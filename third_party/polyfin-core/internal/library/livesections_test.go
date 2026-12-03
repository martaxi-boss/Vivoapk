package library

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/stremio"
)

// sectionsAddon serves the live TV catalog tv/live, whose genres are its
// sections, as an addon that lists each section for its genre and every
// section merged for none, from pages by path. A path it has no page of
// answers an empty page when it skips, else not found. It answers the
// paths of status with that status (429 with Retry-After), those of
// tooLarge with more than Polyfin reads, and those of slow once the
// request gave up; and counts the catalog requests by path.
type sectionsAddon struct {
	mu       sync.Mutex
	manifest stremio.Manifest
	pages    map[string][]stremio.Meta
	status   map[string]int
	tooLarge map[string]bool
	slow     map[string]bool
	requests map[string]int
}

const wholeLive = "catalog/tv/live"

func newSectionsAddon(sections []string, paged bool, pages map[string][]stremio.Meta) *sectionsAddon {
	extra := []stremio.Extra{{Name: "genre", Options: sections}}
	if paged {
		extra = append(extra, stremio.Extra{Name: "skip"})
	}
	return &sectionsAddon{
		manifest: stremio.Manifest{ID: "sections", Name: "Sections", Version: "1", Resources: []stremio.Resource{{Name: "catalog"}},
			Catalogs: []stremio.Catalog{{Type: "tv", ID: "live", Name: "Live", Extra: extra}}},
		pages: pages, status: map[string]int{}, tooLarge: map[string]bool{}, slow: map[string]bool{}, requests: map[string]int{},
	}
}

func (a *sectionsAddon) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimSuffix(strings.TrimPrefix(r.URL.EscapedPath(), "/"), ".json")
	if path == "manifest" {
		_ = json.NewEncoder(w).Encode(a.manifest)
		return
	}
	a.mu.Lock()
	a.requests[path]++
	status, tooLarge, slow := a.status[path], a.tooLarge[path], a.slow[path]
	metas, ok := a.pages[path]
	a.mu.Unlock()
	switch {
	case slow:
		<-r.Context().Done()
	case status == http.StatusTooManyRequests:
		w.Header().Set("Retry-After", "1")
		http.Error(w, "slow down", status)
	case status != 0:
		http.Error(w, "failing", status)
	case tooLarge:
		_, _ = io.WriteString(w, `{"metas": [], "padding": "`+strings.Repeat("x", 8<<20)+`"}`)
	case !ok && !strings.Contains(path, "skip="):
		http.NotFound(w, r)
	default:
		_ = json.NewEncoder(w).Encode(map[string]any{"metas": append([]stremio.Meta{}, metas...)})
	}
}

func (a *sectionsAddon) set(change func(a *sectionsAddon)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	change(a)
}

func (a *sectionsAddon) asked() map[string]int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return maps.Clone(a.requests)
}

func tvChannel(id, name string, genres ...string) stremio.Meta {
	return stremio.Meta{ID: id, Type: "tv", Name: name, Genres: genres}
}

// channelsOf lists user's channels as "number name".
func channelsOf(t *testing.T, e env, user accounts.User) []string {
	t.Helper()
	items, err := e.service.Channels(t.Context(), user)
	if err != nil {
		t.Fatal(err)
	}
	var result []string
	for _, item := range items {
		result = append(result, item.Number+" "+item.Name)
	}
	return result
}

