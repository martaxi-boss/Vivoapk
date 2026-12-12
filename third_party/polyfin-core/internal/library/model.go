// Package library turns the catalogs of a user's Stremio addons into the
// libraries, collections, titles, seasons and episodes Jellyfin apps browse.
package library

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/eclipse"
	"github.com/moodiness/polyfin/internal/stremio"
)

// Kind is what an item is.
type Kind string

const (
	// KindLibrary is a catalog shown as a library.
	KindLibrary Kind = "library"
	// KindCollection is an entry of a collection catalog: a group of
	// catalogs, shown as a Jellyfin collection (BoxSet).
	KindCollection Kind = "collection"
	KindMovie      Kind = "movie"
	KindSeries     Kind = "series"
	KindSeason     Kind = "season"
	KindEpisode    Kind = "episode"
	// KindPerson is someone credited for titles, known by their TMDB
	// identifier, else by name (see PersonID).
	KindPerson Kind = "person"
	// KindChannel is a live TV channel, listed by a tv catalog; KindProgram
	// a programme of its guide.
	KindChannel Kind = "channel"
	KindProgram Kind = "program"
	// KindRecording is a Live TV recording, a file of Polyfin's own (see
	// the recordings package), never listed by the library.
	KindRecording Kind = "recording"
	// KindReplayFolder is a folder of the Replay view: a channel whose
	// provider keeps past programmes; KindReplay is one of them, played
	// from the provider's archive (see replay.go).
	KindReplayFolder Kind = "replayfolder"
	KindReplay       Kind = "replay"
	// The items of Eclipse music addons (see music.go): artists, albums,
	// tracks, the tracks of audiobook addons, and the addons' playlists.
	KindArtist        Kind = "artist"
	KindAlbum         Kind = "album"
	KindTrack         Kind = "track"
	KindAudiobook     Kind = "audiobook"
	KindMusicPlaylist Kind = "musicplaylist"
	// KindVideo is a home video: a title of a local home videos folder,
	// which no metadata addon knows (see VideoType).
	KindVideo Kind = "video"
	// KindFolder is a title of the other or channel type with videos of
	// its own: a folder of videos, each a KindVideo (see othervideos.go).
	KindFolder Kind = "folder"
	// KindExtra is a video a local folder keeps beside a title, and
	// KindThemeSong a theme song: never listed, but reached through the
	// title (see extras.go).
	KindExtra     Kind = "extra"
	KindThemeSong Kind = "themesong"
)

// Home videos are the titles of local home videos folders, of their own
// Stremio type and identifiers: no other addon is asked to describe them
// or for their streams (see describe and streamServing), and their
// libraries are Jellyfin's homevideos.
const (
	VideoType     = "polyfin.homevideo"
	VideoIDPrefix = "polyfin-video:"
)

// Plain videos are the files a local movies or shows folder leaves
// unmatched, listed in its library as movies and series of their own,
// named after their files: their identifiers are their folder's, which no
// other addon is asked about (see serves), and they are unrated.
const PlainIDPrefix = "polyfin-plain:"

