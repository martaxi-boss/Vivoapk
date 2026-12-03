package library

import (
	"encoding/json"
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
	"github.com/moodiness/polyfin/internal/eclipse"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/tmdb"
)

// rankingAddon is a search addon that finds the movies named, in that
// order, whatever the term, as an addon finding titles by an alias or a
// name in another language does.
func rankingAddon(id string, movies ...string) *fakeAddon {
	addon := searchAddon(id, id, false, movies...)
	addon.byPerson = true
	return addon
}

// searchNames searches term for user's movies and series, failing the
// test on an error.
func searchNames(e env, user accounts.User, term string) []string {
	e.t.Helper()
	found, err := e.service.Search(e.t.Context(), user, term, []Kind{KindMovie, KindSeries}, 100)
	if err != nil {
		e.t.Fatalf("search %q: %v", term, err)
	}
	return names(found)
}

// A search ranks what its addons found by how the names match the term:
// the name itself, then names starting with it as a word, names starting
// with it, names holding every word of it, some of them, and last those
// holding none, which an addon found by an alias and are kept. Within a
// match, the addons take turns, in their order.
func TestSearchesRankWhatTheyFindByName(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.install(addons.Shared(), rankingAddon("first", "Quiet Harbor", "Bay of Lanterns", "Lantern Bay Nights", "Lantern Baying"))
	e.install(addons.Shared(), rankingAddon("second", "Old Lantern", "Lantern Bay", "Lantern Bay Days"))
	want := []string{"Lantern Bay", "Lantern Bay Nights", "Lantern Bay Days", "Lantern Baying", "Bay of Lanterns", "Old Lantern", "Quiet Harbor"}
	if got := searchNames(e, e.member, "lantern bay"); !slices.Equal(got, want) {
		t.Errorf("found:\n got %v\nwant %v", got, want)
	}
}

// Names compare without regard to case, accents, compatibility forms or
// punctuation, "&" read as "and", in every script; a word of a script
// written without spaces is found within a name.
func TestSearchesRankNamesOfEveryScript(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	cases := []struct {
		term string
		want []string
	}{
		{"Été à Velmor", []string{"ÉTÉ À VELMOR", "Ete a Velmor, suite", "Un été à Velmor"}},
		{"ＶＥＬＭＯＲ", []string{"Velmor", "Velmore"}},
		{"пристань вельмора", []string{"ПРИСТАНЬ ВЕЛЬМОРА", "Пристань Вельмора: возвращение", "Вельмора, пристань"}},
		{"灯籠岬", []string{"灯籠岬", "灯籠岬の朝", "夜の灯籠岬へ"}},
		{"velmor and sons", []string{"Velmor & Sons", "Sons of Velmor"}},
		{"velmor", []string{"«Velmor»", "¡Velmor! Returns", "Bay of “Velmor”"}},
		{"aeon strasse", []string{"ÆON STRASSE", "Æon Straße 2", "Straße of Æon"}},
	}
	var movies []string
	for _, c := range cases {
		for _, name := range slices.Backward(c.want) {
			movies = append(movies, name)
		}
	}
	e.install(addons.Shared(), rankingAddon("names", movies...))
	for _, c := range cases {
		got := slices.DeleteFunc(searchNames(e, e.member, c.term), func(name string) bool { return !slices.Contains(c.want, name) })
		if !slices.Equal(got, c.want) {
			t.Errorf("%q: %v, want %v", c.term, got, c.want)
		}
	}
}

