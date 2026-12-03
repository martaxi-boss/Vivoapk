package admin

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/stremio"
)

// fakeHost is a server of addons, each under a path of its own, which
// answers each addon's manifest with the status set for it and notes when
// each was asked. One made slow answers after its delay, counting its
// answers under way in busy.
type fakeHost struct {
	server *httptest.Server
	mu     sync.Mutex
	status map[string]int
	asked  map[string][]time.Time
	delay  time.Duration
	busy   *busyCount
}

// busyCount counts the answers under way of several hosts, and the most
// that were at once.
type busyCount struct {
	mu        sync.Mutex
	now, most int
}

func (b *busyCount) add(n int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.now += n
	b.most = max(b.most, b.now)
}

func newFakeHost(t *testing.T) *fakeHost {
	t.Helper()
	f := &fakeHost{status: map[string]int{}, asked: map[string][]time.Time{}}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")[0]
		f.mu.Lock()
		f.asked[name] = append(f.asked[name], time.Now())
		status, delay, busy := f.status[name], f.delay, f.busy
		f.mu.Unlock()
		if busy != nil {
			busy.add(1)
			time.Sleep(delay)
			busy.add(-1)
		}
		if status != 0 {
			w.WriteHeader(status)
			return
		}
		_, _ = w.Write([]byte(`{"id": "` + name + `", "name": "` + name + `", "version": "1.0.0", "resources": ["catalog"],
			"catalogs": [{"type": "movie", "id": "top", "name": "Top"}]}`))
	}))
	t.Cleanup(f.server.Close)
	return f
}

// slow has f answer after delay, counted in busy.
func (f *fakeHost) slow(delay time.Duration, busy *busyCount) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delay, f.busy = delay, busy
}

func (f *fakeHost) manifest(name string) string { return f.server.URL + "/" + name + "/manifest.json" }

func (f *fakeHost) answer(name string, status int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status[name] = status
}

// times tells when name was asked since forget.
func (f *fakeHost) times(name string) []time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]time.Time(nil), f.asked[name]...)
}

func (f *fakeHost) forget() {
	f.mu.Lock()
	defer f.mu.Unlock()
	clear(f.asked)
}

type checkAllAPI struct {
	addonProblemsAPI
	one, other *fakeHost
}

// newCheckAllAPI serves the admin API whose Check all checks a server's
// addons gap apart, and starts checks for bound; configure, if any,
// completes its options.
func newCheckAllAPI(t *testing.T, gap, bound time.Duration, configure ...func(*Options)) checkAllAPI {
	t.Helper()
	c := checkAllAPI{one: newFakeHost(t), other: newFakeHost(t)}
	c.addonProblemsAPI = newAddonProblemsAPI(t, append([]func(*Options){func(o *Options) {
		o.checkAllGap, o.checkAllTime = gap, bound
	}}, configure...)...)
	return c
}

func (c checkAllAPI) install(t *testing.T, scope addons.Scope, manifest string) addons.Addon {
	t.Helper()
	addon, err := c.sources.Install(t.Context(), scope, manifest, false)
	if err != nil {
		t.Fatal(err)
	}
	return addon
}

// run starts a Check all and waits for its end.
func (c checkAllAPI) run(t *testing.T) checkAllJSON {
	t.Helper()
	var state checkAllJSON
	if status := c.admin.raw(http.MethodPost, "/health/addons/check-all", "", &state); status != http.StatusOK {
		t.Fatalf("check all: %d", status)
	}
	// A run with nothing to wait for can end before the POST's answer is
	// written, so the answer may already show it ended.
	if state.StartedAt == nil || (!state.Running && state.FinishedAt == nil) {
		t.Errorf("a Check all started: %+v", state)
	}
	for deadline := time.Now().Add(20 * time.Second); state.Running; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("Check all still running: %+v", state)
		}
		if status := c.admin.raw(http.MethodGet, "/health/addons/check-all", "", &state); status != http.StatusOK {
			t.Fatalf("check all state: %d", status)
		}
	}
	if state.FinishedAt == nil {
		t.Errorf("a Check all ended: %+v", state)
	}
	return state
}

func rowOf(state checkAllJSON, id addons.Addon) checkAllAddonJSON {
	for _, row := range state.Addons {
		if row.ID == id.ID.String() {
			return row
		}
	}
	return checkAllAddonJSON{}
}

