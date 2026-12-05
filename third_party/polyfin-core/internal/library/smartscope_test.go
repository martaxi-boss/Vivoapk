package library

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/ratings"
	"github.com/moodiness/polyfin/internal/smartlists"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/userdata"
	"github.com/moodiness/polyfin/internal/watchlist"
)

// shelfLocal is a local folder, Shelf, whose catalog lists titles, as
// stored: it counts the windows and the pages of it read. The files it
// holds are those of its titles.
type shelfLocal struct {
	Local
	titles         []stremio.Meta
	windows, pages atomic.Int32
}

func (l *shelfLocal) Catalog(_ context.Context, _ accounts.ID, _, _ string, skip int, _ string) ([]stremio.Meta, error) {
	l.pages.Add(1)
	return l.titles[min(skip, len(l.titles)):min(skip+100, len(l.titles))], nil
}

func (l *shelfLocal) CatalogWindow(_ context.Context, _ accounts.ID, _, _ string, start, count int) ([]stremio.Meta, error) {
	l.windows.Add(1)
	return l.titles[min(start, len(l.titles)):min(start+count, len(l.titles))], nil
}

func (l *shelfLocal) HeldTitles(_ context.Context, _ []accounts.ID, ids []string) (map[string]bool, error) {
	asked := map[string]bool{}
	for _, id := range ids {
		asked[id] = true
	}
	held := map[string]bool{}
	for _, t := range l.titles {
		if asked[t.ID] {
			held[t.ID] = true
		}
	}
	return held, nil
}

func (l *shelfLocal) Meta(context.Context, accounts.ID, string) (stremio.Meta, error) {
	return stremio.Meta{}, stremio.ErrNotFound
}

func (l *shelfLocal) Streams(context.Context, accounts.ID, string) ([]stremio.Stream, error) {
	return nil, nil
}
func (l *shelfLocal) Artwork() map[accounts.ID]Images { return nil }
func (l *shelfLocal) Changes() uint64                 { return 0 }

func (l *shelfLocal) HeldVideos(context.Context, []string) (map[string]bool, error) {
	return map[string]bool{}, nil
}

func (l *shelfLocal) TitleDurations(context.Context, []string) (map[string]time.Duration, error) {
	return map[string]time.Duration{}, nil
}

func (l *shelfLocal) EpisodeDurations(context.Context, string) (map[[2]int]time.Duration, error) {
	return map[[2]int]time.Duration{}, nil
}

func (l *shelfLocal) Episodes(context.Context, []accounts.ID, string, *stremio.Meta) ([]stremio.Video, error) {
	return nil, nil
}

// scopeAddon serves Picks, the movies Harbor (tt11, made in the United
// States) and Lantern (tt12, in France), whose listing gives no country,
// and describes them, Shelf's Quarry (tt21, in France and Belgium) and the
// IPTV source's Ridge (tt31, in Japan), with their countries.
func scopeAddon() *fakeAddon {
	addon := &fakeAddon{
		manifest: stremio.Manifest{ID: "scope", Name: "Scope", Version: "1", Types: []string{"movie"}, IDPrefixes: []string{"tt"},
			Resources: []stremio.Resource{{Name: "catalog"}, {Name: "meta"}},
			Catalogs:  []stremio.Catalog{{Type: "movie", ID: "picks", Name: "Picks", Extra: []stremio.Extra{{Name: "skip"}}}}},
		catalogs: map[string][]stremio.Meta{},
		metas:    map[string]stremio.Meta{},
		pageSize: 100,
	}
	for _, m := range []struct {
		id, name, year, country string
		listed                  bool
	}{
		{"tt11", "Harbor", "2001", "United States", true},
		{"tt12", "Lantern", "2005", "France", true},
		{"tt21", "Quarry", "1999", "France, Belgium", false},
		{"tt31", "Ridge", "2010", "Japan", false},
	} {
		meta := stremio.Meta{ID: m.id, Type: "movie", Name: m.name, ReleaseInfo: stremio.Text(m.year)}
		if m.listed {
			addon.catalogs["movie/picks"] = append(addon.catalogs["movie/picks"], meta)
		}
		meta.Country = stremio.Names(strings.Split(m.country, ", "))
		addon.metas["movie/"+m.id] = meta
	}
	return addon
}