// Item is something a Jellyfin app can browse.
type Item struct {
	ID   accounts.ID
	Kind Kind
	Name string
	// ParentID is the folder the item was listed in; zero for libraries.
	ParentID accounts.ID
	// CollectionType is the content of a library: "movies", "tvshows",
	// "boxsets", or empty for mixed content. LocalFolder tells a library,
	// or an item of music, is a local folder's.
	CollectionType  string
	LocalFolder     bool
	Overview        string
	Genres          []string
	ProductionYear  int
	PremiereDate    *time.Time
	EndDate         *time.Time
	Runtime         time.Duration
	CommunityRating float64
	OfficialRating  string
	// Added is when the title was added: a title of an IPTV source or a
	// local folder by the date its catalog sorts it by (see
	// stremio.Meta.Added), with its seasons and episodes; one of an
	// addon's catalog when Polyfin first saw it there, set by the
	// listings sorted by it (see CatalogPool). nil when unknown.
	Added *time.Time
	// Language is the original language a title's addon gives, as it
	// writes it, empty when it gives none.
	Language string
	// OriginalTitle is a title's name as its addon gives it, which the
	// metadata editor may change apart from its name; SortName, when set,
	// is what it sorts by instead of its name. Taglines and Studios come
	// from TMDB with a movie's or series' credits (see titlesFromTMDB),
	// Tags and CustomRating from an administrator's edits only, which win
	// (see Overrides): addons give none. CriticRating comes from MDBList (see
	// ratings.go), and CommunityRating from it rather than the addon,
	// before an administrator's edits.
	OriginalTitle string
	SortName      string
	Taglines      []string
	Tags          []string
	Studios       []string
	CriticRating  *float64
	CustomRating  string
	// Status is "Continuing" or "Ended" for series.
	Status string
	// ProviderIDs are the external identifiers of a title, an
	// administrator's edit laid over its source's (see providerIDs), and
	// sourceIDs its source's alone when an edit changed them, nil
	// otherwise: what an edit is made against (see Overrides.against).
	ProviderIDs map[string]string
	sourceIDs   map[string]string
	// TMDBFromMoviedb tells that the Tmdb of ProviderIDs is the moviedb_id
	// of the title's description (see stremio.Meta.TmdbFromMoviedb): never
	// one an administrator set.
	TMDBFromMoviedb bool
	// ProductionLocations is a person's place of birth, as Jellyfin gives
	// it (see persondetails.go).
	ProductionLocations []string
	People              []Person
	Trailers            []Trailer
	Images              Images
	// WidePrimary tells that the Primary image is wide, as a library's
	// generated image and the backdrop it finds automatically are, rather
	// than what items of its kind usually show.
	WidePrimary bool
	// PosterShape is the shape the addon gives a title's or collection's
	// poster, stremio.ShapeLandscape or stremio.ShapeSquare, empty for the
	// usual 2:3. An image in place of the addon's poster has none.
	PosterShape string
	// TMDBPoster stands for the poster TMDB may give a movie or series
	// whose addon gives none, or a dead one, before TMDB was asked (see
	// tmdbartwork.go): its tag (see ImageTag) is the Primary image's
	// while Images.Primary is empty, the image looked up when asked for.
	TMDBPoster string
	// FolderID is the folder a video of a title's description belongs to
	// (see othervideos.go), zero for other items.
	FolderID accounts.ID
	// Series and season of seasons and episodes.
	SeriesID    accounts.ID
	SeriesName  string
	SeasonID    accounts.ID
	SeasonName  string
	IndexNumber int
	// ParentIndexNumber is the season number of an episode.
	ParentIndexNumber int
	// DisplayOrder is a series' order of episodes, as Jellyfin names it;
	// EpisodeGroup the TMDB episode group a season of such an order is a
	// season of, empty for the addon's seasons; and Shown where an
	// episode shows in its series' order, nil as aired (see
	// episodeorder.go). The fields above keep the episode's own season
	// and number.
	DisplayOrder string
	EpisodeGroup string
	Shown        *Place
	// SeriesPoster is the Primary artwork of a season's or episode's series;
	// SeasonPoster that of an episode's season, empty when the season has
	// none of its own.
	SeriesPoster string
	SeasonPoster string
	// Contents describes the episodes of a series or season, once the
	// series' episodes are known.
	Contents *Contents
	// Available is false for an episode not released yet.
	Available bool
	// StremioType and StremioID identify the title (or the episode's video)
	// for the addons.
	StremioType string
	StremioID   string
	// The native authorized lineup group, used for the commercial channel menu.
	LiveGroupKey, LiveGroupName string
	// Number is a channel's number: its place among the user's channels.
	Number string
	// StartDate is when a programme begins; it ends at EndDate.
	StartDate *time.Time
	// Channel is the channel a programme is on.
	Channel *Item
	// EpisodeTitle is the title of the episode a programme airs, when its
	// guide gives one.
	EpisodeTitle string
	// New and Repeat tell a programme its XMLTV guide marks new, or
	// previously shown; never both.
	New, Repeat bool
	// Music: a track's album, by name and item, and its artwork; a track's
	// or album's artists, and the artists of a track's album, the first
	// its album artist; whether it is explicit; and how many tracks an
	// album or playlist holds, or albums an artist, when known. ISRC
	// identifies a track's recording. Lyrics tells that a track of a local
	// music folder has lyrics of its own (see Service.TrackLyrics), and
	// NormalizationGain is a local track's or album's gain, in dB (see
	// package loudness), nil while unknown; music addons' come from
	// loudness.Service.
	Album             string
	AlbumID           accounts.ID
	AlbumPoster       string
	Artists           []Credit
	AlbumArtists      []Credit
	Explicit          bool
	ChildCount        *int
	ISRC              string
	Lyrics            bool
	NormalizationGain *float64
	// Container is a track's format, as its addon labels it, until its
	// stream is known.
	Container string
	// ExtraType is an extra's, Jellyfin's (see extras.go).
	ExtraType string
}

