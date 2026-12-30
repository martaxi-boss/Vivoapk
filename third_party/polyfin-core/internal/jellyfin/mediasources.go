package jellyfin

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/basepath"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
)

// MediaSourceInfo is a version of a video as Jellyfin describes it. Field
// order follows Jellyfin's.
type MediaSourceInfo struct {
	Protocol                            string
	Id                                  string
	Path                                string `json:",omitempty"`
	Type                                string
	Container                           string
	Size                                *int64 `json:",omitempty"`
	Name                                string
	IsRemote                            bool
	ETag                                string
	RunTimeTicks                        *int64 `json:",omitempty"`
	ReadAtNativeFramerate               bool
	IgnoreDts                           bool
	IgnoreIndex                         bool
	GenPtsInput                         bool
	SupportsTranscoding                 bool
	SupportsDirectStream                bool
	SupportsDirectPlay                  bool
	IsInfiniteStream                    bool
	UseMostCompatibleTranscodingProfile bool
	RequiresOpening                     bool
	RequiresClosing                     bool
	RequiresLooping                     bool
	SupportsProbing                     bool
	VideoType                           string `json:",omitempty"`
	HasSegments                         bool
	MediaStreams                        []playback.MediaStream
	MediaAttachments                    []MediaAttachment
	Formats                             []string
	Bitrate                             *int64 `json:",omitempty"`
	// RequiredHttpHeaders is always empty: players ignore it, and sources
	// that need headers are relayed.
	RequiredHttpHeaders        map[string]string
	TranscodingUrl             string `json:",omitempty"`
	TranscodingSubProtocol     string
	TranscodingContainer       string `json:",omitempty"`
	DefaultAudioStreamIndex    *int   `json:",omitempty"`
	DefaultSubtitleStreamIndex *int   `json:",omitempty"`
}

// playable is a movie or an episode with its versions and the subtitle
// files addons offer for it, and the track preferences of the user it is
// described for.
type playable struct {
	item      library.Item
	versions  []library.Version
	subtitles titleSubtitles
	tracks    trackPreferences
	// unstarted tells a torrent version left out for a while, as it could
	// not start (see playback.Service.Unstarted).
	unstarted bool
	// names are the short names of versions, by version, with Version
	// names on Short (see versionNames); nil otherwise.
	names map[accounts.ID]string
}

// name is a version's name: its short name, else the addon's.
func (p playable) name(version library.Version) string {
	if name, ok := p.names[version.ID]; ok {
		return name
	}
	return version.Name
}

// playable gathers a title's versions and subtitles, both asked of the
// addons at once. Versions that recently failed are left out, and the
// others are offered as the version rules and the user's quality group
// have them (see offered); so are subtitles that cannot be listed.
func (h *Handler) playable(ctx context.Context, user accounts.User, item library.Item) (playable, error) {
	p := playable{item: item, tracks: h.titleTracks(ctx, user, item)}
	if item.Kind == library.KindRecording {
		p.versions = h.recordingVersions(ctx, item)
		return p, nil
	}
	var versionsErr error
	var wg sync.WaitGroup
	wg.Go(func() { p.versions, versionsErr = h.Library.Versions(ctx, user, item.ID) })
	var subtitles []library.ExternalSubtitle
	wg.Go(func() {
		if files, err := h.Library.Subtitles(ctx, user, item.ID); err == nil {
			subtitles = files
		}
	})
	wg.Wait()
	h.offer(ctx, user, &p, p.versions)
	p.subtitles = h.keepSubtitles(user, item.ID, subtitles)
	return p, versionsErr
}