// scopeEnv lists, besides scopeAddon's Picks, Shelf, a local folder, and
// Box, an Xtream account's movies, and the catalogs of the three a smart
// list may draw from.
type scopeEnv struct {
	env
	shelf    *shelfLocal
	catalogs []smartlists.Catalog
}

// newScopeEnv makes a scopeEnv of Box's movies and Shelf's titles, whose
// service's statements statements counts, when set.
func newScopeEnv(t *testing.T, movies []map[string]any, shelf []stremio.Meta, statements **statements) scopeEnv {
	t.Helper()
	e := scopeEnv{env: newEnv(t), shelf: &shelfLocal{titles: shelf}}
	e.service.smartWait = time.Minute
	ctx := t.Context()
	if statements != nil {
		*statements = counted(t, e.service)
		e.service.userData, e.service.watchlist = userdata.New(e.service.db), watchlist.New(e.service.db)
	}
	e.install(addons.Shared(), scopeAddon())
	e.service.UseLocal(e.shelf)
	if _, err := e.addons.Create(ctx, addons.Shared(), addons.KindLocal, "/media/shelf", func(accounts.ID) stremio.Manifest {
		return stremio.Manifest{ID: "polyfin.local.shelf", Version: "1", Name: "Shelf", Types: []string{"movie"},
			Resources: []stremio.Resource{{Name: "catalog"}, {Name: "meta", Types: []string{"movie"}, IDPrefixes: []string{"tt"}}},
			Catalogs:  []stremio.Catalog{{Type: "movie", ID: "local", Name: "Shelf", Extra: []stremio.Extra{{Name: "search"}, {Name: "skip"}}}}}
	}, func(pgx.Tx, addons.Addon) error { return nil }); err != nil {
		t.Fatal(err)
	}
	channels := iptv.New(e.service.db, e.addons, stremio.NewClient("test"), slog.New(slog.NewTextHandler(io.Discard, nil)), e.users.Settings)
	e.service.UseIPTV(channels)
	provider := newStudioXtream(t, movies...)
	on, off := true, false
	if _, err := channels.Add(ctx, addons.Shared(), iptv.NewSource{Name: "Box", Account: iptv.Account{Kind: addons.KindXtream,
		Server: provider.url, Username: "user", Password: "secret"}, Options: &iptv.OptionsPatch{LiveTv: &off, Movies: &on}}, false); err != nil {
		t.Fatal(err)
	}
	choices, err := e.service.SmartCatalogs(ctx, e.admin, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{SmartSourceAddon, SmartSourceFolder, SmartSourceIPTV} {
		i := slices.IndexFunc(choices, func(c SmartCatalog) bool { return c.Source == source && c.Catalog.Type == "movie" })
		if i < 0 {
			t.Fatalf("no %s catalog among %+v", source, choices)
		}
		e.catalogs = append(e.catalogs, smartlists.Catalog{AddonID: choices[i].AddonID, Type: "movie", ID: choices[i].Catalog.ID})
	}
	return e
}

// list saves a list of the server's drawing from the three catalogs.
func (e scopeEnv) list(name string, rules smartlists.Rule, sort string) smartlists.List {
	e.t.Helper()
	list, err := e.service.smart.Create(e.t.Context(), smartlists.List{Name: name, ShownAs: smartlists.ShownAsLibrary, Catalogs: e.catalogs,
		Rules: rules, Sort: sort})
	if err != nil {
		e.t.Fatal(err)
	}
	return list
}

// A list draws from an addon's catalog, a local folder and an IPTV
// source's movies at once, and judges their titles by their tags, their
// countries, their critics' and Metacritic scores, the user's watchlist
// and their local files; sorted by date played, it lists the titles the
// user played the latest first, then the others as their catalogs list
// them. A local folder's title and an IPTV source's are described by the
// addon that describes their IMDb identifier; an IPTV title without one
// by its listing alone.
func TestASmartListDrawsFromAddonsFoldersAndIPTVAndJudgesTheirTitles(t *testing.T) {
	t.Parallel()
	shelf := []stremio.Meta{{ID: "tt21", Type: "movie", Name: "Quarry", Year: "1999"}, {ID: "tt12", Type: "movie", Name: "Lantern", Year: "2005"}}
	ridge, plain := xtreamMovie(1, "Ridge", 0, "1"), xtreamMovie(2, "Plain Box", 0, "1")
	ridge["imdb"] = "tt31"
	e := newScopeEnv(t, []map[string]any{ridge, plain}, shelf, nil)
	ctx := t.Context()
	scores := ratings.New(e.service.db, "http://127.0.0.1:1", "test", slog.New(slog.NewTextHandler(io.Discard, nil)), e.users.Settings)
	t.Cleanup(scores.Close)
	e.service.UseRatings(scores)
	e.setting(func(s *accounts.Settings) { s.MDBListRatingsKey = "k3y" })
	if _, err := e.service.db.Exec(ctx, `INSERT INTO title_ratings (kind, provider, id, found, critics, metacritic, asked_at) VALUES
		('movie', 'imdb', 'tt11', true, 91, 80, now()), ('movie', 'imdb', 'tt12', true, 40, NULL, now()),
		('movie', 'imdb', 'tt21', true, 75, 70, now()), ('movie', 'imdb', 'tt31', true, NULL, 60, now())`); err != nil {
		t.Fatal(err)
	}

	everything := e.list("Everything", group(smartlists.MatchAll), smartlists.SortCatalog)
	page := e.listing(e.member, everything)
	if got, want := names(page.Items), []string{"Harbor", "Quarry", "Plain Box", "Lantern", "Ridge"}; !slices.Equal(got, want) {
		t.Fatalf("every title: %v, want %v", got, want)
	}
	byName := map[string]Item{}
	for _, item := range page.Items {
		byName[item.Name] = item
	}
	for _, name := range []string{"Harbor", "Ridge"} {
		if err := e.service.SaveOverrides(ctx, byName[name], Overrides{Tags: []string{"Award"}}); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"Lantern", "Ridge"} {
		id := byName[name].ID
		if err := e.service.watchlist.Add(ctx, e.member.ID, []watchlist.Group{{Title: id, Items: []accounts.ID{id}}}, 0); err != nil {
			t.Fatal(err)
		}
	}
	played := time.Date(2026, 11, 1, 20, 0, 0, 0, time.UTC)
	for i, name := range []string{"Ridge", "Harbor", "Quarry"} {
		at := played.Add(time.Duration(i) * time.Hour)
		if _, err := e.service.userData.Change(ctx, e.member.ID, []userdata.Item{{ID: byName[name].ID}}, func(d *userdata.Data) {
			d.Played, d.LastPlayed = true, &at
		}); err != nil {
			t.Fatal(err)
		}
	}

	for _, c := range []struct {
		name string
		rule smartlists.Rule
		want []string
	}{
		{"tagged", smartlists.Rule{Field: smartlists.FieldTag, Value: "award"}, []string{"Harbor", "Ridge"}},
		{"made in France", smartlists.Rule{Field: smartlists.FieldCountry, Value: "FR"}, []string{"Lantern", "Quarry"}},
		{"praised by critics", smartlists.Rule{Field: smartlists.FieldCritics, Min: new(70.0)}, []string{"Harbor", "Quarry"}},
		{"Metacritic", smartlists.Rule{Field: smartlists.FieldMetacritic, Min: new(65.0)}, []string{"Harbor", "Quarry"}},
		{"not Metacritic", smartlists.Rule{Field: smartlists.FieldMetacritic, Min: new(65.0), Not: true}, []string{"Ridge"}},
		{"on the watchlist", smartlists.Rule{Field: smartlists.FieldState, Value: smartlists.StateWatchlist}, []string{"Lantern", "Ridge"}},
		{"with a local file", smartlists.Rule{Field: smartlists.FieldLocalFile}, []string{"Lantern", "Quarry"}},
		{"without a local file", smartlists.Rule{Field: smartlists.FieldLocalFile, Not: true}, []string{"Harbor", "Plain Box", "Ridge"}},
	} {
		list := e.list(c.name, group(smartlists.MatchAll, c.rule), smartlists.SortName)
		if got := e.settled(e.member, list); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}

	history := e.list("History", group(smartlists.MatchAll, smartlists.Rule{Field: smartlists.FieldState, Value: smartlists.StatePlayed}),
		smartlists.SortDatePlayed)
	if got, want := names(e.listing(e.member, history).Items), []string{"Quarry", "Harbor", "Ridge"}; !slices.Equal(got, want) {
		t.Errorf("watch history: %v, want %v", got, want)
	}
	byDate := e.list("By date played", group(smartlists.MatchAll), smartlists.SortDatePlayed)
	if got, want := names(e.listing(e.member, byDate).Items), []string{"Quarry", "Harbor", "Ridge", "Plain Box", "Lantern"}; !slices.Equal(got, want) {
		t.Errorf("by date played: %v, want %v", got, want)
	}
	if got := names(e.listing(e.admin, history).Items); len(got) != 0 {
		t.Errorf("another user's history: %v", got)
	}
	if pages := e.shelf.pages.Load(); pages != 0 {
		t.Errorf("Shelf read in %d pages, want whole windows", pages)
	}
}

// A list drawing from 10,000 stored IPTV titles and 10,000 titles of a
// local folder, besides an addon's, reads each of them in one query and
// looks up what its rules and sort need of them in a few statements, not
// one per title: its listing stays within a bounded number of statements,
// and is complete. The listing waits for its catalogs as long as they
// take, not the 3 seconds a listing waits for them: a loaded test
// database, or the race detector, slows their reads apart from the
// queries, past those 3 seconds on a slow runner. The time it took is
// logged. The IPTV source's titles are stored in one statement, as its
// refresh stores them, rather than fetched and parsed from its provider,
// which the test does not measure.
func TestASmartListOfTenThousandStoredTitlesIsAFewQueries(t *testing.T) {
	t.Parallel()
	const stored = 10000
	shelf := make([]stremio.Meta, 0, stored)
	for i := range stored {
		shelf = append(shelf, stremio.Meta{ID: fmt.Sprintf("tt8%06d", i), Type: "movie", Name: fmt.Sprintf("Shelf %05d", i)})
	}
	first := xtreamMovie(1, "Box 00000", 0, "1")
	first["imdb"] = "tt9000000"
	var counter *statements
	e := newScopeEnv(t, []map[string]any{first}, shelf, &counter)
	box := e.catalogs[2].AddonID
	if _, err := e.service.db.Exec(t.Context(), `INSERT INTO iptv_titles (addon_id, type, key, position, name, category, added, imdb, search)
		SELECT $1, 'movie', 'seeded' || i, 1 + i, 'Box ' || lpad(i::text, 5, '0'), c.category, to_timestamp(1700000000 + i),
			'tt9' || lpad(i::text, 6, '0'), 'box ' || lpad(i::text, 5, '0')
		FROM generate_series(1, $2::integer - 1) AS i, (SELECT category FROM iptv_titles WHERE addon_id = $1 LIMIT 1) AS c`,
		box, stored); err != nil {
		t.Fatal(err)
	}
	// Every rule is looked up for every title; the last one, which every
	// title matches, has the list keep them all: both sources' and the
	// addon's two.
	list := e.list("Large", group(smartlists.MatchAny,
		smartlists.Rule{Field: smartlists.FieldTag, Value: "Award"},
		smartlists.Rule{Field: smartlists.FieldCritics, Min: new(70.0)},
		smartlists.Rule{Field: smartlists.FieldState, Value: smartlists.StateWatchlist},
		smartlists.Rule{Field: smartlists.FieldLocalFile, Not: true},
		smartlists.Rule{Field: smartlists.FieldType, Value: "movie"},
	), smartlists.SortDatePlayed)

	var preview SmartPreview
	var took time.Duration
	seen := counter.run(func() {
		start := time.Now()
		var err error
		preview, err = e.service.PreviewSmartList(t.Context(), e.member, list)
		took = time.Since(start)
		if err != nil {
			t.Fatal(err)
		}
	})
	if want := 2*stored + 2; preview.Listed != want || !preview.Complete || preview.Unknown != 0 {
		t.Errorf("listed %d titles (complete %v, %d unknown), want %d", preview.Listed, preview.Complete, preview.Unknown, want)
	}
	t.Logf("%d statements in %v", len(seen), took)
	if len(seen) > 30 {
		var sqls []string
		for _, s := range seen {
			sql := strings.Join(strings.Fields(s.sql), " ")
			sqls = append(sqls, sql[:min(len(sql), 100)])
		}
		t.Errorf("%d statements, want at most 30:\n%s", len(seen), strings.Join(sqls, "\n"))
	}
	if windows, pages := e.shelf.windows.Load(), e.shelf.pages.Load(); windows != 1 || pages != 0 {
		t.Errorf("Shelf read in %d windows and %d pages, want 1 window", windows, pages)
	}
}

// A user under parental control has a smart list's local folder read as
// it is stored, in one query, and its titles judged in one pass, as for
// other users: the titles whose rating is being looked up, and those past
// the request's share of lookups, wait for it, and the titles after them,
// whose rating is known, are listed at once. Read page by page, the folder
// stopped at its first page, which waited for its ratings.
func TestAListUnderParentalControlJudgesAStoredCatalogInOnePass(t *testing.T) {
	t.Parallel()
	const rated, unrated = 150, 150
	shelf := make([]stremio.Meta, 0, rated+unrated)
	described := &fakeAddon{
		manifest: stremio.Manifest{ID: "described", Name: "Described", Version: "1", Types: []string{"movie"}, IDPrefixes: []string{"tt7"},
			Resources: []stremio.Resource{{Name: "meta"}}},
		metas:    map[string]stremio.Meta{},
		metaGate: make(chan struct{}),
	}
	for i := range rated {
		meta := stremio.Meta{ID: fmt.Sprintf("tt7%06d", i), Type: "movie", Name: fmt.Sprintf("Rated %03d", i)}
		shelf = append(shelf, meta)
		meta.Extras = &stremio.Extras{Certification: "G"}
		described.metas["movie/"+meta.ID] = meta
	}
	for i := range unrated {
		// No addon describes these: unrated, the child sees them.
		shelf = append(shelf, stremio.Meta{ID: fmt.Sprintf("shelf:%03d", i), Type: "movie", Name: fmt.Sprintf("Shelf %03d", i)})
	}
	e := newScopeEnv(t, []map[string]any{xtreamMovie(1, "Ridge", 0, "1")}, shelf, nil)
	e.install(addons.Shared(), described)
	// Released before the addon's server closes.
	t.Cleanup(func() { close(described.metaGate) })
	e.service.SetRatingWaitEnd(func(time.Duration) <-chan time.Time { return time.After(200 * time.Millisecond) })
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(13)})
	list, err := e.service.smart.Create(t.Context(), smartlists.List{Name: "Shelf", ShownAs: smartlists.ShownAsLibrary, Catalogs: e.catalogs[1:2],
		Rules: group(smartlists.MatchAll), Sort: smartlists.SortName})
	if err != nil {
		t.Fatal(err)
	}
	if total := e.listing(child, list).Total; total != unrated {
		t.Errorf("%d titles, want the %d whose rating is known", total, unrated)
	}
	if windows, pages := e.shelf.windows.Load(), e.shelf.pages.Load(); windows != 1 || pages != 0 {
		t.Errorf("Shelf read in %d windows and %d pages, want 1 window", windows, pages)
	}
}

