package jellyfin

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/quickconnect"
)

// Each Quick Connect sign-in Polyfin refuses is logged with its reason,
// the app and device it names and its address, and the user once known,
// Silo's canceled and used requests included; a poll of an unknown secret
// or while Quick Connect is off too, and a poll still waiting is not. One
// reason from one address is logged once a minute. No secret or code is
// ever logged.
func TestQuickConnectRefusalsAreLoggedWithTheirReason(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	s.warnings.all.Store(true)
	start := time.Now()
	var clock atomic.Pointer[time.Time]
	clock.Store(&start)
	s.handler.now = func() time.Time { return *clock.Load() }
	alice := s.user("alice", nil)
	ended := s.user("ended", func(c *accounts.UserChanges) { c.EndsOn = new(start.AddDate(0, 0, -1)) })
	local := s.user("local", func(c *accounts.UserChanges) { c.RemoteAccess = new(false) })
	removed := s.user("removed", nil)
	home, cafe := connected(t, s, "192.168.1.20:50000"), connected(t, s, "203.0.113.9:50000")

	var given []string
	ask := func(call func(string, string, string, any) (int, []byte), device string) QuickConnectResult {
		request := initiated(t, call, device)
		given = append(given, request.Secret, request.Code)
		return request
	}
	approve := func(request QuickConnectResult, user accounts.User) {
		t.Helper()
		if err := s.handler.QuickConnect.Authorize(request.Code, user.ID); err != nil {
			t.Fatal(err)
		}
	}
	signIn := func(call func(string, string, string, any) (int, []byte), device, secret string) int {
		status, _ := call(http.MethodPost, "/Users/AuthenticateWithQuickConnect", app(device, ""), map[string]string{"Secret": secret})
		return status
	}
	poll := func(call func(string, string, string, any) (int, []byte), device, secret string) int {
		status, _ := call(http.MethodGet, "/QuickConnect/Connect?secret="+secret, app(device, ""), nil)
		return status
	}

	const unknown = "0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF"
	given = append(given, unknown)
	if status := signIn(home, "tv", unknown); status != http.StatusNotFound {
		t.Errorf("an unknown secret: %d, want 404", status)
	}
	if status := poll(home, "tv", unknown); status != http.StatusNotFound {
		t.Errorf("a poll of an unknown secret: %d, want 404", status)
	}

	pending := ask(home, "console")
	for range 3 {
		if status := poll(home, "console", pending.Secret); status != http.StatusOK {
			t.Errorf("a poll waiting for approval: %d, want 200", status)
		}
		if status := signIn(home, "console", pending.Secret); status != http.StatusNotFound {
			t.Errorf("a sign-in before approval: %d, want 404", status)
		}
	}

	denied := ask(home, "radio")
	if err := s.handler.QuickConnect.Deny(denied.Code); err != nil {
		t.Fatal(err)
	}
	if status := signIn(home, "radio", denied.Secret); status != http.StatusNotFound {
		t.Errorf("a denied request: %d, want 404", status)
	}

	taken := ask(home, "tv")
	approve(taken, alice)
	if status := signIn(home, "tv", taken.Secret); status != http.StatusOK {
		t.Fatalf("the approved TV: %d", status)
	}
	if status := signIn(home, "laptop", taken.Secret); status != http.StatusNotFound {
		t.Errorf("another device with the TV's secret: %d, want 404", status)
	}

	endedRequest := ask(home, "box")
	approve(endedRequest, ended)
	if status := signIn(home, "box", endedRequest.Secret); status != http.StatusForbidden {
		t.Errorf("an ended account: %d, want 403", status)
	}

	remote := ask(cafe, "phone")
	approve(remote, local)
	if status := signIn(cafe, "phone", remote.Secret); status != http.StatusForbidden {
		t.Errorf("an account without remote access from outside: %d, want 403", status)
	}

	orphan := ask(home, "stick")
	approve(orphan, removed)
	if err := s.store.DeleteUser(t.Context(), removed.ID); err != nil {
		t.Fatal(err)
	}
	if status := signIn(home, "stick", orphan.Secret); status != http.StatusNotFound {
		t.Errorf("a removed account: %d, want 404", status)
	}

	// Silo's TV apps: a request the app canceled, and one it signed in
	// with once, each asked from its own address.
	silo := func(address, device string) quickconnect.Request {
		t.Helper()
		request, err := s.handler.QuickConnect.InitiateSilo(quickconnect.Origin{Address: address}, device+"-id", device, "tvos", "Silo", "1.0")
		if err != nil {
			t.Fatal(err)
		}
		given = append(given, request.Secret, request.Code)
		return request
	}
	canceled := silo("192.168.1.31", "silo-a")
	if _, err := s.handler.QuickConnect.Cancel(canceled.Secret); err != nil {
		t.Fatal(err)
	}
	if status := signIn(connected(t, s, "192.168.1.31:50000"), "silo-a", canceled.Secret); status != http.StatusNotFound {
		t.Errorf("a Silo request its app canceled: %d, want 404", status)
	}
	used := silo("192.168.1.32", "silo-b")
	if err := s.handler.QuickConnect.Authorize(used.Code, alice.ID); err != nil {
		t.Fatal(err)
	}
	room := connected(t, s, "192.168.1.32:50000")
	if status := signIn(room, "silo-b", used.Secret); status != http.StatusOK {
		t.Fatalf("the Silo TV's sign-in: %d", status)
	}
	if status := signIn(room, "silo-b", used.Secret); status != http.StatusNotFound {
		t.Errorf("a Silo request used once already: %d, want 404", status)
	}

	const signInRefused, pollRefused = "A Quick Connect sign-in was refused", "A Quick Connect poll was refused"
	type logged struct{ reason, device, address, user string }
	got := func(message string) []logged {
		var found []logged
		for _, attrs := range s.warnings.attrsOf(message) {
			if attrs["client"] != "Test App" {
				t.Errorf("%s: client %q, want the app's name", message, attrs["client"])
			}
			found = append(found, logged{attrs["reason"], attrs["device"], attrs["address"], attrs["user"]})
		}
		return found
	}
	want := []logged{
		{quickconnect.RefusedExpired, "tv", "192.168.1.20", ""},
		{quickconnect.RefusedPending, "console", "192.168.1.20", ""},
		{quickconnect.RefusedDenied, "radio", "192.168.1.20", ""},
		{refusedDevice, "laptop", "192.168.1.20", ""},
		{refusedAccount, "box", "192.168.1.20", "ended"},
		{refusedNetwork, "phone", "203.0.113.9", "local"},
		{refusedRemoved, "stick", "192.168.1.20", ""},
		{quickconnect.RefusedCanceled, "silo-a", "192.168.1.31", ""},
		{quickconnect.RefusedUsed, "silo-b", "192.168.1.32", ""},
	}
	if found := got(signInRefused); !slices.Equal(found, want) {
		t.Errorf("sign-ins refused:\n got %v\nwant %v", found, want)
	}
	if found, want := got(pollRefused), []logged{{quickconnect.RefusedExpired, "tv", "192.168.1.20", ""}}; !slices.Equal(found, want) {
		t.Errorf("polls refused: %v, want %v", found, want)
	}

	// A minute later, the same refusal is logged again; from another
	// address at once.
	if status := signIn(cafe, "console", pending.Secret); status != http.StatusNotFound {
		t.Errorf("a sign-in before approval from elsewhere: %d, want 404", status)
	}
	later := start.Add(refusalInterval)
	clock.Store(&later)
	if status := signIn(home, "console", pending.Secret); status != http.StatusNotFound {
		t.Errorf("a sign-in before approval a minute later: %d, want 404", status)
	}
	pendingLogged := 0
	for _, entry := range got(signInRefused) {
		if entry.reason == quickconnect.RefusedPending {
			pendingLogged++
		}
	}
	if pendingLogged != 3 {
		t.Errorf("sign-ins before approval logged %d times, want 3: once, once from elsewhere, once a minute later", pendingLogged)
	}

	s.setting(t, func(settings *accounts.Settings) { settings.QuickConnectEnabled = false })
	if status := signIn(home, "console", pending.Secret); status != http.StatusUnauthorized {
		t.Errorf("a sign-in with Quick Connect off: %d, want 401", status)
	}
	if found := got(signInRefused); len(found) == 0 || found[len(found)-1].reason != refusedOff {
		t.Errorf("the last sign-in refused: %v, want %q", found, refusedOff)
	}
	if status := poll(home, "console", pending.Secret); status != http.StatusUnauthorized {
		t.Errorf("a poll with Quick Connect off: %d, want 401", status)
	}
	if found := got(pollRefused); len(found) == 0 || found[len(found)-1].reason != refusedOff {
		t.Errorf("the last poll refused: %v, want %q", found, refusedOff)
	}

	for _, message := range []string{signInRefused, pollRefused} {
		for _, attrs := range s.warnings.attrsOf(message) {
			for key, value := range attrs {
				for _, secret := range given {
					if strings.Contains(value, secret) {
						t.Errorf("%s: %s=%q holds a secret or code", message, key, value)
					}
				}
			}
		}
	}
}

