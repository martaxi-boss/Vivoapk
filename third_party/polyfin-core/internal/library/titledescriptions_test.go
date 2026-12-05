package library

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/stremio"
)

// metadataAddon is a metadata addon of movies, by their IMDb or "tmdb:"
// identifiers, whose descriptions name them; it fails the requests for
// the identifiers of failing, and refuses those of limited for their
// rate, once, asking to wait 7 seconds. While gate is set, a description
// asked for tells arrived, and is answered once gate is closed.
type metadataAddon struct {
	*fakeAddon
	url     string
	mu      sync.Mutex
	failing map[string]bool
	limited map[string]bool
	gate    chan struct{}
	arrived chan struct{}
}

func newMetadataAddon(t *testing.T, id string, names map[string]string) *metadataAddon {
	t.Helper()
	metas := map[string]stremio.Meta{}
	for metaID, name := range names {
		metas["movie/"+metaID] = stremio.Meta{ID: metaID, Type: "movie", Name: name, Description: "About " + name + "."}
	}
	a := &metadataAddon{fakeAddon: &fakeAddon{
		manifest: stremio.Manifest{ID: id, Name: id, Version: "1", Types: []string{"movie"},
			Resources: []stremio.Resource{{Name: "meta", Types: []string{"movie"}, IDPrefixes: []string{"tt", "tmdb:"}}}},
		metas: metas,
	}, failing: map[string]bool{}, limited: map[string]bool{}}
	server := httptest.NewServer(a)
	t.Cleanup(server.Close)
	a.url = server.URL + "/manifest.json"
	return a
}

func (a *metadataAddon) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/meta/movie/"), ".json")
	a.mu.Lock()
	failing, limited := a.failing[id], a.limited[id]
	delete(a.limited, id)
	gate, arrived := a.gate, a.arrived
	a.mu.Unlock()
	if gate != nil && strings.HasPrefix(r.URL.Path, "/meta/") {
		select {
		case arrived <- struct{}{}:
		default:
		}
		<-gate
	}
	switch {
	case failing:
		a.fakeAddon.mu.Lock()
		a.requests = append(a.requests, "meta/movie/"+id)
		a.fakeAddon.mu.Unlock()
		http.Error(w, "failing", http.StatusInternalServerError)
	case limited:
		a.fakeAddon.mu.Lock()
		a.requests = append(a.requests, "meta/movie/"+id)
		a.fakeAddon.mu.Unlock()
		w.Header().Set("Retry-After", "7")
		http.Error(w, "too many requests", http.StatusTooManyRequests)
	default:
		a.fakeAddon.ServeHTTP(w, r)
	}
}

// metaRequests lists the descriptions the addon was asked for.
func (a *metadataAddon) metaRequests() []string {
	a.fakeAddon.mu.Lock()
	defer a.fakeAddon.mu.Unlock()
	var result []string
	for _, request := range a.requests {
		if id, ok := strings.CutPrefix(request, "meta/movie/"); ok {
			result = append(result, id)
		}
	}
	return result
}

// describingEnv is a server with an IPTV service, whose description runs
// wait as paced tells.
type describingEnv struct {
	env
	channels *iptv.Service
	paced    *pacer
}

func newDescribingEnv(t *testing.T, paced *pacer) describingEnv {
	t.Helper()
	e := newEnv(t)
	channels := iptv.New(e.service.db, e.addons, stremio.NewClient("test"), slog.New(slog.NewTextHandler(io.Discard, nil)), e.users.Settings)
	e.service.UseIPTV(channels)
	e.service.UseUsers(e.users.User)
	channels.UseDescribe(e.service.QueueTitleDescriptions)
	e.service.titleDescriptions.wait, e.service.titleTurns.now = paced.wait, stillClock()
	return describingEnv{env: e, channels: channels, paced: paced}
}

// A library refresh asked for during a long description of a source's
// titles does not wait for its end: they take every other turn, the
// titles of both LibraryRefreshPace apart, and the refresh ends first.
func TestARefreshAskedDuringADescriptionTakesTurnsWithIt(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(true))
	e.service.refreshes.wait = e.paced.wait
	names := map[string]string{}
	var movies []map[string]any
	for i := range 30 {
		id := fmt.Sprintf("tt%07d", 9000001+i)
		names[id] = fmt.Sprintf("Made Up %d", i+1)
		movies = append(movies, movie(strconv.Itoa(i+1), fmt.Sprintf("Zeb Quest %d", i+1), "", id))
	}
	e.installMetadata(addons.Shared(), newMetadataAddon(t, "metadata", names))
	refreshed := newRefreshAddon("Before.")
	server := httptest.NewServer(refreshed)
	t.Cleanup(server.Close)
	if _, err := e.addons.Install(t.Context(), addons.Shared(), server.URL+"/manifest.json", false); err != nil {
		t.Fatal(err)
	}
	e.children(e.member, "Top", 0, 10)
	source := e.addSource(addons.Shared(), movies...)
	if _, err := e.service.DescribeTitles(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	<-e.paced.waiting
	library := e.library(e.admin, "Top").ID
	if _, err := e.service.RefreshLibrary(t.Context(), library); err != nil {
		t.Fatal(err)
	}
	for e.service.LibraryRefreshes()[library].State != RefreshDone {
		e.paced.release <- struct{}{}
		select {
		case <-e.paced.waiting:
		case <-time.After(holdLimit):
			t.Fatalf("no turn taken: refresh %+v", e.service.LibraryRefreshes()[library])
		}
	}
	refresh, run := e.service.LibraryRefreshes()[library], e.service.TitleDescriptions()[source]
	// The refresh starts while the description goes on, which may take a
	// few turns meanwhile; then they take every other turn.
	if refresh.Titles != 10 || run.State != RefreshRunning || run.Done > refresh.Titles+5 {
		t.Errorf("once the refresh ended: refresh %+v, description %+v", refresh, run)
	}
	if waits := e.paced.recorded(); slices.ContainsFunc(waits, func(d time.Duration) bool { return d != LibraryRefreshPace }) {
		t.Errorf("waits between titles: %v", waits)
	}
	if stopped, err := e.service.StopDescribingTitles(t.Context(), source); !stopped || err != nil {
		t.Errorf("stopping: %v %v", stopped, err)
	}
}

