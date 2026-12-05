package library

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/eclipse"
	"github.com/moodiness/polyfin/internal/stremio"
)

// fakeMusic is an Eclipse music addon whose search finds the artists and
// songs named, whatever the term. gate, when set, holds its searches until
// it is closed. asked counts the searches, ended those whose request ended
// before they answered.
type fakeMusic struct {
	id      string
	artists []string
	tracks  []eclipse.Track
	gate    chan struct{}
	asked   atomic.Int32
	ended   atomic.Int32
}

func (f *fakeMusic) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	answer := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	switch r.URL.Path {
	case "/manifest.json":
		answer(map[string]any{"id": f.id, "name": f.id, "version": "1", "contentType": "music", "resources": []string{"search", "stream"}})
	case "/search":
		f.asked.Add(1)
		if f.gate != nil {
			select {
			case <-f.gate:
			case <-r.Context().Done():
				f.ended.Add(1)
				return
			}
		}
		artists := make([]map[string]string, len(f.artists))
		for i, name := range f.artists {
			artists[i] = map[string]string{"id": f.id + string(rune('a'+i)), "name": name}
		}
		answer(map[string]any{"artists": artists, "tracks": f.tracks})
	default:
		http.NotFound(w, r)
	}
}

// installMusic serves addon and installs it for the server, its searches
// held when held is set until the test ends or the returned gate opens.
func installMusic(e env, addon *fakeMusic, held bool) (id accounts.ID, open func()) {
	e.t.Helper()
	open = func() {}
	if held {
		addon.gate = make(chan struct{})
		opened := false
		open = func() {
			if !opened {
				opened = true
				close(addon.gate)
			}
		}
	}
	server := httptest.NewServer(addon)
	e.t.Cleanup(server.Close)
	e.t.Cleanup(open)
	installed, err := e.addons.Install(e.t.Context(), addons.Shared(), server.URL+"/manifest.json", false)
	if err != nil {
		e.t.Fatal(err)
	}
	return installed.ID, open
}

// timedMusicSearch searches term for artists, failing the test on an
// error, and tells how long the search took.
func timedMusicSearch(e env, term string) ([]string, time.Duration) {
	e.t.Helper()
	started := time.Now()
	found, err := e.service.SearchMusic(e.t.Context(), e.member, term, []Kind{KindArtist}, 100)
	if err != nil {
		e.t.Fatalf("music search %q: %v", term, err)
	}
	return names(found), time.Since(started)
}

// A music addon first in the order that never answers holds a search for
// the patience only, once another addon found something: the search
// answers with what it found, and the next searches leave that addon out
// without waiting for it, until a while has passed. System › Health tells
// it meanwhile.
func TestAMusicAddonThatNeverAnswersHoldsNoSearch(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	elapsed := new(atomic.Int64)
	e.service.now = func() time.Time { return time.Now().Add(time.Duration(elapsed.Load())) }
	e.service.searchPatience = 100 * time.Millisecond
	silent := &fakeMusic{id: "silent", artists: []string{"Lantern Choir"}}
	silentID, _ := installMusic(e, silent, true)
	quickID, _ := installMusic(e, &fakeMusic{id: "quick", artists: []string{"Lantern Band"}}, false)

	// A search that waited for the silent addon would wait for its
	// request's 15-second timeout.
	found, took := timedMusicSearch(e, "lantern")
	if took > 10*time.Second || !slices.Equal(found, []string{"Lantern Band"}) {
		t.Fatalf("first search: %v after %v", found, took)
	}
	if !e.service.SearchesLeaveOut(silentID) {
		t.Error("Health does not tell the late music addon")
	}
	if e.service.SearchesLeaveOut(quickID) {
		t.Error("Health tells the music addon that answered")
	}

	// The next searches do not ask it.
	e.service.musicGrace, e.service.searchPatience, e.service.searchBound = time.Hour, time.Hour, time.Hour
	for _, term := range []string{"harbor", "bay"} {
		if found, took := timedMusicSearch(e, term); took > 10*time.Second || !slices.Equal(found, []string{"Lantern Band"}) {
			t.Errorf("search %q again: %v after %v", term, found, took)
		}
	}
	if got := silent.asked.Load(); got != 1 {
		t.Errorf("the silent addon was asked %d times", got)
	}

	// After a while, it is asked again.
	e.service.musicGrace, e.service.searchPatience, e.service.searchBound = musicSearchGrace, 100*time.Millisecond, searchBound
	elapsed.Store(int64(lateSearchLife + time.Second))
	timedMusicSearch(e, "pier")
	eventually(t, "asking the silent addon again", func() bool { return silent.asked.Load() == 2 })
}

