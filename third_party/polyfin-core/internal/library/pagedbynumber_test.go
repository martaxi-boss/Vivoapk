package library

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/stremio"
)

// byNumberAddon serves a movie catalog, Top, of count positions in pages
// of 20 that it pages by number (see catalogPaging), each page short by
// the titles short tells at its first position.
func byNumberAddon(count int, short map[int]int) *fakeAddon {
	return &fakeAddon{
		manifest: stremio.Manifest{ID: "a", Name: "A", Version: "1", Resources: []stremio.Resource{{Name: "catalog"}},
			Catalogs: []stremio.Catalog{{Type: "movie", ID: "top", Name: "Top", Extra: []stremio.Extra{{Name: "skip"}}}}},
		catalogs: map[string][]stremio.Meta{"movie/top": titles("movie", count)},
		pageSize: 20,
		short:    short,
		byNumber: true,
	}
}

// byNumberTitles names the titles of byNumberAddon(count, short), in order.
func byNumberTitles(count int, short map[int]int) []string {
	var names []string
	for skip := 0; skip < count; skip += 20 {
		for i := skip; i < min(skip+20, count)-short[skip]; i++ {
			names = append(names, fmt.Sprintf("movie %d", i))
		}
	}
	return names
}

// shortFrom shortens by by each page of 20 from position from to count.
func shortFrom(from, count, by int) map[int]int {
	short := map[int]int{}
	for skip := from; skip < count; skip += 20 {
		short[skip] = by
	}
	return short
}

// offGrid returns the pages of Top asked of addon at a skip that is not a
// multiple of 20.
func offGrid(addon *fakeAddon) []string {
	return slices.DeleteFunc(addon.catalogRequests(), func(path string) bool {
		skip, _ := strconv.Atoi(strings.TrimPrefix(path, "catalog/movie/top/skip="))
		return skip%20 == 0
	})
}

// listedTitles lists library name of genre for the member: whole, in one
// listing of 5000 when window is 0, else in windows of window titles each
// asked at the count received, until an empty one, as Odin pages.
func (e env) listedTitles(name, genre string, window int) []string {
	e.t.Helper()
	library := e.library(e.member, name)
	if window == 0 {
		page, err := e.service.Children(e.t.Context(), e.member, library.ID, 0, 5000, genre)
		if err != nil {
			e.t.Fatal(err)
		}
		return names(page.Items)
	}
	var got []string
	for range 100 {
		page, err := e.service.Children(e.t.Context(), e.member, library.ID, len(got), window, genre)
		if err != nil {
			e.t.Fatal(err)
		}
		if len(page.Items) == 0 {
			break
		}
		got = append(got, names(page.Items)...)
	}
	return got
}

// pagedByNumber reports whether the service took any catalog for one its
// addon pages by number.
func (e env) pagedByNumber() bool {
	e.service.sizes.mu.Lock()
	defer e.service.sizes.mu.Unlock()
	for _, paging := range e.service.sizes.byCatalog {
		if paging.byNumber {
			return true
		}
	}
	return false
}

// An addon that pages its catalog by number (page ceil(skip / 20 + 1)), and
// leaves titles out of some pages, is read a page size at a time once a
// page asked past a short one turns out to be the page read ahead: its
// pages hold every title once, and the listing does not end where the
// titles left out add up to a page, which the count of titles listed would
// ask again. An app paging by the count it received, as Odin does, gets
// the same titles.
func TestCatalogsPagedByNumberAreReadWhole(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	short := map[int]int{20: 4, 60: 4, 100: 4, 140: 4, 160: 4, 180: 4}
	addon := byNumberAddon(200, short)
	e.install(addons.Shared(), addon)
	want := byNumberTitles(200, short)
	top := e.library(e.member, "Top")
	page, err := e.service.Children(t.Context(), e.member, top.ID, 0, 500, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := names(page.Items); !slices.Equal(got, want) || page.More || page.Total != len(want) {
		t.Fatalf("catalog paged by number: %d titles of %d, more=%v, total %d", len(got), len(want), page.More, page.Total)
	}
	// Only the read that tells how the addon pages asks pages off the grid
	// of the page size, its pages at once.
	if off := offGrid(addon); len(off) > pageFetches {
		t.Errorf("pages asked off the grid: %v", off)
	}
	if got := e.listedTitles("Top", "", 50); !slices.Equal(got, want) {
		t.Errorf("paged by the count received: %d titles of %d", len(got), len(want))
	}
}

// Read cold in windows of 50, each asked at the count received, a catalog
// paged by number asks one page off the grid of its page size, the one
// that tells how it pages: the next windows read on from the index, which
// keeps where the next page is asked.
func TestCatalogsPagedByNumberAreReadInWindows(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	short := map[int]int{20: 4, 60: 4, 100: 4, 140: 4, 160: 4, 180: 4}
	addon := byNumberAddon(200, short)
	e.install(addons.Shared(), addon)
	want := byNumberTitles(200, short)
	if got := e.listedTitles("Top", "", 50); !slices.Equal(got, want) {
		t.Fatalf("paged by the count received: %d titles of %d", len(got), len(want))
	}
	if off := offGrid(addon); len(off) != 1 {
		t.Errorf("pages asked off the grid: %v", off)
	}
}

// Wherever its first short page falls, a catalog paged by number is told
// so: when that page is the last of the pages read ahead together, the
// last of an app's window, or the catalog's first page, the page at the
// next multiple of the page size is asked with the next round to tell.
func TestCatalogsPagedByNumberAreToldWhereverTheirFirstShortPageFalls(t *testing.T) {
	t.Parallel()
	firstShort := shortFrom(40, 400, 4)
	firstShort[0] = 3
	for _, c := range []struct {
		name   string
		count  int
		short  map[int]int
		window int
	}{
		{"the last page read ahead together", 400, shortFrom(160, 400, 4), 0},
		{"the last page of a window of 50", 400, shortFrom(40, 400, 4), 50},
		{"the first page", 400, firstShort, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.install(addons.Shared(), byNumberAddon(c.count, c.short))
			want := byNumberTitles(c.count, c.short)
			if got := e.listedTitles("Top", "", c.window); !slices.Equal(got, want) {
				t.Fatalf("%d titles of %d", len(got), len(want))
			}
			if !e.pagedByNumber() {
				t.Error("the catalog was not told paged by number")
			}
		})
	}
}

