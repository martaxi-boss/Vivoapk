package iptv

import (
	"context"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/accounts"
)

// The predicates and the counts of a source's titles as they were when
// each title searched its source's array of excluded categories, looked
// for its group, and hashed its category, on its own. The statements now
// read the array once, as a set, count by category and hash each category
// once: they must answer as these did.
const (
	formerShownTitle     = `(t.type = 'movie' AND i.movies OR t.type = 'series' AND i.series) AND NOT (t.type || ':' || t.category = ANY(i.vod_excluded))`
	formerNotGroupedAway = `NOT EXISTS (SELECT 1 FROM iptv_title_members m JOIN iptv_title_groups g
	ON g.addon_id = m.addon_id AND g.type = m.type AND g.tmdb = m.tmdb
	WHERE m.addon_id = t.addon_id AND m.type = t.type AND m.key = t.key AND g.face <> t.key)`
	formerInHashedCategory = `left(encode(sha256(convert_to(t.category, 'UTF8')), 'hex'), 16) = $3`
	formerVODCounts        = `SELECT
		count(*) FILTER (WHERE t.type = 'movie'), count(*) FILTER (WHERE t.type = 'series'),
		count(*) FILTER (WHERE t.type = 'movie' AND ` + formerShownTitle + ` AND ` + formerNotGroupedAway + `),
		count(*) FILTER (WHERE t.type = 'series' AND ` + formerShownTitle + ` AND ` + formerNotGroupedAway + `),
		count(DISTINCT t.category) FILTER (WHERE t.type = 'movie'), count(DISTINCT t.category) FILTER (WHERE t.type = 'series'),
		(SELECT count(*) FROM iptv_episodes WHERE addon_id = $1) +
			(SELECT coalesce(sum(jsonb_array_length(coalesce(details->'episodes', '[]'))), 0) FROM iptv_details WHERE addon_id = $1 AND type = 'series')
		FROM iptv_sources i LEFT JOIN iptv_titles t ON t.addon_id = i.addon_id WHERE i.addon_id = $1`
)

// sentStatements keeps the statements sent on titles, until taken.
type sentStatements struct {
	mu   sync.Mutex
	sent []sentStatement
}

type sentStatement struct {
	sql  string
	args []any
}

func (s *sentStatements) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if strings.Contains(data.SQL, "iptv_titles") {
		s.mu.Lock()
		s.sent = append(s.sent, sentStatement{data.SQL, data.Args})
		s.mu.Unlock()
	}
	return ctx
}

func (s *sentStatements) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func (s *sentStatements) take() []sentStatement {
	s.mu.Lock()
	defer s.mu.Unlock()
	sent := s.sent
	s.sent = nil
	return sent
}

// unusualCategories are the categories of the random sources' titles:
// empty, differing in case only, holding the separator of keys or a
// type's key, quotes, braces, commas, backslashes, a NULL's text,
// padding, accents and LIKE's wildcards.
var unusualCategories = []string{"", "Action", "action", "A:B", "movie:Action", "series", `Kids, "Family" {All}`, `back\slash`, "NULL", " padded ",
	"Ünïcödé ✓", "100%_off", "'quoted'"}

var titleWords = []string{"Alpha", "Beta", "Gamma", "Delta", "Echo", "Zoë", "Night", "One", "Two"}

func rowsOf(t *testing.T, db *pgxpool.Pool, sql string, args ...any) [][]any {
	t.Helper()
	rows, err := db.Query(t.Context(), sql, args...)
	if err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
	values, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) ([]any, error) { return row.Values() })
	if err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
	return values
}

