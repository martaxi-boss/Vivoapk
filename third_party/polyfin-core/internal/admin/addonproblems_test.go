package admin

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/notifications"
	"github.com/moodiness/polyfin/internal/stremio"
)

// addonProblemsAPI serves the admin API over an addon on the local
// network that answers every request with status, OK at first, and the
// stremio client its requests are recorded by. pauses holds, by addon,
// when the pause of its server's background requests for its timeouts
// ends.
type addonProblemsAPI struct {
	testAPI
	admin    browser
	options  *Options
	pool     *pgxpool.Pool
	sources  *addons.Store
	client   *stremio.Client
	manifest string
	status   *atomic.Int32
	pauses   *sync.Map
}

// newAddonProblemsAPI serves the admin API with Health's addons;
// configure, if any, completes its options.
func newAddonProblemsAPI(t *testing.T, configure ...func(*Options)) addonProblemsAPI {
	t.Helper()
	status := new(atomic.Int32)
	status.Store(http.StatusOK)
	addon := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(int(status.Load()))
		_, _ = w.Write([]byte(`{"id": "local", "name": "Local", "version": "1.0.0", "resources": ["catalog"],
			"catalogs": [{"type": "movie", "id": "top", "name": "Top"}], "metas": []}`))
	}))
	t.Cleanup(addon.Close)
	a := addonProblemsAPI{manifest: addon.URL + "/manifest.json", status: status, pauses: &sync.Map{}}
	a.testAPI = newTestAPI(t, 10, func(o *Options, deps testDeps) {
		o.Health = HealthSources{Addons: deps.client, StreamsTimingOut: func(addon addons.Addon) (time.Time, bool) {
			until, ok := a.pauses.Load(addon.ID)
			if !ok {
				return time.Time{}, false
			}
			return until.(time.Time), true
		}}
		a.options, a.pool, a.sources, a.client = o, deps.pool, deps.addons, deps.client
		for _, c := range configure {
			c(o)
		}
	})
	a.admin = a.signedIn("root", true)
	return a
}

// ask has the addon asked for a catalog page times times, confined to
// public addresses or not, answering status.
func (a addonProblemsAPI) ask(t *testing.T, status int, confined bool, times int) {
	t.Helper()
	a.status.Store(int32(status))
	for range times {
		_, _ = a.client.Catalog(t.Context(), a.manifest, "movie", "top", nil, confined)
	}
}

// problems are the addon problems System › Health shows.
func (a addonProblemsAPI) problems(t *testing.T) []healthProblemJSON {
	t.Helper()
	var answer struct {
		Problems []healthProblemJSON `json:"problems"`
	}
	if status := a.admin.raw(http.MethodGet, "/health/problems?language=en", "", &answer); status != http.StatusOK {
		t.Fatalf("problems: %d", status)
	}
	return slices.DeleteFunc(answer.Problems, func(p healthProblemJSON) bool { return p.Code != problemAddon })
}

