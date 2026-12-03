package jellyfin

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/lyrics"
)

// The music of Eclipse addons reaches Jellyfin apps as Jellyfin's music
// libraries do: artists, albums, songs (Audio), audiobooks and playlists,
// listed by /Items and the artist routes, with instant mixes and lyrics.

func (h *Handler) musicRoutes(rt *router) {
	signedIn := func(method, pattern string, handler http.HandlerFunc) {
		rt.handle(method, pattern, h.authenticated(handler))
	}
	signedIn(http.MethodGet, "/Artists", h.artists)
	signedIn(http.MethodGet, "/Artists/AlbumArtists", h.artists)
	signedIn(http.MethodGet, "/Artists/{name}", h.artistByName)
	signedIn(http.MethodGet, "/Artists/InstantMix", h.instantMix)
	signedIn(http.MethodGet, "/MusicGenres/InstantMix", h.instantMix)
	for _, prefix := range []string{"/Items", "/Albums", "/Artists", "/Songs", "/Playlists", "/MusicGenres"} {
		signedIn(http.MethodGet, prefix+"/{itemId}/InstantMix", h.instantMix)
	}
	// Addons give no genres per track: the music genre lists are empty, as
	// on a Jellyfin server whose music has no genre tags.
	signedIn(http.MethodGet, "/MusicGenres", h.emptyQueryResult)
	signedIn(http.MethodGet, "/Audio/{itemId}/Lyrics", h.lyrics)
	// Jellyfin keeps the lyrics search, its downloads, and the upload and
	// removal of lyrics to users who may manage lyrics, and to API keys.
	// Polyfin, without that permission, keeps them to administrators, API
	// keys among them, to whom jellyfin-web shows its lyrics editor; others
	// get an empty 403 before anything is read, as on Jellyfin.
	lyricsManager := func(method, pattern string, handler http.HandlerFunc) {
		signedIn(method, pattern, func(w http.ResponseWriter, r *http.Request) {
			if !callerFrom(r.Context()).User.IsAdministrator {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			handler(w, r)
		})
	}
	lyricsManager(http.MethodGet, "/Audio/{itemId}/RemoteSearch/Lyrics", h.remoteLyrics)
	lyricsManager(http.MethodPost, "/Audio/{itemId}/RemoteSearch/Lyrics/{lyricId}", h.downloadRemoteLyrics)
	lyricsManager(http.MethodDelete, "/Audio/{itemId}/Lyrics", h.deleteLyrics)
	lyricsManager(http.MethodPost, "/Audio/{itemId}/Lyrics", h.uploadLyrics)
}

// credits names artists as Jellyfin lists them with their items.
func credits(list []library.Credit) *[]NameGuidPair {
	result := make([]NameGuidPair, 0, len(list))
	for _, c := range list {
		result = append(result, NameGuidPair{Name: c.Name, Id: c.ID.String()})
	}
	return &result
}

func creditNames(list []library.Credit) *[]string {
	names := make([]string, 0, len(list))
	for _, c := range list {
		names = append(names, c.Name)
	}
	return &names
}

// describeMusic adds to a DTO what describes music: a song's album and
// artists, and whether it has lyrics (those LRCLIB gave, or its own in a
// local music folder), an album's artists and, in its details, its tracks
// and length, as Jellyfin's do; an artist's details count their albums.
// Its album artist is the first of its album's artists, as on Jellyfin. A
// song or album has its gain, nil while unknown (see Handler.gains).
func describeMusic(dto *BaseItemDto, item library.Item, fields fieldSet, detail, hasLyrics bool, gain *float64) {
	if !library.MusicKind(item.Kind) {
		return
	}
	albumArtists := item.AlbumArtists
	if len(albumArtists) > 0 {
		dto.AlbumArtist = albumArtists[0].Name
	}
	hasLyrics = hasLyrics || item.Lyrics
	children := 0
	if item.ChildCount != nil {
		children = *item.ChildCount
	}
	switch item.Kind {
	case library.KindTrack, library.KindAudiobook:
		dto.HasLyrics = new(hasLyrics)
		if dto.Container == "" && item.Kind == library.KindTrack {
			// Until its stream is described: the format its addon labels it with.
			dto.Container = audioContainer(item.Container, "")
		}
		dto.Album = item.Album
		if item.AlbumID != (accounts.ID{}) {
			dto.AlbumId = item.AlbumID.String()
			dto.AlbumPrimaryImageTag = library.ImageTag(item.AlbumPoster)
		}
		if item.IndexNumber > 0 {
			dto.IndexNumber = new(item.IndexNumber)
		}
		// A disc number, which local music folders tell.
		if item.ParentIndexNumber > 0 {
			dto.ParentIndexNumber = new(item.ParentIndexNumber)
		}
		dto.Artists, dto.ArtistItems, dto.AlbumArtists = creditNames(item.Artists), credits(item.Artists), credits(albumArtists)
		if item.Kind == library.KindTrack {
			dto.NormalizationGain = gain
		}
	case library.KindAlbum:
		dto.Artists, dto.ArtistItems, dto.AlbumArtists = creditNames(item.Artists), credits(item.Artists), credits(albumArtists)
		dto.NormalizationGain = gain
		if detail {
			dto.ChildCount, dto.RecursiveItemCount = new(children), new(children)
			dto.CumulativeRunTimeTicks = new(int64(item.Runtime / 100))
			dto.DateLastMediaAdded = new(Time(time.Time{}))
		} else {
			listedCounts(dto, item, fields, children)
		}
	case library.KindArtist:
		// Jellyfin gives artists no length of their own.
		dto.RunTimeTicks = new(int64(0))
		if detail {
			dto.ChildCount, dto.RecursiveItemCount, dto.AlbumCount = new(children), new(0), new(children)
			dto.SongCount, dto.ArtistCount, dto.MovieCount, dto.SeriesCount = new(0), new(0), new(0), new(0)
			dto.EpisodeCount, dto.TrailerCount, dto.MusicVideoCount, dto.ProgramCount = new(0), new(0), new(0), new(0)
			dto.CumulativeRunTimeTicks = new(int64(0))
			dto.DateLastMediaAdded = new(Time(time.Time{}))
		} else {
			listedCounts(dto, item, fields, 0)
		}
	case library.KindMusicPlaylist:
		if detail {
			dto.ChildCount, dto.RecursiveItemCount = new(children), new(children)
			dto.CumulativeRunTimeTicks = new(int64(item.Runtime / 100))
		} else {
			listedCounts(dto, item, fields, children)
		}
	}
}

// listedCounts gives a listed album, artist or playlist the counts its
// details give, ChildCount its known number of children and
// RecursiveItemCount recursive, when the listing asks for them: only once
// Polyfin knows its children, as a listing asks no addon for them.
func listedCounts(dto *BaseItemDto, item library.Item, fields fieldSet, recursive int) {
	if item.ChildCount == nil {
		return
	}
	if fields.has("ChildCount") {
		dto.ChildCount = new(*item.ChildCount)
	}
	if fields.has("RecursiveItemCount") {
		dto.RecursiveItemCount = new(recursive)
	}
}

// musicKinds are the item types of music, by the name Jellyfin gives
// them.
var musicKinds = map[string]library.Kind{
	"musicartist": library.KindArtist, "musicalbum": library.KindAlbum, "audio": library.KindTrack,
	"audiobook": library.KindAudiobook, "playlist": library.KindMusicPlaylist,
}

// requestedMusicKinds lists the kinds of music a listing's item types
// include, and whether it includes nothing else.
func requestedMusicKinds(r *http.Request) (kinds []library.Kind, onlyMusic bool) {
	include := listQuery(r, "includeItemTypes")
	onlyMusic = len(include) > 0
	for _, name := range include {
		if kind, ok := musicKinds[strings.ToLower(name)]; ok {
			if !slices.Contains(kinds, kind) {
				kinds = append(kinds, kind)
			}
		} else {
			onlyMusic = false
		}
	}
	return kinds, onlyMusic
}

// musicSearchKinds lists the kinds of music a search can return given the
// request's type filters.
func musicSearchKinds(keep func(library.Item) bool) []library.Kind {
	var kinds []library.Kind
	for _, kind := range []library.Kind{library.KindTrack, library.KindAudiobook, library.KindAlbum, library.KindArtist, library.KindMusicPlaylist} {
		if keep(library.Item{Kind: kind}) {
			kinds = append(kinds, kind)
		}
	}
	return kinds
}

// guidsOf binds the identifiers of list parameters, leaving out those that
// are not.
func guidsOf(r *http.Request, names ...string) []accounts.ID {
	var ids []accounts.ID
	for _, name := range names {
		for _, raw := range listQuery(r, name) {
			if id, ok := parseGUID(raw); ok {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// musicListing answers the listings of music: a music library's, an
// album's, an artist's or a playlist's children, the tracks or albums of
// artists and albums named, or, without a folder, the music of every music
// library when only music is asked for. It reports whether it answered.
func (h *Handler) musicListing(w http.ResponseWriter, r *http.Request, user accounts.User, parent accounts.ID, hasParent bool, start, limit int) bool {
	kinds, onlyMusic := requestedMusicKinds(r)
	recursive, _ := boolQuery(r, "recursive")
	q := library.MusicQuery{Parent: parent, Kinds: kinds, Recursive: recursive,
		ArtistIDs: guidsOf(r, "artistIds", "albumArtistIds", "contributingArtistIds"), AlbumIDs: guidsOf(r, "albumIds")}
	switch {
	case len(q.ArtistIDs) > 0 || len(q.AlbumIDs) > 0:
		if !hasParent {
			q.Parent = accounts.ID{}
		}
	case hasParent:
		folder, err := h.Library.MusicFolder(r.Context(), user, parent)
		if err != nil {
			h.internalError(w, r, err)
			return true
		}
		if !folder {
			return false
		}
	case onlyMusic && recursive:
	default:
		return false
	}
	items, err := h.Library.Music(r.Context(), user, q)
	if errors.Is(err, library.ErrNotFound) {
		processingError(w, http.StatusBadRequest)
		return true
	}
	if err != nil {
		h.browseError(w, r, err)
		return true
	}
	h.writeMusic(w, r, user, items, start, limit, nil)
	return true
}

// writeMusic answers a page of music, kept by the request's type, name,
// genre and state filters, and sorted as it asks, else by sorting. A genre
// of music's page lists its albums by genreIds.
func (h *Handler) writeMusic(w http.ResponseWriter, r *http.Request, user accounts.User, items []library.Item, start, limit int, sorting []string) {
	keep := itemTypeFilter(r)
	inRange := letterRange(r)
	items = slices.DeleteFunc(items, func(item library.Item) bool { return !keep(item) || !inRange(sortName(item)) })
	if genres, _ := nameFilterOf(r); len(genres.names) > 0 || len(genres.genreIDs) > 0 {
		items = slices.DeleteFunc(items, func(item library.Item) bool { return !slices.ContainsFunc(item.Genres, genres.matches) })
	}
	state, err := h.userState(r.Context(), user, items)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	if f, ok := stateFilterOf(r); ok {
		items = slices.DeleteFunc(items, func(item library.Item) bool { return !f.keeps(item, state) })
	}
	if keys := listQuery(r, "sortBy"); len(keys) > 0 {
		sorting = keys
	}
	sortMusic(items, sorting, listQuery(r, "sortOrder"), state)
	total := len(items)
	from := min(max(start, 0), total)
	page := items[from:min(from+max(limit, 0), total)]
	writeJSON(w, http.StatusOK, QueryResult{Items: h.listDtos(r, user, page, requestedFields(r), state), TotalRecordCount: total, StartIndex: start})
}

// sortName is what items sort by name on, and their SortName: the sort
// name an administrator set, else their name, without regard to case. An
// episode's name follows its season and number where it shows, padded to
// three and four digits as Jellyfin's are, "001 - 0002 - name", so that
// episodes sorted by name come in order.
func sortName(item library.Item) string {
	if item.SortName != "" {
		return strings.ToLower(item.SortName)
	}
	name := strings.ToLower(strings.TrimSpace(item.Name))
	if item.Kind == library.KindEpisode {
		season, number := listedNumbers(item)
		return fmt.Sprintf("%03d - %04d - %s", season, number, name)
	}
	return name
}

// letterRange is what the alphabet pickers of Jellyfin apps narrow a list
// to, by sort name and without regard to case, as Jellyfin does:
// nameStartsWith keeps the names starting with it, nameLessThan those
// sorting before it ("A" for "#"), nameStartsWithOrGreater those sorting
// at or after it. name is lower case.
func letterRange(r *http.Request) func(name string) bool {
	prefix := strings.ToLower(query(r, "nameStartsWith"))
	before := strings.ToLower(query(r, "nameLessThan"))
	from := strings.ToLower(query(r, "nameStartsWithOrGreater"))
	return func(name string) bool {
		return (prefix == "" || strings.HasPrefix(name, prefix)) && (before == "" || name < before) && (from == "" || name >= from)
	}
}

// sortMusic sorts music by Jellyfin's sort keys, in order, each ascending
// unless its sort order says Descending. Without keys, or for keys music
// has no value for, the addon's order is kept: DateCreated, which counts
// as the order the addon lists its items in, keeps it too.
func sortMusic(items []library.Item, keys, orders []string, state userState) {
	descending := func(i int) bool {
		if i >= len(orders) {
			i = len(orders) - 1
		}
		return i >= 0 && strings.EqualFold(orders[i], "Descending")
	}
	if slices.ContainsFunc(keys, func(k string) bool { return strings.EqualFold(k, "Random") }) {
		rand.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
		return
	}
	artist := func(item library.Item) string {
		if len(item.Artists) > 0 {
			return strings.ToLower(item.Artists[0].Name)
		}
		return ""
	}
	albumArtist := func(item library.Item) string {
		if len(item.AlbumArtists) > 0 {
			return strings.ToLower(item.AlbumArtists[0].Name)
		}
		return artist(item)
	}
	slices.SortStableFunc(items, func(a, b library.Item) int {
		for i, key := range keys {
			var c int
			switch strings.ToLower(key) {
			case "sortname", "name":
				c = strings.Compare(sortName(a), sortName(b))
			case "album":
				c = strings.Compare(strings.ToLower(a.Album), strings.ToLower(b.Album))
			case "albumartist":
				c = strings.Compare(albumArtist(a), albumArtist(b))
			case "artist":
				c = strings.Compare(artist(a), artist(b))
			case "productionyear", "premieredate":
				c = cmp.Compare(a.ProductionYear, b.ProductionYear)
			case "runtime":
				c = cmp.Compare(a.Runtime, b.Runtime)
			case "indexnumber":
				c = cmp.Compare(a.IndexNumber, b.IndexNumber)
			case "parentindexnumber":
				c = cmp.Compare(a.ParentIndexNumber, b.ParentIndexNumber)
			case "playcount":
				c = cmp.Compare(state.data[a.ID].PlayCount, state.data[b.ID].PlayCount)
			case "dateplayed":
				c = compareTimes(state.data[a.ID].LastPlayed, state.data[b.ID].LastPlayed)
			case "isfavoriteorliked":
				c = compareFlags(state.of(a).IsFavorite, state.of(b).IsFavorite)
			}
			if c != 0 {
				if descending(i) {
					return -c
				}
				return c
			}
		}
		return 0
	})
}

func compareTimes(a, b *time.Time) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	return a.Compare(*b)
}

func compareFlags(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

// artists lists the artists of the user's music, of one music library or
// folder with parentId, or those the user's music addons find for
// searchTerm: /Artists and /Artists/AlbumArtists alike, as music addons
// tell no album artist apart from the artists of the tracks. Listed, they
// are sorted by name unless sortBy asks otherwise; found, they keep the
// order of the search, ranked by how their name matches the term (see
// library.Service.SearchMusic).
func (h *Handler) artists(w http.ResponseWriter, r *http.Request) {
	b := bindErrors{}
	start, limit := b.paging(r, defaultPageSize)
	parent, hasParent := b.guid(r, "parentId")
	user, ok := h.viewer(w, r, b, unknownListingUser)
	if !ok {
		return
	}
	if hasParent && h.hiddenLibrary(w, r, user, parent) {
		return
	}
	var items []library.Item
	var err error
	sorting := []string{"SortName"}
	term := strings.TrimSpace(query(r, "searchTerm"))
	if term != "" {
		items, err = h.Library.SearchMusic(r.Context(), user, term, []library.Kind{library.KindArtist}, max(start, 0)+limit)
		sorting = nil
	} else {
		if hasParent {
			folder, folderErr := h.Library.MusicFolder(r.Context(), user, parent)
			if folderErr != nil || !folder {
				writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}, StartIndex: start})
				return
			}
		}
		items, err = h.Library.Music(r.Context(), user, library.MusicQuery{Parent: parent, Kinds: []library.Kind{library.KindArtist}, Recursive: true})
	}
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	items = slices.DeleteFunc(items, func(item library.Item) bool { return item.Kind != library.KindArtist })
	h.writeMusic(w, r, user, items, start, limit, sorting)
}

// artistByName describes the artist of a name, which Jellyfin apps open
// artists by.
func (h *Handler) artistByName(w http.ResponseWriter, r *http.Request) {
	user, ok := h.viewer(w, r, bindErrors{}, notFoundProblem)
	if !ok {
		return
	}
	item, err := h.Library.ArtistByName(r.Context(), user, r.PathValue("name"))
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	state, err := h.userState(r.Context(), user, []library.Item{item})
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, h.newItemDto(item, requestedFields(r), true, state))
}

// instantMixLimit is how many tracks an instant mix holds when the app
// sets no limit, as in Jellyfin.
const instantMixLimit = 200

// instantMix answers a mix of tracks made from an item: a track, an album,
// an artist, a playlist or a music library (see library.InstantMix). As in
// Jellyfin, TotalRecordCount counts the whole mix when limit cuts it. The
// item is in the route, or the id parameter.
func (h *Handler) instantMix(w http.ResponseWriter, r *http.Request) {
	b := bindErrors{}
	var id accounts.ID
	if r.PathValue("itemId") != "" {
		id = b.pathID(r, "itemId")
	} else {
		id, _ = b.guid(r, "id")
	}
	limit, limited := b.int32(r, "limit")
	user, ok := h.viewer(w, r, b, notFoundProblem)
	if !ok {
		return
	}
	mix, err := h.Library.InstantMix(r.Context(), user, id, instantMixLimit)
	if errors.Is(err, library.ErrNotFound) {
		if _, itemErr := h.Library.Item(r.Context(), user, id); itemErr == nil {
			// Something the user reaches that holds no music: no mix.
			mix, err = nil, nil
		}
	}
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	total := len(mix)
	if limited && limit >= 0 {
		mix = mix[:min(limit, len(mix))]
	}
	dtos, err := h.dtos(r, user, mix, requestedFields(r), nil)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: dtos, TotalRecordCount: total})
}