// knownPlayable is what item details show of a movie or an episode: the
// versions and subtitles known now, stale lists' included, without waiting
// for addons, which are asked for the others in the background (see
// library.Service.VersionsNow). complete reports whether every addon's
// versions were known, and none asked again. Like playable, it offers the
// versions as the rules and the user's group have them, and the page keeps
// the versions it lists in place (see keptInPlace).
// The page, opened as opened, is told of the versions as they come (see
// versionsChanged). RemuxDB, when on, is asked about the versions it was
// not asked about lately, for a moment at most (see remuxdb.Describe).
func (h *Handler) knownPlayable(ctx context.Context, user accounts.User, item library.Item, opened accounts.ID) (playable, bool, error) {
	p := playable{item: item, tracks: h.titleTracks(ctx, user, item)}
	versions, complete, err := h.Library.VersionsNow(ctx, user, item.ID)
	if err == nil {
		h.watch(user, item.ID, opened)
	}
	h.RemuxDB.Describe(ctx, versions)
	h.offer(ctx, user, &p, versions)
	if err == nil {
		h.watched.show(user.ID, item.ID, p.versions, h.pageKey(ctx, user))
	}
	if subtitles, listed, err := h.Library.SubtitlesNow(ctx, user, item.ID); err == nil {
		p.subtitles = h.shownSubtitles(user, item.ID, subtitles, listed)
	}
	return p, complete, err
}

// cachedPlayable is what listings show of a title's versions: only what is
// already known, stale lists included, as asking addons for every listed
// title is too costly. Like playable, it offers them as the rules and the
// user's group have them.
func (h *Handler) cachedPlayable(ctx context.Context, user accounts.User, item library.Item) playable {
	p := playable{item: item, tracks: h.titleTracks(ctx, user, item)}
	if item.Kind == library.KindRecording {
		p.versions = h.recordingVersions(ctx, item)
		return p
	}
	if versions, ok := h.Library.CachedVersions(ctx, user, item.ID); ok {
		h.offer(ctx, user, &p, versions)
	}
	p.subtitles, _ = h.keptSubtitles(user, item.ID)
	return p
}

// offered leaves out of item's versions those that recently failed, but
// the torrents that did not start in time (see playback.Unstarted), which
// stay in place for the user to pick, a play that picks none skipping
// them (see choose); and, with the version rules or the user's quality
// group, versions naming another title, or versions known not to be ready
// on their debrid service, those they hide, ordering the others (see
// ordered), for the app asking (see appOrder). The version an
// administrator pinned for the title comes first (see pinnedFirst).
func (h *Handler) offered(ctx context.Context, user accounts.User, item library.Item, versions []library.Version) []library.Version {
	versions = slices.DeleteFunc(versions, func(v library.Version) bool { return h.Playback.Failed(v.ID) && !h.didNotStart(v) })
	if h.reordered(ctx, user) || slices.ContainsFunc(versions, elsewhere) || slices.ContainsFunc(versions, uncached) {
		versions = h.ordered(ctx, user, item, versions)
	}
	return h.pinnedFirst(ctx, versions)
}

// offer has p offer its title's versions, of versions, to user (see
// offered), named as the setting has them (see versionNames).
func (h *Handler) offer(ctx context.Context, user accounts.User, p *playable, versions []library.Version) {
	p.versions = h.offered(ctx, user, p.item, versions)
	p.names = h.versionNames(ctx, p.item, p.versions)
}

// pinnedFirst moves the version an administrator pinned for the title
// first among its versions, the others keeping their order. A pin moves
// only a version offered: it brings back none that failed lately, that a
// rule hides or that the user's quality group leaves out, and a pinned
// file no addon lists any more leaves the order as it is.
func (h *Handler) pinnedFirst(ctx context.Context, versions []library.Version) []library.Version {
	if len(versions) < 2 {
		return versions
	}
	pin, ok := h.Library.PinnedVersion(ctx, versions[0].Item)
	if !ok {
		return versions
	}
	if i := slices.IndexFunc(versions, func(v library.Version) bool { return v.ID == pin.Version }); i > 0 {
		pinned := versions[i]
		copy(versions[1:i+1], versions[:i])
		versions[0] = pinned
	}
	return versions
}

// versionSubtitles are a version's subtitle files as its streams list them,
// for user (see titleSubtitles). front come first: the files of its title
// first described, titles of them, then its own (see versionFiles). Its
// tracks follow, then later, the title's files listed since, among the
// text copies of its picture subtitles (see tailItems).
type versionSubtitles struct {
	front  []library.ExternalSubtitle
	titles int
	later  []library.ExternalSubtitle
	user   accounts.ID
}