// A user under parental control has a smart list's local folder read as
// it is stored. Polyfin keeps no page of a local folder or an IPTV source,
// so none is looked for, in memory or in the database. A list reads such
// a catalog to no limit (see view.limit): looking for its pages, once
// their size was known, went through every page up to the
// 2,147,483,647th title, millions of lookups for each read, past the 3
// seconds a listing waits for its catalogs, so that every listing read
// them again (#1649).
func TestAListUnderParentalControlReadsALocalFolderAsItStoresIt(t *testing.T) {
	t.Parallel()
	const stored = 250
	shelf := make([]stremio.Meta, 0, stored)
	for i := range stored {
		// No addon describes these: unrated, the child sees them.
		shelf = append(shelf, stremio.Meta{ID: fmt.Sprintf("shelf:%03d", i), Type: "movie", Name: fmt.Sprintf("Shelf %03d", i)})
	}
	ridge := xtreamMovie(1, "Ridge", 0, "1")
	ridge["imdb"] = "tt31"
	var counter *statements
	e := newScopeEnv(t, []map[string]any{ridge}, shelf, &counter)
	e.service.smartWait = smartWait
	e.service.SetRatingWaitEnd(everyLookup)
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(13)})
	want := 2 + stored + 1
	// The first read learns the size of the folder's pages; another list
	// of the same catalogs reads them again knowing it.
	if total := e.listing(child, e.list("First", group(smartlists.MatchAll), smartlists.SortName)).Total; total != want {
		t.Fatalf("first listing: %d titles, want %d", total, want)
	}
	again := e.list("Again", group(smartlists.MatchAll), smartlists.SortName)
	total := 0
	seen := counter.run(func() { total = e.listing(child, again).Total })
	folder := e.catalogs[1].AddonID
	for _, s := range seen {
		if strings.Contains(s.sql, "FROM catalog_pages") && slices.Contains(s.args, any(folder)) {
			t.Errorf("the folder's pages looked for in the database: %s", strings.Join(strings.Fields(s.sql), " "))
		}
	}
	if entry := e.keptEntry(child, again); total != want || slices.Contains(entry.missing, true) {
		t.Errorf("second listing: %d titles, want %d, catalogs not read in time %v", total, want, entry.missing)
	}
}