// A music search ranks songs by their title, their words counted across
// their artists and album too, a song of the album named as the term
// right after the songs named so, and leaves out those matching no word
// of the term once a song matches one, but a song written in another
// script than the term; with no song matching, it keeps what the addon
// found.
func TestSongsMatchingNoWordOfTheTermAreLeftOut(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	installMusic(e, &fakeMusic{id: "songs", tracks: []eclipse.Track{
		{ID: "s1", Title: "Paper Boats", Artist: "Harbor Choir"},
		{ID: "s2", Title: "Tide Dance", Artist: "Amber Club"},
		{ID: "s3", Title: "Slow Waves", Artist: "Quiet Bay", Album: "Amber Tide"},
		{ID: "s4", Title: "Amber Tide", Artist: "Harbor Choir"},
		{ID: "s5", Title: "Tide", Artist: "Quiet Bay"},
		{ID: "s6", Title: "«Amber Tide»", Artist: "Velmor Quartet"},
		{ID: "s7", Title: "琥珀の潮", Artist: "Velmor Quartet"},
	}}, false)
	songs := func(term string) []string {
		t.Helper()
		found, err := e.service.SearchMusic(t.Context(), e.member, term, []Kind{KindTrack}, 100)
		if err != nil {
			t.Fatal(err)
		}
		return names(found)
	}
	if got, want := songs("amber tide"), []string{"Amber Tide", "«Amber Tide»", "Slow Waves", "Tide Dance", "Tide", "琥珀の潮"}; !slices.Equal(got, want) {
		t.Errorf("amber tide: %v, want %v", got, want)
	}
	if got, want := songs("zephyr"), []string{"Paper Boats", "Tide Dance", "Slow Waves", "Amber Tide", "Tide", "«Amber Tide»", "琥珀の潮"}; !slices.Equal(got, want) {
		t.Errorf("a term no song matches: %v, want %v", got, want)
	}
}

