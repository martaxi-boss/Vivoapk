package stremio

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Text decodes a JSON string or number, as addons send years and ratings
// either way.
type Text string

func (t *Text) UnmarshalJSON(data []byte) error {
	var text string
	if json.Unmarshal(data, &text) == nil {
		*t = Text(text)
		return nil
	}
	var number json.Number
	if json.Unmarshal(data, &number) == nil {
		*t = Text(number.String())
		return nil
	}
	*t = ""
	return nil
}

// ID is the positive whole number t holds, as addons write identifiers
// either way, and 0 when it holds none.
func (t Text) ID() int {
	id, err := strconv.Atoi(strings.TrimSpace(string(t)))
	if err != nil || id < 0 {
		return 0
	}
	return id
}

// Number decodes a JSON number or numeric string. It is 0 when it holds
// none, or one out of int's range, which is 32 bits on 32-bit targets.
type Number int

func (n *Number) UnmarshalJSON(data []byte) error {
	value, err := decodeWhole(data, math.MinInt, math.MaxInt)
	*n = Number(value)
	return err
}

// Number64 decodes a JSON number or numeric string into 64 bits on every
// target, for the byte sizes and times addons send, which Number cannot
// hold on 32-bit targets past 2 GiB. It is 0 when it holds none, or one
// out of range.
type Number64 int64

func (n *Number64) UnmarshalJSON(data []byte) error {
	value, err := decodeWhole(data, math.MinInt64, math.MaxInt64)
	*n = Number64(value)
	return err
}

// decodeWhole decodes a JSON number or numeric string into a whole number
// from low to high, truncating a fraction, and 0 for anything else: Go
// leaves the conversion of a float out of an integer's range to the
// target. A whole number is decoded exactly, past float64's 2^53 too.
func decodeWhole(data []byte, low, high int64) (int64, error) {
	var text Text
	if err := text.UnmarshalJSON(data); err != nil {
		return 0, err
	}
	written := strings.TrimSpace(string(text))
	if value, err := strconv.ParseInt(written, 10, 64); err == nil {
		if value < low || value > high {
			return 0, nil
		}
		return value, nil
	}
	value, err := strconv.ParseFloat(written, 64)
	// -float64(low) is 2^31 or 2^63, exactly, the first value past high.
	if err != nil || math.IsNaN(value) || value < float64(low) || value >= -float64(low) {
		return 0, nil
	}
	return int64(value), nil
}

// Names decodes a list of names, such as genres or directors: a JSON
// array, of which the first maxNested elements are read, or a string some
// addons send instead, its names separated by commas. Elements that are
// not strings, and any other value, are left out rather than failing the
// title.
type Names []string

func (n *Names) UnmarshalJSON(data []byte) error {
	*n = nil
	if elements, err := decodeList(data, maxNested, nil, whole[json.RawMessage], nil); err == nil {
		for _, element := range elements {
			var name string
			if json.Unmarshal(element, &name) == nil {
				*n = append(*n, Cut(name, MaxName))
			}
		}
		return nil
	}
	var text string
	if json.Unmarshal(data, &text) == nil {
		for name := range strings.SplitSeq(text, ",") {
			if len(*n) == maxNested {
				break
			}
			if name = strings.TrimSpace(name); name != "" {
				*n = append(*n, Cut(name, MaxName))
			}
		}
	}
	return nil
}

// Posters decodes a list of image URLs whose places matter: an element
// that is not a string, such as null for an image missing, is kept as an
// empty string. Any other value is left out rather than failing the title.
// The first maxNested elements are read.
type Posters []string

func (p *Posters) UnmarshalJSON(data []byte) error {
	*p = nil
	elements, err := decodeList(data, maxNested, nil, whole[json.RawMessage], nil)
	if err != nil {
		return nil
	}
	*p = make(Posters, len(elements))
	for i, element := range elements {
		_ = json.Unmarshal(element, &(*p)[i])
	}
	return nil
}

