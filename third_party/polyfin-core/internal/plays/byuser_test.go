package plays

import (
	"slices"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
)

// Everyone's statistics tell who played each ranked title, the one who
// played longest first, the guests of share links together whoever shared
// the title; one user's statistics tell no one.
func TestRankedTitlesTellWhoPlayedThem(t *testing.T) {
	t.Parallel()
	h := newHistoryHarness(t)
	start := h.now.Add(-2 * time.Hour)
	keep := func(user accounts.User, title Title, played time.Duration, shared bool) {
		t.Helper()
		h.Record(t.Context(), Change{Kind: Stopped, Playback: Playback{User: user.ID, UserName: user.Name, App: "Web", DeviceName: "Phone",
			Title: title, Started: start, LastReport: start.Add(played), Ended: start.Add(played), Played: played, Shared: shared}})
	}
	keep(h.alice, movie, 20*time.Minute, false)
	keep(h.alice, movie, 30*time.Minute, false)
	keep(h.bob, movie, 90*time.Minute, false)
	keep(h.alice, movie, 10*time.Minute, true)
	keep(h.bob, movie, 5*time.Minute, true)
	keep(h.bob, pilot, 40*time.Minute, false)
	keep(h.alice, news, time.Hour, false)

	st, err := h.Statistics(t.Context(), Filter{Since: h.now.Add(-24 * time.Hour)}, Day, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Movies) != 1 || st.Movies[0].Plays != 5 {
		t.Fatalf("movies %+v, want Night Train played 5 times", st.Movies)
	}
	want := []RankedUser{
		{User: h.bob.ID, Name: "bob", Plays: 1, Played: 90 * time.Minute},
		{User: h.alice.ID, Name: "alice", Plays: 2, Played: 50 * time.Minute},
		{Shared: true, Plays: 2, Played: 15 * time.Minute},
	}
	if !slices.Equal(st.Movies[0].ByUser, want) {
		t.Errorf("who played Night Train: %+v, want %+v", st.Movies[0].ByUser, want)
	}
	if len(st.Series) != 1 || !slices.Equal(st.Series[0].ByUser, []RankedUser{{User: h.bob.ID, Name: "bob", Plays: 1, Played: 40 * time.Minute}}) {
		t.Errorf("series %+v, want Harbour played by bob", st.Series)
	}
	if len(st.Channels) != 1 || !slices.Equal(st.Channels[0].ByUser, []RankedUser{{User: h.alice.ID, Name: "alice", Plays: 1, Played: time.Hour}}) {
		t.Errorf("channels %+v, want News watched by alice", st.Channels)
	}

	own, err := h.Statistics(t.Context(), Filter{Since: h.now.Add(-24 * time.Hour), User: &h.alice.ID}, Day, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if len(own.Movies) != 1 || own.Movies[0].ByUser != nil {
		t.Errorf("alice's movies %+v, want Night Train with no one told", own.Movies)
	}
}
