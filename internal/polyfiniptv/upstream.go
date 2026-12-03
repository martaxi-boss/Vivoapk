// Derived directly from Polyfin v0.100.1 (MIT), tree 6ef232102a6a6886d6a643713fddb3be09f8895a.
// License: ../../third_party/polyfin/LICENSE. See PROVENANCE.md for adaptations.
package polyfiniptv

import (
 "cmp"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "strconv"
 "strings"
 "time"
 "unicode"
 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgtype"
 "golang.org/x/text/unicode/norm"
)

const (
	typeMovie   = "movie"
	typeSeries  = "series"
	KindMovie   = "movie"
	KindEpisode = "episode"
	kindLive    = "live"
)

// Title is a movie or a series of a provider's list: its key, the
// provider's identifier, which its Stremio and Jellyfin identifiers are
// made of; its name without the list's dressing, and the year that came
// with it; its category; the quality its name gives; an Xtream movie's
// container; an M3U movie's stream; the external identifiers the list
// gives; what an Xtream series' listing says beyond that; and what tells
// its details changed.
type Title struct {
	JellyfinID pgtype.UUID // existing keyed VivoAPK client identity
	Type, Key, Name, Category, Poster string
	Year                              int
	Rating                            string
	Added                             *time.Time
	Extension, Quality                string
	TMDB, IMDb                        string
	URL                               string
	Headers                           map[string]string
	Listing                           listing
	Version                           string
}

// listing is what an Xtream series list says of a series besides its
// name and poster.
type listing struct {
	Plot       string   `json:"plot,omitempty"`
	Cast       []string `json:"cast,omitempty"`
	Director   []string `json:"director,omitempty"`
	Genres     []string `json:"genres,omitempty"`
	Released   string   `json:"released,omitempty"`
	Background string   `json:"background,omitempty"`
	Trailer    string   `json:"trailer,omitempty"`
}

// episodeEntry is an episode of an M3U series.
type episodeEntry struct {
	series, key     string
	season, episode int
	name, quality   string
	url             string
	headers         map[string]string
}

func storeTitles(ctx context.Context, tx pgx.Tx, source pgtype.UUID, typ string, titles []Title, episodes []episodeEntry) error {
	if _, err := tx.Exec(ctx, "DELETE FROM iptv_titles WHERE addon_id = $1 AND type = $2", source, typ); err != nil {
		return err
	}
	seen := map[string]bool{}
	unique := make([]Title, 0, len(titles))
	for _, t := range titles {
		if !seen[t.Key] { seen[t.Key] = true; unique = append(unique, t) }
	}
	if err := copyTitleRows(ctx, tx, pgx.Identifier{"iptv_titles"}, source, typ, unique, 0); err != nil { return err }
	if typ == typeSeries {
		if _, err := tx.Exec(ctx, "DELETE FROM iptv_episodes WHERE addon_id = $1", source); err != nil {
			return err
		}
		episodeRows := make([][]any, 0, len(episodes))
		for _, e := range episodes {
			headers := e.headers
			if headers == nil {
				headers = map[string]string{}
			}
			episodeRows = append(episodeRows, []any{source, e.series, e.key, len(episodeRows) + 1, e.season, e.episode, e.name, e.quality, e.url, headers})
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"iptv_episodes"}, []string{"addon_id", "series_key", "key", "position", "season", "episode",
			"name", "quality", "url", "headers"}, pgx.CopyFromRows(episodeRows)); err != nil {
			return err
		}
	}
	_, err := tx.Exec(ctx, `DELETE FROM iptv_details d WHERE addon_id = $1 AND type = $2
		AND NOT EXISTS (SELECT 1 FROM iptv_titles t WHERE t.addon_id = d.addon_id AND t.type = d.type AND t.key = d.key)`, source, typ)
	return err
}

// The original Polyfin title row encoder and COPY, with a target and
// position offset for transactional bounded staging.
func copyTitleRows(ctx context.Context, tx pgx.Tx, target pgx.Identifier, source pgtype.UUID, typ string, titles []Title, offset int) error {
	rows := make([][]any, 0, len(titles))
	for _, t := range titles {
		var year *int
		if t.Year > 0 {
			year = &t.Year
		}
		var address *string
		if t.URL != "" {
			address = &t.URL
		}
		headers := t.Headers
		if headers == nil {
			headers = map[string]string{}
		}
		rows = append(rows, []any{source, typ, t.Key, offset + len(rows) + 1, t.Name, t.Category, t.Poster, year, t.Rating, t.Added, t.Extension, t.Quality,
			t.TMDB, t.IMDb, address, headers, t.Listing, t.Version, Fold(t.Name), t.JellyfinID})
	}
	_, err := tx.CopyFrom(ctx, target, []string{"addon_id", "type", "key", "position", "name", "category", "poster",
		"year", "rating", "added", "extension", "quality", "tmdb", "imdb", "url", "headers", "listing", "version", "search", "jellyfin_id"},
		pgx.CopyFromRows(rows))
	return err
}