// streams describes the files before the tracks as the streams they are.
// Those a user added and the version's own are marked as made for the
// video, which ranks them before the addons' files for the title (see
// trackPreferences.subtitle).
func (s versionSubtitles) streams() []playback.ExternalSubtitle {
	streams := externalStreams(s.front)
	for i := range streams {
		streams[i].Own = i >= s.titles || s.front[i].Uploaded
	}
	return streams
}

// externals are the subtitle files a version lists before its tracks (see
// versionFiles).
func (h *Handler) externals(ctx context.Context, p playable, version library.Version) []playback.ExternalSubtitle {
	return h.versionFiles(ctx, p.subtitles, version).streams()
}

// versionFiles lists the subtitle files of a version: first its title's
// first described, those users added then the addons', followed by its
// own: beside a local file or listed with its stream, then inside its
// torrent (see playback.Service.TorrentSubtitles); after its tracks, its
// title's listed since. A file an addon lists for the title once the list
// was kept thus moves none of the version's own streams.
func (h *Handler) versionFiles(ctx context.Context, titles titleSubtitles, version library.Version) versionSubtitles {
	first := titles.files[:titles.first:titles.first]
	files := versionSubtitles{front: first, titles: len(first), later: titles.files[titles.first:], user: titles.user}
	if inside := h.Playback.TorrentSubtitles(ctx, version); len(version.Subtitles) > 0 || len(inside) > 0 {
		files.front = slices.Concat(first, version.Subtitles, inside)
	}
	return files
}

// tailItems are what a version of item lists after its tracks (see
// playback.AppendTail), in the order they were first listed for the
// user of files (see tailOrder): the text copies of its picture subtitles
// that were read, once it is analyzed, and its title's files listed later.
// One missing from this answer is skipped, those after it closing up, and
// comes back at its place. The copies follow the version's own analysis,
// never RemuxDB's description; when they cannot be read, those listed
// before are listed still, as a database error or a request given up
// says nothing of them. persist keeps the order of what is listed for the
// first time, as descriptions do.
func (h *Handler) tailItems(ctx context.Context, item accounts.ID, version library.Version, files versionSubtitles, analysis media.Analysis,
	analyzed, persist bool) []playback.TailItem {
	var copies []playback.TextCopy
	known := true
	if analyzed {
		var err error
		copies, err = h.Playback.TextCopies(ctx, version, analysis, files.front)
		known = err == nil
	}
	if known && len(copies) == 0 && len(files.later) == 0 {
		return nil
	}
	slots := make([]int, len(copies))
	for i, c := range copies {
		slots[i] = c.Slot
	}
	later := externalStreams(files.later)
	order := h.tailOrder(files.user, item, version.ID, slots, len(later), persist)
	items := make([]playback.TailItem, 0, len(order))
	for _, entry := range order {
		switch slot := -1 - entry; {
		case entry >= 0 && entry < len(later):
			later[entry].Own = files.later[entry].Uploaded
			items = append(items, playback.TailItem{File: later[entry], Later: entry})
		case entry < 0 && analyzed && (!known || slices.Contains(slots, slot)):
			// The original as the version's streams list it now.
			if original, ok := playback.CopyOriginal(analysis, files.front, slot); ok {
				items = append(items, playback.TailItem{Copy: &playback.TextCopy{Original: original, Slot: slot}})
			}
		}
	}
	return items
}

// tailAt returns what a version of item lists at index past its tracks
// (see tailItems), and whether index names one.
func (h *Handler) tailAt(ctx context.Context, item accounts.ID, version library.Version, files versionSubtitles, index int) (playback.TailItem, bool) {
	analysis, known, analyzed := h.knownAnalysis(ctx, version)
	if !known {
		analysis = media.Analysis{}
	}
	at := index - playback.TailBase(analysis, len(files.front))
	if at < 0 {
		return playback.TailItem{}, false
	}
	items := h.tailItems(ctx, item, version, files, analysis, analyzed, false)
	if at >= len(items) {
		return playback.TailItem{}, false
	}
	return items[at], true
}