// lyricsWait is how long a request for a track's lyrics waits for LRCLIB,
// when the track was never looked up; detailsWait, how long a track's
// details wait for it, so that they tell whether it has lyrics. An answer
// that comes later serves the next request.
const (
	lyricsWait  = 5 * time.Second
	detailsWait = time.Second
)

// LyricDto is a track's lyrics as Jellyfin answers them: each line with
// its start when synced (LRC), without when plain.
type LyricDto struct {
	Metadata LyricMetadata
	Lyrics   []LyricLine
}

// LyricMetadata describes lyrics. Jellyfin reads it from the tags of LRC
// files; Polyfin fills it from the track.
type LyricMetadata struct {
	Artist   string `json:",omitempty"`
	Album    string `json:",omitempty"`
	Title    string `json:",omitempty"`
	Length   *int64 `json:",omitempty"`
	IsSynced *bool  `json:",omitempty"`
}

// LyricLine is a line of lyrics. Start, in ticks, is only on synced lines,
// which apps tell synced lyrics by; Cues, the timing of words within the
// line, is empty on them, as Jellyfin gives it for LRC without word timing,
// and missing from plain lines, as for Jellyfin's text lyrics.
type LyricLine struct {
	Text  string
	Start *int64      `json:",omitempty"`
	Cues  *[]LyricCue `json:",omitempty"`
}

