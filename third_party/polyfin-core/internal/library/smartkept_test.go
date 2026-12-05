package library

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/smartlists"
	"github.com/moodiness/polyfin/internal/stremio"
)

// keptEntry returns the titles kept for list as user reads its catalogs.
func (e env) keptEntry(user accounts.User, list smartlists.List) smartEntry {
	e.t.Helper()
	v := e.mustView(user)
	entry, ok := e.service.smartCache.Get(smartKey{list.ID, list.UpdatedAt, smartReader(v, e.service.smartSources(v, list))})
	if !ok {
		e.t.Fatalf("nothing kept for %s", list.Name)
	}
	return entry
}

// sameRead reports whether a and b are the same read of a catalog, not
// two reads of the same titles.
func sameRead(a, b []stremio.Meta) bool {
	return len(a) > 0 && len(b) > 0 && &a[0] == &b[0]
}

// The titles read for a smart list serve its listings as long as its
// catalogs' pages stay as they were: a page fetched again unchanged leaves
// them, and one the addon changed has its catalog read again alone, while
// the collection images, which take the pages kept only, take the titles
// kept until a listing reads them again.
func TestTheTitlesKeptForASmartListLastUntilItsPagesChange(t *testing.T) {
	t.Parallel()
	e, addon, id := smartEnv(t)
	list := e.makeList(nil, "Everything", id, []string{"movie/popular", "series/shows"}, group(smartlists.MatchAll), smartlists.SortCatalog, 0)
	first := names(e.listing(e.member, list).Items)
	read := e.keptEntry(e.member, list)
	if len(first) != 7 || slices.Contains(read.missing, true) {
		t.Fatalf("first listing: %v, missing %v", first, read.missing)
	}
	sources := e.service.smartSources(e.mustView(e.member), list)

	// The series page, fetched again as it was, changes nothing.
	if _, err := e.service.fetchPage(t.Context(), sources[1], sources[1].key(0)); err != nil {
		t.Fatal(err)
	}
	requests := len(addon.catalogRequests())
	if got := names(e.listing(e.member, list).Items); !slices.Equal(got, first) {
		t.Errorf("after an unchanged page: %v", got)
	}
	if kept := e.keptEntry(e.member, list); !sameRead(kept.lists[0], read.lists[0]) || !sameRead(kept.lists[1], read.lists[1]) {
		t.Error("a catalog was read again although its pages did not change")
	}

	// A movie the addon adds shows once its page is fetched again: the
	// movies are read again, the series are not.
	addon.mu.Lock()
	addon.catalogs["movie/popular"] = append([]stremio.Meta{{ID: "tt10", Type: "movie", Name: "Nouveau", ReleaseInfo: "2024",
		ImdbRating: "7.5", Genres: []string{"Drama"}}}, addon.catalogs["movie/popular"]...)
	addon.mu.Unlock()
	if got := names(e.listing(e.member, list).Items); !slices.Equal(got, first) {
		t.Errorf("before the page is fetched again: %v", got)
	}
	if _, err := e.service.fetchPage(t.Context(), sources[0], sources[0].key(0)); err != nil {
		t.Fatal(err)
	}
	images, _, err := e.service.smartCandidates(withKeptOnly(t.Context()), e.mustView(e.member), list)
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(images, func(c smartTitle) bool { return c.item.Name == "Nouveau" }) || len(images) != len(first) {
		t.Errorf("the images' read did not take the titles kept: %d titles", len(images))
	}
	if got := names(e.listing(e.member, list).Items); !slices.Contains(got, "Nouveau") {
		t.Errorf("once the page changed: %v", got)
	}
	kept := e.keptEntry(e.member, list)
	if sameRead(kept.lists[0], read.lists[0]) || !sameRead(kept.lists[1], read.lists[1]) {
		t.Error("the catalog whose page changed was not the only one read again")
	}
	if asked := len(addon.catalogRequests()) - requests; asked != 1 {
		t.Errorf("%d catalog pages asked of the addon, want the one fetched again", asked)
	}
}

