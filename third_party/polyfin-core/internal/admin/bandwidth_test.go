package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/bandwidth"
	"github.com/moodiness/polyfin/internal/forwarded"
	"github.com/moodiness/polyfin/internal/jellyfin"
	"github.com/moodiness/polyfin/internal/playback"
)

// Each play tells the bytes per second it sends and receives, and where
// its version is read from, null when that is not known; a play sent to
// read its source itself says so. The server's totals come apart, with
// the plays they leave out as their apps read the source.
func TestLiveSessionsTellTheirBandwidthAndSource(t *testing.T) {
	t.Parallel()
	sessions := &fakeSessions{sent: 2_500_000, received: 1_800_000, redirected: 1}
	api := newTestAPI(t, 10, func(o *Options, _ testDeps) { o.Sessions = sessions })
	admin := api.signedIn("root", true)
	torrent := jellyfin.LiveSession{
		User:    accounts.User{ID: randomID(), Name: "alice"},
		Device:  accounts.Device{ID: randomID(), DeviceInfo: accounts.DeviceInfo{DeviceName: "TV", Client: "Test App"}},
		Playing: playback.NowPlaying{PlayState: playback.PlayState{PlayMethod: "DirectPlay"}},
		Sent:    1_250_000, Received: 1_800_000,
		Origin: jellyfin.Origin{Kind: jellyfin.OriginTorrent, Name: "Movie Streams", Peers: 12},
	}
	redirected := jellyfin.LiveSession{
		User:       accounts.User{ID: randomID(), Name: "bob"},
		Device:     accounts.Device{ID: randomID(), DeviceInfo: accounts.DeviceInfo{DeviceName: "Phone", Client: "Other App"}},
		Playing:    playback.NowPlaying{PlayState: playback.PlayState{PlayMethod: "DirectPlay"}},
		Redirected: true,
	}
	sessions.sessions = []jellyfin.LiveSession{torrent, redirected}

	var listed []liveSessionJSON
	if status := admin.raw(http.MethodGet, "/sessions", "", &listed); status != http.StatusOK || len(listed) != 2 {
		t.Fatalf("sessions: %d %+v", status, listed)
	}
	first := listed[0]
	if first.Bandwidth != (bandwidthJSON{Sent: 1_250_000, Received: 1_800_000}) {
		t.Errorf("bandwidth: %+v", first.Bandwidth)
	}
	if first.Origin == nil || *first.Origin != (originJSON{Kind: "torrent", Name: "Movie Streams", Peers: 12}) {
		t.Errorf("origin: %+v", first.Origin)
	}
	var raw []map[string]any
	admin.raw(http.MethodGet, "/sessions", "", &raw)
	if second := raw[1]; second["origin"] != nil {
		t.Errorf("an unknown origin: %v", second["origin"])
	}
	if listed[1].Bandwidth != (bandwidthJSON{Redirected: true}) {
		t.Errorf("redirected: %+v", listed[1].Bandwidth)
	}

	var total totalBandwidthJSON
	if status := admin.raw(http.MethodGet, "/bandwidth", "", &total); status != http.StatusOK ||
		total != (totalBandwidthJSON{Sent: 2_500_000, Received: 1_800_000, Redirected: 1}) {
		t.Errorf("totals: %d %+v", status, total)
	}
}