// groupsOf lists the server's channel groups as "name (channels)", and
// each channel's as "name: group".
func groupsOf(t *testing.T, e env) (groups, channels []string) {
	t.Helper()
	choices, listed, err := e.service.ChannelChoices(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, group := range choices {
		names[group.Key] = group.Name
		groups = append(groups, fmt.Sprintf("%s (%d)", group.Name, group.Channels))
	}
	for _, channel := range listed {
		channels = append(channels, channel.Name+": "+names[channel.Group])
	}
	return groups, channels
}

// sectionPages lists the sections News and Sports, both listing Both, a
// channel of Sports giving its own genre, and a whole list that adds a
// channel of no section, with genres of its own but for one.
func sectionPages() map[string][]stremio.Meta {
	news, both, sports := tvChannel("news1", "News 1"), tvChannel("both", "Both"), tvChannel("sports1", "Sports 1", "Football")
	return map[string][]stremio.Meta{
		wholeLive + "/genre=News":   {news, both},
		wholeLive + "/genre=Sports": {sports, both},
		wholeLive:                   {tvChannel("kids1", "Kids 1", "Kids"), news, both, sports},
	}
}

func TestALiveTVCatalogWithGenresIsReadWholeWhenItAnswers(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	addon := newSectionsAddon([]string{"News", "Sports"}, false, sectionPages())
	e.installServing(addons.Shared(), addon)

	want := []string{"1 Kids 1", "2 News 1", "3 Both", "4 Sports 1"}
	for range 2 {
		if got := channelsOf(t, e, e.member); !slices.Equal(got, want) {
			t.Fatalf("channels: %q, want %q", got, want)
		}
	}
	if got, want := addon.asked(), map[string]int{wholeLive: 1}; !maps.Equal(got, want) {
		t.Fatalf("catalog requests: %v, want %v", got, want)
	}
	groups, channels := groupsOf(t, e)
	if want := []string{"Kids (1)", "Live (2)", "Football (1)"}; !slices.Equal(groups, want) {
		t.Errorf("groups: %q, want %q", groups, want)
	}
	if want := []string{"Kids 1: Kids", "News 1: Live", "Both: Live", "Sports 1: Football"}; !slices.Equal(channels, want) {
		t.Errorf("channels' groups: %q, want %q", channels, want)
	}
}

func TestAWholeListTooLargeOrTooSlowIsReadBySection(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		what string
		fail func(a *sectionsAddon)
	}{
		{"too large", func(a *sectionsAddon) { a.tooLarge[wholeLive] = true }},
		{"too slow", func(a *sectionsAddon) { a.slow[wholeLive] = true }},
	} {
		t.Run(c.what, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			addon := newSectionsAddon([]string{"News", "Sports"}, false, sectionPages())
			addon.set(c.fail)
			e.installServing(addons.Shared(), addon)
			e.service.client.SetTimeouts(500*time.Millisecond, stremio.StreamTimeout)

			// The channel two sections list is kept once, in the first;
			// the channels without a genre take their section's.
			want := []string{"1 News 1", "2 Both", "3 Sports 1"}
			for range 2 {
				if got := channelsOf(t, e, e.member); !slices.Equal(got, want) {
					t.Fatalf("channels: %q, want %q", got, want)
				}
			}
			// The whole list is asked once: the catalog is remembered too
			// large, and its sections' pages are kept.
			if got, want := addon.asked(), map[string]int{wholeLive: 1, wholeLive + "/genre=News": 1, wholeLive + "/genre=Sports": 1}; !maps.Equal(got, want) {
				t.Fatalf("catalog requests: %v, want %v", got, want)
			}
			groups, channels := groupsOf(t, e)
			if want := []string{"News (2)", "Football (1)"}; !slices.Equal(groups, want) {
				t.Errorf("groups: %q, want %q", groups, want)
			}
			if want := []string{"News 1: News", "Both: News", "Sports 1: Football"}; !slices.Equal(channels, want) {
				t.Errorf("channels' groups: %q, want %q", channels, want)
			}
		})
	}
}

func TestACatalogReadBySectionIsReadWholeAgainAfterADay(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	elapsed := new(atomic.Int64)
	e.service.now = func() time.Time { return time.Now().Add(time.Duration(elapsed.Load())) }
	addon := newSectionsAddon([]string{"News", "Sports"}, false, sectionPages())
	addon.set(func(a *sectionsAddon) { a.tooLarge[wholeLive] = true })
	e.installServing(addons.Shared(), addon)

	bySection := []string{"1 News 1", "2 Both", "3 Sports 1"}
	for _, after := range []time.Duration{0, 23 * time.Hour} {
		elapsed.Store(int64(after))
		if got := channelsOf(t, e, e.member); !slices.Equal(got, bySection) {
			t.Fatalf("channels %v later: %q, want %q", after, got, bySection)
		}
		if got := addon.asked()[wholeLive]; got != 1 {
			t.Fatalf("whole list asked %d times %v later", got, after)
		}
	}
	// A day later, the whole list is read again, and answers.
	addon.set(func(a *sectionsAddon) { delete(a.tooLarge, wholeLive) })
	elapsed.Store(int64(24*time.Hour + time.Minute))
	if got, want := channelsOf(t, e, e.member), []string{"1 Kids 1", "2 News 1", "3 Both", "4 Sports 1"}; !slices.Equal(got, want) {
		t.Fatalf("channels a day later: %q, want %q", got, want)
	}
	if got := addon.asked()[wholeLive]; got != 2 {
		t.Fatalf("whole list asked %d times a day later", got)
	}
}