// addSource adds an Xtream account of movies to scope, which names its
// titles after the metadata addons.
func (e describingEnv) addSource(scope addons.Scope, movies ...map[string]any) accounts.ID {
	e.t.Helper()
	return e.addProvided(scope, newStudioXtream(e.t, movies...), iptv.OptionsPatch{})
}

// addProvided adds provider's Xtream account of movies to scope, which
// names its titles after the metadata addons, with options.
func (e describingEnv) addProvided(scope addons.Scope, provider *studioXtream, options iptv.OptionsPatch) accounts.ID {
	e.t.Helper()
	on, off := true, false
	options.LiveTv, options.Movies, options.MetadataNames = &off, &on, &on
	source, err := e.channels.Add(e.t.Context(), scope, iptv.NewSource{Name: "Box", Account: iptv.Account{Kind: addons.KindXtream,
		Server: provider.url, Username: "user", Password: "secret"}, Options: &options}, false)
	if err != nil {
		e.t.Fatal(err)
	}
	return source.ID
}

// download downloads a source's list again.
func (e describingEnv) download(source accounts.ID) {
	e.t.Helper()
	if err := e.channels.Refresh(e.t.Context(), addons.Shared(), source, false); err != nil {
		e.t.Fatal(err)
	}
}

// waiting counts a source's titles to describe.
func (e describingEnv) waiting(source accounts.ID) int {
	e.t.Helper()
	c, err := e.channels.Described(e.t.Context(), source)
	if err != nil {
		e.t.Fatal(err)
	}
	return c.Waiting
}

// installMetadata installs a metadata addon in scope.
func (e describingEnv) installMetadata(scope addons.Scope, a *metadataAddon) {
	e.t.Helper()
	if _, err := e.addons.Install(e.t.Context(), scope, a.url, false); err != nil {
		e.t.Fatal(err)
	}
}

// described describes a source's titles, and returns the run once it
// ended.
func (e describingEnv) described(source accounts.ID) DescriptionRun {
	e.t.Helper()
	if _, err := e.service.DescribeTitles(e.t.Context(), source); err != nil {
		e.t.Fatal(err)
	}
	return e.runEnded(source)
}

// runEnded waits for the description of a source's titles to end.
func (e describingEnv) runEnded(source accounts.ID) DescriptionRun {
	e.t.Helper()
	var run DescriptionRun
	eventually(e.t, "the description's end", func() bool {
		run = e.service.TitleDescriptions()[source]
		return run.State != "" && run.State != RefreshQueued && run.State != RefreshRunning
	})
	return run
}

// names lists the names a source's movies show, by their provider's
// identifier.
func (e describingEnv) names(source accounts.ID) []string {
	e.t.Helper()
	metas, _, err := e.channels.CatalogWindow(e.t.Context(), source, "movie", "movies", "", "", 0, 20)
	if err != nil {
		e.t.Fatal(err)
	}
	var result []string
	for _, meta := range metas {
		result = append(result, meta.ID[strings.LastIndexByte(meta.ID, ':')+1:]+" "+meta.Name)
	}
	slices.Sort(result)
	return result
}

func movie(id, name, tmdb, imdb string) map[string]any {
	return map[string]any{"stream_id": id, "name": name, "category_id": "1", "container_extension": "mkv", "tmdb": tmdb, "imdb": imdb}
}

// An administrator has an Xtream account's titles described in the
// background: those whose list gives a TMDB or IMDb id, LibraryRefreshPace
// apart, each named after the addon that described it. A title the addon
// does not have is counted apart from one it failed to describe, and the
// source keeps how each went: asked again, it asks nothing of those. The
// addon's descriptions are not kept, Health counts the requests as
// descriptions read, and the request is forgotten once done.
func TestIPTVTitlesAreDescribedInTheBackground(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(false))
	ctx := t.Context()
	a := newMetadataAddon(t, "metadata", map[string]string{"tt0000001": "Made Up One", "tmdb:9002": "Made Up Two"})
	a.failing["tt0000005"] = true
	e.installMetadata(addons.Shared(), a)
	source := e.addSource(addons.Shared(), movie("1", "Zeb Quest", "", "tt0000001"), movie("2", "BRAND | Orb", "9002", ""),
		movie("3", "Plain One", "", ""), movie("4", "Lumo Road", "", "tt0000004"), movie("5", "Quill Days", "", "tt0000005"))
	run := e.described(source)
	if run.State != RefreshDone || run.Titles != 4 || run.Done != 2 || run.NotFound != 1 || run.Failed != 1 {
		t.Errorf("the run: %+v", run)
	}
	if got := e.names(source); !slices.Equal(got, []string{"1 Made Up One", "2 Made Up Two", "3 Plain One", "4 Lumo Road", "5 Quill Days"}) {
		t.Errorf("names: %q", got)
	}
	if waits := e.paced.recorded(); len(waits) != 3 || slices.ContainsFunc(waits, func(d time.Duration) bool { return d != LibraryRefreshPace }) {
		t.Errorf("waits between titles: %v", waits)
	}
	if c, err := e.channels.Described(ctx, source); err != nil || c != (iptv.DescriptionCounts{Titles: 4, Described: 2, NotFound: 1, Failed: 1, NoID: 1}) {
		t.Errorf("counts: %+v %v", c, err)
	}
	var kept int
	if err := e.service.db.QueryRow(ctx, "SELECT count(*) FROM metas").Scan(&kept); err != nil || kept != 0 {
		t.Errorf("descriptions kept: %d %v", kept, err)
	}
	if health, ok := e.service.client.Health(a.url, false); !ok || health.Traffic.Hour.Requests[stremio.OriginDescriptions] != 4 {
		t.Errorf("requests by origin: %v %v", health.Traffic.Hour.Requests, ok)
	}
	if sources, err := e.channels.DescriptionSources(ctx); err != nil || len(sources) != 0 {
		t.Errorf("sources to describe once done: %v %v", sources, err)
	}
	asked := len(a.metaRequests())
	if run := e.described(source); run.State != RefreshDone || run.Titles != 0 || len(a.metaRequests()) != asked {
		t.Errorf("asked again: %+v, %d requests", run, len(a.metaRequests())-asked)
	}
}