// Editing a list's rules, adding a catalog to it or removing one has its
// next listing read it again.
func TestASmartListEditedIsReadAgain(t *testing.T) {
	t.Parallel()
	e, _, id := smartEnv(t)
	list := e.makeList(nil, "Edited", id, []string{"movie/popular"}, group(smartlists.MatchAll), smartlists.SortName, 0)
	if got := names(e.listing(e.member, list).Items); len(got) != 5 {
		t.Fatalf("first listing: %v", got)
	}
	update := func(change func(*smartlists.List)) {
		t.Helper()
		change(&list)
		updated, err := e.service.smart.Update(t.Context(), list)
		if err != nil {
			t.Fatal(err)
		}
		list = updated
	}
	update(func(l *smartlists.List) {
		l.Rules = group(smartlists.MatchAll, smartlists.Rule{Field: smartlists.FieldRank, Max: new(2.0)})
	})
	if got := names(e.listing(e.member, list).Items); !slices.Equal(got, []string{"La Haine", "Le Dîner"}) {
		t.Errorf("rules edited: %v", got)
	}
	update(func(l *smartlists.List) {
		l.Rules = group(smartlists.MatchAll)
		l.Catalogs = append(l.Catalogs, smartlists.Catalog{AddonID: id, Type: "series", ID: "shows"})
	})
	if got := names(e.listing(e.member, list).Items); len(got) != 7 || !slices.Contains(got, "Friends") {
		t.Errorf("a catalog added: %v", got)
	}
	update(func(l *smartlists.List) { l.Catalogs = l.Catalogs[1:] })
	if got := names(e.listing(e.member, list).Items); !slices.Equal(got, []string{"Friends", "Kaamelott"}) {
		t.Errorf("a catalog removed: %v", got)
	}
}

// A list read to the catalog limit is read again to a new one.
func TestASmartListIsReadAgainToANewCatalogLimit(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.smartWait = time.Minute
	e.setting(func(s *accounts.Settings) { s.CatalogLimit = accounts.MinCatalogLimit })
	e.install(addons.Shared(), pagedAddon(150, 50))
	installed, err := e.addons.Addons(t.Context(), addons.Shared())
	if err != nil || len(installed) != 1 {
		t.Fatalf("addons: %v %v", installed, err)
	}
	list := e.makeList(nil, "Top", installed[0].ID, []string{"movie/top"}, group(smartlists.MatchAll), smartlists.SortCatalog, 0)
	if total := e.listing(e.member, list).Total; total != accounts.MinCatalogLimit {
		t.Errorf("to the catalog limit: %d titles", total)
	}
	e.setting(func(s *accounts.Settings) { s.CatalogLimit = 200 })
	if total := e.listing(e.member, list).Total; total != 150 {
		t.Errorf("to a higher catalog limit: %d titles", total)
	}
}

// lateAddon serves Late, a series catalog of one series.
func lateAddon() *fakeAddon {
	return &fakeAddon{
		manifest: stremio.Manifest{ID: "late", Name: "Late", Version: "1", Types: []string{"series"}, IDPrefixes: []string{"tt"},
			Resources: []stremio.Resource{{Name: "catalog"}, {Name: "meta"}},
			Catalogs:  []stremio.Catalog{{Type: "series", ID: "late", Name: "Late", Extra: []stremio.Extra{{Name: "skip"}}}}},
		catalogs: map[string][]stremio.Meta{"series/late": {{ID: "tt90", Type: "series", Name: "Late Show", ReleaseInfo: "2020",
			ImdbRating: "7.1", Genres: []string{"Drama"}}}},
		metas: map[string]stremio.Meta{},
	}
}