func TestARefusedWholeListIsNotReadBySection(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	addon := newSectionsAddon([]string{"News", "Sports"}, false, sectionPages())
	addon.set(func(a *sectionsAddon) { a.status[wholeLive] = http.StatusTooManyRequests })
	e.installServing(addons.Shared(), addon)

	if got := channelsOf(t, e, e.member); len(got) != 0 {
		t.Fatalf("channels of a refused catalog: %q", got)
	}
	if got, want := addon.asked(), map[string]int{wholeLive: 1}; !maps.Equal(got, want) {
		t.Fatalf("catalog requests: %v, want %v", got, want)
	}
}

func TestASectionThatFailsLeavesTheOthersListed(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	pages := sectionPages()
	pages[wholeLive+"/genre=Movies"] = []stremio.Meta{tvChannel("movies1", "Movies 1")}
	addon := newSectionsAddon([]string{"News", "Movies", "Sports"}, false, pages)
	addon.set(func(a *sectionsAddon) {
		a.tooLarge[wholeLive] = true
		a.status[wholeLive+"/genre=Movies"] = http.StatusInternalServerError
	})
	e.installServing(addons.Shared(), addon)

	if got, want := channelsOf(t, e, e.member), []string{"1 News 1", "2 Both", "3 Sports 1"}; !slices.Equal(got, want) {
		t.Fatalf("channels while a section fails: %q, want %q", got, want)
	}
	addon.set(func(a *sectionsAddon) { delete(a.status, wholeLive+"/genre=Movies") })
	if got, want := channelsOf(t, e, e.member), []string{"1 News 1", "2 Both", "3 Movies 1", "4 Sports 1"}; !slices.Equal(got, want) {
		t.Fatalf("channels once the section answers: %q, want %q", got, want)
	}
}

// A section's first page is read alone, and the rest of it only when that
// page is as long as the longest first page.
func TestASectionIsReadPastItsFirstPageOnlyWhenItIsFull(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	channels := func(prefix string, n int) []stremio.Meta {
		result := make([]stremio.Meta, n)
		for i := range result {
			result[i] = tvChannel(fmt.Sprintf("%s%02d", prefix, i), fmt.Sprintf("%s %d", prefix, i))
		}
		return result
	}
	b := channels("B", 25)
	addon := newSectionsAddon([]string{"A", "B", "C"}, true, map[string][]stremio.Meta{
		wholeLive + "/genre=A":         channels("A", 12),
		wholeLive + "/genre=B":         b[:20],
		wholeLive + "/genre=B&skip=20": b[20:],
		wholeLive + "/genre=C":         channels("C", 5),
	})
	addon.set(func(a *sectionsAddon) { a.tooLarge[wholeLive] = true })
	e.installServing(addons.Shared(), addon)

	if got := channelsOf(t, e, e.member); len(got) != 42 || got[12] != "13 B 0" || got[36] != "37 B 24" {
		t.Fatalf("channels: %d %q", len(got), got)
	}
	asked := addon.asked()
	if asked[wholeLive+"/genre=A"] != 1 || asked[wholeLive+"/genre=C"] != 1 || asked[wholeLive+"/genre=A&skip=12"] != 0 ||
		asked[wholeLive+"/genre=C&skip=5"] != 0 || asked[wholeLive+"/genre=B&skip=20"] != 1 {
		t.Fatalf("catalog requests: %v", asked)
	}
	total := 0
	for _, n := range asked {
		total += n
	}
	// The whole list, A and C once, B's two pages; none further.
	if total != 5 {
		t.Errorf("%d catalog requests: %v", total, asked)
	}
}