// A description stopped by an administrator asks nothing more and is
// forgotten; one the server's stop ends goes on as the server starts
// again, with the titles left. A source with nothing left to describe is
// not described, and its request is forgotten.
func TestIPTVTitleDescriptionsStopAndGoOnAfterARestart(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(true))
	ctx := t.Context()
	a := newMetadataAddon(t, "metadata", map[string]string{"tt0000001": "Made Up One", "tt0000002": "Made Up Two", "tt0000003": "Made Up Three"})
	e.installMetadata(addons.Shared(), a)
	source := e.addSource(addons.Shared(), movie("1", "Zeb Quest", "", "tt0000001"), movie("2", "Orb Tale", "", "tt0000002"),
		movie("3", "Lumo Road", "", "tt0000003"))
	life, end := context.WithCancel(ctx)
	e.service.EndWith(life)
	if _, err := e.service.DescribeTitles(ctx, source); err != nil {
		t.Fatal(err)
	}
	<-e.paced.waiting
	if stopped, err := e.service.StopDescribingTitles(ctx, source); !stopped || err != nil {
		t.Fatalf("stopping: %v %v", stopped, err)
	}
	if run := e.runEnded(source); run.State != RefreshStopped || run.Done != 1 {
		t.Errorf("stopped: %+v", run)
	}
	if sources, err := e.channels.DescriptionSources(ctx); err != nil || len(sources) != 0 {
		t.Errorf("sources to describe once stopped: %v %v", sources, err)
	}
	if stopped, err := e.service.StopDescribingTitles(ctx, source); stopped || err != nil {
		t.Errorf("stopping again: %v %v", stopped, err)
	}

	if _, err := e.service.DescribeTitles(ctx, source); err != nil {
		t.Fatal(err)
	}
	// The server's last turn was taken: the first title waits for its own.
	<-e.paced.waiting
	e.paced.release <- struct{}{}
	<-e.paced.waiting
	end()
	if run := e.runEnded(source); run.State != RefreshStopped || run.Titles != 2 || run.Done != 1 {
		t.Errorf("ended with the server: %+v", run)
	}
	if sources, err := e.channels.DescriptionSources(ctx); err != nil || !slices.Equal(sources, []accounts.ID{source}) {
		t.Errorf("sources to describe as the server starts: %v %v", sources, err)
	}

	restarted := New(e.service.db, e.addons, e.service.client, slog.New(slog.NewTextHandler(io.Discard, nil)), e.users.Settings)
	restarted.UseIPTV(e.channels)
	restarted.titleDescriptions.wait = newPacer(false).wait
	if err := restarted.ResumeTitleDescriptions(ctx); err != nil {
		t.Fatal(err)
	}
	var run DescriptionRun
	eventually(t, "the description's end after the restart", func() bool {
		run = restarted.TitleDescriptions()[source]
		return run.State == RefreshDone
	})
	if run.Titles != 1 || run.Done != 1 {
		t.Errorf("after the restart: %+v", run)
	}
	if asked := a.metaRequests(); !slices.Equal(asked, []string{"tt0000001", "tt0000002", "tt0000003"}) {
		t.Errorf("asked %q", asked)
	}
	if err := e.channels.RequestDescriptions(ctx, source, true); err != nil {
		t.Fatal(err)
	}
	if err := restarted.ResumeTitleDescriptions(ctx); err != nil {
		t.Fatal(err)
	}
	if again := restarted.TitleDescriptions()[source]; again.Started != run.Started {
		t.Errorf("described again with nothing left: %+v", again)
	}
	if sources, err := e.channels.DescriptionSources(ctx); err != nil || len(sources) != 0 {
		t.Errorf("sources to describe with nothing left: %v %v", sources, err)
	}
}

// A server's source is described, and named, by the server's addons only;
// a user's own source by the addons that user uses, their own included.
func TestIPTVTitlesAreDescribedWithTheirSourcesAddons(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(false))
	server := newMetadataAddon(t, "server", map[string]string{"tt0000001": "Made Up One"})
	own := newMetadataAddon(t, "own", map[string]string{"tt0000001": "Own One", "tt0000002": "Own Two"})
	e.installMetadata(addons.Shared(), server)
	// (Users' addons on the local network, as the test's, are an
	// administrator's.)
	e.installMetadata(addons.Personal(e.admin.ID), own)
	movies := []map[string]any{movie("1", "Zeb Quest", "", "tt0000001"), movie("2", "Orb Tale", "", "tt0000002")}

	shared := e.addSource(addons.Shared(), movies...)
	if run := e.described(shared); run.Done != 1 || run.NotFound != 1 {
		t.Errorf("the server's source: %+v", run)
	}
	if got := e.names(shared); !slices.Equal(got, []string{"1 Made Up One", "2 Orb Tale"}) {
		t.Errorf("the server's source's names: %q", got)
	}
	if asked := own.metaRequests(); len(asked) != 0 {
		t.Errorf("a user's own addon was asked for the server's source: %q", asked)
	}

	mine := e.addSource(addons.Personal(e.admin.ID), movies...)
	if run := e.described(mine); run.Done != 2 {
		t.Errorf("the user's own source: %+v", run)
	}
	if got := e.names(mine); !slices.Equal(got, []string{"1 Made Up One", "2 Own Two"}) {
		t.Errorf("the user's own source's names: %q", got)
	}
	if asked := own.metaRequests(); !slices.Equal(asked, []string{"tt0000002"}) {
		t.Errorf("the user's own addon was asked %q", asked)
	}
}

