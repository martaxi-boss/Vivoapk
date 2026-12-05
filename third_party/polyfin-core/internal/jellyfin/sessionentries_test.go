package jellyfin

import (
	"net/http"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/activity"
)

// The handler has the activity log record each sign-out, once the
// device's session ended, and each app back online once a request of it
// is served: a request refused, from outside the local network for a user
// without remote access, records nothing, and the next one served does.
func TestSignOutsAndAppsBackOnlineAreInTheActivityLog(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	ctx := t.Context()
	s.user("alice", nil)
	bob := s.user("bob", func(c *accounts.UserChanges) { c.RemoteAccess = new(false) })
	entries := func(kind string) []string {
		t.Helper()
		page, err := s.activity.Entries(ctx, activity.Query{Types: []string{kind}, Language: "en"})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, e := range page.Entries {
			got = append(got, e.Name+" | "+*e.ShortOverview)
		}
		return got
	}

	if status, _ := s.call(http.MethodPost, "/Sessions/Logout", app("tv", s.signIn("alice", "tv")), nil); status != http.StatusNoContent {
		t.Fatalf("sign-out: %d", status)
	}
	if got := entries("SessionEnded"); len(got) != 1 || got[0] != "alice signed out of tv (Test App) | Address: 127.0.0.1" {
		t.Errorf("sign-outs: %q", got)
	}

	// Bob's phone, left unused for two hours, comes back from the internet,
	// is refused, then from home.
	token := s.signIn("bob", "phone")
	if _, err := s.pool.Exec(ctx, "UPDATE devices SET last_activity_at = now() - interval '2 hours' WHERE user_id = $1", bob.ID); err != nil {
		t.Fatal(err)
	}
	// The resolved tokens are forgotten, as any change of an account does.
	if _, err := s.store.UpdateUser(ctx, bob.ID, accounts.UserChanges{IsHidden: new(true)}, nil); err != nil {
		t.Fatal(err)
	}
	if status, _ := connected(t, s, "203.0.113.9:50000")(http.MethodGet, "/Users/Me", app("phone", token), nil); status != http.StatusForbidden {
		t.Fatalf("from the internet: %d", status)
	}
	if got := entries("SessionStarted"); len(got) != 0 {
		t.Errorf("after a refused request: %q", got)
	}
	if status, _ := connected(t, s, "192.168.1.20:50000")(http.MethodGet, "/Users/Me", app("phone", token), nil); status != http.StatusOK {
		t.Fatalf("from home: %d", status)
	}
	if status, _ := connected(t, s, "192.168.1.20:50000")(http.MethodGet, "/Users/Me", app("phone", token), nil); status != http.StatusOK {
		t.Fatalf("from home again: %d", status)
	}
	if got := entries("SessionStarted"); len(got) != 1 || got[0] != "bob is back online on phone (Test App) | Address: 192.168.1.20" {
		t.Errorf("back online: %q", got)
	}
}
