package admin

import (
	"net/http"
	"slices"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/plays"
)

// Most played tells administrators who played each title, the guests of
// share links as one line; one user's statistics, and a member's own,
// tell no one.
func TestMostPlayedTellsAdministratorsWhoPlayed(t *testing.T) {
	t.Parallel()
	api, history := statisticsAPI(t, &reachedItems{}, true)
	administrator := api.signedIn("root", true)
	member := api.signedIn("sam", false)
	sam, root := userNamed(t, api, "sam"), userNamed(t, api, "root")
	movie := plays.Title{Item: accounts.ID{7}, Kind: plays.Movie, Name: "Amélie"}
	played(t, history, sam, movie, false)
	played(t, history, sam, movie, false)
	played(t, history, root, movie, false)
	played(t, history, root, movie, true)

	type answer struct {
		Movies []statRankedJSON `json:"movies"`
	}
	read := func(b browser, path string) answer {
		t.Helper()
		var body answer
		if status := b.raw(http.MethodGet, path, "", &body); status != http.StatusOK || len(body.Movies) != 1 {
			t.Fatalf("%s: %d %+v", path, status, body)
		}
		return body
	}
	all := read(administrator, "/statistics")
	want := []statRankedUserJSON{
		{ID: sam.ID.String(), Name: "sam", Plays: 2, Played: 120},
		{ID: root.ID.String(), Name: "root", Plays: 1, Played: 60},
		{Shared: true, Plays: 1, Played: 60},
	}
	if !slices.Equal(all.Movies[0].ByUser, want) {
		t.Errorf("who played Amélie: %+v, want %+v", all.Movies[0].ByUser, want)
	}
	for _, one := range []answer{read(administrator, "/statistics?user="+sam.ID.String()), read(member, "/account/statistics")} {
		if one.Movies[0].ByUser != nil {
			t.Errorf("one user's statistics: who played %+v, want no one told", one.Movies[0].ByUser)
		}
	}
}
