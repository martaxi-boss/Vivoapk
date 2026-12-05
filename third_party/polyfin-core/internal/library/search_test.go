package library

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/stremio"
)

// searchEnv is a library whose movies, people, and episodes have names
// holding %, _ and \, with names that these would match as LIKE's
// wildcards, and the statements its service runs.
type searchEnv struct {
	languageEnv
	traced *statements
}

func newSearchEnv(t *testing.T) searchEnv {
	t.Helper()
	e := searchEnv{languageEnv: languageEnv{env: newEnv(t)}, traced: &statements{}}
	config := e.service.db.Config()
	config.ConnConfig.Tracer = e.traced
	traced, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(traced.Close)
	e.service.db = traced
	movie := func(id, name string, cast ...string) stremio.Meta {
		return stremio.Meta{ID: id, Type: "movie", Name: name, Cast: stremio.Names(cast)}
	}
	movies := []stremio.Meta{
		movie("tt1", "50% Off", `Ana 100% Actor`, "Ben a_b Actor"),
		movie("tt2", "50 Off", "Ana 100 Actor", "Ben axb Actor"),
		movie("tt3", "Snake_Case", `Cleo Back\slash`),
		movie("tt4", "SnakeXCase", "Cleo Backslash"),
		// Names shorter than a word the index of names serves.
		movie("tt5", "0% Down"), movie("tt6", "0_ Up"), movie("tt7", "0X Down"),
		movie("tt8", "Ix"), movie("tt10", "Q7"), movie("tt11", "Q"), movie("tt12", "Agent Q7"),
	}
	video := func(episode int, title string) stremio.Video {
		return stremio.Video{ID: "tt9:1:" + strconv.Itoa(episode), Title: title, Season: 1, Episode: stremio.Number(episode), Released: "2020-01-01T00:00:00Z"}
	}
	show := stremio.Meta{ID: "tt9", Type: "series", Name: "The Show", Videos: []stremio.Video{
		video(1, "Part 1%"), video(2, "Part 10"), video(3, "under_score"), video(4, "underXscore"),
		video(5, `back\slash`), video(6, "backslash"),
	}}
	row := func(m stremio.Meta) stremio.Meta {
		m.Videos, m.Cast = nil, nil
		return m
	}
	addon := &fakeAddon{
		manifest: stremio.Manifest{ID: "a", Name: "A", Version: "1", Types: []string{"movie", "series"},
			Resources: []stremio.Resource{{Name: "catalog"}, {Name: "meta", IDPrefixes: []string{"tt"}}},
			Catalogs:  []stremio.Catalog{{Type: "movie", ID: "top", Name: "Top"}, {Type: "series", ID: "top", Name: "Top"}}},
		catalogs: map[string][]stremio.Meta{"series/top": {row(show)}},
		metas:    map[string]stremio.Meta{"series/tt9": show},
	}
	for _, m := range movies {
		addon.catalogs["movie/top"] = append(addon.catalogs["movie/top"], row(m))
		addon.metas["movie/"+m.ID] = m
	}
	e.install(addons.Shared(), addon)
	for _, id := range e.titleIDs("Top (Movies)") {
		if _, err := e.service.Item(t.Context(), e.admin, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.service.Episodes(t.Context(), e.admin, e.titleIDs("Top (Shows)")["The Show"], nil); err != nil {
		t.Fatal(err)
	}
	return e
}

// Searches by name find the text as written: %, _ and \ match themselves
// only, and the case does not count.
func TestNameSearchesMatchWildcardsLiterally(t *testing.T) {
	t.Parallel()
	e := newSearchEnv(t)
	ctx := t.Context()
	people := func(q PeopleQuery) []string {
		t.Helper()
		found, total, err := e.service.People(ctx, e.admin, q)
		if err != nil {
			t.Fatal(err)
		}
		if q.Start == 0 && q.Limit < 0 && total != len(found) {
			t.Errorf("%+v: %d people counted, %d listed", q, total, len(found))
		}
		return names(found)
	}
	for term, want := range map[string][]string{
		"100%": {"Ana 100% Actor"}, "A_B": {"Ben a_b Actor"}, `k\s`: {`Cleo Back\slash`}, "actor": {"Ana 100 Actor", "Ana 100% Actor", "Ben a_b Actor", "Ben axb Actor"},
	} {
		if got := people(PeopleQuery{NameContains: term, Limit: -1}); !slices.Equal(got, want) {
			t.Errorf("people containing %q: %v, want %v", term, got, want)
		}
	}
	if got, want := people(PeopleQuery{NameStartsWith: `cleo back\`, Limit: -1}), []string{`Cleo Back\slash`}; !slices.Equal(got, want) {
		t.Errorf("people starting with a backslash: %v, want %v", got, want)
	}
	if got, want := people(PeopleQuery{NameFrom: "b", NameBefore: "c", Limit: -1}), []string{"Ben a_b Actor", "Ben axb Actor"}; !slices.Equal(got, want) {
		t.Errorf("people from b, before c: %v, want %v", got, want)
	}
	if got, want := people(PeopleQuery{Start: 1, Limit: 2}), []string{"Ana 100% Actor", "Ben a_b Actor"}; !slices.Equal(got, want) {
		t.Errorf("the second page of 2: %v, want %v", got, want)
	}
	for term, want := range map[string][]string{"1%": {"Part 1%"}, "R_S": {"under_score"}, `k\s`: {`back\slash`}} {
		found, err := e.service.SearchEpisodes(ctx, e.admin, term, 10)
		if err != nil {
			t.Fatal(err)
		}
		if got := names(found); !slices.Equal(got, want) {
			t.Errorf("episodes containing %q: %v, want %v", term, got, want)
		}
	}
	// A term without a word of 3 characters finds the names starting with
	// it.
	for term, want := range map[string][]string{
		"50%": {"50% Off"}, "0%": {"0% Down"}, "0_": {"0_ Up"}, "Ix": {"Ix"}, "Q7": {"Q7", "Agent Q7"}, "Q": {"Q", "Q7", "Agent Q7"},
	} {
		found, err := e.service.ShareTitles(ctx, e.admin, term, 10)
		if err != nil {
			t.Fatal(err)
		}
		if got := names(found); !slices.Equal(got, want) {
			t.Errorf("titles containing %q: %v, want %v", term, got, want)
		}
	}
}

// Every name search reads items through an index: with sequential scans
// turned off, a plan that still has one has no index to use. The kept
// titles named as the term are read through the index of their names'
// bytes, which reads only them, not the index of their trigrams, which
// reads every name holding the term's letters. Plans are checked as
// prepared statements first run them, with their arguments, and as
// generic plans, which pgx's cached statements come to. Among a few
// titles, reading an index whole costs less than looking a name up, so
// thousands of others are kept first.
func TestNameSearchesReadItemsThroughIndexes(t *testing.T) {
	t.Parallel()
	e := newSearchEnv(t)
	ctx := t.Context()
	var trigrams bool
	if err := e.service.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'pg_trgm')").Scan(&trigrams); err != nil {
		t.Fatal(err)
	}
	if !trigrams {
		t.Skip("the test server has no pg_trgm")
	}
	if _, err := e.service.db.Exec(ctx, `INSERT INTO items (id, key, kind, data)
		SELECT gen_random_uuid(), 'movie|velmor' || i, 'movie', jsonb_build_object('meta', jsonb_build_object('name', 'Velmor ' || i))
		FROM generate_series(1, 5000) AS i`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.service.db.Exec(ctx, "ANALYZE items"); err != nil {
		t.Fatal(err)
	}
	searches := map[string]func(){
		"people": func() {
			_, _, _ = e.service.People(ctx, e.admin, PeopleQuery{NameContains: "actor", Limit: 10})
		},
		"people starting with": func() {
			_, _, _ = e.service.People(ctx, e.admin, PeopleQuery{NameStartsWith: "ana", Limit: 10})
		},
		"episodes":     func() { _, _ = e.service.SearchEpisodes(ctx, e.admin, "part", 10) },
		"titles":       func() { _, _ = e.service.ShareTitles(ctx, e.admin, "off", 10) },
		"short titles": func() { _, _ = e.service.ShareTitles(ctx, e.admin, "q", 10) },
	}
	for name, search := range searches {
		var checked int
		for _, s := range e.traced.run(search) {
			if !strings.Contains(s.sql, "->>'name'") {
				continue
			}
			checked++
			for plan, args := range map[string][]any{"with its arguments": s.args, "generic": nil} {
				var exact bool
				for _, n := range planOf(t, e.service.db, s.sql, args).nodes() {
					if n.NodeType == "Seq Scan" && n.Relation == "items" {
						t.Errorf("%s, %s: reads every item: %s", name, plan, s.sql)
					}
					exact = exact || n.Index == "items_title_name" && strings.Contains(n.IndexCond, " = ")
				}
				if strings.Contains(s.sql, "lower(data->'meta'->>'name')") && !exact {
					t.Errorf("%s, %s: the titles named as the term are not read through items_title_name: %s", name, plan, s.sql)
				}
			}
		}
		if checked == 0 {
			t.Errorf("%s: no name search ran", name)
		}
	}
}

// planOf is the plan of statement run with args, or its generic plan
// without, with sequential scans turned off (see explained).
func planOf(t *testing.T, db *pgxpool.Pool, statement string, args []any) planNode {
	t.Helper()
	explain := "EXPLAIN (FORMAT JSON) "
	if args == nil {
		explain = "EXPLAIN (GENERIC_PLAN, FORMAT JSON) "
	}
	var plans []struct{ Plan planNode }
	if err := json.Unmarshal([]byte(explained(t, db, explain+statement, args)), &plans); err != nil || len(plans) != 1 {
		t.Fatalf("%s: %v", statement, err)
	}
	return plans[0].Plan
}

// explained is the plan of explain with sequential scans turned off; with
// no args, a generic plan's, its placeholders left unbound.
func explained(t *testing.T, db *pgxpool.Pool, explain string, args []any) string {
	t.Helper()
	tx, err := db.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) }()
	if _, err := tx.Exec(t.Context(), "SET LOCAL enable_seqscan = off"); err != nil {
		t.Fatal(err)
	}
	var lines []string
	if args == nil {
		// pgx would bind the placeholders: the server reads them as they
		// are.
		results, err := tx.Conn().PgConn().Exec(t.Context(), explain).ReadAll()
		if err != nil {
			t.Fatalf("%s: %v", explain, err)
		}
		for _, row := range results[0].Rows {
			lines = append(lines, string(row[0]))
		}
		return strings.Join(lines, "\n")
	}
	rows, err := tx.Query(t.Context(), explain, args...)
	if err != nil {
		t.Fatalf("%s: %v", explain, err)
	}
	if lines, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
		t.Fatalf("%s: %v", explain, err)
	}
	return strings.Join(lines, "\n")
}

// A term without a letter or a digit reads no kept title: the index of
// names could not serve it, and the read would go through every title.
func TestATermWithoutLettersReadsNoKeptTitle(t *testing.T) {
	t.Parallel()
	e := newSearchEnv(t)
	for _, term := range []string{"!!!", "-", "★"} {
		var found []Item
		ran := e.traced.run(func() {
			var err error
			if found, err = e.service.ShareTitles(t.Context(), e.admin, term, 10); err != nil {
				t.Fatal(err)
			}
		})
		if len(found) != 0 {
			t.Errorf("%q: %v", term, names(found))
		}
		for _, s := range ran {
			if strings.Contains(s.sql, "->>'name'") {
				t.Errorf("%q read the kept titles: %s", term, s.sql)
			}
		}
	}
}

// The episodes a search finds are described from their series, read
// together: no series is read on its own, however many episodes match.
func TestEpisodeSearchReadsTheSeriesTogether(t *testing.T) {
	t.Parallel()
	e := newSearchEnv(t)
	var found []Item
	ran := e.traced.run(func() {
		var err error
		if found, err = e.service.SearchEpisodes(t.Context(), e.admin, "a", 10); err != nil {
			t.Fatal(err)
		}
	})
	if len(found) < 4 {
		t.Fatalf("episodes found: %v", names(found))
	}
	var single int
	for _, s := range ran {
		if strings.Contains(s.sql, "FROM items WHERE id = $1") {
			single++
		}
	}
	if single > 0 {
		t.Errorf("%d items read one by one for %d episodes", single, len(found))
	}
}