// The same holds for an IPTV source: once both page sizes are known, no
// page of the local folder or of the IPTV source is looked for.
func TestAListUnderParentalControlReadsAnIPTVSourceAsItStoresIt(t *testing.T) {
	t.Parallel()
	const stored = 250
	shelf := make([]stremio.Meta, 0, stored)
	for i := range stored {
		shelf = append(shelf, stremio.Meta{ID: fmt.Sprintf("shelf:%03d", i), Type: "movie", Name: fmt.Sprintf("Shelf %03d", i)})
	}
	var counter *statements
	e := newScopeEnv(t, []map[string]any{xtreamMovie(1, "Box 000", 0, "1")}, shelf, &counter)
	box := e.catalogs[2].AddonID
	if _, err := e.service.db.Exec(t.Context(), `INSERT INTO iptv_titles (addon_id, type, key, position, name, category, added, search)
		SELECT $1, 'movie', 'seeded' || i, 1 + i, 'Box ' || lpad(i::text, 3, '0'), c.category, to_timestamp(1700000000 + i),
			'box ' || lpad(i::text, 3, '0')
		FROM generate_series(1, $2::integer - 1) AS i, (SELECT category FROM iptv_titles WHERE addon_id = $1 LIMIT 1) AS c`,
		box, stored); err != nil {
		t.Fatal(err)
	}
	e.service.smartWait = smartWait
	e.service.SetRatingWaitEnd(everyLookup)
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(13)})
	want := 2 + 2*stored
	// The IPTV titles' ratings are learned over a few listings.
	warm := e.list("First", group(smartlists.MatchAll), smartlists.SortName)
	for range 6 {
		if e.listing(child, warm).Total == want {
			break
		}
	}
	e.listing(child, e.list("Second", group(smartlists.MatchAll), smartlists.SortName))
	again := e.list("Again", group(smartlists.MatchAll), smartlists.SortName)
	total := 0
	seen := counter.run(func() { total = e.listing(child, again).Total })
	folder := e.catalogs[1].AddonID
	for _, s := range seen {
		if strings.Contains(s.sql, "FROM catalog_pages") && (slices.Contains(s.args, any(folder)) || slices.Contains(s.args, any(box))) {
			t.Errorf("own pages looked for in the database: %s", strings.Join(strings.Fields(s.sql), " "))
		}
	}
	if entry := e.keptEntry(child, again); total != want || slices.Contains(entry.missing, true) {
		t.Errorf("%d titles, want %d, catalogs not read in time %v", total, want, entry.missing)
	}
}