// A music search answers musicSearchGrace after the first music addon in
// the order found something, without the slower ones, which it does not
// leave out: their late answer is kept, also once the request ended, as
// net/http ends it once the handler returns, and the next search of the
// term lists it without asking the addon again.
func TestALateMusicSearchIsKeptForTheNextSearch(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.searchPatience, e.service.searchBound = time.Hour, time.Hour
	installMusic(e, &fakeMusic{id: "quick", artists: []string{"Lantern Band"}}, false)
	slow := &fakeMusic{id: "slow", artists: []string{"Lantern Choir"}}
	slowID, open := installMusic(e, slow, true)

	request, end := context.WithCancel(t.Context())
	found, err := e.service.SearchMusic(request, e.member, "lantern", []Kind{KindArtist}, 100)
	end()
	if err != nil || !slices.Equal(names(found), []string{"Lantern Band"}) {
		t.Fatalf("first search: %v %v", names(found), err)
	}
	if e.service.SearchesLeaveOut(slowID) {
		t.Error("the slower music addon, which held no search, is left out")
	}
	// Long enough for a search the request's end stopped to stop the
	// addon's request before the addon answers.
	time.Sleep(100 * time.Millisecond)
	open()
	eventually(t, "the late answer listed", func() bool {
		found, _ := timedMusicSearch(e, "lantern")
		return slices.Equal(found, []string{"Lantern Band", "Lantern Choir"})
	})
	if asked, ended := slow.asked.Load(), slow.ended.Load(); asked != 1 || ended != 0 {
		t.Errorf("the slow addon was asked %d times, %d of them stopped", asked, ended)
	}
}

// A music search waits musicSearchGrace for the addons after the first
// one that found something, not searchGrace as a title search does: the
// songs of an addon answering past searchGrace are in the first answer.
// Once every addon answered, it answers at once, without that wait.
func TestMusicSearchesWaitForSlowerAddonsWithinASecond(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.searchPatience, e.service.searchBound = time.Hour, time.Hour
	installMusic(e, &fakeMusic{id: "quick", artists: []string{"Lantern Band"}}, false)
	_, open := installMusic(e, &fakeMusic{id: "slower", artists: []string{"Lantern Choir"}}, true)
	open()
	if found, took := timedMusicSearch(e, "harbor"); took > musicSearchGrace/2 || !slices.Equal(found, []string{"Lantern Band", "Lantern Choir"}) {
		t.Errorf("every addon answering at once: %v after %v", found, took)
	}

	e = newEnv(t)
	e.service.searchPatience, e.service.searchBound = time.Hour, time.Hour
	installMusic(e, &fakeMusic{id: "quick", artists: []string{"Lantern Band"}}, false)
	_, open = installMusic(e, &fakeMusic{id: "slower", artists: []string{"Lantern Choir"}}, true)
	// Past searchGrace, within musicSearchGrace.
	time.AfterFunc(2*searchGrace, open)
	if found, took := timedMusicSearch(e, "lantern"); !slices.Equal(found, []string{"Lantern Band", "Lantern Choir"}) {
		t.Errorf("an addon answering in %v: %v after %v", 2*searchGrace, found, took)
	}
}

// A music search no request waits for any more, as an app gave up on its
// term for a longer one, is stopped: the addon's request ends.
func TestAMusicSearchNoOneWaitsForIsStopped(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.musicGrace, e.service.searchPatience, e.service.searchBound = time.Hour, time.Hour, time.Hour
	held := &fakeMusic{id: "held", artists: []string{"Lantern Band"}}
	installMusic(e, held, true)
	ctx, giveUp := context.WithCancel(t.Context())
	searched := make(chan struct{})
	go func() {
		defer close(searched)
		_, _ = e.service.SearchMusic(ctx, e.member, "lantern", []Kind{KindArtist}, 100)
	}()
	eventually(t, "the addon asked", func() bool { return held.asked.Load() == 1 })
	giveUp()
	<-searched
	eventually(t, "the addon's request ended", func() bool { return held.ended.Load() == 1 })
}

// A term of one letter, as an app searching while the user types sends
// first, is not asked of music addons; one of two letters is, and so is a
// single Han, Kana or Hangul character, often a whole word.
func TestMusicAddonsAreNotAskedOneLetter(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	addon := &fakeMusic{id: "quick", artists: []string{"Lantern Band"}}
	installMusic(e, addon, false)
	if found, _ := timedMusicSearch(e, " l "); len(found) != 0 || addon.asked.Load() != 0 {
		t.Errorf("one letter: %v, the addon asked %d times", found, addon.asked.Load())
	}
	if found, _ := timedMusicSearch(e, "é"); len(found) != 0 || addon.asked.Load() != 0 {
		t.Errorf("one accented letter: %v, the addon asked %d times", found, addon.asked.Load())
	}
	if found, _ := timedMusicSearch(e, "la"); !slices.Equal(found, []string{"Lantern Band"}) || addon.asked.Load() != 1 {
		t.Errorf("two letters: %v, the addon asked %d times", found, addon.asked.Load())
	}
	for i, word := range []string{"嵐", "ひ", "カ", "비"} {
		if found, _ := timedMusicSearch(e, word); !slices.Equal(found, []string{"Lantern Band"}) || addon.asked.Load() != int32(i+2) {
			t.Errorf("%q: %v, the addon asked %d times", word, found, addon.asked.Load())
		}
	}
}