// An addon that refuses a title for its rate is waited for as long as it
// asks, and its server gets no background request meanwhile; the title
// is then described.
func TestIPTVTitleDescriptionsWaitOutRateLimits(t *testing.T) {
	t.Parallel()
	clock := new(atomic.Pointer[time.Time])
	start := time.Now()
	clock.Store(&start)
	waits := &advancing{clock: clock}
	e := newDescribingEnv(t, newPacer(false))
	e.service.titleDescriptions.wait = waits.wait
	e.service.pace.now = func() time.Time { return *clock.Load() }
	e.service.titleTurns.now = e.service.pace.now
	a := newMetadataAddon(t, "metadata", map[string]string{"tt0000001": "Made Up One"})
	a.limited["tt0000001"] = true
	e.installMetadata(addons.Shared(), a)
	source := e.addSource(addons.Shared(), movie("1", "Zeb Quest", "", "tt0000001"))
	if run := e.described(source); run.Done != 1 || run.Failed != 0 {
		t.Errorf("the run: %+v", run)
	}
	if got := waits.recorded(); !slices.Equal(got, []time.Duration{7 * time.Second}) {
		t.Errorf("waits: %v", got)
	}
	if asked := a.metaRequests(); !slices.Equal(asked, []string{"tt0000001", "tt0000001"}) {
		t.Errorf("asked %q", asked)
	}
}

// A server's source is described by the server's addons that everyone
// uses only: one that Used by limits, installed first, is not asked, and
// the next one describes and names the title.
func TestIPTVTitlesAreNotDescribedByAddonsUsedByLimits(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(false))
	limited := newMetadataAddon(t, "limited", map[string]string{"tt0000001": "Limited One"})
	everyone := newMetadataAddon(t, "everyone", map[string]string{"tt0000001": "Made Up One"})
	e.installMetadata(addons.Shared(), limited)
	e.installMetadata(addons.Shared(), everyone)
	usedBy := addons.UsedBy{Listed: true, Users: []accounts.ID{e.member.ID}}
	if _, err := e.addons.SetUsedBy(t.Context(), e.installedID(addons.Shared(), "limited"), usedBy); err != nil {
		t.Fatal(err)
	}
	source := e.addSource(addons.Shared(), movie("1", "Zeb Quest", "", "tt0000001"))
	if run := e.described(source); run.Done != 1 {
		t.Errorf("the run: %+v", run)
	}
	if asked := limited.metaRequests(); len(asked) != 0 {
		t.Errorf("the limited addon was asked %q", asked)
	}
	if got := e.names(source); !slices.Equal(got, []string{"1 Made Up One"}) {
		t.Errorf("names: %q", got)
	}
}

// A title whose ids no addon serves is not found, and the next run asks
// nothing; once the addons change, it is described by the addon that
// serves them now. A title the addons answered they have no description
// of waits its 30 days.
func TestIPTVTitlesNoAddonServesAreDescribedOnceTheAddonsChange(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(false))
	a := newMetadataAddon(t, "metadata", map[string]string{"tt0000001": "Made Up One"})
	a.manifest.Resources[0].IDPrefixes = []string{"tt"}
	e.installMetadata(addons.Shared(), a)
	source := e.addSource(addons.Shared(), movie("1", "Zeb Quest", "", "tt0000001"), movie("2", "Orb Tale", "9002", ""),
		movie("3", "Lumo Road", "9003", ""), movie("4", "Quill Days", "", "tt0000004"))
	if run := e.described(source); run.Titles != 4 || run.Done != 1 || run.NotFound != 3 {
		t.Errorf("the run: %+v", run)
	}
	if c, err := e.channels.Described(t.Context(), source); err != nil || c.NotFound != 3 || c.Waiting != 0 {
		t.Errorf("counts: %+v %v", c, err)
	}
	if run := e.described(source); run.Titles != 0 {
		t.Errorf("described again: %+v", run)
	}
	if asked := a.metaRequests(); !slices.Equal(asked, []string{"tt0000001", "tt0000004"}) {
		t.Errorf("asked %q", asked)
	}

	// An IPTV source added serves no title.
	e.addSource(addons.Shared(), movie("1", "Lumo Road", "9003", ""))
	if n := e.waiting(source); n != 0 {
		t.Errorf("waiting once an IPTV source was added: %d", n)
	}
	both := newMetadataAddon(t, "both", map[string]string{"tmdb:9002": "Made Up Two", "tmdb:9003": "Made Up Three", "tt0000004": "Made Up Four"})
	e.installMetadata(addons.Shared(), both)
	if n := e.waiting(source); n != 2 {
		t.Errorf("waiting once an addon serves them: %d", n)
	}
	if run := e.described(source); run.Titles != 2 || run.Done != 2 {
		t.Errorf("the run once an addon serves them: %+v", run)
	}
	if asked := both.metaRequests(); !slices.Equal(asked, []string{"tmdb%3A9002", "tmdb%3A9003"}) {
		t.Errorf("the new addon was asked %q", asked)
	}
	if got := e.names(source); !slices.Equal(got, []string{"1 Made Up One", "2 Made Up Two", "3 Made Up Three", "4 Quill Days"}) {
		t.Errorf("names: %q", got)
	}
}

// A title no addon serves is described once an addon's manifest, read
// again, serves its ids.
func TestIPTVTitlesNoAddonServesAreDescribedOnceAManifestServesThem(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(false))
	a := newMetadataAddon(t, "metadata", map[string]string{"tmdb:9002": "Made Up Two"})
	a.manifest.Resources[0].IDPrefixes = []string{"tt"}
	e.installMetadata(addons.Shared(), a)
	source := e.addSource(addons.Shared(), movie("2", "Orb Tale", "9002", ""))
	if run := e.described(source); run.NotFound != 1 {
		t.Errorf("the run: %+v", run)
	}
	a.fakeAddon.mu.Lock()
	a.manifest.Resources[0].IDPrefixes = []string{"tt", "tmdb:"}
	a.fakeAddon.mu.Unlock()
	if _, _, err := e.addons.Refresh(t.Context(), addons.Shared(), e.installedID(addons.Shared(), "metadata"), false); err != nil {
		t.Fatal(err)
	}
	if n := e.waiting(source); n != 1 {
		t.Errorf("waiting once the manifest serves it: %d", n)
	}
	if run := e.described(source); run.Done != 1 {
		t.Errorf("the run once the manifest serves it: %+v", run)
	}
	if got := e.names(source); !slices.Equal(got, []string{"2 Made Up Two"}) {
		t.Errorf("names: %q", got)
	}
}