// ParentalRating is the rating parental control judges an item by, as
// Jellyfin does: its custom rating, else its official one.
func (i Item) ParentalRating() string {
	if i.CustomRating != "" {
		return i.CustomRating
	}
	return i.OfficialRating
}

// Credit names an artist and the item that stands for them.
type Credit struct {
	ID   accounts.ID
	Name string
}

// Contents describes the episodes under a series or season, or the videos
// of a folder.
type Contents struct {
	// Children counts the seasons of a series, or the episodes of a season,
	// or the videos of a folder.
	Children int
	// Released counts the episodes or videos already released, which last
	// came out at LastReleased and last Runtime together.
	Released     int
	Runtime      time.Duration
	LastReleased *time.Time
	// Videos are a folder's released videos, or the episodes of a season
	// of an episode order (see episodeorder.go), by item: those the user
	// watched count as watched in it.
	Videos []accounts.ID
}

// Images are artwork URLs; empty when the item has none. Banner is only
// ever an administrator's upload or a local folder's image, and Art and
// Disc a local folder's (see Local.Artwork).
type Images struct {
	Primary  string
	Backdrop string
	Logo     string
	Thumb    string
	Banner   string
	Art      string
	Disc     string
	// Frame is a frame of a local episode's file, which shows as its
	// Primary image only when it has no other (see applyLocal); it is no
	// image type of its own.
	Frame string
}

// URL returns the artwork of a Jellyfin image type.
func (i Images) URL(imageType string) string {
	switch strings.ToLower(imageType) {
	case "primary":
		return i.Primary
	case "backdrop":
		return i.Backdrop
	case "logo":
		return i.Logo
	case "thumb":
		return i.Thumb
	case "banner":
		return i.Banner
	case "art":
		return i.Art
	case "disc":
		return i.Disc
	default:
		return ""
	}
}

// Person is someone credited for a title. ID identifies them by name across
// titles; TMDB is their TMDB identifier, when the addon gives one.
type Person struct {
	ID    accounts.ID `json:"-"`
	Name  string      `json:"name"`
	Role  string      `json:"-"`
	Type  string      `json:"-"`
	Image string      `json:"image,omitempty"`
	TMDB  string      `json:"-"`
}

// Trailer is a video presenting a title on a video site's page, which
// apps open in that site's player (see addontrailers.go for the others).
type Trailer struct {
	Name string
	URL  string
}

// itemID derives an item's identifier from its stable key.
func itemID(key string) accounts.ID {
	sum := sha256.Sum256([]byte("polyfin:item:" + key))
	var id accounts.ID
	copy(id[:], sum[:16])
	return id
}