// While the addon of a list's catalog asks to wait, the list lists the
// other catalogs' titles, not complete: its next listings read again only
// the catalog it lacks, without asking that addon, until it answers.
func TestASmartListReadsAgainOnlyTheCatalogItLacks(t *testing.T) {
	t.Parallel()
	e, _, cinema := smartEnv(t)
	late := lateAddon()
	e.install(addons.Shared(), late)
	var lateID accounts.ID
	installed, err := e.addons.Addons(t.Context(), addons.Shared())
	if err != nil {
		t.Fatal(err)
	}
	host := ""
	for _, a := range installed {
		if a.Manifest.ID == "late" {
			lateID, host = a.ID, stremio.HostOf(a.ManifestURL)
		}
	}
	list := e.makeList(nil, "Both", cinema, []string{"movie/popular"}, group(smartlists.MatchAll), smartlists.SortName, 0)
	list.Catalogs = append(list.Catalogs, smartlists.Catalog{AddonID: lateID, Type: "series", ID: "late"})
	list, err = e.service.smart.Update(t.Context(), list)
	if err != nil {
		t.Fatal(err)
	}
	waiting := func(wait bool) {
		e.service.catalogWaits.mu.Lock()
		defer e.service.catalogWaits.mu.Unlock()
		if e.service.catalogWaits.hosts == nil {
			e.service.catalogWaits.hosts = map[string]catalogWait{}
		}
		if wait {
			e.service.catalogWaits.hosts[host] = catalogWait{until: time.Now().Add(time.Hour), last: time.Hour}
		} else {
			delete(e.service.catalogWaits.hosts, host)
		}
	}

	waiting(true)
	if page := e.listing(e.member, list); page.Total != 5 || slices.Contains(names(page.Items), "Late Show") {
		t.Fatalf("while Late asks to wait: %v", names(page.Items))
	}
	read := e.keptEntry(e.member, list)
	if !slices.Equal(read.missing, []bool{false, true}) {
		t.Fatalf("missing: %v", read.missing)
	}
	if page := e.listing(e.member, list); page.Total != 5 {
		t.Errorf("listed again while Late asks to wait: %v", names(page.Items))
	}
	if kept := e.keptEntry(e.member, list); !sameRead(kept.lists[0], read.lists[0]) || !slices.Equal(kept.missing, []bool{false, true}) {
		t.Errorf("listed again: the movies read again, or Late's catalog not lacking: %v", kept.missing)
	}
	if asked := len(late.catalogRequests()); asked != 0 {
		t.Errorf("%d pages asked of Late while it asks to wait", asked)
	}

	waiting(false)
	if page := e.listing(e.member, list); page.Total != 6 || !slices.Contains(names(page.Items), "Late Show") {
		t.Errorf("once Late answers: %v", names(page.Items))
	}
	if kept := e.keptEntry(e.member, list); !sameRead(kept.lists[0], read.lists[0]) || slices.Contains(kept.missing, true) {
		t.Errorf("once Late answers: the movies read again, or a catalog still lacking: %v", kept.missing)
	}
}

// A smart list a user under parental control opens reads its catalogs as
// far as the ratings looked up for them let it: a listing starts 100
// lookups at most. Once those lookups ended, the next listing reads the
// catalogs again, and goes on from where the ratings are known, so that
// the list fills in as they are learned, rather than keeping the first
// read's few titles until the catalogs' pages change (#1649). Each title
// is still looked up once.
func TestASmartListUnderParentalControlFillsInAsRatingsAreLearned(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.smartWait = time.Minute
	e.service.SetRatingWaitEnd(everyLookup)
	const count = maxRatingLookups + 50
	addon := ratedInDescriptions(count, 0)
	e.install(addons.Shared(), addon)
	installed, err := e.addons.Addons(t.Context(), addons.Shared())
	if err != nil || len(installed) != 1 {
		t.Fatalf("addons: %v %v", installed, err)
	}
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(0), BlockUnrated: []string{"Movie"}})
	list := e.makeList(nil, "Picks", installed[0].ID, []string{"movie/top"}, group(smartlists.MatchAll), smartlists.SortCatalog, 0)

	if total := e.listing(child, list).Total; total != maxRatingLookups {
		t.Fatalf("first listing: %d titles, want the %d whose ratings it looked up", total, maxRatingLookups)
	}
	if total := e.listing(child, list).Total; total != count {
		t.Errorf("once the lookups ended: %d titles, want %d", total, count)
	}
	if asked := addon.metaRequests(); asked != count {
		t.Errorf("%d descriptions asked, want one per title", asked)
	}
	read := e.keptEntry(child, list)
	if total := e.listing(child, list).Total; total != count || !sameRead(e.keptEntry(child, list).lists[0], read.lists[0]) {
		t.Errorf("every rating known: %d titles, or the catalog read again", total)
	}
}