// Titles checked against the addons as a run read them, before an addon
// that serves them was installed during the run, stay due: the next run
// asks the new addon.
func TestIPTVTitlesCheckedBeforeAnAddonChangeStayDue(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(false))
	a := newMetadataAddon(t, "imdb", map[string]string{"tt0000001": "Made Up One"})
	a.manifest.Resources[0].IDPrefixes = []string{"tt"}
	e.installMetadata(addons.Shared(), a)
	source := e.addSource(addons.Shared(), movie("1", "Zeb Quest", "", "tt0000001"), movie("2", "Orb Tale", "9002", ""),
		movie("3", "Lumo Road", "9003", ""))
	gate, arrived := make(chan struct{}), make(chan struct{}, 1)
	a.mu.Lock()
	a.gate, a.arrived = gate, arrived
	a.mu.Unlock()
	opened := false
	defer func() {
		if !opened {
			close(gate)
		}
	}()
	if _, err := e.service.DescribeTitles(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	select {
	case <-arrived:
	case <-time.After(holdLimit):
		t.Fatal("title 1 never asked")
	}
	tmdb := newMetadataAddon(t, "tmdb", map[string]string{"tmdb:9002": "Made Up Two", "tmdb:9003": "Made Up Three"})
	e.installMetadata(addons.Shared(), tmdb)
	opened = true
	close(gate)
	if run := e.runEnded(source); run.Done != 1 || run.NotFound != 2 {
		t.Errorf("the run: %+v", run)
	}
	if n := e.waiting(source); n != 2 {
		t.Errorf("waiting once the run ended: %d", n)
	}
	if run := e.described(source); run.Done != 2 {
		t.Errorf("the next run: %+v", run)
	}
	if asked := tmdb.metaRequests(); !slices.Equal(asked, []string{"tmdb%3A9002", "tmdb%3A9003"}) {
		t.Errorf("the new addon was asked %q", asked)
	}
}

// A title that asks no addon takes no turn: a thousand titles no addon
// serves are described without a wait, and a library refresh beside them
// waits only between its own titles.
func TestTitlesThatAskNoAddonTakeNoTurn(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(false))
	e.service.refreshes.wait = e.paced.wait
	refreshed := newRefreshAddon("Before.")
	server := httptest.NewServer(refreshed)
	t.Cleanup(server.Close)
	if _, err := e.addons.Install(t.Context(), addons.Shared(), server.URL+"/manifest.json", false); err != nil {
		t.Fatal(err)
	}
	e.children(e.member, "Top", 0, 10)
	var movies []map[string]any
	for i := range 1000 {
		movies = append(movies, movie(strconv.Itoa(i+1), fmt.Sprintf("Zeb Quest %d", i+1), strconv.Itoa(9001+i), ""))
	}
	source := e.addSource(addons.Shared(), movies...)
	library := e.library(e.admin, "Top").ID
	if _, err := e.service.DescribeTitles(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	if _, err := e.service.RefreshLibrary(t.Context(), library); err != nil {
		t.Fatal(err)
	}
	var run DescriptionRun
	for deadline := time.Now().Add(time.Minute); ; time.Sleep(10 * time.Millisecond) {
		run = e.service.TitleDescriptions()[source]
		if run.State == RefreshDone && e.service.LibraryRefreshes()[library].State == RefreshDone {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("not ended: %+v, refresh %+v", run, e.service.LibraryRefreshes()[library])
		}
	}
	if run.Titles != 1000 || run.NotFound != 1000 {
		t.Errorf("the run: %+v", run)
	}
	if refresh := e.service.LibraryRefreshes()[library]; refresh.Titles != 10 || refresh.Done != 10 {
		t.Errorf("the refresh: %+v", refresh)
	}
	// The refresh's titles took the only turns.
	if waits := e.paced.recorded(); len(waits) != 9 {
		t.Errorf("%d waits between titles", len(waits))
	}
}

// A download that removes a title a run has passed, moving the others in
// the list, skips none of them.
func TestARunSkipsNoTitleADownloadMoves(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(true))
	e.service.titleDescriptions.batch = 1
	e.installMetadata(addons.Shared(), newMetadataAddon(t, "metadata",
		map[string]string{"tt0000001": "Made Up One", "tt0000005": "Made Up Five", "tt0000030": "Made Up Thirty"}))
	provider := newStudioXtream(t, movie("1", "Zeb Quest", "", "tt0000001"), movie("5", "Orb Tale", "", "tt0000005"),
		movie("30", "Lumo Road", "", "tt0000030"))
	source := e.addProvided(addons.Shared(), provider, iptv.OptionsPatch{})
	if _, err := e.service.DescribeTitles(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	<-e.paced.waiting
	provider.set(movie("5", "Orb Tale", "", "tt0000005"), movie("30", "Lumo Road", "", "tt0000030"))
	e.download(source)
	e.paced.release <- struct{}{}
	e.paced.releaseAll(t.Context())
	if run := e.runEnded(source); run.State != RefreshDone {
		t.Errorf("the run: %+v", run)
	}
	if n := e.waiting(source); n != 0 {
		t.Errorf("waiting once the run ended: %d", n)
	}
	if got := e.names(source); !slices.Equal(got, []string{"30 Made Up Thirty", "5 Made Up Five"}) {
		t.Errorf("names: %q", got)
	}
}