func Fold(text string) string {
	var folded strings.Builder
	for _, r := range norm.NFKD.String(text) {
		if !unicode.Is(unicode.Mn, r) {
			folded.WriteRune(unicode.ToLower(r))
		}
	}
	return folded.String()
}

func likePattern(q string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(Fold(strings.TrimSpace(q)))
	return "%" + escaped + "%"
}

// Backoff is how long after its failures-th failure in a row a list or a
// guide is tried again: 5 minutes, 15 minutes, then every hour, never later
// than interval (LiveTvRefreshHours), and not before after (what the
// provider asked, through Retry-After).
func Backoff(failures int, interval, after time.Duration) time.Duration {
	steps := []time.Duration{5 * time.Minute, 15 * time.Minute, time.Hour}
	wait := steps[min(max(failures, 1), len(steps))-1]
	return max(min(wait, interval), after)
}

// Due reports whether a list or guide last tried at checked is due at now:
// at retry after a failure, else once interval passed.
func Due(checked, retry *time.Time, interval time.Duration, now time.Time) bool {
	switch {
	case retry != nil:
		return !now.Before(*retry)
	case checked != nil:
		return now.Sub(*checked) >= interval
	}
	return true
}

func typeCatalogID(typ string) string {
	if typ == typeMovie {
		return "movies"
	}
	return "series"
}

func categoryCatalogID(typ, category string) string { return typ + "." + shortHash(category) }

// searchCatalogID is the identifier of the catalog searches use when a
// source's libraries are by category.
func searchCatalogID(typ string) string { return typeCatalogID(typ) + ".search" }

// shortHash is the first 16 hex digits of text's SHA-256.
func shortHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:8])
}

// groupedAway joins, as m, the members of a source's groups other than
// their face: the titles catalogs and counts leave out.
const groupedAway = `iptv_title_members m JOIN iptv_title_groups g
	ON g.addon_id = m.addon_id AND g.type = m.type AND g.tmdb = m.tmdb AND g.face <> m.key`

// notGroupedAway selects, for t, the titles a catalog lists: all but the
// members of a group other than its face (see groupedAway).
const notGroupedAway = `NOT EXISTS (SELECT 1 FROM ` + groupedAway + `
	WHERE m.addon_id = t.addon_id AND m.type = t.type AND m.key = t.key)`

// groupOfFace joins, as g, the group t is the face of, if any.
const groupOfFace = ` LEFT JOIN iptv_title_groups g ON g.addon_id = t.addon_id AND g.type = t.type AND g.tmdb = t.tmdb AND g.face = t.key`

const namesShown = `i.enrichment AND i.metadata_names`

// learnedNames joins, for t of source i, the group g it is the face of
// (see groupOfFace) and the names learned while i shows them: as ln, the
// name g's leader learned; as fn, t's own.
const learnedNames = ` LEFT JOIN iptv_title_names ln ON ` + namesShown + ` AND ln.addon_id = t.addon_id AND ln.type = t.type AND ln.key = g.leader
	LEFT JOIN iptv_title_names fn ON ` + namesShown + ` AND fn.addon_id = t.addon_id AND fn.type = t.type AND fn.key = t.key`

// learnedName is the name a title of learnedNames shows instead of the
// provider's, empty for none.
const learnedName = `coalesce(ln.name, fn.name, '')`

// learnedMatch selects, for t of source $1 and type $2, the titles whose
// name shown matches the pattern of parameter number pattern, while the
// source shows the names learned: a group's face by its leader's name,
// else a title by its own, as learnedNames shows them. The keys are read
// once, before the titles, so that a search filters them as it reads
// them, joining nothing.
func learnedMatch(pattern string) string {
	return `t.key = ANY(ARRAY(SELECT n.key FROM iptv_title_names n JOIN iptv_sources i ON i.addon_id = n.addon_id AND ` + namesShown + `
			WHERE n.addon_id = $1 AND n.type = $2 AND n.search LIKE $` + pattern + `
			AND NOT EXISTS (SELECT 1 FROM iptv_title_groups g JOIN iptv_title_names l ON l.addon_id = g.addon_id AND l.type = g.type AND l.key = g.leader
				WHERE g.addon_id = n.addon_id AND g.type = n.type AND g.face = n.key AND g.leader <> n.key)
		UNION SELECT g.face FROM iptv_title_groups g JOIN iptv_sources i ON i.addon_id = g.addon_id AND ` + namesShown + `
			JOIN iptv_title_names n ON n.addon_id = g.addon_id AND n.type = g.type AND n.key = g.leader
			WHERE g.addon_id = $1 AND g.type = $2 AND n.search LIKE $` + pattern + `))`
}