// Meta describes a title, as returned by catalogs (a preview) and by the
// meta resource (complete).
type Meta struct {
	ID              string `json:"id"`
	Type            string `json:"type"`
	Name            string `json:"name"`
	Poster          string `json:"poster,omitempty"`
	Background      string `json:"background,omitempty"`
	Logo            string `json:"logo,omitempty"`
	LandscapePoster string `json:"landscapePoster,omitempty"`
	PosterShape     string `json:"posterShape,omitempty"` // see Shape
	Description     string `json:"description,omitempty"`
	ReleaseInfo     Text   `json:"releaseInfo,omitempty"`
	Year            Text   `json:"year,omitempty"`
	Released        string `json:"released,omitempty"`
	Runtime         Text   `json:"runtime,omitempty"`
	Genres          Names  `json:"genres,omitempty"`
	Director        Names  `json:"director,omitempty"`
	Writer          Names  `json:"writer,omitempty"`
	Cast            Names  `json:"cast,omitempty"`
	ImdbRating      Text   `json:"imdbRating,omitempty"`
	Status          string `json:"status,omitempty"`
	Language        string `json:"language,omitempty"`
	// Country names the countries the title was made in, as Cinemeta
	// writes them ("United States, France"), which smart lists judge.
	Country        Names         `json:"country,omitempty"`
	ImdbID         string        `json:"imdb_id,omitempty"`
	TmdbID         Text          `json:"_tmdbId,omitempty"`
	TvdbID         Text          `json:"_tvdbId,omitempty"`
	Trailers       []Trailer     `json:"trailers,omitempty"`
	TrailerStreams []Stream      `json:"trailerStreams,omitempty"` // see TrailerLinks
	Videos         []Video       `json:"videos,omitempty"`
	Collection     *Collection   `json:"collection,omitempty"`
	Extras         *Extras       `json:"app_extras,omitempty"`
	BehaviorHints  *MetaBehavior `json:"behaviorHints,omitempty"`
	// TmdbFromMoviedb is Polyfin's own mark, kept with the description,
	// that TmdbID was read from its moviedb_id (see described.ids),
	// which a metadata addon may give wrong, and which the library checks
	// on TMDB while a key is saved: an addon's own mark is never taken.
	TmdbFromMoviedb bool `json:"_tmdbIdFromMoviedb,omitempty"`
	// ChannelNumber and GuideID describe a channel of Polyfin's own IPTV
	// sources: the number its provider gives it, 0 for none, and its
	// channel in XMLTV guides; GuideNumber is a tuner's number of the
	// channel ("5.1"), which it shows and which guide channels may be
	// named by; ChannelGroup is the key of the line-up category it shows
	// in, which refreshes keep. Addons never send them.
	ChannelNumber int    `json:"-"`
	GuideID       string `json:"-"`
	GuideNumber   string `json:"-"`
	ChannelGroup  string `json:"-"`
	// Added is when a title of Polyfin's own IPTV sources and local
	// folders was added, as their catalogs sort it: the date an IPTV
	// provider gives, a local folder's files' dates. Addons never send it.
	Added *time.Time `json:"-"`
}

// The shapes of a poster an addon declares (Meta.PosterShape) other than
// the usual 2:3.
const (
	ShapeLandscape = "landscape"
	ShapeSquare    = "square"
)

// Shape is the shape of the meta's poster: ShapeLandscape, ShapeSquare,
// or empty for a poster of 2:3, as the addon protocol takes a missing or
// unknown shape.
func (m Meta) Shape() string {
	switch m.PosterShape {
	case ShapeLandscape, ShapeSquare:
		return m.PosterShape
	}
	return ""
}

// Trailer is a trailer a description lists: Source is a YouTube video's
// identifier or a link (see TrailerLinks).
type Trailer struct {
	Source string `json:"source"`
	Type   string `json:"type,omitempty"`
	Name   string `json:"name,omitempty"`
}

// TrailerLink is a trailer of a title: a video site's page, Page, which
// apps open in that site's player, or a link to the video itself, which
// plays as the stream Stream, of the addon that gave it.
type TrailerLink struct {
	Name   string
	Page   string
	Stream Stream
}

// youTubeWatch is the address of the page of a YouTube video by its
// identifier.
const youTubeWatch = "https://www.youtube.com/watch?v="