// knownAnalysis tells a version's tracks as its descriptions do: its
// analysis, when analyzed, else RemuxDB's description of its file, when
// known.
func (h *Handler) knownAnalysis(ctx context.Context, version library.Version) (analysis media.Analysis, known, analyzed bool) {
	analysis, analyzed = h.Playback.Analyzed(ctx, version.ID)
	known = analyzed
	if !known {
		analysis, known = h.RemuxDB.Described(version)
	}
	return analysis, known, analyzed
}

// currentFile returns a version's subtitle file to serve now: one of its
// own listed with its stream as it is now, as the links an addon lists
// with a stream expire with its version list (see
// library.Service.VersionSubtitle). A file inside a torrent, or one of the
// title's, is served as it is.
func (h *Handler) currentFile(ctx context.Context, version library.Version, file library.ExternalSubtitle) (library.ExternalSubtitle, error) {
	if file.Torrent != nil || !slices.ContainsFunc(version.Subtitles, func(own library.ExternalSubtitle) bool { return own.ID == file.ID }) {
		return file, nil
	}
	return h.Library.VersionSubtitle(ctx, version, file)
}

// pictureCodecs are the codecs of the picture subtitle files beside local
// files, by their format, as Jellyfin names them: PGS files, and VobSub
// pairs, by their .idx file.
var pictureCodecs = map[string]string{"sup": "PGSSUB", "idx": "DVDSUB"}

// pictureFile reports whether a subtitle file is pictures, which Polyfin
// serves as they are or burns in, but never converts.
func pictureFile(file library.ExternalSubtitle) bool {
	return pictureCodecs[file.Format] != ""
}

// externalStreams describes subtitle files as the streams they are.
func externalStreams(files []library.ExternalSubtitle) []playback.ExternalSubtitle {
	result := make([]playback.ExternalSubtitle, len(files))
	for i, subtitle := range files {
		// Addon files are served as SubRip whatever they are; a file a user
		// added or a local file keeps its format, as Jellyfin names its
		// external files.
		codec := "subrip"
		if subtitle.Format != "" {
			codec = cmp.Or(subtitleCodecs[subtitle.Format], pictureCodecs[subtitle.Format])
		}
		result[i] = playback.ExternalSubtitle{Language: subtitle.Language, Title: subtitle.Title, Codec: codec,
			Forced: subtitle.Forced, HearingImpaired: subtitle.HearingImpaired, Default: subtitle.Default}
	}
	return result
}

// openedIndex is the index, among versions, of the version an item opened
// as opened stands for: the version of that identifier, else the first,
// for the title's own identifier or a version no longer listed.
func openedIndex(opened accounts.ID, versions []library.Version) int {
	return max(slices.IndexFunc(versions, func(v library.Version) bool { return v.ID == opened }), 0)
}

// sourceID names a version as a media source: the version the item was
// opened as (see openedIndex) carries the identifier it was opened with,
// as Jellyfin names a single version after its item and apps look for the
// source carrying the item's id; the others carry their own. A title
// opened by its own identifier thus names its first version after itself.
func sourceID(opened accounts.ID, version library.Version, stands bool) accounts.ID {
	if stands {
		return opened
	}
	return version.ID
}

// mediaSources describes an item's versions for item details and listings,
// where Jellyfin evaluates no device profile: every version is playable,
// and named, when the setting is on, for the last PlaybackInfo profile of
// the device asking (see detailsNamer). opened is the identifier the item
// was asked by. The versions keep their order whatever version the item was
// opened as: Jellyfin 12.2 puts the source of a version opened as an item
// first, which jellyfin-web's version menu, opening the version picked,
// shows as the list reordering itself.
func (h *Handler) mediaSources(r *http.Request, p playable, opened accounts.ID) []MediaSourceInfo {
	at := openedIndex(opened, p.versions)
	n := h.detailsNamer(r, p.item)
	sources := make([]MediaSourceInfo, len(p.versions))
	for i, version := range p.versions {
		sources[i] = h.describedSource(r, p, version, sourceID(opened, version, i == at), n)
	}
	return sources
}