// A misspelt term keeps the songs an addon found by correcting it: they
// hold its words nearly, a letter apart, and rank after the songs holding
// them as typed. Words a letter apart that start with another letter, or
// of fewer than 5 letters, are other words, and their songs are left out.
func TestMisspeltSearchesKeepTheSongsTheAddonsCorrected(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	installMusic(e, &fakeMusic{id: "songs", tracks: []eclipse.Track{
		{ID: "s1", Title: "Lanterna Rhapsody", Artist: "Amber Club"},
		{ID: "s2", Title: "Lanetrna Rapsody (cover)", Artist: "Velmor"},
		{ID: "s3", Title: "Lanterna Rhapsody (Live)", Artist: "Quiet Bay"},
		{ID: "s4", Title: "Paper Boats", Artist: "Harbor Choir"},
		{ID: "s5", Title: "Planetrna", Artist: "Harbor Choir"},
		{ID: "s6", Title: "Rhapsody in Tide", Artist: "Harbor Choir"},
	}}, false)
	found, err := e.service.SearchMusic(t.Context(), e.member, "lanetrna rapsody", []Kind{KindTrack}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := names(found), []string{"Lanetrna Rapsody (cover)", "Lanterna Rhapsody", "Lanterna Rhapsody (Live)", "Rhapsody in Tide"}; !slices.Equal(got, want) {
		t.Errorf("found %v, want %v", got, want)
	}
	if got := newSearchTerm("lanterna").match("Lanetrna Bay"); got != matchNearWords {
		t.Errorf("a Latin word a letter apart: %v", got)
	}
	if got := newSearchTerm("tyde").match("Tide"); got != matchNone {
		t.Errorf("a word of 4 letters held a letter apart: %v", got)
	}
	// A Han or Kana character apart, a Hangul syllable, or a Thai or Khmer
	// letter whose marks folding leaves out, is another word.
	for _, pair := range [][2]string{{"사랑", "사람"}, {"灯籠岬の朝日", "灯籠岬の夕日"}, {"ความสุข", "ความสูง"}, {"ការងារ", "ការពារ"}} {
		if got := newSearchTerm(pair[0]).match(pair[1]); got != matchNone {
			t.Errorf("%q held nearly by %q: %v", pair[0], pair[1], got)
		}
	}
}

// A search of an artist's name lists the artist's songs with the songs
// titled as the term, before the songs whose title only starts with it,
// as uploads named after the artist are; a search of an album's name
// lists its songs so too.
func TestArtistSearchesListTheArtistsSongsFirst(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	installMusic(e, &fakeMusic{id: "songs", tracks: []eclipse.Track{
		{ID: "s1", Title: "Velmor Quartet - Harbor Lights (full album)", Artist: "Uploads"},
		{ID: "s2", Title: "Paper Boats", Artist: "Velmor Quartet"},
		{ID: "s3", Title: "Slow Waves", Artist: "Velmor Quartet & Amber Club"},
		{ID: "s4", Title: "Velmor Quartet Tribute", Artist: "Bay Strings"},
		{ID: "s5", Title: "Harbor Lights Medley", Artist: "Bay Strings"},
		{ID: "s6", Title: "Tide", Artist: "Velmor Quartet", Album: "Harbor Lights"},
	}}, false)
	songs := func(term string) []string {
		t.Helper()
		found, err := e.service.SearchMusic(t.Context(), e.member, term, []Kind{KindTrack}, 100)
		if err != nil {
			t.Fatal(err)
		}
		return names(found)
	}
	if got, want := songs("velmor quartet"), []string{"Paper Boats", "Slow Waves", "Tide", "Velmor Quartet - Harbor Lights (full album)", "Velmor Quartet Tribute"}; !slices.Equal(got, want) {
		t.Errorf("velmor quartet: %v, want %v", got, want)
	}
	if got, want := songs("harbor lights"), []string{"Tide", "Harbor Lights Medley", "Velmor Quartet - Harbor Lights (full album)"}; !slices.Equal(got, want) {
		t.Errorf("harbor lights: %v, want %v", got, want)
	}
}

// An artist counts for the music by the artist searched by their whole
// name, or among the artists a field names together, not by a longer
// name starting with the term: a band named "Love …" doesn't put its
// songs before the titles starting with "love", and an artist starting
// with the term keeps its place before its own songs.
func TestLongerArtistNamesKeepTheirPlace(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	installMusic(e, &fakeMusic{id: "songs", artists: []string{"Velmor Quartet"}, tracks: []eclipse.Track{
		{ID: "s1", Title: "Love Harbor", Artist: "Quiet Bay"},
		{ID: "s2", Title: "Lovesick Tide", Artist: "Quiet Bay"},
		{ID: "s3", Title: "Paper Boats", Artist: "Love Lantern Club"},
		{ID: "s4", Title: "Slow Waves", Artist: "Love Lantern Club"},
		{ID: "s5", Title: "Love", Artist: "Amber Club"},
		{ID: "s6", Title: "Harbor Rain", Artist: "Velmor Quartet"},
		{ID: "s7", Title: "Quiet Pier", Artist: "Velmor Quartet"},
		{ID: "s8", Title: "Low Tide", Artist: "Velmor Quartet"},
	}}, false)
	search := func(term string, kinds []Kind, limit int) []string {
		t.Helper()
		found, err := e.service.SearchMusic(t.Context(), e.member, term, kinds, limit)
		if err != nil {
			t.Fatal(err)
		}
		return names(found)
	}
	if got, want := search("love", []Kind{KindTrack}, 100), []string{"Love", "Love Harbor", "Lovesick Tide", "Paper Boats", "Slow Waves"}; !slices.Equal(got, want) {
		t.Errorf("love: %v, want %v", got, want)
	}
	if got, want := search("velmor", []Kind{KindArtist, KindTrack}, 3), []string{"Velmor Quartet", "Harbor Rain", "Quiet Pier"}; !slices.Equal(got, want) {
		t.Errorf("velmor, 3 artists and songs: %v, want %v", got, want)
	}
	velmor := newSearchTerm("velmor")
	for _, artist := range []string{"Velmor", "Velmor & Amber Club", "Velmor feat. Amber", "Velmor x Amber", "Velmor, Amber Club",
		"Velmor/Amber", "Velmor ft Amber", "Velmor vs. Amber", "Velmor featuring Amber", "Velmor × Amber", "Velmor＆Amber",
		"Velmor、Amber", "Amber Club & Velmor", "Amber feat. Velmor", "Amber Club & Velmor feat. Tide"} {
		if !velmor.by([]string{artist}) {
			t.Errorf("velmor does not name %q", artist)
		}
	}
	for _, artist := range []string{"Velmor Quartet", "Max Velmor", "Xavier Velmor", "Velmors", "Velmor Featherweight", "Amber Velmor & Tide"} {
		if velmor.by([]string{artist}) {
			t.Errorf("velmor names %q", artist)
		}
	}
	// Runs of parts: a duo keeps its collaborations, and a name starting
	// with a word that may join names is still whole.
	for _, c := range [][2]string{{"velmor & amber", "Velmor & Amber feat. Tide"}, {"velmor & amber", "Velmor & Amber, Tide"},
		{"amber club & velmor", "Amber Club & Velmor feat. Tide"}, {"velmor feat. tide", "Amber Club & Velmor feat. Tide"},
		{"x", "X & Amber"}, {"with velmor", "With Velmor & Amber"}} {
		if !newSearchTerm(c[0]).by([]string{c[1]}) {
			t.Errorf("%q does not name %q", c[0], c[1])
		}
	}
	if newSearchTerm("velmor & amber").by([]string{"Velmor & Amber Club"}) {
		t.Error(`"velmor & amber" names "Velmor & Amber Club"`)
	}
}

// A search finds the movies and series Polyfin keeps from the catalogs of
// the user's addons, those of catalogs without a search too, asking no
// addon: but those of the addons the user does not use, those their
// parental control or blocked genres hide, those they hid, and the movies
// waiting for their digital release. A kept title is judged by what is
// known of it: once a listing learned its genres or its release, for a
// user blocking genres or while movies wait for their release.
func TestSearchesFindTheTitlesKept(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.ratingWait = 30 * time.Second
	now := time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC)
	e.service.SetClock(func() time.Time { return now })
	// Echo Harbor is in cinemas only, since 1 October.
	f := newFakeReleasesTMDB(t, map[string]releasesOf{"tt0000955": {955, map[int]string{3: "2026-10-01"}}})
	e.service.UseTMDB(tmdb.New(f.URL+"/3", f.URL+"/img/", "test", e.users.Settings))
	title := func(id, kind, name, rating, released string, genres ...string) stremio.Meta {
		return stremio.Meta{ID: id, Type: kind, Name: name, ReleaseInfo: stremio.Text(released[:4]), Released: released + "T00:00:00.000Z",
			Genres: genres, Extras: &stremio.Extras{Certification: rating}}
	}
	movies := []stremio.Meta{
		title("tt0000951", "movie", "Ash Harbor", "PG", "2001-05-05", "Drama"),
		title("tt0000952", "movie", "Blue Harbor", "PG", "2002-05-05", "Crime"),
		title("tt0000953", "movie", "Cold Harbor", "R", "2003-05-05", "Drama"),
		title("tt0000955", "movie", "Echo Harbor", "PG", "2026-10-01", "Drama"),
		title("tt0000956", "movie", "Fern Harbor", "PG", "2005-05-05", "Comedy"),
		title("tt0000957", "movie", "Quiet Days", "PG", "2006-05-05", "Drama"),
	}
	shows := []stremio.Meta{title("tt0000961", "series", "Harbor Tales", "TV-PG", "2010-05-05", "Drama")}
	shelf := &fakeAddon{
		manifest: stremio.Manifest{ID: "shelf", Name: "Shelf", Version: "1", Types: []string{"movie", "series"}, IDPrefixes: []string{"tt"},
			Resources: []stremio.Resource{{Name: "catalog"}, {Name: "meta"}},
			Catalogs:  []stremio.Catalog{{Type: "movie", ID: "shelf", Name: "Shelf"}, {Type: "series", ID: "shows", Name: "Shows"}}},
		catalogs: map[string][]stremio.Meta{"movie/shelf": movies, "series/shows": shows},
		metas:    map[string]stremio.Meta{},
	}
	for _, m := range slices.Concat(movies, shows) {
		shelf.metas[m.Type+"/"+m.ID] = m
	}
	e.install(addons.Shared(), shelf)
	// The administrator's own pick, of an addon the others do not use.
	picks := &fakeAddon{
		manifest: stremio.Manifest{ID: "picks", Name: "Picks", Version: "1", Types: []string{"movie"}, Resources: []stremio.Resource{{Name: "catalog"}},
			Catalogs: []stremio.Catalog{{Type: "movie", ID: "picks", Name: "Picks"}}},
		catalogs: map[string][]stremio.Meta{"movie/picks": {title("tt0000958", "movie", "Owl Harbor", "PG", "2007-05-05", "Drama")}},
	}
	e.install(addons.Shared(), picks)
	if _, err := e.addons.SetUsedBy(t.Context(), e.addonID("picks"), addons.UsedBy{Listed: true, Users: []accounts.ID{e.admin.ID}}); err != nil {
		t.Fatal(err)
	}
	ids := map[string]accounts.ID{}
	for _, library := range []string{"Shelf", "Shows", "Picks"} {
		for _, item := range e.children(e.admin, library, 0, 20).Items {
			ids[item.Name] = item.ID
		}
	}
	found := func(user accounts.User) []string {
		t.Helper()
		requests := len(shelf.catalogRequests())
		got := searchNames(e, user, "harbor")
		if asked := len(shelf.catalogRequests()) - requests; asked != 0 {
			t.Errorf("%d catalog requests while searching", asked)
		}
		slices.Sort(got)
		return got
	}
	all := []string{"Ash Harbor", "Blue Harbor", "Cold Harbor", "Echo Harbor", "Fern Harbor", "Harbor Tales"}
	without := func(names ...string) []string {
		return slices.DeleteFunc(slices.Clone(all), func(name string) bool { return slices.Contains(names, name) })
	}
	if got, want := found(e.admin), append(slices.Clone(all), "Owl Harbor"); !slices.Equal(got, slices.Sorted(slices.Values(want))) {
		t.Errorf("the administrator's titles: %v", got)
	}
	if got := found(e.member); !slices.Equal(got, all) {
		t.Errorf("the member's titles: %v", got)
	}
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(13)})
	if got := found(child); !slices.Equal(got, without("Cold Harbor")) {
		t.Errorf("for a child: %v", got)
	}
	calm, err := e.users.CreateUser(t.Context(), accounts.NewUser{Name: "calm", Password: "correct horse"})
	if err != nil {
		t.Fatal(err)
	}
	if calm, err = e.users.UpdateUser(t.Context(), calm.ID, accounts.UserChanges{BlockedGenres: &[]string{"crime"}}, nil); err != nil {
		t.Fatal(err)
	}
	// A catalog's genres count only when they hold a blocked one: the
	// user's listings learn the others.
	if got := found(calm); len(got) != 0 {
		t.Errorf("for a user blocking crimes, before their genres are known: %v", got)
	}
	for _, library := range []string{"Shelf", "Shows"} {
		e.children(calm, library, 0, 20)
	}
	if got := found(calm); !slices.Equal(got, without("Blue Harbor")) {
		t.Errorf("for a user blocking crimes: %v", got)
	}
	if err := e.service.userData.Hide(t.Context(), e.member.ID, ids["Fern Harbor"], time.Now()); err != nil {
		t.Fatal(err)
	}
	if got := found(e.member); !slices.Equal(got, without("Fern Harbor")) {
		t.Errorf("for a user who hid Fern Harbor: %v", got)
	}
	e.setting(func(s *accounts.Settings) { s.TMDBKey = "k3y"; s.WaitDigitalRelease = true })
	// The listing learns the releases.
	e.children(e.admin, "Shelf", 0, 20)
	if got := found(e.admin); !slices.Equal(got, slices.Sorted(slices.Values(append(without("Echo Harbor"), "Owl Harbor")))) {
		t.Errorf("with the wait for digital releases: %v", got)
	}
}