// told are the addon problems notifications tell.
func (a addonProblemsAPI) told(t *testing.T) []notifications.Problem {
	t.Helper()
	told, err := HealthProblems(*a.options)(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(told, func(p notifications.Problem) bool { return p.Page != "/system/health#addons" })
}

// An addon is told failing once two requests in a row failed, or a check
// by hand did: a single failure, which the next request may follow with
// an answer, is not, neither on System › Health nor to notifications. The
// next success clears it, and it goes an hour after the last failure when
// nothing was asked since, whatever the addon's tile says; the next
// failure tells it again.
func TestAnAddonIsToldFailingAfterTwoFailuresInARow(t *testing.T) {
	t.Parallel()
	a := newAddonProblemsAPI(t)
	addon, err := a.sources.Install(t.Context(), addons.Shared(), a.manifest, false)
	if err != nil {
		t.Fatal(err)
	}
	failing := func(failure string) []healthProblemJSON {
		return []healthProblemJSON{{Key: "addon:" + addon.ID.String(), Code: problemAddon, Tone: notifications.SeverityWarning,
			To: "/system/health#addons", Name: "Local", Failure: failure}}
	}
	expect := func(when string, want []healthProblemJSON) {
		t.Helper()
		if got := a.problems(t); !reflect.DeepEqual(got, want) && (len(got) != 0 || len(want) != 0) {
			t.Errorf("%s:\n%+v\nwant\n%+v", when, got, want)
		}
	}

	a.ask(t, http.StatusForbidden, false, 1)
	expect("after one failure", nil)
	if got := a.told(t); len(got) != 0 {
		t.Errorf("told after one failure: %+v", got)
	}
	a.ask(t, http.StatusForbidden, false, 1)
	expect("after two failures in a row", failing(stremio.FailureHTTPError))
	wantTold := []notifications.Problem{{Key: "addon:" + addon.ID.String(), Severity: notifications.SeverityWarning,
		Text: "Local: refused the request", Page: "/system/health#addons"}}
	if got := a.told(t); !slices.Equal(got, wantTold) {
		t.Errorf("told after two failures in a row:\n%+v\nwant\n%+v", got, wantTold)
	}
	a.ask(t, http.StatusOK, false, 1)
	expect("after a success", nil)

	// A check by hand that fails is told at once.
	a.status.Store(http.StatusForbidden)
	if status := a.admin.raw(http.MethodPost, "/health/addons/"+addon.ID.String()+"/check", "", nil); status != http.StatusOK {
		t.Fatalf("check: %d", status)
	}
	expect("after a failed check", failing(stremio.FailureHTTPError))
	a.ask(t, http.StatusOK, false, 1)
	a.ask(t, http.StatusBadGateway, false, 1)
	expect("after one failure that followed a success", nil)
	a.ask(t, http.StatusBadGateway, false, 1)
	expect("after two server errors", failing(stremio.FailureServerError))

	// An hour after the last failure, nothing asked since, it goes; the
	// addon's tile still tells its failure, and notifications keep it, as
	// nothing went through since it was told.
	health, _ := a.client.Health(a.manifest, false)
	a.clock.Store(new(health.LastFailure.Add(failureTold + time.Minute)))
	expect("an hour after the last failure", nil)
	heldTold := []notifications.Problem{{Key: "addon:" + addon.ID.String(), Severity: notifications.SeverityWarning,
		Text: "Local: answered with a server error", Page: "/system/health#addons"}}
	if got := a.told(t); !slices.Equal(got, heldTold) {
		t.Errorf("told an hour after the last failure:\n%+v\nwant\n%+v", got, heldTold)
	}
	// The tile tells the run of two an hour old, which the admin app no
	// longer shows failing, as Health's problems do.
	var tile healthJSON
	a.admin.raw(http.MethodGet, "/health", "", &tile)
	if len(tile.Addons) != 1 || tile.Addons[0].Failure != stremio.FailureServerError || tile.Addons[0].FailuresInRow != 2 ||
		tile.Addons[0].ByHand || tile.Addons[0].LastFailureAt == nil || !tile.Addons[0].LastFailureAt.Equal(health.LastFailure) {
		t.Errorf("the tile an hour after: %+v", tile.Addons)
	}
	a.ask(t, http.StatusBadGateway, false, 1)
	a.clock.Store(new(time.Now()))
	expect("after the next failure, within the hour of the last", failing(stremio.FailureServerError))
	a.ask(t, http.StatusOK, false, 1)
	if got := a.told(t); len(got) != 0 {
		t.Errorf("told after a success: %+v", got)
	}
}

// The tile and the rows of Health's addons tell the failures in a row of
// an addon and whether a check by hand failed, so that the admin app
// shows an addon failing by Health's problems' rule: a single failure is
// an addon answering, with when it failed.
func TestTheAddonsTileTellsTheFailuresInARow(t *testing.T) {
	t.Parallel()
	a := newAddonProblemsAPI(t)
	addon, err := a.sources.Install(t.Context(), addons.Shared(), a.manifest, false)
	if err != nil {
		t.Fatal(err)
	}
	tile := func(when string, failure string, inRow int, byHand bool) {
		t.Helper()
		var health healthJSON
		a.admin.raw(http.MethodGet, "/health", "", &health)
		if len(health.Addons) != 1 || health.Addons[0].Failure != failure || health.Addons[0].FailuresInRow != inRow ||
			health.Addons[0].ByHand != byHand {
			t.Errorf("%s: %+v", when, health.Addons)
		}
	}
	a.ask(t, http.StatusForbidden, false, 1)
	tile("after one failure", stremio.FailureHTTPError, 1, false)
	a.ask(t, http.StatusForbidden, false, 1)
	tile("after two failures", stremio.FailureHTTPError, 2, false)
	a.ask(t, http.StatusOK, false, 1)
	tile("after a success", "", 0, false)
	a.status.Store(http.StatusBadGateway)
	if status := a.admin.raw(http.MethodPost, "/health/addons/"+addon.ID.String()+"/check", "", nil); status != http.StatusOK {
		t.Fatalf("check: %d", status)
	}
	tile("after a failed check", stremio.FailureServerError, 1, true)
}

// While the wait an addon's server asked for runs, the addon refused is
// told, and the other addons of that server are not: they wait, as their
// details tell, and keep their own state, which background work's
// refusals for the rate leave as it was.
func TestAWaitTellsTheAddonRefusedAlone(t *testing.T) {
	t.Parallel()
	a := newAddonProblemsAPI(t)
	refused, err := a.sources.Install(t.Context(), addons.Shared(), a.manifest, false)
	if err != nil {
		t.Fatal(err)
	}
	sibling := strings.TrimSuffix(a.manifest, "/manifest.json") + "/sibling/manifest.json"
	if _, err := a.sources.Install(t.Context(), addons.Shared(), sibling, false); err != nil {
		t.Fatal(err)
	}
	a.ask(t, http.StatusTooManyRequests, false, 1)
	a.status.Store(http.StatusTooManyRequests)
	_, _ = a.client.Catalog(stremio.InBackground(t.Context()), sibling, "movie", "top", nil, false)
	until := time.Now().Add(time.Minute)
	a.client.CatalogsWait(a.manifest, until)
	want := []healthProblemJSON{{Key: "addon:" + refused.ID.String(), Code: problemAddon, Tone: notifications.SeverityWarning,
		To: "/system/health#addons", Name: "Local", Failure: stremio.FailureRateLimited}}
	if got := a.problems(t); !reflect.DeepEqual(got, want) {
		t.Errorf("during the wait:\n%+v\nwant\n%+v", got, want)
	}
	var health healthJSON
	a.admin.raw(http.MethodGet, "/health", "", &health)
	if len(health.Addons) != 2 {
		t.Fatalf("addons: %+v", health.Addons)
	}
	for _, addon := range health.Addons {
		wantFailure := ""
		if addon.ID == refused.ID.String() {
			wantFailure = stremio.FailureRateLimited
		}
		if addon.Failure != wantFailure || addon.CatalogsWaitUntil == nil || !addon.CatalogsWaitUntil.Equal(until) {
			t.Errorf("%s during the wait: %+v", addon.ID, addon)
		}
	}
}

// While its server's wait runs, an addon whose last request failed
// otherwise than for its rate is told by the rule of any failure: not at
// the first, at the second in a row.
func TestAWaitTellsNoOtherFailureAtOnce(t *testing.T) {
	t.Parallel()
	a := newAddonProblemsAPI(t)
	addon, err := a.sources.Install(t.Context(), addons.Shared(), a.manifest, false)
	if err != nil {
		t.Fatal(err)
	}
	a.client.CatalogsWait(a.manifest, time.Now().Add(time.Minute))
	a.ask(t, http.StatusForbidden, false, 1)
	if got := a.problems(t); len(got) != 0 {
		t.Errorf("one refusal during the wait: %+v", got)
	}
	a.ask(t, http.StatusForbidden, false, 1)
	want := []healthProblemJSON{{Key: "addon:" + addon.ID.String(), Code: problemAddon, Tone: notifications.SeverityWarning,
		To: "/system/health#addons", Name: "Local", Failure: stremio.FailureHTTPError}}
	if got := a.problems(t); !reflect.DeepEqual(got, want) {
		t.Errorf("two refusals during the wait:\n%+v\nwant\n%+v", got, want)
	}
}

// Notifications tell an addon found once, and solved once a request goes
// through: an hour after its last failure, Health no longer shows it, but
// as nothing went through since, notifications neither tell it solved nor
// found again when its next failures show it again.
func TestNotificationsKeepAnAddonFailingPastTheHour(t *testing.T) {
	t.Parallel()
	a := newAddonProblemsAPI(t)
	addon, err := a.sources.Install(t.Context(), addons.Shared(), a.manifest, false)
	if err != nil {
		t.Fatal(err)
	}
	key := "addon:" + addon.ID.String()
	service := notifications.New(notifications.Options{DB: a.pool, Accounts: a.store, Problems: HealthProblems(*a.options),
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	t.Cleanup(service.Close)
	// check runs the notifications' health checks times times, and tells
	// how often the addon was told found, and whether it is told and kept.
	check := func(when string, times, wantFound int, wantKept bool) {
		t.Helper()
		for range times {
			service.CheckHealth(t.Context())
		}
		var found int
		var kept bool
		if err := a.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM notification_health_found WHERE key = $1),
			EXISTS (SELECT FROM notification_health WHERE key = $1 AND announced)`, key).Scan(&found, &kept); err != nil {
			t.Fatal(err)
		}
		if found != wantFound || kept != wantKept {
			t.Errorf("%s: found %d times, kept %t; want %d, %t", when, found, kept, wantFound, wantKept)
		}
	}

	a.ask(t, http.StatusForbidden, false, 1)
	check("after one failure", 2, 0, false)
	a.ask(t, http.StatusForbidden, false, 1)
	check("after two failures", 2, 1, true)

	health, _ := a.client.Health(a.manifest, false)
	a.clock.Store(new(health.LastFailure.Add(failureTold + time.Minute)))
	if got := a.problems(t); len(got) != 0 {
		t.Errorf("Health an hour after the last failure: %+v", got)
	}
	check("an hour after the last failure", 3, 1, true)

	a.clock.Store(new(time.Now()))
	a.ask(t, http.StatusForbidden, false, 2)
	if got := a.problems(t); len(got) != 1 {
		t.Errorf("Health after the next failures: %+v", got)
	}
	check("after the next failures", 2, 1, true)

	a.ask(t, http.StatusOK, false, 1)
	check("after a success", 1, 1, true)
	check("solved", 1, 1, false)
}

// A single refusal for its rate is told while the wait its server asked
// for runs, and not without one.
func TestAnAddonWaitedForIsToldFromItsFirstRefusal(t *testing.T) {
	t.Parallel()
	a := newAddonProblemsAPI(t)
	addon, err := a.sources.Install(t.Context(), addons.Shared(), a.manifest, false)
	if err != nil {
		t.Fatal(err)
	}
	a.ask(t, http.StatusTooManyRequests, false, 1)
	if got := a.problems(t); len(got) != 0 {
		t.Errorf("a 429 without a wait: %+v", got)
	}
	a.client.CatalogsWait(a.manifest, time.Now().Add(time.Minute))
	want := []healthProblemJSON{{Key: "addon:" + addon.ID.String(), Code: problemAddon, Tone: notifications.SeverityWarning,
		To: "/system/health#addons", Name: "Local", Failure: stremio.FailureRateLimited}}
	if got := a.problems(t); !reflect.DeepEqual(got, want) {
		t.Errorf("a 429 while the wait runs:\n%+v\nwant\n%+v", got, want)
	}
}

// Copies of an address are counted, however many; one whose own server's
// background requests pause for its timeouts is told apart, with when the
// pause ends.
func TestACopyWhoseRequestsPauseIsToldApart(t *testing.T) {
	t.Parallel()
	a := newAddonProblemsAPI(t)
	a.signedIn("kim", true)
	users, err := a.store.Users(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	server, err := a.sources.Install(t.Context(), addons.Shared(), a.manifest, false)
	if err != nil {
		t.Fatal(err)
	}
	var kim addons.Addon
	var kimOwner *ownerJSON
	for _, user := range users {
		copied, err := a.sources.Install(t.Context(), addons.Personal(user.ID), a.manifest, false)
		if err != nil {
			t.Fatal(err)
		}
		if user.Name == "kim" {
			kim, kimOwner = copied, &ownerJSON{ID: user.ID.String(), Name: user.Name}
		}
	}

	a.ask(t, http.StatusForbidden, false, 2)
	shared := healthProblemJSON{Key: "addon:" + server.ID.String(), Code: problemAddon, Tone: notifications.SeverityWarning,
		To: "/system/health#addons", Name: "Local", Copies: 2, Failure: stremio.FailureHTTPError}
	if got := a.problems(t); !reflect.DeepEqual(got, []healthProblemJSON{shared}) {
		t.Errorf("three copies:\n%+v\nwant\n%+v", got, shared)
	}
	wantTold := []notifications.Problem{{Key: shared.Key, Severity: notifications.SeverityWarning,
		Text: "Local (and 2 other copies): refused the request", Page: "/system/health#addons"}}
	if got := a.told(t); !slices.Equal(got, wantTold) {
		t.Errorf("told:\n%+v\nwant\n%+v", got, wantTold)
	}

	until := time.Now().Add(10 * time.Minute).Truncate(time.Second)
	a.pauses.Store(kim.ID, until)
	shared.Copies = 1
	got := a.problems(t)
	if len(got) != 2 || !reflect.DeepEqual(got[0], shared) || got[1].Key != "addon:"+kim.ID.String() ||
		got[1].Failure != stremio.FailureTimeout || got[1].Until == nil || !got[1].Until.Equal(until) ||
		*got[1].Owner != *kimOwner || got[1].Copies != 0 || got[1].To != "/system/health#addons" {
		t.Errorf("with kim's copy paused:\n%+v", got)
	}
}

// The copies of an address whose requests reach the same networks share
// them: the server's and an administrator's own are one problem, named
// after the first, the server's, with the other copies counted. A
// member's own copy, whose requests are confined to public addresses, has
// a record of its own: its failures and the others' successes leave each
// other's state alone.
func TestTheCopiesOfAnAddressAreToldOnce(t *testing.T) {
	t.Parallel()
	a := newAddonProblemsAPI(t)
	a.signedIn("sam", false)
	users, err := a.store.Users(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	server, err := a.sources.Install(t.Context(), addons.Shared(), a.manifest, false)
	if err != nil {
		t.Fatal(err)
	}
	var own addons.Addon
	var sam *ownerJSON
	for _, user := range users {
		copied, err := a.sources.Install(t.Context(), addons.Personal(user.ID), a.manifest, false)
		if err != nil {
			t.Fatal(err)
		}
		if user.Name == "sam" {
			own, sam = copied, &ownerJSON{ID: user.ID.String(), Name: user.Name}
		}
	}

	a.ask(t, http.StatusForbidden, false, 2)
	shared := healthProblemJSON{Key: "addon:" + server.ID.String(), Code: problemAddon, Tone: notifications.SeverityWarning,
		To: "/system/health#addons", Name: "Local", Copies: 1, Failure: stremio.FailureHTTPError}
	if got := a.problems(t); !reflect.DeepEqual(got, []healthProblemJSON{shared}) {
		t.Errorf("after the shared record's failures:\n%+v\nwant\n%+v", got, shared)
	}
	wantTold := []notifications.Problem{{Key: "addon:" + server.ID.String(), Severity: notifications.SeverityWarning,
		Text: "Local (and 1 other copy): refused the request", Page: "/system/health#addons"}}
	if got := a.told(t); !slices.Equal(got, wantTold) {
		t.Errorf("told:\n%+v\nwant\n%+v", got, wantTold)
	}

	// Sam's copy may not reach the local network.
	a.ask(t, http.StatusOK, true, 2)
	samProblem := healthProblemJSON{Key: "addon:" + own.ID.String(), Code: problemAddon, Tone: notifications.SeverityWarning,
		To: "/system/health#addons", Name: "Local", Owner: sam, Failure: stremio.FailurePrivateNetwork}
	if got := a.problems(t); !reflect.DeepEqual(got, []healthProblemJSON{shared, samProblem}) {
		t.Errorf("after sam's copy's failures:\n%+v", got)
	}
	a.ask(t, http.StatusOK, false, 1)
	if got := a.problems(t); !reflect.DeepEqual(got, []healthProblemJSON{samProblem}) {
		t.Errorf("after a success of the shared record:\n%+v", got)
	}
}
