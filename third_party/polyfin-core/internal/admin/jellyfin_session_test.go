package admin

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
)

// jellyfinToken signs a Jellyfin app in as user and returns its access
// token, as jellyfin-web keeps it.
func (api testAPI) jellyfinToken(user accounts.User) string {
	api.t.Helper()
	token, _, err := api.store.SignInDevice(api.t.Context(), user.ID, accounts.DeviceInfo{
		DeviceID: "browser-" + user.Name, DeviceName: "Browser", Client: "Jellyfin Web", ClientVersion: "12.4.0",
	})
	if err != nil {
		api.t.Fatal(err)
	}
	return token
}

func (api testAPI) createUser(name string, administrator bool) accounts.User {
	api.t.Helper()
	user, err := api.store.CreateUser(api.t.Context(), accounts.NewUser{Name: name, Password: "correct horse", IsAdministrator: administrator})
	if err != nil {
		api.t.Fatal(err)
	}
	return user
}

// exchange asks for an admin session with a Jellyfin token in the
// Authorization header, as the admin app sends jellyfin-web's.
func (b browser) exchange(token string) (int, map[string]any) {
	b.api.t.Helper()
	status, body, _ := b.call(http.MethodPost, "/session/jellyfin", nil,
		"Authorization", `MediaBrowser Client="Jellyfin Web", Device="Browser", DeviceId="browser", Version="12.4.0", Token="`+token+`"`)
	return status, body
}

func (b browser) hasSession() bool {
	b.api.t.Helper()
	status, _, _ := b.call(http.MethodGet, "/session", nil)
	return status == http.StatusOK
}

func TestJellyfinSignInOpensTheAdminAppForAdministrators(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 100)
	root := api.createUser("root", true)
	b := api.browser()
	status, body := b.exchange(api.jellyfinToken(root))
	if user, _ := body["user"].(map[string]any); status != http.StatusOK || user["name"] != "root" || user["isAdministrator"] != true {
		t.Fatalf("administrator's token: %d %v", status, body)
	}
	if !b.hasSession() {
		t.Error("no admin session after the exchange")
	}
	var page struct {
		Items []activityEntryJSON `json:"items"`
	}
	b.raw(http.MethodGet, "/activity?limit=1", "", &page)
	if len(page.Items) != 1 || page.Items[0].Type != "AuthenticationSucceeded" || page.Items[0].Name != "root signed in from the admin app" {
		t.Errorf("activity: %+v", page.Items)
	}
}

// A member's token opens a member's session, logged as a sign-in: their own
// pages answer, the administrators' stay forbidden.
func TestJellyfinSignInOpensTheAdminAppForMembers(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 100)
	admin := api.signedIn("root", true)
	b := api.browser()
	status, body := b.exchange(api.jellyfinToken(api.createUser("alice", false)))
	if user, _ := body["user"].(map[string]any); status != http.StatusOK || user["name"] != "alice" || user["isAdministrator"] != false {
		t.Fatalf("member's token: %d %v", status, body)
	}
	if status, body, _ := b.call(http.MethodGet, "/session", nil); status != http.StatusOK || body["user"].(map[string]any)["name"] != "alice" {
		t.Errorf("session after the exchange: %d %v", status, body)
	}
	if status, body, _ := b.call(http.MethodGet, "/account/devices", nil); status != http.StatusOK {
		t.Errorf("own devices: %d %v", status, body)
	}
	for _, path := range []string{"/users", "/activity"} {
		if status, body, _ := b.call(http.MethodGet, path, nil); status != http.StatusForbidden || body["error"] != "forbidden" {
			t.Errorf("%s: %d %v", path, status, body)
		}
	}
	var page struct {
		Items []activityEntryJSON `json:"items"`
	}
	admin.raw(http.MethodGet, "/activity?limit=10", "", &page)
	if !slices.ContainsFunc(page.Items, func(entry activityEntryJSON) bool {
		return entry.Type == "AuthenticationSucceeded" && entry.Name == "alice signed in from the admin app"
	}) {
		t.Errorf("activity: %+v", page.Items)
	}
}