// A run asked for again by an administrator while the source's titles are
// described goes on after a restart, as any run asked for.
func TestADescriptionAskedForDuringARunGoesOnAfterARestart(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(true))
	ctx := t.Context()
	e.installMetadata(addons.Shared(), newMetadataAddon(t, "metadata",
		map[string]string{"tt0000001": "Made Up One", "tt0000002": "Made Up Two", "tt0000003": "Made Up Three"}))
	provider := newStudioXtream(t, movie("1", "Zeb Quest", "", "tt0000001"), movie("2", "Orb Tale", "", "tt0000002"))
	source := e.addProvided(addons.Shared(), provider, iptv.OptionsPatch{})
	life, end := context.WithCancel(ctx)
	e.service.EndWith(life)
	if _, err := e.service.DescribeTitles(ctx, source); err != nil {
		t.Fatal(err)
	}
	<-e.paced.waiting
	// The latest added is listed first: the run has passed it.
	newest := movie("3", "Lumo Road", "", "tt0000003")
	newest["added"] = "1767225600"
	provider.set(movie("1", "Zeb Quest", "", "tt0000001"), movie("2", "Orb Tale", "", "tt0000002"), newest)
	e.download(source)
	first, err := e.service.DescribeTitles(ctx, source)
	if err != nil {
		t.Fatal(err)
	}
	e.paced.release <- struct{}{}
	// The run asked for again waits its first title's turn.
	<-e.paced.waiting
	if again := e.service.TitleDescriptions()[source]; again.State != RefreshRunning || again.Started.Equal(first.Started) {
		t.Errorf("the run asked for again: %+v", again)
	}
	end()
	if run := e.runEnded(source); run.State != RefreshStopped {
		t.Errorf("ended with the server: %+v", run)
	}
	if sources, err := e.channels.DescriptionSources(ctx); err != nil || !slices.Equal(sources, []accounts.ID{source}) {
		t.Errorf("sources to describe as the server starts: %v %v", sources, err)
	}

	restarted := New(e.service.db, e.addons, e.service.client, slog.New(slog.NewTextHandler(io.Discard, nil)), e.users.Settings)
	restarted.UseIPTV(e.channels)
	restarted.titleDescriptions.wait = newPacer(false).wait
	if err := restarted.ResumeTitleDescriptions(ctx); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the description's end after the restart", func() bool {
		return restarted.TitleDescriptions()[source].State == RefreshDone
	})
	if got := e.names(source); !slices.Equal(got, []string{"1 Made Up One", "2 Made Up Two", "3 Made Up Three"}) {
		t.Errorf("names after the restart: %q", got)
	}
}

// A title the list gives another id during a run, after the run read it,
// keeps nothing of the old id: neither its name, nor how it went, nor
// the age rating and genres its record keeps. It is described again by
// its new id.
func TestIPTVTitlesWhoseIDsChangeDuringARunKeepNothingOfTheOldID(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(true))
	a := newMetadataAddon(t, "metadata", map[string]string{"tt0000001": "Made Up One", "tt0000002": "Made Up Two", "tt0000009": "Made Up Nine"})
	old := a.metas["movie/tt0000002"]
	old.Genres, old.Extras = stremio.Names{"Horror"}, &stremio.Extras{Certification: "R"}
	a.metas["movie/tt0000002"] = old
	e.installMetadata(addons.Shared(), a)
	provider := newStudioXtream(t, movie("1", "Zeb Quest", "", "tt0000001"), movie("2", "Orb Tale", "", "tt0000002"))
	source := e.addProvided(addons.Shared(), provider, iptv.OptionsPatch{})
	items := e.movieItems()
	if _, err := e.service.DescribeTitles(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	<-e.paced.waiting
	provider.set(movie("1", "Zeb Quest", "", "tt0000001"), movie("2", "Orb Tale", "", "tt0000009"))
	e.download(source)
	e.paced.release <- struct{}{}
	if run := e.runEnded(source); run.State != RefreshDone {
		t.Errorf("the run: %+v", run)
	}
	if got := e.names(source); !slices.Equal(got, []string{"1 Made Up One", "2 Orb Tale"}) {
		t.Errorf("names once the id changed: %q", got)
	}
	for _, item := range items {
		if item.Name != "Orb Tale" {
			continue
		}
		if r, err := e.service.load(t.Context(), item.ID); err != nil || r.Rating != nil || r.Genres != nil && slices.Contains(*r.Genres, "Horror") {
			t.Errorf("the record of the title whose id changed: rating %v, genres %v, %v", r.Rating, r.Genres, err)
		}
	}
	if n := e.waiting(source); n != 1 {
		t.Errorf("waiting once the id changed: %d", n)
	}
	e.paced.releaseAll(t.Context())
	if run := e.described(source); run.Done != 1 {
		t.Errorf("described by its new id: %+v", run)
	}
	if got := e.names(source); !slices.Equal(got, []string{"1 Made Up One", "2 Made Up Nine"}) {
		t.Errorf("names by the new id: %q", got)
	}
}

// A source asked for again while its titles are described, by its option
// turned on and a download bringing a title the run has passed, is
// described again once the run ends.
func TestADownloadDuringARunIsDescribedOnceItEnds(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(true))
	a := newMetadataAddon(t, "metadata", map[string]string{"tt0000001": "Made Up One", "tt0000002": "Made Up Two", "tt0000003": "Made Up Three"})
	e.installMetadata(addons.Shared(), a)
	provider := newStudioXtream(t, movie("1", "Zeb Quest", "", "tt0000001"), movie("2", "Orb Tale", "", "tt0000002"))
	source := e.addProvided(addons.Shared(), provider, iptv.OptionsPatch{})
	if _, err := e.service.DescribeTitles(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	<-e.paced.waiting
	// The latest added is listed first: the run has passed it.
	newest := movie("3", "Lumo Road", "", "tt0000003")
	newest["added"] = "1767225600"
	provider.set(movie("1", "Zeb Quest", "", "tt0000001"), movie("2", "Orb Tale", "", "tt0000002"), newest)
	on := true
	if err := e.channels.Update(t.Context(), addons.Shared(), source, iptv.Changes{Options: &iptv.OptionsPatch{DescribeAfterDownload: &on}}, false); err != nil {
		t.Fatal(err)
	}
	e.download(source)
	e.paced.release <- struct{}{}
	e.paced.releaseAll(t.Context())
	eventually(t, "the new title described", func() bool {
		return e.service.TitleDescriptions()[source].State == RefreshDone && e.waiting(source) == 0
	})
	if got := e.names(source); !slices.Equal(got, []string{"1 Made Up One", "2 Made Up Two", "3 Made Up Three"}) {
		t.Errorf("names: %q", got)
	}
}