// The refusals remembered stay within maxRefusals: past them, new ones go
// unlogged, and a minute later the expired ones give way.
func TestQuickConnectRefusalsAreBounded(t *testing.T) {
	t.Parallel()
	logged := &warnings{}
	logged.all.Store(true)
	now := time.Now()
	q := newQuickConnectRefusals(slog.New(logged), func() time.Time { return now })
	refuse := func(address string) int {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/QuickConnect/Connect", http.NoBody)
		r.RemoteAddr = address + ":50000"
		q.poll(r, quickconnect.RefusedExpired)
		return len(logged.attrsOf("A Quick Connect poll was refused"))
	}
	for i := range maxRefusals {
		refuse(fmt.Sprintf("10.0.%d.%d", i/250, i%250))
	}
	if n := refuse("192.168.1.20"); n != maxRefusals || len(q.logged) != maxRefusals {
		t.Errorf("past the bound: %d logged, %d remembered, want %d of each", n, len(q.logged), maxRefusals)
	}
	now = now.Add(refusalInterval)
	if n := refuse("192.168.1.20"); n != maxRefusals+1 || len(q.logged) != 1 {
		t.Errorf("a minute later: %d logged, %d remembered, want %d and 1", n, len(q.logged), maxRefusals+1)
	}
}

// One IPv6 client holds its whole /64, as the store counts it: refusals
// from thousands of its addresses are logged once, under the address seen,
// and take no room from the others. The home TV's refusal right after is
// logged.
func TestQuickConnectRefusalsCountAnIPv6ClientByItsPrefix(t *testing.T) {
	t.Parallel()
	logged := &warnings{}
	logged.all.Store(true)
	now := time.Now()
	q := newQuickConnectRefusals(slog.New(logged), func() time.Time { return now })
	refuse := func(remote string) {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/QuickConnect/Connect", http.NoBody)
		r.RemoteAddr = remote
		q.poll(r, quickconnect.RefusedExpired)
	}
	for i := range 5 * maxRefusals {
		refuse(fmt.Sprintf("[2001:db8:1:2::%x]:50000", i+1))
	}
	refuse("192.168.1.20:50000")
	var addresses []string
	for _, attrs := range logged.attrsOf("A Quick Connect poll was refused") {
		addresses = append(addresses, attrs["address"])
	}
	if want := []string{"2001:db8:1:2::1", "192.168.1.20"}; !slices.Equal(addresses, want) {
		t.Errorf("refusals logged from: %v, want %v", addresses, want)
	}
}