// LyricCue is the timing of a word of a line, which Polyfin never has.
type LyricCue struct {
	Position, EndPosition int
	Start                 int64
	End                   *int64 `json:",omitempty"`
}

// lyricsTrack is what LRCLIB is asked about a music track: its artist,
// title, album and length. Only songs have lyrics: audiobooks, as on
// Jellyfin, have none.
func lyricsTrack(item library.Item) (lyrics.Track, bool) {
	if item.Kind != library.KindTrack {
		return lyrics.Track{}, false
	}
	track := lyrics.Track{ID: item.ID, Title: item.Name, Album: item.Album, Duration: item.Runtime}
	if len(item.Artists) > 0 {
		track.Artist = item.Artists[0].Name
	} else if len(item.AlbumArtists) > 0 {
		track.Artist = item.AlbumArtists[0].Name
	}
	return track, true
}

// lookUpLyrics asks LRCLIB about a track played, in the background, so
// that its lyrics are known when an app asks for them; never about a
// track with lyrics of its own.
func (h *Handler) lookUpLyrics(item library.Item) {
	if track, ok := lyricsTrack(item); ok && !item.Lyrics {
		h.Lyrics.LookUp(track)
	}
}

// lyrics answers a track's lyrics as Jellyfin answers those of a track
// with an LRC or text file: synced line by line when they are, plain
// otherwise. Lyrics an administrator uploaded come first, and those chosen
// in a lyrics search while lyrics from LRCLIB are on (see uploadLyrics and
// downloadRemoteLyrics). Then a track of a local music folder has those of
// its lyrics file, else of its lyrics tag (see library.Service.TrackLyrics),
// whether lyrics from LRCLIB are on or not; other tracks those of LRCLIB
// (see lyrics.Service). A track without lyrics, an instrumental, one LRCLIB
// does not know, one whose lyrics an administrator removed (see
// deleteLyrics), and every track without its own or uploaded lyrics while
// lyrics are turned off, answers as Jellyfin does without lyrics. A track
// never looked up is looked up now, waited for lyricsWait at most.
func (h *Handler) lyrics(w http.ResponseWriter, r *http.Request) {
	user, item, track, ok := h.lyricsItem(w, r)
	if !ok {
		return
	}
	own, err := h.Library.TrackLyrics(r.Context(), user, item.ID)
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	found, ok := lyrics.Parse(own)
	if ok {
		// Lyrics uploaded or chosen in a lyrics search replace the track's own.
		if chosen, picked := h.Lyrics.Chosen(r.Context(), item.ID); picked {
			found = chosen
		}
	} else {
		found, ok = h.Lyrics.Lyrics(r.Context(), track, lyricsWait)
	}
	if !ok {
		notFoundProblem(w)
		return
	}
	writeJSON(w, http.StatusOK, lyricDto(item, track, found))
}