// keptAndFound installs an addon whose catalog lists 120 movies named
// "Harbor Kept N", without rating, and whose search finds 10 others,
// "Harbor Found N", without rating either; its descriptions rate them
// all PG. The administrator lists the catalog, so that Polyfin keeps its
// movies. It returns the names the user's search for "harbor" finds
// among the 10.
func keptAndFound(e env) func(user accounts.User) []string {
	e.t.Helper()
	shelf := searchAddon("shelf", "Shelf", true)
	shelf.manifest.IDPrefixes = []string{"tt"}
	shelf.manifest.Catalogs = append(shelf.manifest.Catalogs, stremio.Catalog{Type: "movie", ID: "kept", Name: "Kept"})
	shelf.metas = map[string]stremio.Meta{}
	for i := range 130 {
		m := stremio.Meta{ID: fmt.Sprintf("tt%07d", 100+i), Type: "movie", Name: fmt.Sprintf("Harbor Kept %d", i)}
		list := "movie/kept"
		if i >= 120 {
			m.Name, list = fmt.Sprintf("Harbor Found %d", i-120), "movie/shelf_search"
		}
		shelf.catalogs[list] = append(shelf.catalogs[list], m)
		described := m
		described.Extras = &stremio.Extras{Certification: "PG"}
		shelf.metas["movie/"+m.ID] = described
	}
	e.install(addons.Shared(), shelf)
	if page := e.children(e.admin, "Kept", 0, 120); len(page.Items) != 120 {
		e.t.Fatalf("the kept movies: %d", len(page.Items))
	}
	return func(user accounts.User) []string {
		e.t.Helper()
		found, err := e.service.Search(e.t.Context(), user, "harbor", []Kind{KindMovie}, 100)
		if err != nil {
			e.t.Fatal(err)
		}
		return slices.DeleteFunc(names(found), func(name string) bool { return !strings.HasPrefix(name, "Harbor Found") })
	}
}