// A code an app such as the web player approves and Polyfin refuses is
// logged with why, for the user who gave it and from their address, never
// with the code: one no device waits with, and one already approved.
func TestRefusedQuickConnectApprovalsAreLoggedWithWhy(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	s.warnings.all.Store(true)
	s.user("alice", nil)
	web := app("browser", s.signIn("alice", "browser"))
	tv := initiated(t, s.call, "tv")
	authorize := func(code string) int {
		status, _ := s.call(http.MethodPost, "/QuickConnect/Authorize?code="+code, web, nil)
		return status
	}
	unknown := fmt.Sprintf("%06d", (mustCode(t, tv.Code)+1)%1_000_000)
	if status := authorize(unknown); status != http.StatusNotFound {
		t.Errorf("an unknown code: %d, want 404", status)
	}
	if status := authorize(tv.Code); status != http.StatusOK {
		t.Fatalf("the TV's code: %d", status)
	}
	if status := authorize(tv.Code); status != http.StatusNotFound {
		t.Errorf("the TV's code again: %d, want 404", status)
	}
	logged := s.warnings.attrsOf("A Quick Connect code was refused")
	var reasons []string
	for _, attrs := range logged {
		reasons = append(reasons, attrs["reason"])
		if attrs["user"] != "alice" || attrs["address"] == "" {
			t.Errorf("a refusal without its user and address: %v", attrs)
		}
		for key, value := range attrs {
			if strings.Contains(value, tv.Code) || strings.Contains(value, unknown) || strings.Contains(value, tv.Secret) {
				t.Errorf("%s=%q holds a code or the secret", key, value)
			}
		}
	}
	if want := []string{quickconnect.RefusedExpired, quickconnect.RefusedApproved}; !slices.Equal(reasons, want) {
		t.Errorf("refusals logged: %q, want %q", reasons, want)
	}
}

// mustCode reads a code's digits.
func mustCode(t *testing.T, code string) int {
	t.Helper()
	number, err := strconv.Atoi(code)
	if err != nil {
		t.Fatal(err)
	}
	return number
}