// Read by section, a catalog maps its guides from the sections that
// answer, and the channels of a section that does not keep their
// automatic mappings.
func TestGuideMappingsAreKeptFromAnIncompleteList(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	start := time.Now().UTC().Truncate(time.Minute)
	elapsed := new(atomic.Int64)
	e.service.now = func() time.Time { return start.Add(time.Duration(elapsed.Load())) }
	e.setting(func(s *accounts.Settings) { s.CatalogRefreshMinutes = 10 })
	addon := newSectionsAddon([]string{"News", "Sports", "Movies"}, false, map[string][]stremio.Meta{
		wholeLive + "/genre=News":   {tvChannel("n1", "Une")},
		wholeLive + "/genre=Sports": {tvChannel("s1", "Deux")},
		wholeLive + "/genre=Movies": {tvChannel("m1", "Trois")},
	})
	addon.set(func(a *sectionsAddon) { a.tooLarge[wholeLive] = true })
	e.installServing(addons.Shared(), addon)
	key := addons.LibraryKey{AddonID: e.installedID(addons.Shared(), "sections"), CatalogType: "tv", CatalogID: "live"}
	guide := newGuideServer(t, `<tv><channel id="une"><display-name>Une</display-name></channel>
		<channel id="deux"><display-name>Deux</display-name></channel><channel id="trois"><display-name>Trois</display-name></channel></tv>`)
	guides, err := e.service.SetCatalogGuides(t.Context(), addons.Shared(), key, []addons.GuideAddress{{URL: guide.url}})
	if err != nil {
		t.Fatal(err)
	}
	mapped := []string{"Une=1:une", "Deux=1:deux", "Trois=1:trois"}
	if got := e.mappingsOf(key, guides.Guides); !slices.Equal(got, mapped) {
		t.Fatalf("mapped: %q, want %q", got, mapped)
	}

	// Every page expires, and a section fails.
	elapsed.Store(int64(26 * time.Hour))
	addon.set(func(a *sectionsAddon) { a.status[wholeLive+"/genre=Sports"] = http.StatusInternalServerError })
	if err := e.service.RefreshGuide(t.Context(), addons.Shared(), key); err != nil {
		t.Fatal(err)
	}
	if got, want := e.mappingsOf(key, guides.Guides), []string{"Une=1:une", "Trois=1:trois"}; !slices.Equal(got, want) {
		t.Errorf("mappings while a section fails: %q, want %q", got, want)
	}
	if got := e.count("SELECT count(*) FROM live_guide_maps WHERE addon_id = $1 AND NOT manual", key.AddonID); got != 3 {
		t.Errorf("%d automatic mappings kept while a section fails, want 3", got)
	}
	addon.set(func(a *sectionsAddon) { delete(a.status, wholeLive+"/genre=Sports") })
	if got := e.mappingsOf(key, guides.Guides); !slices.Equal(got, mapped) {
		t.Errorf("mappings once the section answers: %q, want %q", got, mapped)
	}
}

// A paged whole list that fails on a later page, too slow, lists the
// pages before it as any catalog, and is not read by section.
func TestAWholeListFailingPastItsFirstPageIsNotReadBySection(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	pages := sectionPages()
	pages[wholeLive] = pages[wholeLive][:2]
	addon := newSectionsAddon([]string{"News", "Sports"}, true, pages)
	addon.set(func(a *sectionsAddon) { a.slow[wholeLive+"/skip=2"] = true })
	e.installServing(addons.Shared(), addon)
	e.service.client.SetTimeouts(500*time.Millisecond, stremio.StreamTimeout)

	want := []string{"1 Kids 1", "2 News 1"}
	for range 2 {
		if got := channelsOf(t, e, e.member); !slices.Equal(got, want) {
			t.Fatalf("channels: %q, want %q", got, want)
		}
	}
	if got, want := addon.asked(), map[string]int{wholeLive: 1, wholeLive + "/skip=2": 2}; !maps.Equal(got, want) {
		t.Fatalf("catalog requests: %v, want %v", got, want)
	}
}

