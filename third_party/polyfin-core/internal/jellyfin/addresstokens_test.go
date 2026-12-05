package jellyfin

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/coder/websocket"

	"github.com/moodiness/polyfin/internal/accounts"
)

// withoutGrant is a media address Polyfin gave a caller without its query,
// which must hold a grant alone: the path names what it serves, whatever
// grant it carries.
func withoutGrant(t *testing.T, address string) string {
	t.Helper()
	path, query, _ := strings.Cut(address, "?")
	if values, err := url.ParseQuery(query); err != nil || len(values) != 1 || values.Get(grantParameter) == "" {
		t.Errorf("%s carries %q, want a grant alone", path, query)
	}
	return path
}

// addressPath is address without its query.
func addressPath(address string) string {
	path, _, _ := strings.Cut(address, "?")
	return path
}

// The addresses PlaybackInfo gives a signed-in device never carry its
// token: the Path, the subtitle's DeliveryUrl and the TranscodingUrl, and
// the HLS playlist it opens, carry a grant or the play session. They play
// without credentials, and end once the device is signed out.
func TestAddressesGivenCarryNoToken(t *testing.T) {
	t.Parallel()
	p := playing(t)
	p.remuxable(t)
	played := keyedPlaybackInfo(t, p, p.token, "", true)
	converted := keyedPlaybackInfo(t, p, p.token, "", false)
	for name, answer := range map[string]playbackInfoResponse{"played as it is": played, "converted": converted} {
		if data, _ := json.Marshal(answer); strings.Contains(string(data), p.token) {
			t.Errorf("PlaybackInfo %s carries the token: %s", name, data)
		}
	}
	delivery := p.url + subtitleDelivery(t, played.MediaSources[0])
	if mustQuery(t, delivery, grantParameter) == "" {
		t.Errorf("the DeliveryUrl carries no grant: %s", delivery)
	}
	if response, body := fetchURL(t, delivery, nil); response.StatusCode != http.StatusOK || !strings.Contains(body, "Bonjour") {
		t.Errorf("the DeliveryUrl: %d %q", response.StatusCode, body)
	}
	playlist := p.url + converted.MediaSources[0].TranscodingUrl
	status, _, master := fetchText(t, playlist)
	if status != http.StatusOK || !strings.Contains(master, "\nmain.m3u8?") || strings.Contains(master, p.token) {
		t.Errorf("the HLS playlist: %d %s", status, master)
	}

	if err := p.store.SignOutDevice(t.Context(), p.token); err != nil {
		t.Fatal(err)
	}
	if response, body := fetchURL(t, delivery, nil); response.StatusCode != http.StatusNotFound {
		t.Errorf("the DeliveryUrl of a device signed out: %d %q, want 404", response.StatusCode, body)
	}
	if status, _, _ := fetchText(t, playlist); status != http.StatusUnauthorized {
		t.Errorf("the HLS playlist of a device signed out: %d, want 401", status)
	}
}

// A token in the query string, a user's or an API key, opens the routes
// apps load without their headers, the media, the WebSocket and the stop
// of a play, and no other: account, session, server and administration
// routes answer it as a request without a token.
func TestATokenInTheAddressOpensMediaAlone(t *testing.T) {
	t.Parallel()
	p := playing(t)
	_, key, err := p.store.CreateAPIKey(t.Context(), "Script", nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, token := range map[string]string{"a user's token": p.token, "an API key": key} {
		for _, path := range []string{"/Users/Me", "/Sessions", "/System/Info", "/System/Configuration", "/Auth/Keys", "/Users/" + p.user.ID.String() + "/Items"} {
			for _, parameter := range []string{"ApiKey", "api_key"} {
				if status, body := p.call(http.MethodGet, path+"?"+parameter+"="+token, "", nil); status != http.StatusUnauthorized {
					t.Errorf("%s as %s on %s: %d %s, want 401", name, parameter, path, status, body)
				}
			}
		}
		// ApiKey, and api_key with legacy authorization off, in any letter
		// case, as apps write them.
		for _, parameter := range []string{"ApiKey", "api_key", "APIKEY"} {
			stream := p.url + "/Videos/" + p.movie + "/stream?static=true&mediaSourceId=" + p.versions[1].ID.String() + "&" + parameter + "=" + token
			if status := mediaStatus(t, stream); status != http.StatusPartialContent {
				t.Errorf("%s as %s on a stream: %d, want 206", name, parameter, status)
			}
			subtitle := p.url + "/Videos/" + p.movie + "/" + p.movie + "/Subtitles/0/Stream.srt?" + parameter + "=" + token
			if response, body := fetchURL(t, subtitle, nil); response.StatusCode != http.StatusOK || !strings.Contains(body, "Bonjour") {
				t.Errorf("%s as %s on a subtitle: %d %q", name, parameter, response.StatusCode, body)
			}
		}
	}
	for _, parameter := range []string{"ApiKey", "api_key"} {
		conn, response, err := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(p.url, "http")+"/socket?"+parameter+"="+p.token, nil)
		if err != nil {
			t.Fatalf("a WebSocket with the token in its address as %s: %v %+v", parameter, err, response)
		}
		_ = conn.CloseNow()
		if status, body := p.call(http.MethodGet, "/FallbackFont/Fonts?"+parameter+"="+p.token, "", nil); status != http.StatusOK {
			t.Errorf("the fallback fonts with the token as %s: %d %s", parameter, status, body)
		}
		stop := map[string]any{"ItemId": p.movie, "MediaSourceId": p.versions[1].ID.String(), "PositionTicks": 10_000_000}
		if status, body := p.call(http.MethodPost, "/Sessions/Playing/Stopped?"+parameter+"="+p.token, "", stop); status != http.StatusNoContent {
			t.Errorf("a play's stop with the token as %s: %d %s", parameter, status, body)
		}
	}
}