// The kept titles start no rating lookup: a child's search, whose titles
// all need their rating looked up, keeps the lookups for the titles the
// addon's search found, and lists them all.
func TestKeptTitlesLeaveTheLookupsToTheAddons(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	search := keptAndFound(e)
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(13)})
	if got := search(child); len(got) != 10 {
		t.Errorf("the child's search lists %d of the addon's 10 titles: %v", len(got), got)
	}
}

// The kept titles start no release lookup either: while movies wait for
// their digital release, with TMDB answering in 300 ms, a member's search
// lists the addon's titles, within the rating wait.
func TestKeptTitlesLeaveTheReleaseLookupsToTheAddons(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	f := newFakeReleasesTMDB(t, nil)
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		f.Config.Handler.ServeHTTP(w, r)
	}))
	t.Cleanup(slow.Close)
	e.service.UseTMDB(tmdb.New(slow.URL+"/3", slow.URL+"/img/", "test", e.users.Settings))
	search := keptAndFound(e)
	e.setting(func(s *accounts.Settings) { s.TMDBKey = "k3y"; s.WaitDigitalRelease = true })
	started := time.Now()
	if got := search(e.member); len(got) != 10 || time.Since(started) >= e.service.ratingWait {
		t.Errorf("the member's search lists %d of the addon's 10 titles after %v: %v", len(got), time.Since(started), got)
	}
}