func libraryKey(addon accounts.ID, catalogType, catalogID string) string {
	return "library|" + addon.String() + "|" + catalogType + "|" + catalogID
}

func collectionKey(addon accounts.ID, metaID string) string {
	return "collection|" + addon.String() + "|" + metaID
}

func titleKey(kind Kind, stremioID string) string { return string(kind) + "|" + stremioID }

func seasonKey(seriesID string, season int) string {
	return "season|" + seriesID + "|" + strconv.Itoa(season)
}

func episodeKey(videoID string) string { return "episode|" + videoID }

func personKey(name string) string { return "person|" + strings.ToLower(name) }

// personTMDBKey is the key of the person TMDB identifies as id.
func personTMDBKey(id string) string { return "persontmdb|" + id }

func channelKey(stremioID string) string { return "channel|" + stremioID }

func programKey(channel, programme string) string { return "program|" + channel + "|" + programme }

func replayFolderKey(channel string) string { return "replayfolder|" + channel }

func replayKey(channel string, start time.Time) string {
	return "replay|" + channel + "|" + start.UTC().Format(time.RFC3339)
}

// ImageTag identifies a version of an artwork for HTTP caching; it is empty
// when there is no artwork. It is the URL's, with the stamp of a picture
// that changed behind it folded in (see StampImage).
func ImageTag(url string) string {
	if url == "" {
		return ""
	}
	key := url
	if stamp := ImageStamp(url); stamp != "" {
		key += "\x00" + stamp
	}
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:16])
}

// titleKind maps a Stremio type to a playable title kind. The tv type is
// live TV, which lists channels rather than titles (see LiveCatalog). The
// other and channel types, and every type Polyfin has no use of its own
// for, are videos, or folders of videos, as their descriptions tell (see
// othervideos.go): their identifiers are those of videos either way.
func titleKind(stremioType string) (Kind, bool) {
	switch stremioType {
	case "movie", "anime.movie":
		return KindMovie, true
	case VideoType:
		return KindVideo, true
	case "series", "anime.series", "anime":
		return KindSeries, true
	}
	if otherType(stremioType) {
		return KindVideo, true
	}
	return "", false
}

// collectionType maps a catalog type to the content of its library. An
// Eclipse addon's rows are music libraries, its audiobook rows aside (see
// musicCollectionType). Catalogs of other videos, of any type Polyfin has
// no use of its own for, are home videos (see otherType).
func collectionType(catalogType string) string {
	switch catalogType {
	case "movie", "anime.movie":
		return "movies"
	case "series", "anime.series":
		return "tvshows"
	case "collection":
		return "boxsets"
	case VideoType:
		return "homevideos"
	case eclipse.TypeTrack, eclipse.TypeAlbum, eclipse.TypeArtist, eclipse.TypePlaylist:
		return "music"
	}
	if otherType(catalogType) {
		return "homevideos"
	}
	return ""
}

var (
	yearPattern    = regexp.MustCompile(`\d{4}`)
	runtimePattern = regexp.MustCompile(`(?i)(\d+)\s*(h|hr|hrs|hour|hours|m|min|mins|minute|minutes)?`)
)

// parseRuntime reads durations such as "142 min", "1h 42min", "55min" or "102".
func parseRuntime(text string) time.Duration {
	var total time.Duration
	for _, match := range runtimePattern.FindAllStringSubmatch(text, -1) {
		value, _ := strconv.Atoi(match[1])
		if unit := strings.ToLower(match[2]); strings.HasPrefix(unit, "h") {
			total += time.Duration(value) * time.Hour
		} else {
			total += time.Duration(value) * time.Minute
		}
	}
	return total
}

// parseRating reads an addon's IMDb rating, 0 for none. Text that reads as
// a number that is not finite ("NaN", "Infinity", "1e999") is none, as
// Jellyfin 12.4 keeps none: JSON has no such numbers.
func parseRating(text string) float64 {
	rating, _ := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if math.IsNaN(rating) || math.IsInf(rating, 0) {
		return 0
	}
	return rating
}