// An administrator reads where each play goes: the app's address and
// whether it is on the local network, the host of an addon's link, and a
// torrent's route with no host. A member reading their own plays is told
// none of them.
func TestLiveSessionsTellAddressesToAdministratorsOnly(t *testing.T) {
	t.Parallel()
	sessions := &fakeSessions{}
	api := newTestAPI(t, 10, func(o *Options, _ testDeps) { o.Sessions = sessions })
	admin := api.signedIn("root", true)
	member := api.signedIn("sam", false)
	users, err := api.store.Users(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var sam accounts.User
	for _, u := range users {
		if u.Name == "sam" {
			sam = u
		}
	}
	played := playback.NowPlaying{PlayState: playback.PlayState{PlayMethod: "DirectPlay"}}
	addon := jellyfin.LiveSession{
		User:    sam,
		Device:  accounts.Device{ID: randomID(), DeviceInfo: accounts.DeviceInfo{DeviceName: "TV", RemoteAddress: "192.168.1.24"}},
		Playing: played,
		Origin:  jellyfin.Origin{Kind: jellyfin.OriginAddon, Name: "Demo Catalog", Host: "cdn.example.net"},
	}
	torrent := jellyfin.LiveSession{
		User:    sam,
		Device:  accounts.Device{ID: randomID(), DeviceInfo: accounts.DeviceInfo{DeviceName: "Phone", RemoteAddress: "203.0.113.10"}},
		Playing: played,
		Origin: jellyfin.Origin{Kind: jellyfin.OriginTorrent, Name: "Movie Streams", Peers: 4, Route: "wireguard",
			RouteName: "vpn.example.com:51820"},
	}
	sessions.sessions = []jellyfin.LiveSession{addon, torrent}

	var all []liveSessionJSON
	if status := admin.raw(http.MethodGet, "/sessions", "", &all); status != http.StatusOK || len(all) != 2 {
		t.Fatalf("administrator's sessions: %d %+v", status, all)
	}
	if device := all[0].Device; device.Address != "192.168.1.24" || !device.Local {
		t.Errorf("an app on the local network: %+v", device)
	}
	if origin := all[0].Origin; origin == nil || origin.Host != "cdn.example.net" || origin.Route != "" {
		t.Errorf("an addon's link: %+v", origin)
	}
	if device := all[1].Device; device.Address != "203.0.113.10" || device.Local {
		t.Errorf("an app on the internet: %+v", device)
	}
	if origin := all[1].Origin; origin == nil || origin.Host != "" || origin.Route != "wireguard" || origin.RouteName != "vpn.example.com:51820" {
		t.Errorf("a torrent: %+v", origin)
	}

	var mine []liveSessionJSON
	if status := member.raw(http.MethodGet, "/sessions", "", &mine); status != http.StatusOK || len(mine) != 2 {
		t.Fatalf("member's sessions: %d %+v", status, mine)
	}
	for _, s := range mine {
		if s.Device.Address != "" || s.Device.Local || s.Origin == nil || s.Origin.Host != "" || s.Origin.Route != "" || s.Origin.RouteName != "" {
			t.Errorf("a member is told an address: %+v %+v", s.Device, s.Origin)
		}
		if s.Origin != nil && s.Origin.Name == "" {
			t.Errorf("a member is no longer told the source: %+v", s.Origin)
		}
	}
}

// Behind a reverse proxy missing from Known proxies, every app shows the
// proxy's address: it is not told as the local network, as
// forwarded.InLocalNetwork does not count it.
func TestLiveSessionsDoNotCountAnUnknownProxyAsLocal(t *testing.T) {
	t.Parallel()
	sessions := &fakeSessions{}
	var options *Options
	api := newTestAPI(t, 10, func(o *Options, _ testDeps) {
		o.Sessions = sessions
		o.Health = HealthSources{Proxies: forwarded.New(o.Accounts.KnownProxies, nil)}
		options = o
	})
	admin := api.signedIn("root", true)
	request := httptest.NewRequest(http.MethodGet, "/web/", nil)
	request.RemoteAddr = "192.168.1.2:52000"
	request.Header.Set("X-Forwarded-For", "203.0.113.9")
	options.Health.Proxies.Handler(http.NotFoundHandler()).ServeHTTP(httptest.NewRecorder(), request)
	played := playback.NowPlaying{PlayState: playback.PlayState{PlayMethod: "DirectPlay"}}
	device := func(address string) accounts.Device {
		return accounts.Device{ID: randomID(), DeviceInfo: accounts.DeviceInfo{DeviceName: address, RemoteAddress: address}}
	}
	sessions.sessions = []jellyfin.LiveSession{
		{User: accounts.User{ID: randomID(), Name: "alice"}, Device: device("192.168.1.2"), Playing: played},
		{User: accounts.User{ID: randomID(), Name: "bob"}, Device: device("192.168.1.30"), Playing: played},
	}
	var all []liveSessionJSON
	if status := admin.raw(http.MethodGet, "/sessions", "", &all); status != http.StatusOK || len(all) != 2 {
		t.Fatalf("sessions: %d %+v", status, all)
	}
	if behind := all[0].Device; behind.Address != "192.168.1.2" || behind.Local {
		t.Errorf("an app behind the unknown proxy: %+v", behind)
	}
	if direct := all[1].Device; !direct.Local {
		t.Errorf("an app on the local network: %+v", direct)
	}
}

// The history tells each range in its steps, null where nothing was
// recorded, to administrators only; another range is refused.
func TestBandwidthHistoryRanges(t *testing.T) {
	t.Parallel()
	// Apart, so that swapping the two directions shows.
	meters := func(bytes int) *bandwidth.Meters {
		ms := bandwidth.New()
		held := ms.Hold("play")
		ms.Sample()
		held.Add(bytes)
		ms.Sample()
		return ms
	}
	sessions := &fakeSessions{sentHistory: meters(1000), receivedHistory: meters(3000)}
	// Past the step under way of every range, which the history leaves out.
	later := time.Now().Add(5 * time.Minute)
	api := newTestAPI(t, 10, func(o *Options, _ testDeps) {
		o.Sessions = sessions
		o.Now = func() time.Time { return later }
	})
	admin := api.signedIn("root", true)
	member := api.signedIn("sam", false)

	for _, want := range []struct {
		query  string
		step   int
		points int
		span   time.Duration
	}{
		{"", 10, 360, time.Hour},
		{"?range=15m", 10, 90, 15 * time.Minute},
		{"?range=1h", 10, 360, time.Hour},
		{"?range=6h", 60, 360, 6 * time.Hour},
		{"?range=24h", 240, 360, 24 * time.Hour},
	} {
		var history struct {
			Step     int       `json:"step"`
			End      time.Time `json:"end"`
			Sent     []*int64  `json:"sent"`
			Received []*int64  `json:"received"`
		}
		if status := admin.raw(http.MethodGet, "/bandwidth/history"+want.query, "", &history); status != http.StatusOK {
			t.Fatalf("%q: %d", want.query, status)
		}
		if history.Step != want.step || len(history.Sent) != want.points || len(history.Received) != want.points {
			t.Errorf("%q: %d points of %d s, want %d of %d s", want.query, len(history.Sent), history.Step, want.points, want.step)
		}
		if end := later.Truncate(time.Duration(want.step) * time.Second); !history.End.Equal(end) {
			t.Errorf("%q: ends at %v, want %v", want.query, history.End, end)
		}
		total := func(points []*int64) (bytes, recorded int64) {
			for _, point := range points {
				if point != nil {
					bytes += *point
					recorded++
				}
			}
			return bytes, recorded
		}
		sent, recorded := total(history.Sent)
		received, _ := total(history.Received)
		if sent != 1000 || received != 3000 || recorded == 0 || recorded == int64(want.points) {
			t.Errorf("%q: %d bytes sent and %d received in %d steps recorded of %d, want 1000 and 3000, and the steps before the start null",
				want.query, sent, received, recorded, want.points)
		}
	}
	sessions.mu.Lock()
	if len(sessions.asked) != 5 || sessions.asked[0] != time.Hour || sessions.asked[4] != 24*time.Hour {
		t.Errorf("spans asked: %v", sessions.asked)
	}
	sessions.mu.Unlock()

	for _, query := range []string{"?range=2h", "?range=1d", "?range=15"} {
		if status := admin.raw(http.MethodGet, "/bandwidth/history"+query, "", nil); status != http.StatusBadRequest {
			t.Errorf("%q: %d, want 400", query, status)
		}
	}
	if status := member.raw(http.MethodGet, "/bandwidth/history", "", nil); status != http.StatusForbidden {
		t.Errorf("member: %d, want 403", status)
	}
	if status := api.browser().raw(http.MethodGet, "/bandwidth/history", "", nil); status != http.StatusUnauthorized {
		t.Errorf("anonymous: %d, want 401", status)
	}
}