// Check all asks each address once for all its copies, the servers at
// once, and a server's addons one at a time, the gap apart.
func TestCheckAllAsksEachAddressOnceAndAServersAddonsInTurn(t *testing.T) {
	t.Parallel()
	const gap = 300 * time.Millisecond
	c := newCheckAllAPI(t, gap, time.Minute)
	users, err := c.store.Users(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	first := c.install(t, addons.Shared(), c.one.manifest("first"))
	copied := c.install(t, addons.Personal(users[0].ID), c.one.manifest("first"))
	second := c.install(t, addons.Shared(), c.one.manifest("second"))
	elsewhere := c.install(t, addons.Shared(), c.other.manifest("elsewhere"))
	c.one.forget()
	c.other.forget()

	state := c.run(t)
	if state.Total != 3 || state.Checked != 3 || len(state.Addons) != 4 {
		t.Errorf("the run: %+v", state)
	}
	for _, addon := range []addons.Addon{first, copied, second, elsewhere} {
		if row := rowOf(state, addon); row.State != checkChecked || row.Reason != "" {
			t.Errorf("%s: %+v", addon.ManifestURL, row)
		}
	}
	firstAsked, secondAsked, elsewhereAsked := c.one.times("first"), c.one.times("second"), c.other.times("elsewhere")
	if len(firstAsked) != 1 || len(secondAsked) != 1 || len(elsewhereAsked) != 1 {
		t.Fatalf("asked: %d, %d, %d", len(firstAsked), len(secondAsked), len(elsewhereAsked))
	}
	if apart := secondAsked[0].Sub(firstAsked[0]); apart < gap {
		t.Errorf("a server's addons asked %v apart", apart)
	}
	if apart := elsewhereAsked[0].Sub(firstAsked[0]).Abs(); apart >= gap {
		t.Errorf("two servers asked %v apart", apart)
	}
	var health healthJSON
	c.admin.raw(http.MethodGet, "/health", "", &health)
	for _, addon := range health.Addons {
		if addon.LastSuccessAt == nil || addon.Failure != "" {
			t.Errorf("health after Check all: %+v", addon)
		}
	}
}

// Check all leaves an addon checked by hand less than a minute ago, and
// the addons of a server that asked to wait, saying so on their rows.
func TestCheckAllLeavesWhatWasCheckedAndServersThatWait(t *testing.T) {
	t.Parallel()
	c := newCheckAllAPI(t, time.Millisecond, time.Minute)
	checked := c.install(t, addons.Shared(), c.one.manifest("checked"))
	asked := c.install(t, addons.Shared(), c.one.manifest("asked"))
	waiting := c.install(t, addons.Shared(), c.other.manifest("waiting"))
	if status := c.admin.raw(http.MethodPost, "/health/addons/"+checked.ID.String()+"/check", "", nil); status != http.StatusOK {
		t.Fatalf("check: %d", status)
	}
	until := time.Now().Add(time.Minute).Truncate(time.Second)
	c.client.CatalogsWait(waiting.ManifestURL, until)
	c.one.forget()
	c.other.forget()

	state := c.run(t)
	if state.Total != 1 || state.Checked != 1 {
		t.Errorf("the run: %+v", state)
	}
	if row := rowOf(state, checked); row.State != checkSkipped || row.Reason != skipCheckedLately {
		t.Errorf("an addon checked by hand: %+v", row)
	}
	if row := rowOf(state, waiting); row.State != checkSkipped || row.Reason != skipServerWaits || row.Until == nil || !row.Until.Equal(until) {
		t.Errorf("an addon whose server waits: %+v", row)
	}
	if row := rowOf(state, asked); row.State != checkChecked {
		t.Errorf("the addon checked: %+v", row)
	}
	if len(c.one.times("checked")) != 0 || len(c.other.times("waiting")) != 0 || len(c.one.times("asked")) != 1 {
		t.Errorf("asked: %d, %d, %d", len(c.one.times("checked")), len(c.other.times("waiting")), len(c.one.times("asked")))
	}
	// What Check all checked is not checked again by hand within the
	// minute.
	if status := c.admin.raw(http.MethodPost, "/health/addons/"+asked.ID.String()+"/check", "", nil); status != http.StatusTooManyRequests {
		t.Errorf("a check right after Check all: %d", status)
	}
}

// A refusal for its rate during Check all is told at a second failure in
// a row, as any request's: the addons a server serves may be refused
// together. Any other failure of Check all is told at once.
func TestCheckAllTellsARefusalForItsRateAtTheSecondInARow(t *testing.T) {
	t.Parallel()
	c := newCheckAllAPI(t, time.Millisecond, time.Minute)
	limited := c.install(t, addons.Shared(), c.one.manifest("limited"))
	refusing := c.install(t, addons.Shared(), c.other.manifest("refusing"))
	c.one.answer("limited", http.StatusTooManyRequests)
	c.other.answer("refusing", http.StatusForbidden)

	c.run(t)
	got := c.problems(t)
	if len(got) != 1 || got[0].Key != "addon:"+refusing.ID.String() || got[0].Failure != stremio.FailureHTTPError {
		t.Errorf("after Check all:\n%+v", got)
	}
	var health healthJSON
	c.admin.raw(http.MethodGet, "/health", "", &health)
	for _, addon := range health.Addons {
		if addon.ID == limited.ID.String() && (addon.Failure != stremio.FailureRateLimited || addon.ByHand || addon.FailuresInRow != 1) {
			t.Errorf("the addon refused for its rate: %+v", addon)
		}
	}
}

// Check all starts no check past its time: the addons left are told
// unchecked, and not asked.
func TestCheckAllStartsNoCheckPastItsTime(t *testing.T) {
	t.Parallel()
	c := newCheckAllAPI(t, 300*time.Millisecond, 100*time.Millisecond)
	first := c.install(t, addons.Shared(), c.one.manifest("first"))
	late := c.install(t, addons.Shared(), c.one.manifest("late"))
	c.one.forget()

	state := c.run(t)
	if state.Total != 2 || state.Checked != 1 {
		t.Errorf("the run: %+v", state)
	}
	if row := rowOf(state, first); row.State != checkChecked {
		t.Errorf("the first addon: %+v", row)
	}
	if row := rowOf(state, late); row.State != checkSkipped || row.Reason != skipOutOfTime {
		t.Errorf("the addon past the time: %+v", row)
	}
	if len(c.one.times("late")) != 0 {
		t.Error("the addon past the time was asked")
	}
}

// Check all checks at most checkAllHosts servers at once.
func TestCheckAllChecksFourServersAtOnce(t *testing.T) {
	t.Parallel()
	c := newCheckAllAPI(t, time.Millisecond, time.Minute)
	busy := &busyCount{}
	const servers = 7
	for i := range servers {
		host := newFakeHost(t)
		c.install(t, addons.Shared(), host.manifest(fmt.Sprint("addon", i)))
		host.slow(300*time.Millisecond, busy)
	}
	state := c.run(t)
	if state.Total != servers || state.Checked != servers {
		t.Errorf("the run: %+v", state)
	}
	busy.mu.Lock()
	defer busy.mu.Unlock()
	if busy.most != checkAllHosts {
		t.Errorf("%d servers checked at once, want %d", busy.most, checkAllHosts)
	}
}

// Check all leaves the addons of a server whose background requests pause
// as it refused one for its rate, and says until when; a pause for
// requests for streams left unanswered is no wait the server asked for.
func TestCheckAllLeavesTheAddonsOfAServerThatRefusedBackgroundWork(t *testing.T) {
	t.Parallel()
	var pauses sync.Map
	c := newCheckAllAPI(t, time.Millisecond, time.Minute, func(o *Options) {
		o.Health.BackgroundPause = func(addon addons.Addon) (time.Time, string, bool) {
			pause, ok := pauses.Load(addon.ID)
			if !ok {
				return time.Time{}, "", false
			}
			p := pause.([2]any)
			return p[0].(time.Time), p[1].(string), true
		}
	})
	refusing := c.install(t, addons.Shared(), c.one.manifest("refusing"))
	slow := c.install(t, addons.Shared(), c.other.manifest("slow"))
	until := time.Now().Add(time.Minute).Truncate(time.Second)
	pauses.Store(refusing.ID, [2]any{until, stremio.FailureRateLimited})
	pauses.Store(slow.ID, [2]any{until, stremio.FailureTimeout})
	c.one.forget()
	c.other.forget()

	state := c.run(t)
	if row := rowOf(state, refusing); row.State != checkSkipped || row.Reason != skipServerWaits || row.Until == nil || !row.Until.Equal(until) {
		t.Errorf("the addon of a server that refused background work: %+v", row)
	}
	if row := rowOf(state, slow); row.State != checkChecked {
		t.Errorf("the addon of a server paused for its timeouts: %+v", row)
	}
	if len(c.one.times("refusing")) != 0 || len(c.other.times("slow")) != 1 {
		t.Errorf("asked: %d, %d", len(c.one.times("refusing")), len(c.other.times("slow")))
	}
}