// Steps of a page size learned from pages none of which is full fall one
// position short of the addon's pages, and now and then land on the page
// just read: the read steps once more rather than ending there.
func TestCatalogsPagedByNumberWithNoFullPageAreReadWhole(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	short := map[int]int{}
	for skip := 0; skip < 600; skip += 20 {
		short[skip] = 1 + skip/20%3
	}
	e.install(addons.Shared(), byNumberAddon(600, short))
	want := byNumberTitles(600, short)
	if got := e.listedTitles("Top", "", 0); !slices.Equal(got, want) {
		t.Fatalf("%d titles of %d", len(got), len(want))
	}
}

// A listing that asks no addon, as a pool of titles reads what is kept,
// asks no page to tell how a catalog is paged: the next listing that asks
// the addon still asks it, and tells a catalog paged by number.
func TestAListingAskingNoAddonLeavesThePageThatTellsToTheNext(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	short := shortFrom(40, 400, 4)
	e.install(addons.Shared(), byNumberAddon(400, short))
	top := e.library(e.member, "Top")
	// A window of 50 stops just past the first short page.
	if page, err := e.service.Children(t.Context(), e.member, top.ID, 0, 50, ""); err != nil || len(page.Items) != 50 {
		t.Fatalf("first window: %d titles, %v", len(page.Items), err)
	}
	if _, err := e.service.Children(WithKeptOnly(t.Context()), e.member, top.ID, 0, 500, ""); err != nil {
		t.Fatal(err)
	}
	want := byNumberTitles(400, short)
	if got := e.listedTitles("Top", "", 50); !slices.Equal(got, want) {
		t.Fatalf("%d titles of %d", len(got), len(want))
	}
	if !e.pagedByNumber() {
		t.Error("the catalog was not told paged by number")
	}
}

// A page asked to tell how a catalog is paged that the addon could not
// give does not count: a later read asks one again, and tells a catalog
// paged by number.
func TestAPageThatTellsIsAskedAgainWhenTheAddonCouldNotGiveIt(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	short := shortFrom(40, 400, 4)
	addon := byNumberAddon(400, short)
	// The second window of 50 asks the page at 60 to tell.
	addon.failOnce = map[int]bool{60: true}
	e.install(addons.Shared(), addon)
	want := byNumberTitles(400, short)
	if got := e.listedTitles("Top", "", 50); !slices.Equal(got, want) {
		t.Fatalf("%d titles of %d", len(got), len(want))
	}
	if !e.pagedByNumber() {
		t.Error("the catalog was not told paged by number")
	}
	if got := requestsTo(addon, "catalog/movie/top/skip=60"); got == 0 {
		t.Error("the page at 60 was never asked")
	}
}