func parseDate(text string) *time.Time {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02", "2006"} {
		if parsed, err := time.Parse(layout, text); err == nil {
			parsed = parsed.UTC()
			return &parsed
		}
	}
	return nil
}

// parseYears reads the first and, for "2010-2014", last year of a release.
func parseYears(text string) (first, last int) {
	years := yearPattern.FindAllString(text, 2)
	if len(years) > 0 {
		first, _ = strconv.Atoi(years[0])
	}
	if len(years) > 1 {
		last, _ = strconv.Atoi(years[1])
	}
	return first, last
}

// sourceIDs collects the external identifiers a title's source gives it,
// under the names Jellyfin uses: the identifier of its kind its Stremio
// identifier is, then those of its description, whose TMDB identifier is
// its _tmdbId, else its moviedb_id (see stremio.Meta.TmdbFromMoviedb).
// Only providerIDs and fromMeta read them, to lay administrators' edits
// over them: every other reader of a title's identifiers, of a
// description's TmdbID and TvdbID among them, goes through those.
func sourceIDs(meta stremio.Meta) map[string]string {
	ids := map[string]string{}
	add := func(name, value string) {
		if value != "" && ids[name] == "" {
			ids[name] = value
		}
	}
	id := meta.ID
	switch {
	case strings.HasPrefix(id, "tt"):
		add("Imdb", strings.SplitN(id, ":", 2)[0])
	case strings.HasPrefix(id, "tmdb:"):
		add("Tmdb", strings.SplitN(strings.TrimPrefix(id, "tmdb:"), ":", 2)[0])
	case strings.HasPrefix(id, "tvdb:"):
		add("Tvdb", strings.SplitN(strings.TrimPrefix(id, "tvdb:"), ":", 2)[0])
	}
	add("Imdb", meta.ImdbID)
	add("Tmdb", string(meta.TmdbID))
	add("Tvdb", string(meta.TvdbID))
	return ids
}

// providerIDs returns the external identifiers of the movie or series of
// the item id, which meta describes, under the names Jellyfin uses: every
// reader of a title's identifiers takes them from here, or from an item
// fromMeta filled. An administrator's edit wins over every source (see
// Overrides.TmdbID and identified).
func (s *Service) providerIDs(id accounts.ID, meta stremio.Meta) map[string]string {
	return s.overridesNow().fields[id].identifiers(meta)
}

// ProviderIDs returns the external identifiers of the movie or series of
// kind that meta describes, as providerIDs does.
func (s *Service) ProviderIDs(kind Kind, meta stremio.Meta) map[string]string {
	return s.providerIDs(itemID(titleKey(kind, meta.ID)), meta)
}

// fromMeta fills an item with a title's or collection's metadata, rated
// as country rates it, and a movie's or series' provider identifiers with
// what administrators set of them (see providerIDs).
func (s *Service) fromMeta(item *Item, meta stremio.Meta, country string) {
	// Some addons wrap names in direction marks, which would upset sorting.
	// Names and overviews are bounded as an addon's are (see stremio.Cut),
	// whatever gave them.
	item.Name = stremio.Cut(strings.TrimFunc(meta.Name, func(r rune) bool { return unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) }), stremio.MaxName)
	if item.Kind == KindMovie || item.Kind == KindSeries {
		item.OriginalTitle = item.Name
	}
	item.Overview = stremio.Cut(meta.Description, stremio.MaxOverview)
	item.Genres = slices.Clip(meta.Genres)
	first, last := parseYears(string(meta.ReleaseInfo))
	if first == 0 {
		first, _ = parseYears(string(meta.Year))
	}
	item.ProductionYear = first
	item.PremiereDate = parseDate(meta.Released)
	if item.PremiereDate == nil && first > 0 {
		date := time.Date(first, time.January, 1, 0, 0, 0, 0, time.UTC)
		item.PremiereDate = &date
	}
	item.Runtime = parseRuntime(string(meta.Runtime))
	item.Language = strings.TrimSpace(meta.Language)
	item.CommunityRating = parseRating(string(meta.ImdbRating))
	item.OfficialRating = certification(meta, country)
	s.withFacts(item, meta, last)
	item.Added = meta.Added
	item.Images = Images{Primary: meta.Poster, Backdrop: meta.Background, Logo: meta.Logo, Thumb: meta.LandscapePoster}
	item.PosterShape = meta.Shape()
	item.People = people(meta)
	item.Trailers = append(item.Trailers, siteTrailers(meta)...)
	item.StremioType, item.StremioID = meta.Type, meta.ID
}

