package jellyfin

import (
	"maps"
	"testing"
)

// A series' page in Silo's apps names the episode order an administrator
// chose for it: the TMDB episode group its seasons come from, by TMDB's
// identifier and name, the group's own seasons, its files and its streams
// as aired. It names none while the series shows as aired, or in an order
// TMDB gives it no group of.
func TestSiloAppsNameTheEpisodeOrder(t *testing.T) {
	t.Parallel()
	o := newOrderedShow(t)
	allowSilo(t, o.testServer)
	a := servingSilo(t, o.testServer)
	token, profile := a.signIn(t, "admin")
	order := func() map[string]any {
		t.Helper()
		var detail struct {
			EpisodeOrder map[string]any `json:"episode_order"`
		}
		a.get(t, "/api/v2/catalog/items/"+o.series, token, profile, &detail)
		return detail.EpisodeOrder
	}
	if got := order(); got != nil {
		t.Errorf("as aired: %v", got)
	}
	o.order(t, "dvd")
	want := map[string]any{"provider": "tmdb", "order_id": "dvd", "order_name": "DVD", "layout": "seasons", "file_order": "",
		"custom_arrangement": false}
	if got := order(); !maps.Equal(got, want) {
		t.Errorf("dvd: %v, want %v", got, want)
	}
	o.order(t, "absolute")
	if got := order(); got != nil {
		t.Errorf("an order without a group: %v", got)
	}
}