// nightToken returns the token of a new user allowed on weekdays from 9 to
// 17 only.
func (api testAPI) nightToken(name string, administrator bool) string {
	api.t.Helper()
	user := api.createUser(name, administrator)
	token := api.jellyfinToken(user)
	weekdays := &[]accounts.AccessSchedule{{Day: "Weekday", StartHour: 9, EndHour: 17}}
	if _, err := api.store.UpdateUser(api.t.Context(), user.ID, accounts.UserChanges{AccessSchedules: weekdays}, nil); err != nil {
		api.t.Fatal(err)
	}
	return token
}

// disabledToken returns the token a new user had before being disabled.
func (api testAPI) disabledToken(name string, administrator bool) string {
	api.t.Helper()
	user := api.createUser(name, administrator)
	token := api.jellyfinToken(user)
	yes := true
	if _, err := api.store.UpdateUser(api.t.Context(), user.ID, accounts.UserChanges{IsDisabled: &yes}, nil); err != nil {
		api.t.Fatal(err)
	}
	return token
}

func TestJellyfinSignInRefusesWhoMayNotHaveASession(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 100)
	root := api.createUser("root", true)
	revoked := api.jellyfinToken(api.createUser("former", true))
	if err := api.store.SignOutDevice(t.Context(), revoked); err != nil {
		t.Fatal(err)
	}
	_, key, err := api.store.CreateAPIKey(t.Context(), "Requests", nil)
	if err != nil {
		t.Fatal(err)
	}
	disabled, disabledMember := api.disabledToken("disabled", true), api.disabledToken("gone", false)
	night, nightMember := api.nightToken("night", true), api.nightToken("owl", false)
	saturday := time.Date(2026, time.October, 10, 12, 0, 0, 0, time.Local)
	api.clock.Store(&saturday)
	for _, tc := range []struct {
		name, token string
		status      int
		code        string
	}{
		{"API key", key, http.StatusUnauthorized, "invalid_credentials"},
		{"signed-out device", revoked, http.StatusUnauthorized, "invalid_credentials"},
		{"disabled administrator", disabled, http.StatusUnauthorized, "invalid_credentials"},
		{"disabled member", disabledMember, http.StatusUnauthorized, "invalid_credentials"},
		{"administrator outside allowed hours", night, http.StatusForbidden, "outside_allowed_hours"},
		{"member outside allowed hours", nightMember, http.StatusForbidden, "outside_allowed_hours"},
		{"no token", "", http.StatusUnauthorized, "invalid_credentials"},
	} {
		b := api.browser()
		if status, body := b.exchange(tc.token); status != tc.status || body["error"] != tc.code {
			t.Errorf("%s: %d %v, want %d %s", tc.name, status, body, tc.status, tc.code)
		}
		if b.hasSession() {
			t.Errorf("%s: an admin session was opened", tc.name)
		}
	}
	// Only the Authorization header carries the token: never the URL, as
	// Jellyfin's ApiKey and api_key parameters, nor legacy headers.
	token := api.jellyfinToken(root)
	for _, request := range [][]string{
		{"/session/jellyfin?ApiKey=" + token},
		{"/session/jellyfin?api_key=" + token},
		{"/session/jellyfin?token=" + token},
		{"/session/jellyfin", "X-Emby-Token", token},
		{"/session/jellyfin", "X-Emby-Authorization", `MediaBrowser Token="` + token + `"`},
	} {
		b := api.browser()
		if status, body, _ := b.call(http.MethodPost, request[0], nil, request[1:]...); status != http.StatusUnauthorized || b.hasSession() {
			t.Errorf("%v: %d %v", request, status, body)
		}
	}
}