// describedSource describes a version as item details do, without a
// device profile: playable as it is, unless it is not one file, its tracks
// as far as it was analyzed, or, until it is, as RemuxDB describes its
// file. With n, a version whose tracks are known is named for n's profile
// (see playName); one whose tracks are unknown, with an estimate from its
// labels, which names it only (see likelyName).
func (h *Handler) describedSource(r *http.Request, p playable, version library.Version, id accounts.ID, n *versionNamer) MediaSourceInfo {
	analysis, known, analyzed := h.knownAnalysis(r.Context(), version)
	source := h.baseSource(r, p, version, id, analysis, known, analyzed)
	whole := !h.Playback.ReadsInput(version)
	source.SupportsDirectPlay, source.SupportsDirectStream = whole, whole
	if known {
		source.Container = playback.DisplayContainer(analysis, version.Filename)
		source.DefaultAudioStreamIndex = p.tracks.audio(source.MediaStreams)
		if n != nil {
			source.Name = h.playName(n, p, version, source.MediaStreams, analysis)
		}
	} else if n != nil {
		source.Name = h.likelyName(r.Context(), n, p, version)
	}
	source.DefaultSubtitleStreamIndex = p.tracks.subtitle(source.MediaStreams, source.DefaultAudioStreamIndex)
	if h.knownAndroidMKVPlayer(r.Context(), analysis, source.MediaStreams) {
		projectAndroidMKV(&source)
	}
	return source
}

// placeholderSource stands for a title's versions in a listing or its
// details when none is known yet: its identifier is the item's, which plays
// the first version.
func (h *Handler) placeholderSource(r *http.Request, item library.Item) MediaSourceInfo {
	version := library.Version{ID: item.ID, Item: item.ID, Name: item.Name, Runtime: item.Runtime}
	source := h.baseSource(r, playable{item: item}, version, item.ID, media.Analysis{}, false, false)
	source.SupportsDirectPlay, source.SupportsDirectStream = true, true
	return source
}

// baseSource fills what every description of a version shares. analysis
// tells the version's tracks when known: its analysis, when analyzed, or
// RemuxDB's description of its file.
func (h *Handler) baseSource(r *http.Request, p playable, version library.Version, id accounts.ID, analysis media.Analysis, known, analyzed bool) MediaSourceInfo {
	source := MediaSourceInfo{
		Protocol:               "Http",
		Id:                     id.String(),
		Type:                   "Default",
		Container:              containerOfName(version.Filename),
		Name:                   p.name(version),
		IsRemote:               true,
		ETag:                   version.ID.String(),
		SupportsProbing:        true,
		VideoType:              "VideoFile",
		MediaAttachments:       []MediaAttachment{},
		Formats:                []string{},
		RequiredHttpHeaders:    map[string]string{},
		TranscodingSubProtocol: "http",
	}
	source.Path = h.streamURL(r, p.item.ID, id, version, source.Container, mustRelay(r, version) || h.boostRelay(r))
	// jellyfin-web asks for the segments of the version it plays only when
	// the version says it has some: movies and episodes may, while the skip
	// buttons are on and a segment database is asked, or the version's own
	// chapters name an intro, a recap, a preview or credits (see
	// versionSegments), or an intro or credits were found in the audio of
	// an episode's local file (see audioSegments); recordings may when
	// commercial breaks were found in them (see package commercials).
	switch p.item.Kind {
	case library.KindMovie, library.KindEpisode:
		source.HasSegments = h.Accounts.Settings().SkipButtons && (h.Segments.Asks() || known && len(chapterSegments(analysis)) > 0 ||
			p.item.Kind == library.KindEpisode && h.foundInAudio(r.Context(), version))
	case library.KindRecording:
		source.HasSegments = h.Commercials.Has(r.Context(), p.item.ID)
	}
	size, runtime := version.Size, version.Runtime
	source.MediaStreams = h.sourceStreams(r.Context(), p, version, analysis, known, analyzed)
	if known {
		source.MediaAttachments = mediaAttachments(analysis)
		size = cmp.Or(analysis.Size, size)
		runtime = cmp.Or(analysis.Duration, runtime)
		if analysis.Bitrate > 0 {
			source.Bitrate = new(analysis.Bitrate)
		}
	}
	if size > 0 {
		source.Size = new(size)
	}
	if runtime > 0 {
		source.RunTimeTicks = new(int64(runtime / 100))
		if source.Bitrate == nil && size > 0 {
			source.Bitrate = new(int64(float64(size*8) / runtime.Seconds()))
		}
	}
	return source
}