// Judging an IPTV source's titles of unknown rating reads the source's
// state, as each may be described from the source's details: a listing
// that judges a whole catalog of them reads it once, not once for each
// title.
func TestAListUnderParentalControlReadsAnIPTVSourcesStateOnce(t *testing.T) {
	t.Parallel()
	const stored = 250
	first := xtreamMovie(1, "Box 000", 0, "1")
	first["imdb"] = "tt9000000"
	var counter *statements
	e := newScopeEnv(t, []map[string]any{first}, nil, &counter)
	box := e.catalogs[2].AddonID
	if _, err := e.service.db.Exec(t.Context(), `INSERT INTO iptv_titles (addon_id, type, key, position, name, category, added, imdb, search)
		SELECT $1, 'movie', 'seeded' || i, 1 + i, 'Box ' || lpad(i::text, 3, '0'), c.category, to_timestamp(1700000000 + i),
			'tt9' || lpad(i::text, 6, '0'), 'box ' || lpad(i::text, 3, '0')
		FROM generate_series(1, $2::integer - 1) AS i, (SELECT category FROM iptv_titles WHERE addon_id = $1 LIMIT 1) AS c`,
		box, stored); err != nil {
		t.Fatal(err)
	}
	e.service.SetRatingWaitEnd(func(time.Duration) <-chan time.Time { return time.After(200 * time.Millisecond) })
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(13)})
	list, err := e.service.smart.Create(t.Context(), smartlists.List{Name: "Box", ShownAs: smartlists.ShownAsLibrary, Catalogs: e.catalogs[2:],
		Rules: group(smartlists.MatchAll), Sort: smartlists.SortName})
	if err != nil {
		t.Fatal(err)
	}
	states := 0
	for _, s := range counter.run(func() { e.listing(child, list) }) {
		if strings.Contains(s.sql, "enrichment AND metadata_names") && slices.Contains(s.args, any(box)) {
			states++
		}
	}
	if states > 2 {
		t.Errorf("the IPTV source's state read %d times", states)
	}
}