// ratedInDescriptions serves n movies in pages of 50, the first listed of
// them rated G in the catalog itself, every one rated G in its
// description.
func ratedInDescriptions(n, listed int) *fakeAddon {
	addon := &fakeAddon{
		manifest: stremio.Manifest{ID: "rated", Name: "Rated", Version: "1", Types: []string{"movie"}, IDPrefixes: []string{"tt"},
			Resources: []stremio.Resource{{Name: "catalog"}, {Name: "meta"}},
			Catalogs:  []stremio.Catalog{{Type: "movie", ID: "top", Name: "Top", Extra: []stremio.Extra{{Name: "skip"}}}}},
		catalogs: map[string][]stremio.Meta{"movie/top": titles("movie", n)},
		metas:    map[string]stremio.Meta{},
		pageSize: 50,
	}
	for i, meta := range addon.catalogs["movie/top"] {
		meta.Extras = &stremio.Extras{Certification: "G"}
		addon.metas["movie/"+meta.ID] = meta
		if i < listed {
			addon.catalogs["movie/top"][i].Extras = &stremio.Extras{Certification: "G"}
		}
	}
	return addon
}

// While the lookups a smart list's read started for a user under parental
// control are under way, the next listing takes the titles kept; once they
// ended, the next one reads the catalog again and goes further.
func TestASmartListIsNotReadAgainWhileItsLookupsRun(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.smartWait = time.Minute
	e.service.SetRatingWaitEnd(func(time.Duration) <-chan time.Time { return time.After(300 * time.Millisecond) })
	addon := ratedInDescriptions(150, 10)
	addon.metaGate = make(chan struct{})
	e.install(addons.Shared(), addon)
	installed, err := e.addons.Addons(t.Context(), addons.Shared())
	if err != nil || len(installed) != 1 {
		t.Fatalf("addons: %v %v", installed, err)
	}
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(0), BlockUnrated: []string{"Movie"}})
	list := e.makeList(nil, "Picks", installed[0].ID, []string{"movie/top"}, group(smartlists.MatchAll), smartlists.SortCatalog, 0)
	first := e.listing(child, list).Total
	kept := e.keptEntry(child, list)
	e.listing(child, list)
	if !sameRead(e.keptEntry(child, list).lists[0], kept.lists[0]) {
		t.Error("read again while its lookups were under way")
	}
	close(addon.metaGate)
	for deadline := time.Now().Add(30 * time.Second); kept.lookups[0].running.Load() > 0 && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	if total := e.listing(child, list).Total; total <= first {
		t.Errorf("once the lookups ended: %d titles, then %d", first, total)
	}
}

// Descriptions the addon fails to give are not asked again at the next
// listing of a smart list a user under parental control opens: the read
// learned nothing to go further with, and asking again would spend the
// addon's requests for nothing. A refusal for the rate pauses the lookups
// instead, as it does background work's (see
// TestRatingLookupsWaitForAnAddonsPause).
func TestASmartListIsNotReadAgainForRatingsNotGiven(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.smartWait = time.Minute
	e.service.SetRatingWaitEnd(everyLookup)
	addon := ratedInDescriptions(150, 10)
	var refused atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/meta/") {
			refused.Add(1)
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		addon.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	if _, err := e.addons.Install(t.Context(), addons.Shared(), server.URL+"/manifest.json", false); err != nil {
		t.Fatal(err)
	}
	installed, err := e.addons.Addons(t.Context(), addons.Shared())
	if err != nil || len(installed) != 1 {
		t.Fatalf("addons: %v %v", installed, err)
	}
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(0), BlockUnrated: []string{"Movie"}})
	list := e.makeList(nil, "Picks", installed[0].ID, []string{"movie/top"}, group(smartlists.MatchAll), smartlists.SortCatalog, 0)
	e.listing(child, list)
	asked := refused.Load()
	if asked == 0 {
		t.Fatal("no description asked at the first listing")
	}
	if total := e.listing(child, list).Total; total != 10 || refused.Load() != asked {
		t.Errorf("next listing: %d titles, %d descriptions asked again", total, refused.Load()-asked)
	}
}