// A page repeated past a short page, as by a genre whose addon ignores
// skip, brings no title not listed yet: it does not tell a catalog paged
// by number. Another genre of the catalog, whose pages honor skip and are
// short, then still lists every title.
func TestARepeatedPageIsNotTakenForPagesByNumber(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	action := make([]stremio.Meta, 15)
	for i := range action {
		action[i] = stremio.Meta{ID: fmt.Sprintf("ttaction%02d", i), Type: "movie", Name: fmt.Sprintf("action %d", i), Genres: []string{"Action"}}
	}
	addon := &fakeAddon{
		manifest: stremio.Manifest{ID: "a", Name: "A", Version: "1", Resources: []stremio.Resource{{Name: "catalog"}},
			Catalogs: []stremio.Catalog{{Type: "movie", ID: "top", Name: "Top",
				Extra: []stremio.Extra{{Name: "skip"}, {Name: "genre", Options: []string{"Action", "Comedy"}}}}}},
		catalogs:    map[string][]stremio.Meta{"movie/top": append(titles("movie", 200, "Comedy"), action...)},
		pageSize:    20,
		short:       map[int]int{20: 6, 60: 6, 100: 6},
		ignoresSkip: "Action",
	}
	e.install(addons.Shared(), addon)
	// The catalog's page size is known: pages of 20.
	if _, err := e.service.db.Exec(t.Context(), `INSERT INTO catalog_sizes (addon_id, catalog_type, catalog_id, page_size) VALUES ($1, 'movie', 'top', 20)`,
		e.installedID(addons.Shared(), "a")); err != nil {
		t.Fatal(err)
	}
	e = e.restarted()
	if got := e.listedTitles("Top", "Action", 0); len(got) != 15 {
		t.Fatalf("Action: %v", got)
	}
	if e.pagedByNumber() {
		t.Error("a repeated page was taken for a catalog paged by number")
	}
	var comedy []string
	for i := range 200 {
		comedy = append(comedy, fmt.Sprintf("movie %d", i))
	}
	if got := e.listedTitles("Top", "Comedy", 0); !slices.Equal(got, comedy) {
		t.Errorf("Comedy: %d titles of 200", len(got))
	}
}

// Catalogs whose addon honors skip, with short pages anywhere, are never
// taken for catalogs paged by number, listed whole or in windows, cold,
// warm or after a restart, and list every title once.
func TestCatalogsThatHonorSkipAreNotTakenForPagesByNumber(t *testing.T) {
	t.Parallel()
	everyThird := map[int]int{}
	for skip := 0; skip < 400; skip += 20 {
		if skip/20%3 == 1 {
			everyThird[skip] = 1 + skip/20%4
		}
	}
	for _, c := range []struct {
		name  string
		count int
		size  int
		short map[int]int
	}{
		{"pages of 10, a short last page", 75, 10, nil},
		{"pages of 20, a short last page", 145, 20, nil},
		{"pages of 25, a short last page", 190, 25, nil},
		{"pages of 50, a short last page", 430, 50, nil},
		{"pages of 100, a short last page", 950, 100, nil},
		{"ending on a multiple", 200, 20, nil},
		{"short pages along the catalog", 400, 20, everyThird},
	} {
		for _, window := range []int{0, 50} {
			t.Run(fmt.Sprintf("%s, window %d", c.name, window), func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.install(addons.Shared(), &fakeAddon{
					manifest: stremio.Manifest{ID: "a", Name: "A", Version: "1", Resources: []stremio.Resource{{Name: "catalog"}},
						Catalogs: []stremio.Catalog{{Type: "movie", ID: "top", Name: "Top", Extra: []stremio.Extra{{Name: "skip"}}}}},
					catalogs: map[string][]stremio.Meta{"movie/top": titles("movie", c.count)},
					pageSize: c.size,
					short:    c.short,
				})
				var want []string
				for i := range c.count {
					want = append(want, fmt.Sprintf("movie %d", i))
				}
				for _, read := range []string{"cold", "warm", "after a restart"} {
					if read == "after a restart" {
						e = e.restarted()
					}
					if got := e.listedTitles("Top", "", window); !slices.Equal(got, want) {
						t.Fatalf("%s: %d titles of %d", read, len(got), len(want))
					}
					if e.pagedByNumber() {
						t.Errorf("%s: taken for a catalog paged by number", read)
					}
				}
			})
		}
	}
}

// Catalogs paged by number list every title once, whole or in windows,
// cold, warm and after a restart, which learns again how they are paged:
// short pages one after the other, one page in three short up to a short
// last page, a catalog ending on a multiple of the page size, and one of
// 2000 positions leaving out a title in 23 from its fourth page on.
func TestCatalogsPagedByNumberListEveryTitleOnce(t *testing.T) {
	t.Parallel()
	everyThird := map[int]int{}
	for skip := 0; skip < 395; skip += 20 {
		if skip/20%3 == 1 {
			everyThird[skip] = 1 + skip/20%4
		}
	}
	everyThird[380] = 3
	sparse := map[int]int{}
	for i := 60; i < 2000; i++ {
		if i%23 == 22 {
			sparse[i/20*20]++
		}
	}
	for _, c := range []struct {
		name  string
		count int
		short map[int]int
	}{
		{"nine short pages from the second", 200, shortFrom(20, 200, 4)},
		{"one page in three short, a short last page", 395, everyThird},
		{"ending on a multiple", 400, shortFrom(100, 300, 2)},
		{"2000 positions, a title in 23 left out", 2000, sparse},
	} {
		for _, window := range []int{0, 50} {
			t.Run(fmt.Sprintf("%s, window %d", c.name, window), func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.install(addons.Shared(), byNumberAddon(c.count, c.short))
				want := byNumberTitles(c.count, c.short)
				for _, read := range []string{"cold", "warm", "after a restart"} {
					if read == "after a restart" {
						e = e.restarted()
					}
					if got := e.listedTitles("Top", "", window); !slices.Equal(got, want) {
						t.Fatalf("%s: %d titles of %d", read, len(got), len(want))
					}
				}
			})
		}
	}
}