// A title Polyfin keeps is found while the addon whose search would find
// it is too slow for the search: the kept titles found count as a source
// that answered, last in the order, so the search waits the patience for
// the addon, not its bound. An addon whose search fails answers nothing:
// the slow addon is not left out for it.
func TestAKeptTitleIsFoundWhileItsAddonIsSlow(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.searchPatience, e.service.searchBound = 100*time.Millisecond, 3*time.Second
	addon := searchAddon("slow", "Slow", false, "Lantern Point")
	addon.manifest.Catalogs = append(addon.manifest.Catalogs, stremio.Catalog{Type: "movie", ID: "top", Name: "Top"})
	addon.catalogs["movie/top"] = addon.catalogs["movie/slow_search"]
	e.install(addons.Shared(), addon)
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/manifest.json" {
			http.Error(w, "failing", http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(stremio.Manifest{ID: "broken", Name: "Broken", Version: "1", Types: []string{"movie"},
			Resources: []stremio.Resource{{Name: "catalog"}},
			Catalogs:  []stremio.Catalog{{Type: "movie", ID: "broken_search", Name: "Search", Extra: []stremio.Extra{{Name: "search", IsRequired: true}}}}})
	}))
	t.Cleanup(broken.Close)
	if _, err := e.addons.Install(t.Context(), addons.Shared(), broken.URL+"/manifest.json", false); err != nil {
		t.Fatal(err)
	}
	if page := e.children(e.member, "Top", 0, 20); !slices.Equal(names(page.Items), []string{"Lantern Point"}) {
		t.Fatalf("the library: %v", names(page.Items))
	}
	gate := make(chan struct{})
	addon.mu.Lock()
	addon.catalogGate = gate
	addon.mu.Unlock()
	t.Cleanup(func() { close(gate) })
	if found, took := timedSearch(e, "lantern"); !slices.Equal(found, []string{"Lantern Point"}) || took > 2*time.Second {
		t.Errorf("found %v after %v", found, took)
	}
	// Only the kept titles answered: the addon is merely slower than the
	// database, and is not left out.
	if e.service.SearchesLeaveOut(e.addonID("slow")) {
		t.Error("the slow addon is left out")
	}
}