// While an addon's server pauses its background requests after it refused
// one for its rate, the ratings a listing looks up are not asked of it: a
// kid's Home, listed every few seconds, does not keep the pause going for
// everyone. A title a user opens is still described at once.
func TestRatingLookupsWaitForAnAddonsPause(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.smartWait = time.Minute
	e.service.SetRatingWaitEnd(func(time.Duration) <-chan time.Time { return time.After(200 * time.Millisecond) })
	addon := ratedInDescriptions(20, 0)
	e.install(addons.Shared(), addon)
	installed, err := e.addons.Addons(t.Context(), addons.Shared())
	if err != nil || len(installed) != 1 {
		t.Fatalf("addons: %v %v", installed, err)
	}
	e.service.refusedFor(installed[0], time.Minute)
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(0), BlockUnrated: []string{"Movie"}})
	list := e.makeList(nil, "Picks", installed[0].ID, []string{"movie/top"}, group(smartlists.MatchAll), smartlists.SortCatalog, 0)
	if total := e.listing(child, list).Total; total != 0 || addon.metaRequests() != 0 {
		t.Errorf("%d titles, %d descriptions asked while the addon's pause runs", total, addon.metaRequests())
	}
	page := e.listing(e.admin, list)
	if len(page.Items) == 0 {
		t.Fatal("the administrator lists no title")
	}
	if _, err := e.service.Item(t.Context(), e.admin, page.Items[0].ID); err != nil || addon.metaRequests() == 0 {
		t.Errorf("a title opened not described at once: %d descriptions asked, %v", addon.metaRequests(), err)
	}
}

// listedBy serves an addon's titles and descriptions as rated does,
// with what it serves counted: the most meta requests under way at once,
// each answered after a short wait.
func listedBy(t *testing.T, e env, addon *fakeAddon, most *atomic.Int32) {
	t.Helper()
	var running atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/meta/") {
			n := running.Add(1)
			defer running.Add(-1)
			for m := most.Load(); n > m && !most.CompareAndSwap(m, n); m = most.Load() {
			}
			time.Sleep(20 * time.Millisecond)
		}
		addon.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	if _, err := e.addons.Install(t.Context(), addons.Shared(), server.URL+"/manifest.json", false); err != nil {
		t.Fatal(err)
	}
}

// The ratings a user's listing looks up go a few at a time to an addon's
// server, lookupsAtOnce at most, without waiting behind background work's
// window of requests: a listing of 40 titles learns them all within the
// seconds it waits.
func TestRatingLookupsGoAFewAtOnceToAServer(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.smartWait = time.Minute
	e.service.SetRatingWaitEnd(func(time.Duration) <-chan time.Time { return time.After(4 * time.Second) })
	var most atomic.Int32
	listedBy(t, e, ratedInDescriptions(40, 0), &most)
	installed, err := e.addons.Addons(t.Context(), addons.Shared())
	if err != nil || len(installed) != 1 {
		t.Fatalf("addons: %v %v", installed, err)
	}
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(0), BlockUnrated: []string{"Movie"}})
	list := e.makeList(nil, "Picks", installed[0].ID, []string{"movie/top"}, group(smartlists.MatchAll), smartlists.SortCatalog, 0)
	if total := e.listing(child, list).Total; total != 40 {
		t.Errorf("%d titles, want the 40 looked up", total)
	}
	if at := most.Load(); at > lookupsAtOnce || at < 2 {
		t.Errorf("%d descriptions asked at once, want %d at most", at, lookupsAtOnce)
	}
}