// Like a wrong password, an unknown token counts toward the client's failed
// attempts; a valid token that may not open a session now counts toward
// nothing.
func TestJellyfinSignInCountsUnknownTokensAsFailures(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 3)
	root := api.createUser("root", true)
	night := api.nightToken("owl", false)
	saturday := time.Date(2026, time.October, 10, 12, 0, 0, 0, time.Local)
	api.clock.Store(&saturday)
	for range 5 {
		api.browser().exchange(night)
	}
	if status, body := api.browser().exchange(api.jellyfinToken(root)); status != http.StatusOK {
		t.Fatalf("after tokens outside allowed hours: %d %v", status, body)
	}
	for range 3 {
		api.browser().exchange("0123456789abcdef0123456789abcdef")
	}
	if status, body := api.browser().exchange(api.jellyfinToken(root)); status != http.StatusTooManyRequests {
		t.Errorf("after unknown tokens: %d %v", status, body)
	}
}

// A block after wrong passwords is of a client's passwords: the token of
// a device the account signed in from still opens a session, from the
// blocked address too, while the password is refused there.
func TestJellyfinSignInPassesABlockAfterWrongPasswords(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 100)
	admin := api.signedIn("admin", true)
	if status := admin.raw(http.MethodPut, "/settings", `{"serverName":"Polyfin","quickConnectEnabled":true,"legacyAuthorization":false,"language":"en","loginAttempts":3}`, nil); status != http.StatusOK {
		t.Fatalf("settings: %d", status)
	}
	for _, administrator := range []bool{true, false} {
		name := map[bool]string{true: "root", false: "alice"}[administrator]
		token := api.jellyfinToken(api.createUser(name, administrator))
		for range 3 {
			api.browser().call(http.MethodPost, "/session", map[string]string{"name": name, "password": "wrong password"})
		}
		if status, body, _ := api.browser().call(http.MethodPost, "/session", map[string]string{"name": name, "password": "correct horse"}); status != http.StatusUnauthorized {
			t.Fatalf("the password of %s from the blocked address: %d %v", name, status, body)
		}
		b := api.browser()
		if status, body := b.exchange(token); status != http.StatusOK || !b.hasSession() {
			t.Errorf("the token of %s during the block: %d %v", name, status, body)
		}
	}
}

// signInOn signs user in on the device identifier deviceID, as jellyfin-web
// does for whoever signs in in one browser, and returns the token and the
// device.
func (api testAPI) signInOn(user accounts.User, deviceID string) (string, accounts.Device) {
	api.t.Helper()
	token, device, err := api.store.SignInDevice(api.t.Context(), user.ID, accounts.DeviceInfo{
		DeviceID: deviceID, DeviceName: "Chrome", Client: "Jellyfin Web", ClientVersion: "12.4.0",
	})
	if err != nil {
		api.t.Fatal(err)
	}
	return token, device
}

// An administrator opens the admin app from the web client, then signs out
// of the web client, and a member signs in there in the same browser: the
// administrator's admin session ended with the web client's, and the
// member's token opens only the member's pages.
func TestWebClientSignOutEndsTheAdminSessionItOpened(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 100)
	root := api.createUser("root", true)
	alice := api.createUser("alice", false)
	b := api.browser()
	rootToken, _ := api.signInOn(root, "shared-browser")
	if status, body := b.exchange(rootToken); status != http.StatusOK {
		t.Fatalf("administrator's token: %d %v", status, body)
	}
	// jellyfin-web's Sign Out, through /Sessions/Logout.
	if err := api.store.SignOutDevice(t.Context(), rootToken); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/session", "/users", "/settings"} {
		if status, _, _ := b.call(http.MethodGet, path, nil); status != http.StatusUnauthorized {
			t.Errorf("%s after the web client signed out: %d", path, status)
		}
	}
	aliceToken, _ := api.signInOn(alice, "shared-browser")
	if status, body := b.exchange(aliceToken); status != http.StatusOK || body["user"].(map[string]any)["name"] != "alice" {
		t.Fatalf("member's token: %d %v", status, body)
	}
	if status, body, _ := b.call(http.MethodGet, "/users", nil); status != http.StatusForbidden {
		t.Errorf("/users as the member: %d %v", status, body)
	}
}