// A kept title whose name holds a long word of the term within one of its
// own words, as compounds do, is found last by the share search; the
// search leaves it out, as most such names hold another word ("Mother"
// for "other"). A shorter word held so is a coincidence, and its title is
// left out by both. A name holding "½" is found by the term as typed.
func TestKeptTitlesFoundWithinCompoundsAndAsTyped(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	var metas []stremio.Meta
	for i, name := range []string{"Velmorkrieg", "Krieg Bay", "Heart Velmor", "The Art Show", "9½ Velmor", "Mother Velmor", "Other Velmor"} {
		metas = append(metas, stremio.Meta{ID: fmt.Sprintf("tt%07d", 801+i), Type: "movie", Name: name})
	}
	e.install(addons.Shared(), &fakeAddon{
		manifest: stremio.Manifest{ID: "shelf", Name: "Shelf", Version: "1", Types: []string{"movie"}, Resources: []stremio.Resource{{Name: "catalog"}},
			Catalogs: []stremio.Catalog{{Type: "movie", ID: "shelf", Name: "Shelf"}}},
		catalogs: map[string][]stremio.Meta{"movie/shelf": metas},
	})
	e.children(e.member, "Shelf", 0, 20)
	shared := func(term string) []string {
		t.Helper()
		found, err := e.service.ShareTitles(t.Context(), e.member, term, 20)
		if err != nil {
			t.Fatal(err)
		}
		return names(found)
	}
	for term, want := range map[string][]string{"krieg": {"Krieg Bay"}, "other": {"Other Velmor"}, "art": {"The Art Show"}, "9½": {"9½ Velmor"}} {
		if got := searchNames(e, e.member, term); !slices.Equal(got, want) {
			t.Errorf("search %q: %v, want %v", term, got, want)
		}
	}
	for term, want := range map[string][]string{"krieg": {"Krieg Bay", "Velmorkrieg"}, "art": {"The Art Show"}, "9½": {"9½ Velmor"}} {
		if got := shared(term); !slices.Equal(got, want) {
			t.Errorf("share search %q: %v, want %v", term, got, want)
		}
	}
}