// A lookup waiting for an addon's server to end its pause holds none of
// the places lookups share across servers: another server's titles are
// looked up meanwhile.
func TestALookupWaitingForAPauseDelaysNoOtherServer(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.smartWait = time.Minute
	e.service.SetRatingWaitEnd(func(time.Duration) <-chan time.Time { return time.After(2 * time.Second) })
	paused := ratedInDescriptions(20, 0)
	other := ratedInDescriptions(20, 0)
	other.manifest.ID, other.manifest.Name, other.manifest.IDPrefixes = "other", "Other", []string{"to"}
	for i, meta := range other.catalogs["movie/top"] {
		described := other.metas["movie/"+meta.ID]
		delete(other.metas, "movie/"+meta.ID)
		meta.ID, described.ID = "to"+meta.ID[2:], "to"+meta.ID[2:]
		other.catalogs["movie/top"][i], other.metas["movie/"+meta.ID] = meta, described
	}
	var most atomic.Int32
	listedBy(t, e, paused, &most)
	listedBy(t, e, other, &most)
	installed, err := e.addons.Addons(t.Context(), addons.Shared())
	if err != nil || len(installed) != 2 {
		t.Fatalf("addons: %v %v", installed, err)
	}
	byID := map[string]addons.Addon{}
	for _, a := range installed {
		byID[a.Manifest.ID] = a
	}
	e.service.refusedFor(byID["rated"], time.Minute)
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(0), BlockUnrated: []string{"Movie"}})
	waiting := e.makeList(nil, "Waiting", byID["rated"].ID, []string{"movie/top"}, group(smartlists.MatchAll), smartlists.SortCatalog, 0)
	e.listing(child, waiting)
	list := e.makeList(nil, "Other", byID["other"].ID, []string{"movie/top"}, group(smartlists.MatchAll), smartlists.SortCatalog, 0)
	if total := e.listing(child, list).Total; total != 20 || paused.metaRequests() != 0 {
		t.Errorf("%d of the other server's titles, %d descriptions asked of the server that paused", total, paused.metaRequests())
	}
}

// A lookup that had its place in its server's lane, and waits for one of
// the places lookups share, sends nothing once the server's pause started
// meanwhile.
func TestARatingLookupSendsNothingOnceAPauseStarted(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.smartWait = time.Minute
	e.service.SetRatingWaitEnd(func(time.Duration) <-chan time.Time { return time.After(300 * time.Millisecond) })
	gate := make(chan struct{})
	t.Cleanup(func() {
		select {
		case <-gate:
		default:
			close(gate)
		}
	})
	var held, sent atomic.Int32
	byID := map[string]addons.Addon{}
	for i, prefix := range []string{"ta", "tb", "tc"} {
		addon := ratedInDescriptions(20, 0)
		addon.manifest.ID, addon.manifest.IDPrefixes = fmt.Sprintf("s%d", i), []string{prefix}
		for j, meta := range addon.catalogs["movie/top"] {
			described := addon.metas["movie/"+meta.ID]
			delete(addon.metas, "movie/"+meta.ID)
			meta.ID, described.ID = prefix+meta.ID[2:], prefix+meta.ID[2:]
			addon.catalogs["movie/top"][j], addon.metas["movie/"+meta.ID] = meta, described
		}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/meta/") {
				if i < 2 {
					// The first two servers hold the 8 places lookups share.
					held.Add(1)
					<-gate
				} else {
					sent.Add(1)
				}
			}
			addon.ServeHTTP(w, r)
		}))
		t.Cleanup(server.Close)
		if _, err := e.addons.Install(t.Context(), addons.Shared(), server.URL+"/manifest.json", false); err != nil {
			t.Fatal(err)
		}
	}
	installed, err := e.addons.Addons(t.Context(), addons.Shared())
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range installed {
		byID[a.Manifest.ID] = a
	}
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(0), BlockUnrated: []string{"Movie"}})
	for _, id := range []string{"s0", "s1"} {
		e.listing(child, e.makeList(nil, "Held "+id, byID[id].ID, []string{"movie/top"}, group(smartlists.MatchAll), smartlists.SortCatalog, 0))
	}
	for deadline := time.Now().Add(10 * time.Second); held.Load() < 2*lookupsAtOnce && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	host := stremio.HostOf(byID["s2"].ManifestURL)
	e.listing(child, e.makeList(nil, "Paused", byID["s2"].ID, []string{"movie/top"}, group(smartlists.MatchAll), smartlists.SortCatalog, 0))
	places := 0
	for deadline := time.Now().Add(5 * time.Second); places < lookupsAtOnce && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
		e.service.pace.mu.Lock()
		if h := e.service.pace.hosts[host]; h != nil {
			places = h.lookups
		}
		e.service.pace.mu.Unlock()
	}
	if places != lookupsAtOnce {
		t.Fatalf("%d lookups had their place in the lane, want %d", places, lookupsAtOnce)
	}
	e.service.refusedFor(byID["s2"], time.Minute)
	close(gate)
	time.Sleep(time.Second)
	if n := sent.Load(); n != 0 {
		t.Errorf("%d descriptions sent once the pause started", n)
	}
}