// An IPTV source a user under parental control has read page by page keeps
// the version of what it stores: once its lists changed, the next listing
// reads it again, and the one after takes what that read kept.
func TestAListUnderParentalControlReadsAnIPTVSourceAgainOnlyOnceItChanged(t *testing.T) {
	t.Parallel()
	shelf := []stremio.Meta{{ID: "tt21", Type: "movie", Name: "Quarry", Year: "1999"}}
	ridge := xtreamMovie(1, "Ridge", 0, "1")
	ridge["imdb"] = "tt31"
	e := newScopeEnv(t, []map[string]any{ridge}, shelf, nil)
	e.service.SetRatingWaitEnd(everyLookup)
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(13)})
	list := e.list("Everything", group(smartlists.MatchAll), smartlists.SortName)
	e.service.storedChanges.Add(1)
	if total := e.listing(child, list).Total; total != 4 {
		t.Fatalf("first listing: %d titles, want 4", total)
	}
	read := e.keptEntry(child, list)
	e.listing(child, list)
	if !sameRead(e.keptEntry(child, list).lists[2], read.lists[2]) {
		t.Error("the IPTV source read again, its lists unchanged")
	}
	e.service.storedChanges.Add(1)
	e.listing(child, list)
	if sameRead(e.keptEntry(child, list).lists[2], read.lists[2]) {
		t.Error("the IPTV source not read again once its lists changed")
	}
}