// sourceStreams lists a version's streams as baseSource describes them:
// the subtitle files, then its tracks when analysis tells them, then what
// comes after them (see tailItems), numbered 0, 1, 2 and so on, as
// Jellyfin numbers them, since some apps read a stream by its place.
func (h *Handler) sourceStreams(ctx context.Context, p playable, version library.Version, analysis media.Analysis, known, analyzed bool) []playback.MediaStream {
	language := h.Accounts.Settings().Language
	files := h.versionFiles(ctx, p.subtitles, version)
	var streams []playback.MediaStream
	if known {
		streams = playback.MediaStreams(analysis, files.streams(), language)
	} else {
		analysis = media.Analysis{}
		streams = playback.ExternalStreams(files.streams(), language)
	}
	items := h.tailItems(ctx, p.item.ID, version, files, analysis, analyzed, true)
	if len(items) == 0 {
		return streams
	}
	return playback.AppendTail(streams, playback.TailBase(analysis, len(files.front)), items, language)
}

// versionStreams lists a version's streams as describedSource describes
// them.
func (h *Handler) versionStreams(ctx context.Context, p playable, version library.Version) []playback.MediaStream {
	analysis, known, analyzed := h.knownAnalysis(ctx, version)
	return h.sourceStreams(ctx, p, version, analysis, known, analyzed)
}

// textCopyOf is the index of the text copy of the subtitle of index
// index among streams, -1 when it has none.
func textCopyOf(streams []playback.MediaStream, index int) int {
	for _, stream := range streams {
		if stream.CopyOf != nil && *stream.CopyOf == index {
			return stream.Index
		}
	}
	return -1
}

// streamURL is the address players fetch a version from when they use a
// media source's Path. Players send no credentials with it, so it carries a
// grant signed for the caller (see keyedGrant), which tells whether Polyfin
// must relay the source rather than redirect the player to it; a relayed
// one also says so in relayParameter, for Polyfin's script (see
// boostRelay). The grant names the caller's device: the bytes of the
// address are that device's playback's (see mediaDevice).
func (h *Handler) streamURL(r *http.Request, item, sourceID accounts.ID, version library.Version, container string, relay bool) string {
	query := url.Values{
		"static":        {"true"},
		"mediaSourceId": {sourceID.String()},
		"Tag":           {version.ID.String()},
		grantParameter:  {h.grant(keyedGrant(r, version.ID, relay))},
	}
	if relay {
		query.Set(relayParameter, "1")
	}
	extension := container
	if container == "hls" {
		// Players recognize HLS by the extension.
		extension = "m3u8"
	}
	return baseURL(r) + "/Videos/" + item.String() + "/stream." + extension + "?" + query.Encode()
}

// grantParameter carries a signed grant in the URLs Polyfin makes.
const grantParameter = "PolyfinGrant"

// relayParameter marks the address of a version Polyfin relays rather
// than redirecting the player to its source.
const relayParameter = "PolyfinRelay"

// mustRelay reports whether a player cannot follow a redirect to the
// version's source: one that refuses redirects from http to https (see
// refusesCrossProtocolRedirects), reaching Polyfin over http, is relayed
// https sources.
func mustRelay(r *http.Request, version library.Version) bool {
	return requestScheme(r) == "http" && strings.HasPrefix(version.URL, "https:") && refusesCrossProtocolRedirects(r)
}