// The kept titles start no release lookup in the background either: the
// releases TMDB told days ago, which a listing would ask about again, are
// left as they are by a search, which asks TMDB nothing.
func TestKeptTitlesAskNoReleaseAgain(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	var now atomic.Int64
	now.Store(time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC).UnixNano())
	e.service.SetClock(func() time.Time { return time.Unix(0, now.Load()) })
	// Velmor Harbor is in cinemas only, since 1 October.
	f := newFakeReleasesTMDB(t, map[string]releasesOf{"tt0000971": {971, map[int]string{3: "2026-10-01"}}})
	var asked atomic.Int32
	counting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		f.Config.Handler.ServeHTTP(w, r)
	}))
	t.Cleanup(counting.Close)
	e.service.UseTMDB(tmdb.New(counting.URL+"/3", counting.URL+"/img/", "test", e.users.Settings))
	e.setting(func(s *accounts.Settings) { s.TMDBKey = "k3y"; s.WaitDigitalRelease = true })
	e.install(addons.Shared(), &fakeAddon{
		manifest: stremio.Manifest{ID: "shelf", Name: "Shelf", Version: "1", Types: []string{"movie"}, Resources: []stremio.Resource{{Name: "catalog"}},
			Catalogs: []stremio.Catalog{{Type: "movie", ID: "shelf", Name: "Shelf"}}},
		catalogs: map[string][]stremio.Meta{"movie/shelf": {{ID: "tt0000971", Type: "movie", Name: "Velmor Harbor", Released: "2026-10-01T00:00:00.000Z"}}},
	})
	e.children(e.admin, "Shelf", 0, 20)
	eventually(t, "the release kept", func() bool {
		var kept int
		err := e.service.db.QueryRow(t.Context(), `SELECT count(*) FROM movie_releases WHERE id = 'tt0000971'`).Scan(&kept)
		return err == nil && kept == 1
	})
	// Four days on, the release is due to be asked again. A client of its
	// own asks TMDB anew, keeping none of the answers of the listing.
	now.Add(int64(4 * 24 * time.Hour))
	e.service.UseTMDB(tmdb.New(counting.URL+"/3", counting.URL+"/img/", "test", e.users.Settings))
	before := asked.Load()
	if got := searchNames(e, e.admin, "velmor"); len(got) != 0 {
		t.Errorf("found %v", got)
	}
	time.Sleep(300 * time.Millisecond)
	if got := asked.Load() - before; got != 0 {
		t.Errorf("the search asked TMDB %d times", got)
	}
}

// A title an addon's search found that Polyfin keeps too shows once, as
// the addon found it: the same item, or the same title by an identifier
// of another source, IMDb, TMDB or TheTVDB. Two kept copies of a title
// with the same IMDb identifier show once. The other titles kept follow
// those the addons found that match the term as well.
func TestAKeptTitleTheAddonsFoundShowsOnce(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.install(addons.Shared(), &fakeAddon{
		manifest: stremio.Manifest{ID: "shelf", Name: "Shelf", Version: "1", Types: []string{"movie"}, Resources: []stremio.Resource{{Name: "catalog"}},
			Catalogs: []stremio.Catalog{{Type: "movie", ID: "shelf", Name: "Shelf"}}},
		catalogs: map[string][]stremio.Meta{"movie/shelf": {
			{ID: "tt0000001", Type: "movie", Name: "Lantern Bay"},
			{ID: "tt0000002", Type: "movie", Name: "Lantern Cove"},
			{ID: "tt0000003", Type: "movie", Name: "Lantern Reef"},
			{ID: "tt0000004", Type: "movie", Name: "Lantern Dune", TvdbID: "404"},
			{ID: "tt0000005", Type: "movie", Name: "Lantern Isle"},
			{ID: "tmdb:505", Type: "movie", Name: "Lantern Isle", ImdbID: "tt0000005"},
		}},
	})
	e.children(e.member, "Shelf", 0, 20)
	finder := searchAddon("finder", "Finder", false)
	finder.catalogs["movie/finder_search"] = []stremio.Meta{
		{ID: "tmdb:101", Type: "movie", Name: "LANTERN BAY", ImdbID: "tt0000001"},
		{ID: "tt0000002", Type: "movie", Name: "LANTERN COVE"},
		{ID: "tmdb:404", Type: "movie", Name: "LANTERN DUNE", TvdbID: "404"},
	}
	e.install(addons.Shared(), finder)
	got := searchNames(e, e.member, "lantern")
	if len(got) != 5 || !slices.Equal(got[:3], []string{"LANTERN BAY", "LANTERN COVE", "LANTERN DUNE"}) ||
		!slices.Equal(slices.Sorted(slices.Values(got[3:])), []string{"Lantern Isle", "Lantern Reef"}) {
		t.Errorf("found %v", got)
	}
}