// A metadata addon that serves every identifier, paused after a refusal,
// does not hold back a child's list of IPTV titles: the IPTV source
// describes its own titles first, and its lookups take no place in that
// addon's lane.
func TestAPausedAddonDoesNotHoldBackAChildsIPTVTitles(t *testing.T) {
	t.Parallel()
	const stored = 50
	e := newScopeEnv(t, []map[string]any{xtreamMovie(1, "Box 000", 0, "1")}, nil, nil)
	box := e.catalogs[2].AddonID
	if _, err := e.service.db.Exec(t.Context(), `INSERT INTO iptv_titles (addon_id, type, key, position, name, category, added, search)
		SELECT $1, 'movie', 'seeded' || i, 1 + i, 'Box ' || lpad(i::text, 3, '0'), c.category, to_timestamp(1700000000 + i),
			'box ' || lpad(i::text, 3, '0')
		FROM generate_series(1, $2::integer - 1) AS i, (SELECT category FROM iptv_titles WHERE addon_id = $1 LIMIT 1) AS c`,
		box, stored); err != nil {
		t.Fatal(err)
	}
	every := &fakeAddon{
		manifest: stremio.Manifest{ID: "every", Name: "Every", Version: "1", Types: []string{"movie"}, Resources: []stremio.Resource{{Name: "meta"}}},
		metas:    map[string]stremio.Meta{},
	}
	e.install(addons.Shared(), every)
	installed, err := e.addons.Addons(t.Context(), addons.Shared())
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range installed {
		if a.Manifest.ID == "every" {
			e.service.refusedFor(a, time.Minute)
		}
	}
	e.service.SetRatingWaitEnd(func(time.Duration) <-chan time.Time { return time.After(2 * time.Second) })
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(13)})
	list, err := e.service.smart.Create(t.Context(), smartlists.List{Name: "Box", ShownAs: smartlists.ShownAsLibrary, Catalogs: e.catalogs[2:],
		Rules: group(smartlists.MatchAll), Sort: smartlists.SortName})
	if err != nil {
		t.Fatal(err)
	}
	if total := e.listing(child, list).Total; total != stored {
		t.Errorf("%d of the %d IPTV titles", total, stored)
	}
}

// A smart list shown as a collection is judged, then listed, in one
// request: the listing takes the judgement's read, which started the
// request's lookups, rather than reading again with none left.
func TestASmartCollectionIsReadOncePerRequest(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.smartWait = time.Minute
	e.service.SetRatingWaitEnd(everyLookup)
	addon := ratedInDescriptions(300, 10)
	e.install(addons.Shared(), addon)
	installed, err := e.addons.Addons(t.Context(), addons.Shared())
	if err != nil || len(installed) != 1 {
		t.Fatalf("addons: %v %v", installed, err)
	}
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(0), BlockUnrated: []string{"Movie"}})
	list, err := e.service.smart.Create(t.Context(), smartlists.List{Name: "Shelf", ShownAs: smartlists.ShownAsCollection, Rules: group(smartlists.MatchAll),
		Sort: smartlists.SortCatalog, Catalogs: []smartlists.Catalog{{AddonID: installed[0].ID, Type: "movie", ID: "top"}}})
	if err != nil {
		t.Fatal(err)
	}
	e.listing(child, list)
	if kept := e.keptEntry(child, list).lookups[0]; kept == nil || kept.started.Load() == 0 {
		t.Error("the request read the list again with its lookups spent")
	}
}