// TrailerLinks lists the trailers a description gives, each once: its
// trailer streams first, as Stremio apps prefer them, then its trailers.
// A YouTube identifier, or a link to a page of YouTube, is a page; a
// link to another web address is a video to play. A trailer stream of
// another kind, as a torrent, is left out.
func (m Meta) TrailerLinks() []TrailerLink {
	var links []TrailerLink
	add := func(link TrailerLink) {
		if !slices.ContainsFunc(links, func(l TrailerLink) bool { return l.Page == link.Page && l.Stream.URL == link.Stream.URL }) {
			links = append(links, link)
		}
	}
	for _, stream := range m.TrailerStreams {
		name := strings.TrimSpace(cmp.Or(stream.Title, stream.Name))
		switch {
		case stream.YouTubeID != "":
			add(TrailerLink{Name: name, Page: youTubeWatch + stream.YouTubeID})
		case youTubePage(stream.URL):
			add(TrailerLink{Name: name, Page: stream.URL})
		case webLink(stream.URL):
			add(TrailerLink{Name: name, Stream: stream})
		}
	}
	for _, trailer := range m.Trailers {
		name := strings.TrimSpace(cmp.Or(trailer.Name, trailer.Type))
		switch source := strings.TrimSpace(trailer.Source); {
		case source == "":
		case youTubePage(source):
			add(TrailerLink{Name: name, Page: source})
		case webLink(source):
			add(TrailerLink{Name: name, Stream: Stream{Title: name, URL: source}})
		case !strings.Contains(source, "://"):
			add(TrailerLink{Name: name, Page: youTubeWatch + source})
		}
	}
	return links
}

// SiteTrailers lists the trailers of the description that are pages of a
// video site, as trailers whose source is the page: those any addon's
// description may give another's (see TrailerLinks).
func (m Meta) SiteTrailers() []Trailer {
	var trailers []Trailer
	for _, link := range m.TrailerLinks() {
		if link.Page != "" {
			trailers = append(trailers, Trailer{Source: link.Page, Name: link.Name})
		}
	}
	return trailers
}

