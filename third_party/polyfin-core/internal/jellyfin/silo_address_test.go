package jellyfin

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/forwarded"
	"github.com/moodiness/polyfin/internal/silo/silotest"
)

// Silo's sign-in judges the client the Jellyfin API's sign-in judges, and
// that every later request of Silo's apps judges: an account without
// remote access signs in, and is served, from the local network only,
// directly, behind a known proxy whichever header names the client, or
// through a proxy missing from Known proxies, whose clients are outside
// the local network whatever address its headers name.
func TestSiloSignInJudgesTheClientAsEveryRequestDoes(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 100)
	allowSilo(t, s)
	knowProxies(t, s, "10.0.0.2/32")
	s.user("homebody", func(c *accounts.UserChanges) { c.RemoteAccess = new(false) })
	proxies := forwarded.New(s.store.KnownProxies, nil)
	jellyfinAPI, siloApps := proxies.Handler(s.handler), proxies.Handler(siloAPI(s))
	send := func(handler http.Handler, connection string, headers map[string]string, path, authorization string, body any) (int, []byte) {
		t.Helper()
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody)
		if body != nil {
			encoded, _ := json.Marshal(body)
			request = httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, bytes.NewReader(encoded))
			request.Header.Set("Content-Type", "application/json")
		}
		request.RemoteAddr = connection
		if authorization != "" {
			request.Header.Set("Authorization", authorization)
		}
		for name, value := range headers {
			request.Header.Set(name, value)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder.Code, recorder.Body.Bytes()
	}
	// A session signed in from the local network, for the requests that
	// follow a sign-in.
	status, data := send(siloApps, "192.168.1.50:40000", nil, "/api/v2/auth/login", "", map[string]string{"username": "homebody", "password": "correct horse"})
	var pair struct {
		AccessToken string `json:"access_token"`
	}
	if status != http.StatusOK || json.Unmarshal(data, &pair) != nil || pair.AccessToken == "" {
		t.Fatalf("sign-in from the local network: %d %s", status, data)
	}

	for _, tc := range []struct {
		name, connection string
		headers          map[string]string
		local            bool
	}{
		{"a remote client", "203.0.113.5:40000", nil, false},
		{"a remote client behind a known proxy, X-Forwarded-For", "10.0.0.2:40000", map[string]string{"X-Forwarded-For": "203.0.113.5"}, false},
		{"a remote client behind a known proxy, X-Real-IP", "10.0.0.2:40000", map[string]string{"X-Real-IP": "203.0.113.5"}, false},
		{"a local client behind a known proxy, X-Forwarded-For", "10.0.0.2:40000", map[string]string{"X-Forwarded-For": "192.168.1.50"}, true},
		{"a local client behind a known proxy, X-Real-IP", "10.0.0.2:40000", map[string]string{"X-Real-IP": "192.168.1.50"}, true},
		{"a remote client behind an unlisted proxy, X-Forwarded-For", "172.18.0.1:41000", map[string]string{"X-Forwarded-For": "203.0.113.5"}, false},
		{"a local client behind an unlisted proxy, X-Forwarded-For", "172.18.0.1:41000", map[string]string{"X-Forwarded-For": "192.168.1.50"}, false},
		{"a local client behind an unlisted proxy, X-Real-IP", "172.18.0.1:41000", map[string]string{"X-Real-IP": "192.168.1.50"}, false},
		{"a local client behind an unlisted proxy, Forwarded", "172.18.0.1:41000", map[string]string{"Forwarded": "for=192.168.1.50"}, false},
		{"a local client", "192.168.1.50:40000", nil, true},
	} {
		want := http.StatusForbidden
		if tc.local {
			want = http.StatusOK
		}
		if status, _ := send(jellyfinAPI, tc.connection, tc.headers, "/Users/AuthenticateByName", app("laptop", ""),
			map[string]string{"Username": "homebody", "Pw": "correct horse"}); status != want {
			t.Errorf("%s: the Jellyfin API's sign-in %d, want %d", tc.name, status, want)
		}
		if status, data := send(siloApps, tc.connection, tc.headers, "/api/v2/auth/login", "",
			map[string]string{"username": "homebody", "password": "correct horse"}); status != want {
			t.Errorf("%s: Silo's sign-in %d, want %d: %s", tc.name, status, want, data)
		}
		if status, data := send(siloApps, tc.connection, tc.headers, "/api/v2/account/me", "Bearer "+pair.AccessToken, nil); status != want {
			t.Errorf("%s: Silo's request of a session %d, want %d: %s", tc.name, status, want, data)
		}
	}

	// A TV signing in with a code through the unlisted proxy is told
	// denied once a session on the local network approves its code.
	tv := map[string]string{"X-Forwarded-For": "192.168.1.60", "X-Silo-Device-Id": "living-room-tv"}
	status, data = send(siloApps, "172.18.0.1:41000", tv, "/api/v2/auth/device/start", "", map[string]string{"device_name": "Living room"})
	code, secret, err := silotest.CheckDeviceStart(data)
	if status != http.StatusCreated || err != nil {
		t.Fatalf("a TV's code: %d %v %s", status, err, data)
	}
	if status, data := send(siloApps, "192.168.1.50:40000", nil, "/api/v2/auth/device/approve", "Bearer "+pair.AccessToken,
		map[string]string{"code": code}); status != http.StatusOK {
		t.Fatalf("approving the TV's code: %d %s", status, data)
	}
	status, data = send(siloApps, "172.18.0.1:41000", tv, "/api/v2/auth/device/poll", "", map[string]string{"device_code": secret})
	if state, _, err := silotest.CheckDevicePoll(data); status != http.StatusOK || err != nil || state != "denied" {
		t.Errorf("a TV signing in with a code through the unlisted proxy: %d %s %v", status, state, err)
	}
}