// A source added to describe its titles after each download describes
// them at once: its titles are known.
func TestASourceAddedToDescribeItsTitlesDescribesThemAtOnce(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(false))
	e.installMetadata(addons.Shared(), newMetadataAddon(t, "metadata", map[string]string{"tt0000001": "Made Up One"}))
	on := true
	source := e.addProvided(addons.Shared(), newStudioXtream(t, movie("1", "Zeb Quest", "", "tt0000001")), iptv.OptionsPatch{DescribeAfterDownload: &on})
	if run := e.runEnded(source); run.State != RefreshDone || run.Done != 1 {
		t.Errorf("the run: %+v", run)
	}
	if got := e.names(source); !slices.Equal(got, []string{"1 Made Up One"}) {
		t.Errorf("names: %q", got)
	}
}

// A source whose titles are no longer described during a run ends it
// stopped, not failed, and its request is forgotten.
func TestARunEndsStoppedOnceItsSourceNoLongerDescribesItsTitles(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(true))
	e.installMetadata(addons.Shared(), newMetadataAddon(t, "metadata", map[string]string{"tt0000001": "Made Up One", "tt0000002": "Made Up Two"}))
	source := e.addSource(addons.Shared(), movie("1", "Zeb Quest", "", "tt0000001"), movie("2", "Orb Tale", "", "tt0000002"))
	if _, err := e.service.DescribeTitles(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	<-e.paced.waiting
	off := false
	if err := e.channels.Update(t.Context(), addons.Shared(), source, iptv.Changes{Options: &iptv.OptionsPatch{Enrichment: &off}}, false); err != nil {
		t.Fatal(err)
	}
	e.paced.release <- struct{}{}
	if run := e.runEnded(source); run.State != RefreshStopped || run.Done != 1 {
		t.Errorf("the run: %+v", run)
	}
	if sources, err := e.channels.DescriptionSources(t.Context()); err != nil || len(sources) != 0 {
		t.Errorf("sources to describe: %v %v", sources, err)
	}
	on := true
	if err := e.channels.Update(t.Context(), addons.Shared(), source, iptv.Changes{Options: &iptv.OptionsPatch{Enrichment: &on}}, false); err != nil {
		t.Fatal(err)
	}
	if sources, err := e.channels.DescriptionSources(t.Context()); err != nil || len(sources) != 0 {
		t.Errorf("sources to describe once enrichment is back: %v %v", sources, err)
	}
}

// A source turned off during a run ends it stopped at its next title,
// which asks nothing, and its request is forgotten.
func TestARunEndsStoppedOnceItsSourceIsTurnedOff(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(true))
	a := newMetadataAddon(t, "metadata", map[string]string{"tt0000001": "Made Up One", "tt0000002": "Made Up Two"})
	e.installMetadata(addons.Shared(), a)
	source := e.addSource(addons.Shared(), movie("1", "Zeb Quest", "", "tt0000001"), movie("2", "Orb Tale", "", "tt0000002"))
	if _, err := e.service.DescribeTitles(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	<-e.paced.waiting
	if _, err := e.addons.SetEnabled(t.Context(), addons.Shared(), source, false); err != nil {
		t.Fatal(err)
	}
	e.paced.release <- struct{}{}
	if run := e.runEnded(source); run.State != RefreshStopped || run.Done != 1 {
		t.Errorf("the run: %+v", run)
	}
	if asked := a.metaRequests(); !slices.Equal(asked, []string{"tt0000001"}) {
		t.Errorf("asked %q", asked)
	}
	if sources, err := e.channels.DescriptionSources(t.Context()); err != nil || len(sources) != 0 {
		t.Errorf("sources to describe: %v %v", sources, err)
	}
}

// A run reads the addons again for each batch of titles: an addon turned
// off meanwhile is no longer asked.
func TestARunNoLongerAsksAnAddonTurnedOff(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(true))
	e.service.titleDescriptions.batch = 1
	a := newMetadataAddon(t, "metadata", map[string]string{"tt0000001": "Made Up One", "tt0000002": "Made Up Two"})
	e.installMetadata(addons.Shared(), a)
	source := e.addSource(addons.Shared(), movie("1", "Zeb Quest", "", "tt0000001"), movie("2", "Orb Tale", "", "tt0000002"))
	if _, err := e.service.DescribeTitles(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	<-e.paced.waiting
	if _, err := e.addons.SetEnabled(t.Context(), addons.Shared(), e.installedID(addons.Shared(), "metadata"), false); err != nil {
		t.Fatal(err)
	}
	e.paced.release <- struct{}{}
	if run := e.runEnded(source); run.Done != 1 || run.NotFound != 1 {
		t.Errorf("the run: %+v", run)
	}
	if asked := a.metaRequests(); !slices.Equal(asked, []string{"tt0000001"}) {
		t.Errorf("asked %q", asked)
	}
}

// A run's requests are background work: an addon's server whose
// background requests pause after a refusal gets none until the pause
// ends, then the title is described.
func TestIPTVTitleDescriptionsWaitForTheAddonsPause(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(false))
	clock := newPaceClock()
	e.service.pace.now, e.service.pace.after = clock.Now, clock.after
	a := newMetadataAddon(t, "metadata", map[string]string{"tt0000001": "Made Up One"})
	e.installMetadata(addons.Shared(), a)
	source := e.addSource(addons.Shared(), movie("1", "Zeb Quest", "", "tt0000001"))
	e.service.pace.refused(stremio.HostOf(a.url), time.Minute)
	if _, err := e.service.DescribeTitles(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the title's request to wait for the pause", func() bool {
		_, timed := clock.first()
		return timed
	})
	if asked := a.metaRequests(); len(asked) != 0 {
		t.Errorf("asked during the pause: %q", asked)
	}
	clock.next(t)
	if run := e.runEnded(source); run.Done != 1 {
		t.Errorf("the run: %+v", run)
	}
	if asked := a.metaRequests(); !slices.Equal(asked, []string{"tt0000001"}) {
		t.Errorf("asked %q", asked)
	}
}