// refusesCrossProtocolRedirects reports whether the player making r
// never follows a redirect from http to https: Findroid's ExoPlayer, known
// by its client name, and the players on Android's default HTTP stack
// (HttpURLConnection, whose User-Agent starts with "Dalvik/") or the
// JDK's ("Java/"), known by the stream request itself, as the client name
// of a PlaybackInfo request is that of the app's API client.
func refusesCrossProtocolRedirects(r *http.Request) bool {
	if strings.Contains(strings.ToLower(callerFrom(r.Context()).Device.Client), "findroid") {
		return true
	}
	agent := r.Header.Get("User-Agent")
	return strings.HasPrefix(agent, "Dalvik/") || strings.HasPrefix(agent, "Java/")
}

// baseURL is the address the player reached Polyfin at, with the base
// path it came under (see basepath): a reverse proxy that forwards only
// /jellyfin to Polyfin then receives the requests to the addresses
// Polyfin builds on it, as Jellyfin's own addresses carry its BaseUrl.
func baseURL(r *http.Request) string {
	host := r.Host
	if forwarded := r.Header.Get("X-Forwarded-Host"); forwarded != "" {
		host, _, _ = strings.Cut(forwarded, ",")
	}
	return requestScheme(r) + "://" + strings.TrimSpace(host) + basepath.Of(r)
}

func requestScheme(r *http.Request) string {
	if r.TLS != nil || strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
		return "https"
	}
	return "http"
}

// fileContainer is the container a version's file is described and
// served as: the one its analysis found, named as item details name it
// (see playback.DisplayContainer), else the one its file name suggests.
// A source may name its file wrongly, and answer with a wrong type too.
func fileContainer(analysis media.Analysis, known bool, filename string) string {
	if known {
		if container := playback.DisplayContainer(analysis, filename); container != "" {
			return container
		}
	}
	return containerOfName(filename)
}

// versionContainer is fileContainer for a version, as far as it was
// analyzed, or, until it is, as RemuxDB describes its file, as its media
// sources describe it.
func (h *Handler) versionContainer(ctx context.Context, version library.Version) string {
	analysis, known := h.Playback.Analyzed(ctx, version.ID)
	if !known {
		analysis, known = h.RemuxDB.Described(version)
	}
	return fileContainer(analysis, known, version.Filename)
}

// containerOfName guesses a container from a file name until the version
// is analyzed.
func containerOfName(filename string) string {
	switch strings.ToLower(strings.TrimPrefix(path.Ext(filename), ".")) {
	case "mp4", "m4v":
		return "mp4"
	case "webm":
		return "webm"
	case "avi":
		return "avi"
	case "mov":
		return "mov"
	case "ts", "m2ts", "mts", "m2t", "tp", "trp":
		return "ts"
	case "mpg", "mpeg", "vob":
		return "mpeg"
	case "m3u8":
		return "hls"
	default:
		return "mkv"
	}
}

// subtitleURL is a subtitle's DeliveryUrl: relative, as Jellyfin writes
// it, with a grant for the caller (see deliveryQuery).
func (h *Handler) subtitleURL(r *http.Request, item, sourceID accounts.ID, index int, format string) string {
	return "/Videos/" + hyphenated(item) + "/" + sourceID.String() + "/Subtitles/" + strconv.Itoa(index) + "/0/Stream." + format + h.deliveryQuery(r)
}

// deliveryQuery is the query of a DeliveryUrl made for r's caller: a
// grant given to the caller (see keyedGrant), for its device, or for an
// API key's caller naming the key, for the user it named. Jellyfin writes
// the caller's token there, which would open the whole API to whoever
// reads the address; a grant plays media alone, and ends with the device's
// sign-in or the key. Empty for a request made with neither.
func (h *Handler) deliveryQuery(r *http.Request) string {
	if callerFrom(r.Context()).Token == "" {
		return ""
	}
	return "?" + grantParameter + "=" + h.grant(keyedGrant(r, accounts.ID{}, false))
}