// lyricsItem reads the track a lyrics request names, as the user the
// request is for sees it, and what LRCLIB is asked about it. A track the
// user cannot see, and an item that is no song, answer 404, as on
// Jellyfin.
func (h *Handler) lyricsItem(w http.ResponseWriter, r *http.Request) (accounts.User, library.Item, lyrics.Track, bool) {
	b := bindErrors{}
	id := b.pathID(r, "itemId")
	user, ok := h.viewer(w, r, b, notFoundProblem)
	if !ok {
		return accounts.User{}, library.Item{}, lyrics.Track{}, false
	}
	item, err := h.Library.Item(r.Context(), user, id)
	if err != nil {
		h.browseError(w, r, err)
		return accounts.User{}, library.Item{}, lyrics.Track{}, false
	}
	track, ok := lyricsTrack(item)
	if !ok {
		notFoundProblem(w)
		return accounts.User{}, library.Item{}, lyrics.Track{}, false
	}
	return user, item, track, true
}

// lyricDto is a track's lyrics as Jellyfin answers them, described by the
// track.
func lyricDto(item library.Item, track lyrics.Track, found lyrics.Lyrics) LyricDto {
	dto := LyricDto{
		Metadata: LyricMetadata{Artist: track.Artist, Album: track.Album, Title: track.Title, IsSynced: new(found.Synced)},
		Lyrics:   lyricLines(found),
	}
	if item.Runtime > 0 {
		dto.Metadata.Length = new(int64(item.Runtime / 100))
	}
	return dto
}