// randomSource adds source number n of a round: excluded categories of
// either type, of no title, repeated, and for n 1 a NULL; types on and
// off; titles of unusual categories, of the same date or none, grouped
// in groups of one to four members, whose face is any member or the
// leader, some of them no longer listed, or in none; names learned;
// episodes and details. Source 0 has no titles.
func randomSource(t *testing.T, db *pgxpool.Pool, random *rand.Rand, round, n int) accounts.ID {
	t.Helper()
	ctx := t.Context()
	source := accounts.ID{0x15, 0x96, byte(round), byte(n)}
	var excluded []*string
	for _, typ := range []string{typeMovie, typeSeries} {
		for _, category := range unusualCategories {
			if random.IntN(3) == 0 {
				excluded = append(excluded, new(typ+":"+category))
			}
		}
	}
	for _, key := range []string{"movie:Nope", "Action", "movie:movie:Action", "series:A:B", "movie:ACTION"} {
		if random.IntN(2) == 0 {
			excluded = append(excluded, new(key))
		}
	}
	if len(excluded) > 0 && random.IntN(2) == 0 {
		excluded = append(excluded, excluded[0])
	}
	if n == 1 {
		excluded = append(excluded, nil)
	}
	random.Shuffle(len(excluded), func(i, j int) { excluded[i], excluded[j] = excluded[j], excluded[i] })
	if excluded == nil {
		excluded = []*string{}
	}
	if _, err := db.Exec(ctx, `INSERT INTO addons (id, manifest_url, manifest, position, kind) VALUES ($1, $2, '{}', $3, 'xtream')`,
		source, "http://source.invalid/"+source.String(), round*100+n+1); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO iptv_sources (addon_id, movies, series, vod_excluded, title_versions, metadata_names) VALUES ($1, $2, $3, $4, true, $5)`,
		source, random.IntN(4) != 0, random.IntN(4) != 0, excluded, random.IntN(2) == 0); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		return source
	}
	day := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	var titles, groups, members, names [][]any
	for _, typ := range []string{typeMovie, typeSeries} {
		count := 20 + random.IntN(60)
		positions := random.Perm(count)
		keys := make([]string, count)
		for i := range count {
			keys[i] = strconv.Itoa(1000 + i)
			name := titleWords[random.IntN(len(titleWords))] + " " + titleWords[random.IntN(len(titleWords))]
			var added *time.Time
			if random.IntN(5) != 0 {
				added = new(day.AddDate(0, 0, -random.IntN(4)))
			}
			tmdb := ""
			if random.IntN(2) == 0 {
				tmdb = strconv.Itoa(random.IntN(20))
			}
			titles = append(titles, []any{source, typ, keys[i], positions[i] + 1, name, unusualCategories[random.IntN(len(unusualCategories))], added, tmdb,
				Fold(name)})
			if random.IntN(4) == 0 {
				names = append(names, []any{source, typ, keys[i], "Learned " + name, Fold("Learned " + name), tmdb, ""})
			}
		}
		random.Shuffle(count, func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
		for g := 0; len(keys) > 0 && random.IntN(6) != 0; g++ {
			group := slices.Clone(keys[:min(1+random.IntN(4), len(keys))])
			keys = keys[len(group):]
			if random.IntN(4) == 0 {
				group = append(group, "gone"+strconv.Itoa(g))
			}
			leader, face := group[0], group[random.IntN(len(group))]
			tmdb := "g" + strconv.Itoa(g)
			groups = append(groups, []any{source, typ, tmdb, leader, face})
			for position, key := range group {
				members = append(members, []any{source, typ, key, tmdb, position, !strings.HasPrefix(key, "gone")})
			}
		}
	}
	for _, table := range []struct {
		name    string
		columns []string
		rows    [][]any
	}{
		{"iptv_titles", []string{"addon_id", "type", "key", "position", "name", "category", "added", "tmdb", "search"}, titles},
		{"iptv_title_groups", []string{"addon_id", "type", "tmdb", "leader", "face"}, groups},
		{"iptv_title_members", []string{"addon_id", "type", "key", "tmdb", "position", "listed"}, members},
		{"iptv_title_names", []string{"addon_id", "type", "key", "name", "search", "tmdb", "imdb"}, names},
	} {
		if _, err := db.CopyFrom(ctx, pgx.Identifier{table.name}, table.columns, pgx.CopyFromRows(table.rows)); err != nil {
			t.Fatal(table.name, err)
		}
	}
	// Episodes and details of about a third of the titles, chosen by a
	// hash of the source and key so that a seed always makes the same.
	for _, statement := range []string{
		`INSERT INTO iptv_episodes (addon_id, series_key, key, position, season, episode, url)
			SELECT addon_id, key, 'e' || n, n, 1, n, 'http://episode.invalid/' || n FROM iptv_titles, generate_series(1, 3) n
			WHERE addon_id = $1 AND type = 'series' AND abs(hashtext(addon_id::text || ':' || key)) % 10 < 3`,
		`INSERT INTO iptv_details (addon_id, type, key, fetched_at, details)
			SELECT addon_id, type, key, now(), CASE WHEN abs(hashtext(addon_id::text || ':details:' || key)) % 10 < 3 THEN '{}'
				ELSE jsonb_build_object('episodes', jsonb_build_array(1, 2, 3)) END
			FROM iptv_titles WHERE addon_id = $1 AND abs(hashtext(addon_id::text || ':' || type || ':' || key)) % 10 < 3`,
	} {
		if _, err := db.Exec(ctx, statement, source); err != nil {
			t.Fatal(err)
		}
	}
	return source
}

// formerStatement is a statement on titles as it was: shownTitle,
// notGroupedAway and a category catalog's filter as each title asked them.
func formerStatement(t *testing.T, sql string) string {
	t.Helper()
	if !strings.Contains(sql, shownTitle) {
		t.Fatalf("no shown titles in\n%s", sql)
	}
	return strings.NewReplacer(shownTitle, formerShownTitle, notGroupedAway, formerNotGroupedAway, inHashedCategory("3"), formerInHashedCategory).Replace(sql)
}

// Counts, catalog pages and their totals, and the titles every other
// statement shows, answer as they did when each title searched its
// source's excluded categories, and looked for its group, on its own: on
// random sources of excluded categories, one holding a NULL, of types on
// and off, of groups of every shape, of titles of unusual categories,
// and of none.
func TestShownTitlesAnswerAsBefore(t *testing.T) {
	t.Parallel()
	sent := &sentStatements{}
	e := tracedEnv(t, sent)
	db := e.service.db
	ctx := t.Context()
	// How many titles each answer of the former predicates gave, so that
	// none of them goes untried.
	seen := map[string]int{}
	for round := range 3 {
		random := rand.New(rand.NewPCG(uint64(round), 1596))
		var sources []accounts.ID
		for n := range 6 {
			sources = append(sources, randomSource(t, db, random, round, n))
		}
		// A source of no row counts nothing.
		sources = append(sources, accounts.ID{0x15, 0x96, byte(round), 0xff})
		for _, source := range sources {
			for _, row := range rowsOf(t, db, `SELECT t.type, t.key, `+shownTitle+`, `+formerShownTitle+`, `+notGroupedAway+`, `+formerNotGroupedAway+`
				FROM iptv_titles t JOIN iptv_sources i ON i.addon_id = t.addon_id WHERE t.addon_id = $1`, source) {
				if !reflect.DeepEqual(row[2], row[3]) || !reflect.DeepEqual(row[4], row[5]) {
					t.Errorf("source %v %s %s: shown %v, was %v; not grouped away %v, was %v", source, row[0], row[1], row[2], row[3], row[4], row[5])
				}
				seen[fmt.Sprintf("shown %v, not grouped away %v", row[3], row[5])]++
			}
			counts, err := e.service.vodCounts(ctx, source)
			if err != nil {
				t.Fatal(err)
			}
			var former VODCounts
			if err := db.QueryRow(ctx, formerVODCounts, source).Scan(&former.Movies, &former.Series, &former.ShownMovies, &former.ShownSeries,
				&former.MovieCategories, &former.SeriesCategories, &former.Episodes); err != nil {
				t.Fatal(err)
			}
			if counts != former {
				t.Errorf("source %v counts %+v, were %+v", source, counts, former)
			}
			for _, typ := range []string{typeMovie, typeSeries} {
				catalogs := [][3]string{{typeCatalogID(typ), "", ""}, {typeCatalogID(typ), "", "a"}, {searchCatalogID(typ), "", "on"},
					{typeCatalogID(typ), "absent", ""}, {categoryCatalogID(typ, "absent"), "", ""}}
				for _, category := range unusualCategories {
					catalogs = append(catalogs, [3]string{typeCatalogID(typ), category, ""}, [3]string{categoryCatalogID(typ, category), "", ""})
				}
				for _, c := range catalogs {
					for _, window := range [][2]int{{0, 1000}, {3, 5}} {
						sent.take()
						metas, total, err := e.service.CatalogWindow(ctx, source, typ, c[0], c[1], c[2], window[0], window[1])
						if err != nil {
							t.Fatal(err)
						}
						statements := sent.take()
						if (len(metas) < window[1] || c[2] != "") && (window[0] == 0 || len(metas) > 0) {
							if len(statements) != 1 {
								t.Fatalf("page %v of %s %q sent %d statements", window, c[0], c[1:], len(statements))
							}
							// Check the page's total against a separate count and
							// compare both queries with their former equivalents.
							empty, count, err := e.service.CatalogWindow(ctx, source, typ, c[0], c[1], c[2], 0, 0)
							if err != nil || len(empty) != 0 || count != total {
								t.Fatalf("count only: %d titles, total %d, want %d, %v", len(empty), count, total, err)
							}
							statements = append(statements, sent.take()...)
						}
						if len(statements) != 2 {
							t.Fatalf("%s %q: %d statements", c[0], c[1:], len(statements))
						}
						var former [][][]any
						for i, statement := range statements {
							got := rowsOf(t, db, statement.sql, statement.args...)
							want := rowsOf(t, db, formerStatement(t, statement.sql), statement.args...)
							if !reflect.DeepEqual(got, want) {
								t.Errorf("source %v %s %q %v statement %d:\n%v\nwas\n%v", source, c[0], c[1:], window, i, got, want)
							}
							former = append(former, want)
						}
						if counted := fmt.Sprint(former[1][0][0]); strconv.Itoa(total) != counted || len(metas) != len(former[0]) {
							t.Errorf("source %v %s %q %v: %d of %d titles, %d of %s were", source, c[0], c[1:], window, len(metas), total, len(former[0]), counted)
						}
						if c[0] != typeCatalogID(typ) && c[0] != searchCatalogID(typ) {
							seen["listed by a category catalog"] += len(metas)
						}
					}
				}
			}
		}
	}
	for _, answer := range []string{"shown true, not grouped away true", "shown true, not grouped away false", "shown false, not grouped away true",
		"shown <nil>, not grouped away true", "listed by a category catalog"} {
		if seen[answer] == 0 {
			t.Errorf("no title %s: %v", answer, seen)
		}
	}
}