// siteTrailers lists the trailers of a description on a video site, which
// apps get as its title's remote trailers. A trailer that links to the
// video itself is an addon trailer, an extra of its own (see
// addontrailers.go).
func siteTrailers(meta stremio.Meta) []Trailer {
	var trailers []Trailer
	for _, trailer := range meta.TrailerLinks() {
		if trailer.Page != "" {
			trailers = append(trailers, Trailer{Name: trailer.Name, URL: trailer.Page})
		}
	}
	return trailers
}

// withFacts fills an item with what a title's metadata tells of its run
// and identity: its end date, of the last year of its release, last, its
// status, and a movie's or series' provider identifiers with what
// administrators set of them (see providerIDs). Those are what listings
// take from a kept description (see withDescribedFacts).
func (s *Service) withFacts(item *Item, meta stremio.Meta, last int) {
	if last > 0 {
		end := time.Date(last, time.December, 31, 0, 0, 0, 0, time.UTC)
		item.EndDate = &end
	}
	// A series whose release closes, "2001-2004", has ended when its
	// description gives no status.
	switch strings.ToLower(meta.Status) {
	case "ended", "canceled", "cancelled":
		item.Status = "Ended"
	case "":
		if last > 0 && item.Kind == KindSeries {
			item.Status = "Ended"
		}
	default:
		item.Status = "Continuing"
	}
	item.ProviderIDs, item.sourceIDs, item.TMDBFromMoviedb = sourceIDs(meta), nil, meta.TmdbFromMoviedb
	if item.Kind == KindMovie || item.Kind == KindSeries {
		s.overridesNow().fields[item.ID].identify(item, meta)
	}
}

// people are the people a description credits, by name, with the TMDB
// identifier the addon gives (see creditedAs).
func people(meta stremio.Meta) []Person {
	var result []Person
	add := func(name, role, kind, image, tmdb string) {
		result = append(result, Person{ID: PersonID(name), Name: name, Role: role, Type: kind, Image: image, TMDB: tmdb})
	}
	if meta.Extras != nil && len(meta.Extras.Cast) > 0 {
		for _, member := range meta.Extras.Cast {
			add(member.Name, member.Character, "Actor", member.Photo, member.PersonTMDB())
		}
	} else {
		for _, name := range meta.Cast {
			add(name, "", "Actor", "", "")
		}
	}
	for _, name := range meta.Director {
		add(name, "Director", "Director", "", "")
	}
	for _, name := range meta.Writer {
		add(name, "Writer", "Writer", "", "")
	}
	return result
}

// released reports whether an episode can already be watched.
func released(video stremio.Video, now time.Time) bool {
	return releasedOn(video, parseDate(video.Released), now)
}

// releasedOn is released for an episode released on date, its Released
// as read (see parseDate). A Released without a time of day, such as
// "2024-03-05", tells the day only: the episode counts as out at the end
// of that day (UTC), not at its first instant.
func releasedOn(video stremio.Video, date *time.Time, now time.Time) bool {
	if video.Available != nil {
		return *video.Available
	}
	if date == nil {
		return true
	}
	if len(strings.TrimSpace(video.Released)) == len(time.DateOnly) {
		return !date.AddDate(0, 0, 1).After(now)
	}
	return !date.After(now)
}