// An addon that answers first with an empty page starts no grace: the
// search waits for a slower addon that finds titles within its empty
// wait.
func TestAnEmptySearchPageStartsNoGrace(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.searchPatience, e.service.searchBound = time.Hour, time.Hour
	e.install(addons.Shared(), searchAddon("quick", "Quick", false, "Harbor Light"))
	open := held(e, searchAddon("slow", "Slow", false, "Lantern Point"))
	// Past the grace, within the empty wait.
	time.AfterFunc(2*searchGrace, open)
	if found, _ := timedSearch(e, "lantern"); !slices.Equal(found, []string{"Lantern Point"}) {
		t.Errorf("found %v", found)
	}
}

// A search whose first answer, in the addons' order, found nothing ends
// at its empty wait, leaving no addon out: the slower one is merely
// slower, and Health does not tell it. So does one where a later addon
// found titles meanwhile, rather than waiting the patience for the
// slower one.
func TestASearchEndsAtItsEmptyWaitLeavingNoAddonOut(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.searchBound = time.Hour
	e.service.searchEmptyWait = 200 * time.Millisecond
	e.install(addons.Shared(), searchAddon("quick", "Quick", false, "Harbor Light"))
	held(e, searchAddon("slow", "Slow", false, "Lantern Point"))
	if found, took := timedSearch(e, "lantern"); len(found) != 0 || took > 2*time.Second {
		t.Errorf("found %v after %v", found, took)
	}
	e.install(addons.Shared(), searchAddon("later", "Later", false, "Lantern Bay"))
	if found, took := timedSearch(e, "bay"); !slices.Equal(found, []string{"Lantern Bay"}) || took > 2*time.Second {
		t.Errorf("with a later addon: %v after %v", found, took)
	}
	if e.service.SearchesLeaveOut(e.addonID("slow")) {
		t.Error("the slower addon is left out")
	}
}

// The empty wait does not depend on the order the answers come in: with
// the later addon's titles in before the first addon's empty page, the
// search still ends at the empty wait, and leaves no addon out.
func TestAnEmptyWaitWhateverTheOrderAnswersComeIn(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.searchBound = time.Hour
	e.service.searchEmptyWait = 200 * time.Millisecond
	openQuick := held(e, searchAddon("quick", "Quick", false, "Harbor Light"))
	held(e, searchAddon("slow", "Slow", false, "Lantern Point"))
	later := searchAddon("later", "Later", false, "Lantern Bay")
	e.install(addons.Shared(), later)
	searched := make(chan []Item, 1)
	go func() {
		found, _ := e.service.Search(t.Context(), e.member, "bay", []Kind{KindMovie}, 100)
		searched <- found
	}()
	eventually(t, "the later addon asked", func() bool { return len(later.catalogRequests()) == 1 })
	// The later addon's page, asked, comes well within this.
	time.Sleep(100 * time.Millisecond)
	openQuick()
	if found := names(<-searched); !slices.Equal(found, []string{"Lantern Bay"}) {
		t.Errorf("found %v", found)
	}
	if e.service.SearchesLeaveOut(e.addonID("slow")) {
		t.Error("the slower addon is left out")
	}
}

// An empty page behind an addon that has not answered starts no empty
// wait: an addon first in the order that finds the title after a quick
// source's empty page, such as an IPTV list's or a local folder's, still
// lists it, within the patience.
func TestAnEmptyPageWaitsForTheAddonsBeforeIt(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.service.searchBound = time.Hour
	e.service.searchEmptyWait = 200 * time.Millisecond
	openFirst := held(e, searchAddon("first", "First", false, "Lantern Point"))
	e.install(addons.Shared(), searchAddon("quick", "Quick", false))
	time.AfterFunc(3*e.service.searchEmptyWait, openFirst)
	if found, _ := timedSearch(e, "lantern"); !slices.Equal(found, []string{"Lantern Point"}) {
		t.Errorf("found %v", found)
	}
}

// The titles a people search finds, by the name of someone credited in
// them, come after those the title searches find, whatever the order of
// their addons.
func TestPeopleSearchesComeAfterTitleSearches(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	people := &fakeAddon{
		manifest: stremio.Manifest{ID: "people", Name: "People", Version: "1", Types: []string{"movie"}, Resources: []stremio.Resource{{Name: "catalog"}},
			Catalogs: []stremio.Catalog{{Type: "movie", ID: "people_search_movie", Name: "People Search", Extra: []stremio.Extra{{Name: "search", IsRequired: true}}}}},
		catalogs: map[string][]stremio.Meta{"movie/people_search_movie": {
			{ID: "tt7001", Type: "movie", Name: "Harbor Story"}, {ID: "tt7002", Type: "movie", Name: "Quiet Days"}}},
		byPerson: true,
	}
	e.install(addons.Shared(), people)
	e.install(addons.Shared(), searchAddon("titles", "Titles", false, "Lantern Harbor", "Lantern Bay"))
	want := []string{"Lantern Harbor", "Lantern Bay", "Harbor Story", "Quiet Days"}
	if found, _ := timedSearch(e, "lantern"); !slices.Equal(found, want) {
		t.Errorf("found %v, want %v", found, want)
	}
}