// heldFolder is Shelf, which counts its changes, and whose first window
// read once armed holds, with the titles it read, until released.
type heldFolder struct {
	*shelfLocal
	changes          atomic.Uint64
	mu               sync.Mutex
	armed            atomic.Bool
	reached, release chan struct{}
}

func (l *heldFolder) CatalogWindow(ctx context.Context, id accounts.ID, kind, catalog string, start, count int) ([]stremio.Meta, error) {
	l.mu.Lock()
	metas, err := l.shelfLocal.CatalogWindow(ctx, id, kind, catalog, start, count)
	l.mu.Unlock()
	if l.armed.CompareAndSwap(true, false) {
		close(l.reached)
		<-l.release
	}
	return metas, err
}

func (l *heldFolder) HeldTitles(ctx context.Context, folders []accounts.ID, ids []string) (map[string]bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.shelfLocal.HeldTitles(ctx, folders, ids)
}

func (l *heldFolder) Changes() uint64 { return l.changes.Load() }

// waitReached waits for the folder's one-query read to hold, and fails the
// test, rather than hanging it, when the folder is never read so.
func (l *heldFolder) waitReached(t *testing.T) {
	t.Helper()
	select {
	case <-l.reached:
	case <-time.After(30 * time.Second):
		t.Fatal("the folder was never read in one query")
	}
}

// newHeldFolder makes Shelf a heldFolder of stored titles, a child of
// the scope's limited to PG-13, and a list of the scope's catalogs.
func newHeldFolder(t *testing.T, stored int) (scopeEnv, *heldFolder, accounts.User, smartlists.List) {
	t.Helper()
	shelf := make([]stremio.Meta, 0, stored)
	for i := range stored {
		shelf = append(shelf, stremio.Meta{ID: fmt.Sprintf("shelf:%03d", i), Type: "movie", Name: fmt.Sprintf("Shelf %03d", i)})
	}
	e := newScopeEnv(t, []map[string]any{xtreamMovie(1, "Ridge", 0, "1")}, shelf, nil)
	folder := &heldFolder{shelfLocal: e.shelf, reached: make(chan struct{}), release: make(chan struct{})}
	e.service.UseLocal(folder)
	e.service.SetRatingWaitEnd(everyLookup)
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(13)})
	return e, folder, child, e.list("Everything", group(smartlists.MatchAll), smartlists.SortName)
}