const shownTitle = `(t.type = 'movie' AND i.movies OR t.type = 'series' AND i.series)
	AND t.type || ':' || t.category NOT IN (SELECT unnest(vod_excluded) FROM iptv_sources WHERE addon_id = $1)`

const titleColumns = `t.type, t.key, t.name, t.category, t.poster, coalesce(t.year, 0), t.rating, t.added, t.tmdb, t.imdb, t.listing, t.version,
	t.extension, t.quality, t.url, t.headers`

// storedTitle is a title as stored, with its source's address.
type storedTitle struct {
	Title
	address *string
	// kind, manifestAddress and manifest are the source's kind, address
	// (holding its credentials) and name; confined keeps its requests on
	// public addresses; userAgent is the one its administrator set;
	// titleVersions tells it groups its titles (see groups.go).
	kind, manifestAddress, manifest, userAgent string
	confined, titleVersions                    bool
}

// scanTitle reads a title of titleColumns, then extra columns.
func scanTitle(row pgx.Row, t *storedTitle, extra ...any) error {
	err := row.Scan(append([]any{&t.Type, &t.Key, &t.Name, &t.Category, &t.Poster, &t.Year, &t.Rating, &t.Added, &t.TMDB, &t.IMDb, &t.Listing,
		&t.Version, &t.Extension, &t.Quality, &t.address, &t.Headers}, extra...)...)
	if t.address != nil {
		t.URL = *t.address
	}
	return err
}

func inHashedCategory(n string) string {
	return `t.category = ANY(ARRAY(SELECT c FROM unnest(ARRAY(SELECT DISTINCT category FROM iptv_titles WHERE addon_id = $1 AND type = $2)) c
		WHERE left(encode(sha256(convert_to(c, 'UTF8')), 'hex'), 16) = $` + n + `))`
}

func (s queryService) catalogWindow(ctx context.Context, source pgtype.UUID, catalogType, catalog, genre, search string, skip, limit int,
	counted bool) ([]Title, int, error) {
	if catalogType != typeMovie && catalogType != typeSeries {
		return nil, 0, nil
	}
	filter, args := "", []any{source, catalogType}
	switch catalog {
	case typeCatalogID(catalogType), searchCatalogID(catalogType):
		if genre != "" {
			args = append(args, genre)
			filter += " AND t.category = $" + strconv.Itoa(len(args))
		}
	default:
		hash, ok := strings.CutPrefix(catalog, catalogType+".")
		if !ok {
			return nil, 0, nil
		}
		args = append(args, hash)
		filter += " AND " + inHashedCategory(strconv.Itoa(len(args)))
	}
	// rank lists first, in a search, the titles whose name shown starts
	// with the term.
	rank := "false"
	if search = strings.TrimSpace(search); search != "" {
		args = append(args, likePattern(search), strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(Fold(search))+"%")
		// The provider's name, or the keys of the names shown that match
		// (see learnedMatch), filter the titles as they are read.
		matches := func(pattern int) string {
			n := strconv.Itoa(pattern)
			return "(t.search LIKE $" + n + " OR " + learnedMatch(n) + ")"
		}
		filter += " AND " + matches(len(args)-1)
		rank = matches(len(args))
	} else if catalog == searchCatalogID(catalogType) {
		return nil, 0, nil
	}
	from := ` FROM iptv_titles t JOIN iptv_sources i ON i.addon_id = t.addon_id WHERE t.addon_id = $1 AND t.type = $2 AND ` + shownTitle + ` AND ` +
		notGroupedAway + filter
	total := 0
	if counted {
		countArgs := args
		if search != "" {
			countArgs = args[:len(args)-1]
		}
		if err := s.db.QueryRow(ctx, "SELECT count(*)"+from, countArgs...).Scan(&total); err != nil {
			return nil, 0, err
		}
	}
	// The page is read first, then its titles' groups and names.
	page := `SELECT t.*, ` + rank + ` AS search_rank` + from + ` ORDER BY search_rank DESC, t.added DESC NULLS LAST, t.position` +
		fmt.Sprintf(" LIMIT %d OFFSET %d", max(limit, 0), max(skip, 0))
	rows, err := s.db.Query(ctx, `SELECT `+titleColumns+`, g.leader, `+learnedName+` FROM (`+page+`) t JOIN iptv_sources i ON i.addon_id = t.addon_id`+
		groupOfFace+learnedNames+` ORDER BY t.search_rank DESC, t.added DESC NULLS LAST, t.position`, args...)
	if err != nil {
		return nil, 0, err
	}
	metas, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Title, error) {
		var t storedTitle
		var leader *string
		var learned string
		err := scanTitle(row, &t, &leader, &learned)
		meta := t.Title
		if leader != nil {
			meta.Key = *leader
		}
		meta.Name = cmp.Or(learned, meta.Name)
		return meta, err
	})
	if metas == nil {
		metas = []Title{}
	}
	return metas, total, err
}