// webLink reports whether link is an http or https address.
func webLink(link string) bool {
	parsed, err := url.Parse(link)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

// youTubePage reports whether link is a web address of YouTube, which
// plays in its player only.
func youTubePage(link string) bool {
	if !webLink(link) {
		return false
	}
	parsed, _ := url.Parse(link)
	host := strings.ToLower(parsed.Hostname())
	return host == "youtu.be" || host == "youtube.com" || strings.HasSuffix(host, ".youtube.com") || host == "youtube-nocookie.com" ||
		strings.HasSuffix(host, ".youtube-nocookie.com")
}

// Video is an episode of a series, a video of another title, or a
// programme of a live TV channel.
type Video struct {
	ID        string `json:"id"`
	Title     string `json:"title,omitempty"`
	Name      string `json:"name,omitempty"`
	Season    Number `json:"season"`
	Episode   Number `json:"episode"`
	Number    Number `json:"number,omitempty"`
	Released  string `json:"released,omitempty"`
	Thumbnail string `json:"thumbnail,omitempty"`
	Overview  string `json:"overview,omitempty"`
	Available *bool  `json:"available,omitempty"`
	Runtime   Text   `json:"runtime,omitempty"`
	// MoviedbID and TvdbID are the episode's own TMDB and TVDB
	// identifiers, as metadata addons give them, a number or a string.
	MoviedbID Text `json:"moviedb_id,omitempty"`
	TvdbID    Text `json:"tvdb_id,omitempty"`
	// StartTime and EndTime, ISO 8601, make a video a programme of a
	// channel's guide; Genres are its categories.
	StartTime string `json:"startTime,omitempty"`
	EndTime   string `json:"endTime,omitempty"`
	Genres    Names  `json:"genres,omitempty"`
	// Streams are the video's own streams, which Stremio apps play
	// without asking the stream resource (see library's embedded
	// streams).
	Streams []Stream `json:"streams,omitempty"`
}

// EpisodeNumber reads the episode number from either field addons use.
func (v Video) EpisodeNumber() int {
	if v.Episode != 0 {
		return int(v.Episode)
	}
	return int(v.Number)
}

// DisplayName is the episode's name from either field addons use.
func (v Video) DisplayName() string {
	if v.Title != "" {
		return v.Title
	}
	return v.Name
}

// Collection is an entry of a "collection" catalog: it groups catalogs,
// each optionally narrowed to a genre, or other collections.
type Collection struct {
	// Items are collections this one groups, as previews.
	Items []Meta `json:"items,omitempty"`
	// Sources are the catalogs this one groups.
	Sources []CollectionSource `json:"sources,omitempty"`
}

// CollectionSource is one catalog of a collection.
type CollectionSource struct {
	Type      string `json:"type"`
	CatalogID string `json:"catalogId"`
	Genre     string `json:"genre,omitempty"`
}

// Extras are details some metadata addons add. SeasonPosters holds a
// series' season posters in the order of its seasons, without their
// numbers (see library.seasonPosters); SeasonPosterByNumber holds them by
// season number.
type Extras struct {
	Cast                 []CastMember      `json:"cast,omitempty"`
	SeasonPosterByNumber map[string]string `json:"seasonPosterByNumber,omitempty"`
	SeasonPosters        Posters           `json:"seasonPosters,omitempty"`
	// Certification is a title's age rating, often the US one;
	// CertificationLocal is that of the country the addon was set up
	// for, or the US one again when that country has none, or another
	// database's own text; Certifications are the ratings of every
	// country that has one, by ISO 3166-1 alpha-2 code.
	Certification      string         `json:"certification,omitempty"`
	CertificationLocal string         `json:"certificationLocal,omitempty"`
	Certifications     Certifications `json:"certifications,omitempty"`
}

// Certifications are a title's ratings by country, keyed by the country's
// ISO 3166-1 alpha-2 code in upper case.
type Certifications map[string]string

// UnmarshalJSON reads an object of ratings by country, in any case. A
// value that is not a text, or is empty, is left out, and so is anything
// but an object, so that the rest of the description is still read.
func (c *Certifications) UnmarshalJSON(data []byte) error {
	var byCountry map[string]json.RawMessage
	if json.Unmarshal(data, &byCountry) != nil {
		*c = nil
		return nil
	}
	result := Certifications{}
	for country, raw := range byCountry {
		var rating string
		if json.Unmarshal(raw, &rating) == nil && strings.TrimSpace(rating) != "" {
			result[strings.ToUpper(strings.TrimSpace(country))] = strings.TrimSpace(rating)
		}
	}
	*c = nil
	if len(result) > 0 {
		*c = result
	}
	return nil
}

// UnmarshalJSON reads Extras as decode does, as when they are read back
// from where Polyfin keeps them.
func (e *Extras) UnmarshalJSON(data []byte) error { return e.decode(data, nil) }

// decode reads Extras, whose seasonPosters some addons send as a list in
// season order and others as an object keyed by season number, such as
// {"0": …, "1": …}, depending on the database a series came from. The
// object form names its seasons, so it joins SeasonPosterByNumber, where
// seasonPosterByNumber itself wins. The cast is read within the bounds of
// the answer, of which within is the room left, nil for none.
func (e *Extras) decode(data []byte, within *room) error {
	type plain Extras
	var decoded struct {
		plain
		// Shallower than plain's fields of the same names, so they take
		// the values: the posters whatever their form, and the cast to
		// read it apart.
		SeasonPosters json.RawMessage `json:"seasonPosters"`
		Cast          json.RawMessage `json:"cast"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	cast, err := decodeList(decoded.Cast, maxNested, within, whole[CastMember], nil)
	if err != nil {
		return err
	}
	*e = Extras(decoded.plain)
	e.Cast = cast
	if len(decoded.SeasonPosters) == 0 {
		return nil
	}
	_ = json.Unmarshal(decoded.SeasonPosters, &e.SeasonPosters)
	var byNumber map[string]json.RawMessage
	if json.Unmarshal(decoded.SeasonPosters, &byNumber) != nil {
		return nil
	}
	for number, raw := range byNumber {
		var poster string
		if _, err := strconv.Atoi(number); err != nil || json.Unmarshal(raw, &poster) != nil || poster == "" {
			continue
		}
		if e.SeasonPosterByNumber == nil {
			e.SeasonPosterByNumber = map[string]string{}
		}
		if _, set := e.SeasonPosterByNumber[number]; !set {
			e.SeasonPosterByNumber[number] = poster
		}
	}
	return nil
}

// CastMember is an actor with their role. Some addons identify the actor:
// by their TMDB identifier, as tmdb_id or as a numeric id (see
// PersonTMDB).
type CastMember struct {
	Name      string `json:"name"`
	Character string `json:"character,omitempty"`
	Photo     string `json:"photo,omitempty"`
	ID        Text   `json:"id,omitempty"`
	TmdbID    Text   `json:"tmdb_id,omitempty"`
}

// PersonTMDB is the actor's TMDB identifier, a number, empty when the
// addon gives none.
func (m CastMember) PersonTMDB() string {
	for _, id := range []Text{m.TmdbID, m.ID} {
		text := strings.TrimSpace(string(id))
		if value, err := strconv.Atoi(text); err == nil && value > 0 {
			return strconv.Itoa(value)
		}
	}
	return ""
}

// described is a meta as an addon writes it, with its links, which the
// Stremio protocol gives in place of the cast, director and writer lists
// it deprecates. Polyfin reads the people of links into those lists (see
// decodeMeta) and keeps no other link.
type described struct {
	Meta
	Links links `json:"links"`
	// MoviedbID and TVDBID are the TMDB and TVDB identifiers a metadata
	// addon may give in place of _tmdbId and _tvdbId (see ids).
	MoviedbID Text `json:"moviedb_id"`
	TVDBID    Text `json:"tvdb_id"`
	// Videos, Trailers, TrailerStreams, Collection and Extras are read
	// apart, within the bounds of the answer (see decode), into Meta's
	// fields of the same names: shallower than those, they take the
	// values.
	Videos         json.RawMessage `json:"videos"`
	Trailers       json.RawMessage `json:"trailers"`
	TrailerStreams json.RawMessage `json:"trailerStreams"`
	Collection     json.RawMessage `json:"collection"`
	Extras         json.RawMessage `json:"app_extras"`
}

// meta is the meta described, its cast, directors and writers read from
// its links when it gives no list of them, and its identifiers completed
// (see ids).
func (d described) meta() Meta {
	meta := d.Meta
	d.Links.credit(&meta)
	d.ids(&meta)
	return meta
}

// as is the meta described, under the identifier id it was asked by. An
// addon may give it another one, which still tells the title's TMDB, TVDB
// or IMDb identifier, as a title's own identifier does, where the
// description names none.
func (d described) as(id string) Meta {
	given := d.ID
	d.ID = id
	if given != id {
		if rest, ok := strings.CutPrefix(given, "tmdb:"); ok && d.TmdbID == "" {
			number, _, _ := strings.Cut(rest, ":")
			d.TmdbID = Text(number)
		} else if rest, ok := strings.CutPrefix(given, "tvdb:"); ok && d.TvdbID == "" {
			number, _, _ := strings.Cut(rest, ":")
			d.TvdbID = Text(number)
		} else if strings.HasPrefix(given, "tt") && d.ImdbID == "" {
			d.ImdbID, _, _ = strings.Cut(given, ":")
		}
	}
	return d.meta()
}

// ids fills meta's TMDB identifier from moviedb_id, and a series' TVDB
// one from tvdb_id, when neither its Stremio identifier ("tmdb:<id>",
// "tvdb:<id>") nor _tmdbId or _tvdbId gives it: these win, as an addon
// that writes them means them. A moviedb_id that is not a positive number
// is left out, and so is one equal to a TVDB identifier the description
// gives, as an addon was seen to copy a series' TVDB identifier there,
// which names another title on TMDB. A movie's tvdb_id is left out, as
// nothing uses TVDB's identifiers of movies.
func (d described) ids(meta *Meta) {
	meta.TmdbFromMoviedb = false
	tvdb := d.TVDBID.ID()
	if meta.Type == "series" && tvdb > 0 && meta.TvdbID == "" && !strings.HasPrefix(meta.ID, "tvdb:") {
		meta.TvdbID = Text(strconv.Itoa(tvdb))
	}
	tmdb := d.MoviedbID.ID()
	if tmdb == 0 || meta.TmdbID != "" || strings.HasPrefix(meta.ID, "tmdb:") {
		return
	}
	tvdbs := [3]int{tvdb, meta.TvdbID.ID()}
	if rest, ok := strings.CutPrefix(meta.ID, "tvdb:"); ok {
		id, _, _ := strings.Cut(rest, ":")
		tvdbs[2] = Text(id).ID()
	}
	if slices.Contains(tvdbs[:], tmdb) {
		return
	}
	meta.TmdbID, meta.TmdbFromMoviedb = Text(strconv.Itoa(tmdb)), true
}

// link is one of a meta's links, which Stremio apps list by category.
type link struct {
	Name     string `json:"name"`
	Category string `json:"category"`
}

// links decodes a meta's links, of which the first maxNested are read. An
// element that is not a link, such as one whose name is not a string, is
// left out rather than failing the title, as is any other value.
type links []link

func (l *links) UnmarshalJSON(data []byte) error {
	*l = nil
	elements, err := decodeList(data, maxNested, nil, whole[json.RawMessage], nil)
	if err != nil {
		return nil
	}
	for _, element := range elements {
		var entry link
		if json.Unmarshal(element, &entry) == nil {
			*l = append(*l, entry)
		}
	}
	return nil
}

// The categories of links that credit people, in lower case: the plural
// ones Stremio apps show, such as "Cast" and "Directors", and the singular
// ones the addon SDK's documentation recommends, such as "actor".
var (
	castCategories     = []string{"cast", "actor", "actors"}
	directorCategories = []string{"director", "directors"}
	writerCategories   = []string{"writer", "writers"}
)

// credit fills each of meta's cast, director and writer lists that is
// empty with the names of the links of its categories, in any letter case,
// in their order.
func (l links) credit(meta *Meta) {
	for _, list := range []struct {
		names      *Names
		categories []string
	}{{&meta.Cast, castCategories}, {&meta.Director, directorCategories}, {&meta.Writer, writerCategories}} {
		if len(*list.names) > 0 {
			continue
		}
		for _, entry := range l {
			name := strings.TrimSpace(entry.Name)
			if name != "" && slices.Contains(list.categories, strings.ToLower(strings.TrimSpace(entry.Category))) {
				*list.names = append(*list.names, Cut(name, MaxName))
			}
		}
	}
}

// decodeMeta decodes a meta an addon sends, as unmarshal does, as
// described.meta completes it.
func decodeMeta(data []byte, meta *Meta) error {
	var decoded described
	err := unmarshal(data, &decoded)
	*meta = decoded.meta()
	return err
}

// MetaBehavior holds hints about how a title is played.
type MetaBehavior struct {
	DefaultVideoID string `json:"defaultVideoId,omitempty"`
}

// encodeComponent escapes like JavaScript's encodeURIComponent, which
// addons use to decode path segments.
func encodeComponent(value string) string {
	var out strings.Builder
	for _, b := range []byte(value) {
		if 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' || '0' <= b && b <= '9' || strings.IndexByte("-_.!~*'()", b) >= 0 {
			out.WriteByte(b)
			continue
		}
		fmt.Fprintf(&out, "%%%02X", b)
	}
	return out.String()
}

// ExtraValue is a resource request property, sent in order.
type ExtraValue struct {
	Name  string
	Value string
}

// extraPath encodes request properties as the path segment addons expect,
// with its leading slash, or nothing when there are none.
func extraPath(extra []ExtraValue) string {
	if len(extra) == 0 {
		return ""
	}
	pairs := make([]string, 0, len(extra))
	for _, value := range extra {
		pairs = append(pairs, encodeComponent(value.Name)+"="+encodeComponent(value.Value))
	}
	return "/" + strings.Join(pairs, "&")
}

// Catalog lists one page of a catalog.
func (c *Client) Catalog(ctx context.Context, manifestURL, catalogType, catalogID string, extra []ExtraValue, confined bool) ([]Meta, error) {
	target := ResourceURL(manifestURL, "/catalog/"+encodeComponent(catalogType)+"/"+encodeComponent(catalogID)+extraPath(extra)+".json")
	body, err := c.get(ctx, manifestURL, target, confined, c.timeout)
	if err != nil {
		return nil, err
	}
	// Guide pages, those of live TV catalogs asked for a date, list their
	// channels with their programmes as metasDetailed.
	var response struct {
		Metas         json.RawMessage `json:"metas"`
		MetasDetailed json.RawMessage `json:"metasDetailed"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("%w: catalog: %v", ErrInvalidResponse, err)
	}
	if !present(response.Metas) {
		response.Metas = response.MetasDetailed
	}
	// Every title keeps its place in the page, whose length tells where the
	// next page starts: none is left out, and a page past MaxMetas, or the
	// room of an answer, is cut there.
	metas, err := decodeList(response.Metas, MaxMetas, &room{left: metaRoom}, pageMeta, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: catalog: %v", ErrInvalidResponse, err)
	}
	if metas == nil {
		metas = []Meta{}
	}
	return metas, nil
}

// unmarshal decodes what an addon describes. A field of another type than
// Polyfin reads, such as an object where it reads a list, is left empty
// and the rest decoded, as encoding/json goes on past such a field: one
// odd field must not lose a title, or a catalog page.
func unmarshal(data []byte, v any) error {
	err := json.Unmarshal(data, v)
	if _, mismatched := errors.AsType[*json.UnmarshalTypeError](err); mismatched {
		return nil
	}
	return err
}

// Meta returns the complete description of a title. A description that
// is not the title's (see Describes) is ErrInvalidResponse, a failed
// description, so that it is never kept as the title's; one of another
// identifier that says the addon refused the request for its rate is,
// whatever its type, and ErrRateLimited too. Both are notices, recorded
// for Health. A description the addon gives by another identifier is
// returned under the one asked, which its title is recorded by: what is
// recorded from it, its seasons among it, names that title and no other.
func (c *Client) Meta(ctx context.Context, manifestURL, metaType, id string, confined bool) (Meta, error) {
	body, err := c.get(ctx, manifestURL, ResourceURL(manifestURL, "/meta/"+encodeComponent(metaType)+"/"+encodeComponent(id)+".json"), confined, c.timeout)
	if err != nil {
		return Meta{}, err
	}
	var response struct {
		Meta *described `json:"meta"`
	}
	if err := unmarshal(body, &response); err != nil {
		return Meta{}, fmt.Errorf("%w: meta: %w", ErrInvalidResponse, err)
	}
	if response.Meta == nil || response.Meta.ID == "" {
		return Meta{}, ErrNotFound
	}
	noticed := func() {
		c.health.noticed(ctx, manifestURL, confined, []string{keptNotice(joinTexts(response.Meta.Name, response.Meta.Description))})
	}
	if response.Meta.ID != id && SaysRateLimited(response.Meta.Name, response.Meta.Description) {
		noticed()
		return Meta{}, fmt.Errorf("%w: %w: meta: asked for %s %q", ErrInvalidResponse, ErrRateLimited, metaType, id)
	}
	if !response.Meta.Describes(metaType, id) {
		noticed()
		return Meta{}, fmt.Errorf("%w: meta: asked for %s %q, the addon described %s %q", ErrInvalidResponse, metaType, id,
			response.Meta.Type, response.Meta.Name)
	}
	return response.Meta.as(id), nil
}

// Describes reports whether m may describe the title of type metaType
// and identifier id. A description of another identifier and another
// type is not the title's but the addon's notice, such as an error it
// describes as a title when it refuses a request. An addon may describe a
// title by another identifier, or say nothing of its type.
func (m Meta) Describes(metaType, id string) bool {
	return m.ID == id || m.Type == "" || m.Type == metaType
}