// The page size Polyfin remembers of a catalog's whole list does not
// tell when its sections' first pages are full: theirs does.
func TestASectionIsReadPastAFirstPageShorterThanTheWholeListsPages(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	channels := func(prefix string, n int) []stremio.Meta {
		result := make([]stremio.Meta, n)
		for i := range result {
			result[i] = tvChannel(fmt.Sprintf("%s%02d", prefix, i), fmt.Sprintf("%s %d", prefix, i))
		}
		return result
	}
	a := channels("A", 25)
	addon := newSectionsAddon([]string{"A", "B"}, true, map[string][]stremio.Meta{
		wholeLive + "/genre=A":         a[:20],
		wholeLive + "/genre=A&skip=20": a[20:],
		wholeLive + "/genre=B":         channels("B", 12),
	})
	addon.set(func(a *sectionsAddon) { a.tooLarge[wholeLive] = true })
	e.installServing(addons.Shared(), addon)
	if _, err := e.service.db.Exec(t.Context(), `INSERT INTO catalog_sizes (addon_id, catalog_type, catalog_id, page_size) VALUES ($1, 'tv', 'live', 50)`,
		e.installedID(addons.Shared(), "sections")); err != nil {
		t.Fatal(err)
	}

	if got := channelsOf(t, e, e.member); len(got) != 37 || got[24] != "25 A 24" {
		t.Fatalf("channels: %d %q", len(got), got)
	}
	// The whole list's pages are asked ahead at the size remembered, as
	// any catalog's; the sections' are not.
	asked := addon.asked()
	maps.DeleteFunc(asked, func(path string, _ int) bool { return !strings.Contains(path, "genre=") })
	if want := map[string]int{wholeLive + "/genre=A": 1, wholeLive + "/genre=A&skip=20": 1, wholeLive + "/genre=B": 1}; !maps.Equal(asked, want) {
		t.Fatalf("section requests: %v, want %v", asked, want)
	}
}

// requiredGenreAddon serves a live TV catalog that requires one of
// sections as its genre, one per language, each listing its own channels.
func requiredGenreAddon(sections ...string) *sectionsAddon {
	pages := map[string][]stremio.Meta{}
	for _, section := range sections {
		pages[wholeLive+"/genre="+section] = []stremio.Meta{tvChannel("ch-"+section, "Channel "+section)}
	}
	addon := newSectionsAddon(sections, false, pages)
	addon.manifest.Catalogs[0].Extra[0].IsRequired = true
	return addon
}

// A catalog that requires a genre answers its first genre's channels
// when asked for it as Stremio requires: it is read by section, every
// genre's channels listed in their genre's group.
func TestALiveTVCatalogThatRequiresAGenreIsReadByGenre(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	addon := requiredGenreAddon("French", "Multi")
	e.installServing(addons.Shared(), addon)

	want := []string{"1 Channel French", "2 Channel Multi"}
	for range 2 {
		if got := channelsOf(t, e, e.member); !slices.Equal(got, want) {
			t.Fatalf("channels: %q, want %q", got, want)
		}
	}
	if got, want := addon.asked(), map[string]int{wholeLive + "/genre=French": 1, wholeLive + "/genre=Multi": 1}; !maps.Equal(got, want) {
		t.Fatalf("catalog requests: %v, want %v", got, want)
	}
	groups, channels := groupsOf(t, e)
	if want := []string{"French (1)", "Multi (1)"}; !slices.Equal(groups, want) {
		t.Errorf("groups: %q, want %q", groups, want)
	}
	if want := []string{"Channel French: French", "Channel Multi: Multi"}; !slices.Equal(channels, want) {
		t.Errorf("channels' groups: %q, want %q", channels, want)
	}
}

// A catalog that requires a genre among more than liveSectionsMost is
// read by its first liveSectionsMost.
func TestALiveTVCatalogThatRequiresAGenreIsReadByItsFirstGenres(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	var sections []string
	for i := range liveSectionsMost + 2 {
		sections = append(sections, fmt.Sprintf("S%02d", i))
	}
	addon := requiredGenreAddon(sections...)
	e.installServing(addons.Shared(), addon)

	got := channelsOf(t, e, e.member)
	if len(got) != liveSectionsMost || got[len(got)-1] != fmt.Sprintf("%d Channel S%02d", liveSectionsMost, liveSectionsMost-1) {
		t.Fatalf("channels: %d %q", len(got), got)
	}
	if asked := addon.asked(); len(asked) != liveSectionsMost || asked[wholeLive+"/genre=S00"] != 1 {
		t.Fatalf("catalog requests: %v", asked)
	}
}
