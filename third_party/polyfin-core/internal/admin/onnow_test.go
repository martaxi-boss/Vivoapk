package admin

import (
	"net/http"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
)

// A user chooses under My account whether On Now lists only their
// favorite channels, and resetting their preferences turns it off again.
// The choice is offered to a user with Live TV.
func TestUsersChooseFavoriteChannelsOnlyForOnNow(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 10)
	member := api.signedIn("member", false)
	if status, body, _ := member.call(http.MethodGet, "/account/on-now", nil); status != http.StatusOK || body["favoritesOnly"] != false ||
		body["available"] != true {
		t.Fatalf("by default: %d %v", status, body)
	}
	if status, _, _ := member.call(http.MethodPut, "/account/on-now", map[string]any{}); status != http.StatusBadRequest {
		t.Errorf("without a choice: %d", status)
	}
	if status, body, _ := member.call(http.MethodPut, "/account/on-now", map[string]bool{"favoritesOnly": true}); status != http.StatusOK ||
		body["favoritesOnly"] != true {
		t.Errorf("turning it on: %d %v", status, body)
	}
	if status, body, _ := member.call(http.MethodGet, "/account/on-now", nil); status != http.StatusOK || body["favoritesOnly"] != true {
		t.Errorf("once on: %d %v", status, body)
	}
	if status, _, _ := member.call(http.MethodPost, "/account/preferences/reset", nil); status != http.StatusNoContent {
		t.Fatalf("resetting: %d", status)
	}
	if status, body, _ := member.call(http.MethodGet, "/account/on-now", nil); status != http.StatusOK || body["favoritesOnly"] != false {
		t.Errorf("after the reset: %d %v", status, body)
	}
	users, err := api.store.Users(t.Context())
	if err != nil || len(users) != 1 {
		t.Fatalf("users: %+v %v", users, err)
	}
	if _, err := api.store.UpdateUser(t.Context(), users[0].ID, accounts.UserChanges{LiveTv: new(false)}, nil); err != nil {
		t.Fatal(err)
	}
	if status, body, _ := member.call(http.MethodGet, "/account/on-now", nil); status != http.StatusOK || body["available"] != false {
		t.Errorf("without Live TV: %d %v", status, body)
	}
}