// A local folder that changes while a user under parental control has it
// read shows the change at the next listing: the read keeps the version
// taken before it, not the one the change made.
func TestAListUnderParentalControlSeesAFolderChangedDuringItsRead(t *testing.T) {
	t.Parallel()
	const stored = 250
	e, folder, child, list := newHeldFolder(t, stored)
	folder.armed.Store(true)
	done := make(chan error, 1)
	go func() {
		_, err := e.service.Children(t.Context(), child, SmartListItemID(list.ID), 0, 100, "")
		done <- err
	}()
	// Once the read has the folder's titles, a title comes first, which
	// the read lacks.
	folder.waitReached(t)
	folder.mu.Lock()
	folder.titles = append([]stremio.Meta{{ID: "shelf:new", Type: "movie", Name: "Shelf new"}}, folder.titles...)
	folder.mu.Unlock()
	folder.changes.Add(1)
	close(folder.release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if total, want := e.listing(child, list).Total, 2+stored+1+1; total != want {
		t.Errorf("next listing: %d titles, want %d, the folder's new one among them", total, want)
	}
}

// The listings of a smart list that run at once for the same user share
// one read of its catalogs, as Home lists a list several times at once,
// and apps retry: a listing that comes while another reads the list waits
// for that read.
func TestListingsOfASmartListAtOnceShareOneRead(t *testing.T) {
	t.Parallel()
	const stored = 250
	e, folder, child, list := newHeldFolder(t, stored)
	folder.armed.Store(true)
	totals := make(chan int, 2)
	listing := func() {
		page, err := e.service.Children(t.Context(), child, SmartListItemID(list.ID), 0, 100, "")
		if err != nil {
			t.Error(err)
		}
		totals <- page.Total
	}
	go listing()
	folder.waitReached(t)
	go listing()
	// A listing that reads on its own reads the folder again meanwhile.
	for deadline := time.Now().Add(2 * time.Second); folder.windows.Load() < 2 && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	close(folder.release)
	want := 2 + stored + 1
	if first, second := <-totals, <-totals; first != want || second != want {
		t.Errorf("%d and %d titles, want %d", first, second, want)
	}
	if windows := folder.windows.Load(); windows != 1 {
		t.Errorf("the folder read %d times, want once", windows)
	}
}

// Listings of a list at once share its read only when they would read it
// the same way: another user, a listing narrowed by a rating filter, and
// background work each read it on their own.
func TestListingsOfASmartListAtOnceShareOnlyTheSameRead(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		other func(t *testing.T, e scopeEnv, child accounts.User) (context.Context, accounts.User)
	}{
		{"another child", func(t *testing.T, e scopeEnv, _ accounts.User) (context.Context, accounts.User) {
			return t.Context(), e.restrict("sibling", accounts.ParentalControl{MaxRating: new(13)})
		}},
		{"the administrator", func(t *testing.T, e scopeEnv, _ accounts.User) (context.Context, accounts.User) {
			return t.Context(), e.admin
		}},
		{"a rating filter", func(t *testing.T, _ scopeEnv, child accounts.User) (context.Context, accounts.User) {
			return WithRatingFilter(t.Context(), RatingFilter{MaxOfficialRating: "PG"}), child
		}},
		{"background work", func(t *testing.T, _ scopeEnv, child accounts.User) (context.Context, accounts.User) {
			return Background(t.Context()), child
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, folder, child, list := newHeldFolder(t, 50)
			ctx, user := c.other(t, e, child)
			folder.armed.Store(true)
			done := make(chan error, 2)
			go func() {
				_, err := e.service.Children(t.Context(), child, SmartListItemID(list.ID), 0, 100, "")
				done <- err
			}()
			folder.waitReached(t)
			go func() {
				_, err := e.service.Children(ctx, user, SmartListItemID(list.ID), 0, 100, "")
				done <- err
			}()
			for deadline := time.Now().Add(5 * time.Second); folder.windows.Load() < 2 && time.Now().Before(deadline); {
				time.Sleep(10 * time.Millisecond)
			}
			close(folder.release)
			for range 2 {
				if err := <-done; err != nil {
					t.Error(err)
				}
			}
			if windows := folder.windows.Load(); windows != 2 {
				t.Errorf("the folder read %d times, want once for each listing", windows)
			}
		})
	}
}