// lyricLines are lyrics line by line, each with its start, in ticks, when
// they are synced.
func lyricLines(found lyrics.Lyrics) []LyricLine {
	lines := make([]LyricLine, 0, len(found.Lines))
	for _, line := range found.Lines {
		l := LyricLine{Text: line.Text}
		if found.Synced {
			l.Start, l.Cues = new(int64(line.Start/100)), &[]LyricCue{}
		}
		lines = append(lines, l)
	}
	return lines
}

// RemoteLyricInfoDto is lyrics a lyrics search found: their identifier,
// the provider that has them, and the lyrics, described by the track the
// provider has them for.
type RemoteLyricInfoDto struct {
	Id           string
	ProviderName string
	Lyrics       LyricDto
}

// remoteLyrics answers the lyrics search of jellyfin-web's lyrics editor,
// as a Jellyfin server with an LRCLIB lyrics provider does: LRCLIB's
// lyrics for the song's title, artist and album, those of the closest
// length first, synced before plain (see lyrics.Service.Search), each
// with all its lines, which the editor previews. It lists none while
// lyrics from LRCLIB are turned off, as a server without a lyrics
// provider, or when LRCLIB cannot be asked.
func (h *Handler) remoteLyrics(w http.ResponseWriter, r *http.Request) {
	_, _, track, ok := h.lyricsItem(w, r)
	if !ok {
		return
	}
	found := h.Lyrics.Search(r.Context(), track)
	results := make([]RemoteLyricInfoDto, 0, len(found))
	for _, result := range found {
		metadata := LyricMetadata{Artist: result.Artist, Album: result.Album, Title: result.Title, IsSynced: new(result.Lyrics.Synced)}
		if result.Duration > 0 {
			metadata.Length = new(int64(result.Duration / 100))
		}
		results = append(results, RemoteLyricInfoDto{Id: result.ID, ProviderName: lyrics.ProviderName,
			Lyrics: LyricDto{Metadata: metadata, Lyrics: lyricLines(result.Lyrics)}})
	}
	writeJSON(w, http.StatusOK, results)
}