// A sign-in on the device the admin session came from ends it, whoever
// signs in: another user, as when the web client changes user without
// signing out, or the same user, whose former token is replaced.
func TestASignInOnTheDeviceEndsTheAdminSessionItOpened(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 100)
	root := api.createUser("root", true)
	alice := api.createUser("alice", false)
	for _, who := range []accounts.User{alice, root} {
		b := api.browser()
		token, _ := api.signInOn(root, "browser-"+who.Name)
		if status, body := b.exchange(token); status != http.StatusOK {
			t.Fatalf("administrator's token: %d %v", status, body)
		}
		other := api.browser()
		otherToken, _ := api.signInOn(root, "elsewhere-"+who.Name)
		if status, body := other.exchange(otherToken); status != http.StatusOK {
			t.Fatalf("administrator's token elsewhere: %d %v", status, body)
		}
		api.signInOn(who, "browser-"+who.Name)
		if b.hasSession() {
			t.Errorf("%s signed in on the device: the administrator's admin session stays", who.Name)
		}
		if !other.hasSession() {
			t.Errorf("%s signed in on another device: the admin session there ended", who.Name)
		}
	}
}

// Signing a device out from Devices, the user's own or an administrator's,
// ends the admin session its token opened. Sessions opened with a password
// do not depend on any device, and stay.
func TestDeviceSignOutEndsTheAdminSessionItOpened(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 100)
	admin := api.signedIn("admin", true)
	alice := api.createUser("alice", false)
	b := api.browser()
	token, device := api.signInOn(alice, "alice-browser")
	if status, body := b.exchange(token); status != http.StatusOK {
		t.Fatalf("member's token: %d %v", status, body)
	}
	if status, body, _ := admin.call(http.MethodDelete, "/users/"+alice.ID.String()+"/devices/"+device.ID.String(), nil); status != http.StatusNoContent {
		t.Fatalf("signing the device out: %d %v", status, body)
	}
	if b.hasSession() {
		t.Error("the admin session stays after its device was signed out")
	}

	// The same from the user's own Devices, in a session opened with a
	// password, which stays.
	own := api.browser()
	if status, body, _ := own.call(http.MethodPost, "/session", map[string]string{"name": "alice", "password": "correct horse"}); status != http.StatusOK {
		t.Fatalf("password sign-in: %d %v", status, body)
	}
	token, device = api.signInOn(alice, "alice-browser")
	b = api.browser()
	if status, body := b.exchange(token); status != http.StatusOK {
		t.Fatalf("member's token again: %d %v", status, body)
	}
	if status, body, _ := own.call(http.MethodDelete, "/account/devices/"+device.ID.String(), nil); status != http.StatusNoContent {
		t.Fatalf("signing the own device out: %d %v", status, body)
	}
	if b.hasSession() {
		t.Error("the admin session stays after its device was signed out from My account")
	}
	if !own.hasSession() || !admin.hasSession() {
		t.Error("a password session ended with a device")
	}
}

// Changing one's password signs the account out everywhere but where it was
// changed: from an admin session taken from the web client, that is both the
// session and the web client's sign-in, which the session lasts as long as.
func TestOwnPasswordChangeKeepsTheWebClientTheSessionCameFrom(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 100)
	alice := api.createUser("alice", false)
	b := api.browser()
	token, _ := api.signInOn(alice, "alice-browser")
	if status, body := b.exchange(token); status != http.StatusOK {
		t.Fatalf("member's token: %d %v", status, body)
	}
	elsewhere, _ := api.signInOn(alice, "alice-phone")
	change := map[string]string{"currentPassword": "correct horse", "newPassword": "another horse"}
	if status, body, _ := b.call(http.MethodPut, "/account/password", change); status != http.StatusNoContent {
		t.Fatalf("password change: %d %v", status, body)
	}
	if !b.hasSession() {
		t.Error("the admin session that changed the password ended")
	}
	if _, _, err := api.store.DeviceByToken(t.Context(), token, ""); err != nil {
		t.Errorf("the web client the session came from: %v", err)
	}
	if _, _, err := api.store.DeviceByToken(t.Context(), elsewhere, ""); err == nil {
		t.Error("another device of the account stays signed in")
	}
}