// An API key stands with the administrator who made it: it is revoked
// once their password changes, they are disabled, they are no longer an
// administrator, or their account is deleted, and so are the keys made
// with it and what was given to their callers. A key made before keys
// named their maker stands until it is revoked, and makes no key.
func TestAPIKeysGoWithTheirMaker(t *testing.T) {
	t.Parallel()
	p := playing(t)
	yes, no := true, false
	p.testServer.user("root", func(c *accounts.UserChanges) { c.IsAdministrator = &yes })
	_, earlier, err := p.store.CreateAPIKey(t.Context(), "Earlier", nil)
	if err != nil {
		t.Fatal(err)
	}
	keyHeader := func(key string) string { return `MediaBrowser Token="` + key + `"` }
	works := func(key string) int {
		t.Helper()
		status, _ := p.call(http.MethodGet, "/Auth/Keys", keyHeader(key), nil)
		return status
	}
	if status, body := p.call(http.MethodPost, "/Auth/Keys?app=Minted", keyHeader(earlier), nil); status != http.StatusForbidden {
		t.Errorf("a key made with a key made before keys named their maker: %d %s, want 403", status, body)
	}
	// makeKey makes a key with /Auth/Keys, as jellyfin-web does, and reads
	// it in the listing that follows.
	makeKey := func(app, authorization string) string {
		t.Helper()
		if status, body := p.call(http.MethodPost, "/Auth/Keys?app="+url.QueryEscape(app), authorization, nil); status != http.StatusNoContent {
			t.Fatalf("making %s: %d %s", app, status, body)
		}
		var keys listResult[AuthenticationInfo]
		_, body := p.call(http.MethodGet, "/Auth/Keys", authorization, nil)
		if err := json.Unmarshal(body, &keys); err != nil {
			t.Fatal(err)
		}
		for _, key := range keys.Items {
			if key.AppName == app {
				return key.AccessToken
			}
		}
		t.Fatalf("%s is not listed: %s", app, body)
		return ""
	}
	for _, event := range []struct {
		name   string
		happen func(t *testing.T, admin accounts.User, device string)
	}{
		{"a password change", func(t *testing.T, _ accounts.User, device string) {
			if status, body := p.call(http.MethodPost, "/Users/Password", device,
				map[string]string{"CurrentPw": "correct horse", "NewPw": "battery staple"}); status != http.StatusNoContent {
				t.Fatalf("password change: %d %s", status, body)
			}
		}},
		{"being disabled", func(t *testing.T, admin accounts.User, _ string) {
			if _, err := p.store.UpdateUser(t.Context(), admin.ID, accounts.UserChanges{IsDisabled: &yes}, nil); err != nil {
				t.Fatal(err)
			}
		}},
		{"no longer being an administrator", func(t *testing.T, admin accounts.User, _ string) {
			if _, err := p.store.UpdateUser(t.Context(), admin.ID, accounts.UserChanges{IsAdministrator: &no}, nil); err != nil {
				t.Fatal(err)
			}
		}},
		{"the account deleted", func(t *testing.T, admin accounts.User, _ string) {
			if err := p.store.DeleteUser(t.Context(), admin.ID); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		name := "admin " + strings.ReplaceAll(event.name, " ", "-")
		admin := p.testServer.user(name, func(c *accounts.UserChanges) { c.IsAdministrator = &yes })
		device := app("tv", p.signIn(name, "tv"))
		key := makeKey(event.name, device)
		child := makeKey(event.name+" by its key", keyHeader(key))
		path := keyedPlaybackInfo(t, p, key, "", true).MediaSources[0].Path
		if works(key) != http.StatusOK || works(child) != http.StatusOK || mediaStatus(t, path) != http.StatusPartialContent {
			t.Fatalf("before %s: the key %d, the key made with it %d, its Path %d", event.name, works(key), works(child), mediaStatus(t, path))
		}
		event.happen(t, admin, device)
		if works(key) != http.StatusUnauthorized || works(child) != http.StatusUnauthorized {
			t.Errorf("after %s: the key %d, the key made with it %d, want 401", event.name, works(key), works(child))
		}
		if status := mediaStatus(t, path); status != http.StatusUnauthorized {
			t.Errorf("after %s: the Path given to the key's caller %d, want 401", event.name, status)
		}
		if works(earlier) != http.StatusOK {
			t.Errorf("after %s: the key made before keys named their maker %d", event.name, works(earlier))
		}
	}
}
