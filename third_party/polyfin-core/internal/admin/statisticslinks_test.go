package admin

import (
	"io"
	"log/slog"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/plays"
)

// statisticsAPI is an admin API keeping a playback history, whose
// titles the reader reaches as reached says.
func statisticsAPI(t *testing.T, reached *reachedItems, webClient bool) (testAPI, *plays.History) {
	t.Helper()
	var history *plays.History
	api := newTestAPI(t, 10, func(o *Options, deps testDeps) {
		history = plays.NewHistory(deps.pool, o.Accounts.Settings, slog.New(slog.NewTextHandler(io.Discard, nil)))
		o.Plays, o.ActivityTitles, o.WebClient = history, reached, webClient
	})
	return api, history
}

// played keeps a playback of title by user, an hour ago.
func played(t *testing.T, history *plays.History, user accounts.User, title plays.Title, shared bool) {
	t.Helper()
	start := time.Now().Add(-time.Hour)
	history.Record(t.Context(), plays.Change{Kind: plays.Stopped, Playback: plays.Playback{User: user.ID, UserName: user.Name, App: "Web",
		DeviceName: "Phone", Title: title, Started: start, LastReport: start.Add(time.Minute), Ended: start.Add(time.Minute),
		Played: time.Minute, Shared: shared}})
}

// Recent playbacks link the titles their reader still reaches, while the
// web player is served, as Recent activity does: a channel removed, or a
// title out of the reader's view, stays plain text.
func TestHistoryLinksTheTitlesTheReaderReaches(t *testing.T) {
	t.Parallel()
	shown, gone := accounts.ID{1}, accounts.ID{2}
	reached := &reachedItems{ids: []accounts.ID{shown}}
	api, history := statisticsAPI(t, reached, true)
	administrator := api.signedIn("root", true)
	member := api.signedIn("sam", false)
	sam := userNamed(t, api, "sam")
	played(t, history, sam, plays.Title{Item: shown, Kind: plays.Movie, Name: "Amélie"}, false)
	played(t, history, sam, plays.Title{Item: gone, Kind: plays.Channel, Name: "News", ChannelID: gone, ChannelName: "News"}, false)
	played(t, history, sam, plays.Title{Item: shown, Kind: plays.Movie, Name: "Amélie"}, false)

	linked := func(b browser, path string) map[string][]bool {
		t.Helper()
		var page struct {
			Items []historyEntryJSON `json:"items"`
		}
		if status := b.raw(http.MethodGet, path, "", &page); status != http.StatusOK {
			t.Fatalf("%s: %d", path, status)
		}
		links := map[string][]bool{}
		for _, e := range page.Items {
			links[e.Item.Name] = append(links[e.Item.Name], e.Linked)
		}
		return links
	}
	want := map[string][]bool{"Amélie": {true, true}, "News": {false}}
	for _, read := range []struct {
		who  browser
		path string
	}{{administrator, "/history"}, {member, "/account/history"}} {
		if got := linked(read.who, read.path); !slices.Equal(got["Amélie"], want["Amélie"]) || !slices.Equal(got["News"], want["News"]) {
			t.Errorf("%s: links %v, want %v", read.path, got, want)
		}
	}
	// One lookup per page, as its reader.
	if !slices.Equal(reached.asked, []string{"root", "sam"}) {
		t.Errorf("titles looked up for %v, want root then sam once each", reached.asked)
	}

	unserved, history := statisticsAPI(t, &reachedItems{ids: []accounts.ID{shown}}, false)
	reader := unserved.signedIn("root", true)
	played(t, history, userNamed(t, unserved, "root"), plays.Title{Item: shown, Kind: plays.Movie, Name: "Amélie"}, false)
	if got := linked(reader, "/history"); !slices.Equal(got["Amélie"], []bool{false}) {
		t.Errorf("without the web player: links %v, want none", got)
	}
}