// A server's source keeps the age rating and genres the description of a
// title gives its record, as opening it does: parental control reads
// them.
func TestIPTVTitleDescriptionsKeepTheAgeRatingAndGenres(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(false))
	a := newMetadataAddon(t, "metadata", map[string]string{"tt0000001": "Made Up One"})
	described := a.metas["movie/tt0000001"]
	described.Genres, described.Extras = stremio.Names{"Drama"}, &stremio.Extras{Certification: "PG-13"}
	a.metas["movie/tt0000001"] = described
	e.installMetadata(addons.Shared(), a)
	source := e.addSource(addons.Shared(), movie("1", "Zeb Quest", "", "tt0000001"))
	items := e.movieItems()
	if len(items) != 1 {
		t.Fatalf("listing: %d titles", len(items))
	}
	if run := e.described(source); run.Done != 1 {
		t.Errorf("the run: %+v", run)
	}
	r, err := e.service.load(t.Context(), items[0].ID)
	if err != nil || r.Rating == nil || *r.Rating != "PG-13" || r.Genres == nil || !slices.Contains(*r.Genres, "Drama") {
		t.Errorf("record: rating %v, genres %v, %v", r.Rating, r.Genres, err)
	}
}

// movieItems lists the titles of the movies library, which gives them
// records.
func (e describingEnv) movieItems() []Item {
	e.t.Helper()
	libraries, err := e.service.Libraries(e.t.Context(), e.admin)
	if err != nil {
		e.t.Fatal(err)
	}
	var box accounts.ID
	for _, l := range libraries {
		if l.CollectionType == "movies" {
			box = l.ID
		}
	}
	page, err := e.service.Children(e.t.Context(), e.admin, box, 0, 10, "")
	if err != nil {
		e.t.Fatal(err)
	}
	return page.Items
}

// A source's descriptions and a library refresh running at once share
// one pace: no two of their titles are asked for less than
// LibraryRefreshPace apart, whichever run asks.
func TestDescriptionsAndARefreshShareOnePace(t *testing.T) {
	t.Parallel()
	e := newDescribingEnv(t, newPacer(true))
	clock := &heldClock{at: time.Now(), held: e.paced}
	e.service.titleDescriptions.wait, e.service.refreshes.wait, e.service.titleTurns.now = clock.wait, clock.wait, clock.now
	names := map[string]string{}
	var movies []map[string]any
	for i := range 30 {
		id := fmt.Sprintf("tt%07d", 9000001+i)
		names[id] = fmt.Sprintf("Made Up %d", i+1)
		movies = append(movies, movie(strconv.Itoa(i+1), fmt.Sprintf("Zeb Quest %d", i+1), "", id))
	}
	a := newMetadataAddon(t, "metadata", names)
	e.installMetadata(addons.Shared(), a)
	refreshed := newRefreshAddon("Before.")
	server := httptest.NewServer(refreshed)
	t.Cleanup(server.Close)
	if _, err := e.addons.Install(t.Context(), addons.Shared(), server.URL+"/manifest.json", false); err != nil {
		t.Fatal(err)
	}
	e.children(e.member, "Top", 0, 10)
	source := e.addSource(addons.Shared(), movies...)
	asked := func() int {
		refreshed.mu.Lock()
		defer refreshed.mu.Unlock()
		n := len(a.metaRequests())
		for _, request := range refreshed.requests {
			if strings.HasPrefix(request, "meta/") {
				n++
			}
		}
		return n
	}
	// Each title asked for is stamped with the clock once seen: the clock
	// moves only as a wait is released, and the test waits for a title
	// asked for before it releases the next wait.
	var stamps []time.Time
	stamp := func() {
		for n := asked(); len(stamps) < n; {
			stamps = append(stamps, clock.now())
		}
	}
	if _, err := e.service.DescribeTitles(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	<-e.paced.waiting
	library := e.library(e.admin, "Top").ID
	if _, err := e.service.RefreshLibrary(t.Context(), library); err != nil {
		t.Fatal(err)
	}
	for e.service.LibraryRefreshes()[library].State != RefreshDone {
		stamp()
		select {
		case e.paced.release <- struct{}{}:
		case <-time.After(holdLimit):
			t.Fatalf("no turn taken: refresh %+v", e.service.LibraryRefreshes()[library])
		}
		before := len(stamps)
		eventually(t, "a title asked for", func() bool { return asked() > before })
	}
	stamp()
	if stopped, err := e.service.StopDescribingTitles(t.Context(), source); !stopped || err != nil {
		t.Errorf("stopping: %v %v", stopped, err)
	}
	if refresh := e.service.LibraryRefreshes()[library]; refresh.Done != 10 {
		t.Errorf("the refresh: %+v", refresh)
	}
	for i := 1; i < len(stamps); i++ {
		if gap := stamps[i].Sub(stamps[i-1]); gap < LibraryRefreshPace {
			t.Errorf("titles %d and %d asked for %v apart", i, i+1, gap)
		}
	}
}

// heldClock is the clock of runs whose waits held holds, each moving it
// on by its length once released.
type heldClock struct {
	mu   sync.Mutex
	at   time.Time
	held *pacer
}

func (c *heldClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *heldClock) wait(ctx context.Context, d time.Duration) error {
	if err := c.held.wait(ctx, d); err != nil {
		return err
	}
	c.mu.Lock()
	c.at = c.at.Add(d)
	c.mu.Unlock()
	return nil
}

// advancing records the waits of a run, each moving clock on by its
// length.
type advancing struct {
	clock *atomic.Pointer[time.Time]
	mu    sync.Mutex
	waits []time.Duration
}

func (a *advancing) wait(ctx context.Context, d time.Duration) error {
	a.mu.Lock()
	a.waits = append(a.waits, d)
	a.mu.Unlock()
	next := a.clock.Load().Add(d)
	a.clock.Store(&next)
	return ctx.Err()
}

func (a *advancing) recorded() []time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.waits)
}