// downloadRemoteLyrics makes the lyrics of a search result the song's, as
// Jellyfin saves those a provider downloads beside the song: they are kept
// as the lyrics LRCLIB answered are, and no look-up replaces them (see
// lyrics.Service.Choose). It answers them as the song's lyrics, or 404, as
// Jellyfin, for an identifier none of LRCLIB's results has, lyrics LRCLIB
// no longer has or could not give, and while lyrics from LRCLIB are
// turned off.
func (h *Handler) downloadRemoteLyrics(w http.ResponseWriter, r *http.Request) {
	_, item, track, ok := h.lyricsItem(w, r)
	if !ok {
		return
	}
	found, err := h.Lyrics.Choose(r.Context(), item.ID, r.PathValue("lyricId"))
	if errors.Is(err, lyrics.ErrNotFound) {
		notFoundProblem(w)
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, lyricDto(item, track, found))
}

// deleteLyrics is the lyrics editor's removal of a song's lyrics, which
// Jellyfin answers 204 whether it deleted a lyrics file or found none.
// Polyfin removes the lyrics it keeps for the song, chosen or found, and
// keeps the removal as the administrator's choice: no look-up gives the
// song lyrics again, until others are chosen (see lyrics.Service.Remove).
// A local song's own lyrics file is never touched, and shows again.
func (h *Handler) deleteLyrics(w http.ResponseWriter, r *http.Request) {
	_, item, _, ok := h.lyricsItem(w, r)
	if !ok {
		return
	}
	if err := h.Lyrics.Remove(r.Context(), item.ID); err != nil {
		h.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// uploadLyrics is the lyrics editor's upload of a lyrics file, which
// jellyfin-web sends as text, named by the fileName query parameter. Like
// Jellyfin, it answers 400 without a file name, without a body, or for a
// name without an extension, then the song's lyrics read from the file.
// They are read as a local song's lyrics file is (see lyrics.ParseUpload):
// a file that is not an LRC or text file, not text, or without a line of
// text answers 400, as a file Jellyfin cannot parse; one over
// lyrics.MaxUpload answers 413, as one over Jellyfin's bound on request
// bodies does. Polyfin keeps them as an administrator's choice, served
// whatever Song lyrics from LRCLIB says (see lyrics.Service.Upload); the
// song's files, those of a local music folder, are never touched.
func (h *Handler) uploadLyrics(w http.ResponseWriter, r *http.Request) {
	name, _ := queryParam(r, "fileName")
	if strings.TrimSpace(name) == "" {
		validationProblem(w, map[string][]string{"fileName": {"The fileName field is required."}})
		return
	}
	_, item, track, ok := h.lyricsItem(w, r)
	if !ok {
		return
	}
	if r.ContentLength == 0 {
		writeJSON(w, http.StatusBadRequest, "No lyrics uploaded")
		return
	}
	if extension := path.Ext(strings.ReplaceAll(name, `\`, "/")); extension == "" || extension == "." {
		writeJSON(w, http.StatusBadRequest, "Extension is required on filename")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, lyrics.MaxUpload))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			processingError(w, http.StatusRequestEntityTooLarge)
			return
		}
		h.internalError(w, r, err)
		return
	}
	if len(body) == 0 {
		writeJSON(w, http.StatusBadRequest, "No lyrics uploaded")
		return
	}
	found, err := h.Lyrics.Upload(r.Context(), item.ID, name, body)
	switch {
	case errors.Is(err, lyrics.ErrNoExtension), errors.Is(err, lyrics.ErrNotLyrics):
		badRequestProblem(w)
		return
	case errors.Is(err, lyrics.ErrNotFound):
		notFoundProblem(w)
		return
	case err != nil:
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, lyricDto(item, track, found))
}
