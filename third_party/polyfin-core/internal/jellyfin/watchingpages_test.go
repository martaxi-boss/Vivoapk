package jellyfin

import (
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/userdata"
)

// Adapted from Polyfin 266a1b4, internal/jellyfin/watchingpages_test.go.
// Same reader and per-request statement counts as the library tests.
func (c *statementCounter) resumeReads(fragment string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	var count int
	for sql, n := range c.sent {
		if strings.Contains(sql, fragment) {
			count += n
		}
	}
	return count
}

func TestWatchingWindowClampsBeforeAddingTheOffset(t *testing.T) {
	t.Parallel()
	values := []int{1, 2, 3}
	for _, start := range []int{1, 2, math.MaxInt} {
		want := values[min(start, len(values)):]
		if got := window(values, start, math.MaxInt); !slices.Equal(got, want) {
			t.Errorf("page from %d: %v, want %v", start, got, want)
		}
	}
}

// A client asking for a single card may have to pass many episodes to
// find a movie, an episode in a particular series or a matching title.
func TestShortResumePagesReadSkippedItemsTogether(t *testing.T) {
	t.Parallel()
	const shows, episodes = 12, 16
	x := newAddonShows(t, shows, episodes)
	var history []userdata.Item
	var last []string
	for i := range shows {
		var page QueryResult
		id := x.series[fmt.Sprintf("Show %d", i)]
		if status := x.get(t, "/Shows/"+id+"/Episodes", x.token, &page); status != http.StatusOK || len(page.Items) != episodes {
			t.Fatalf("show %d: status %d, %d episodes", i, status, len(page.Items))
		}
		last = itemIDs(page.Items)
		for _, ep := range page.Items {
			history = append(history, userdata.Item{ID: mustID(t, ep.Id), Series: mustID(t, ep.SeriesId), Season: mustID(t, ep.SeasonId)})
		}
	}
	now := time.Now().UTC()
	if _, err := x.handler.UserData.ChangeEach(t.Context(), x.member.ID, history, func(_ userdata.Item, d *userdata.Data) {
		date := now
		now = now.Add(-time.Minute)
		d.Position, d.Runtime, d.LastPlayed = 10*time.Minute, 45*time.Minute, &date
	}); err != nil {
		t.Fatal(err)
	}
	counter := &statementCounter{}
	config := x.pool.Config()
	config.ConnConfig.Tracer = counter
	counted, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(counted.Close)
	options := x.handler.Options
	options.Library = library.New(counted, x.addons, options.Stremio, options.Logger, x.store.Settings)
	options.Library.SetFollowUps()
	options.UserData = userdata.New(counted)
	server := httptest.NewServer(New(options))
	t.Cleanup(server.Close)
	s := x
	s.url = server.URL
	check := func(query string, want []string, total, budget int) {
		t.Helper()
		counter.reset()
		var page QueryResult
		status := s.get(t, "/UserItems/Resume?"+query, x.token, &page)
		if status != http.StatusOK || page.TotalRecordCount != total || !slices.Equal(itemIDs(page.Items), want) {
			t.Errorf("%s: status %d, items %v, total %d", query, status, itemIDs(page.Items), page.TotalRecordCount)
		}
		if n := counter.resumeReads("SELECT id, key, data FROM items WHERE id = ANY"); n > budget {
			t.Errorf("%s: %d item reads for %d positions, want at most %d", query, n, len(history), budget)
		}
	}
	const short = "EnableTotalRecordCount=false&"
	check(short+"Limit=1&IncludeItemTypes=Movie", nil, 0, 0)
	check(short+"Limit=1&SearchTerm=missing", nil, 0, 22)
	parent := "ParentId=" + x.series["Show 11"]
	check(short+"StartIndex=1&Limit=3&"+parent, last[1:4], 3, 2)
	check("StartIndex=1&Limit=3&"+parent, last[1:4], episodes, 2)
	check(short+"StartIndex=1&Limit=2147483647&"+parent, last[1:], episodes-1, 2)
	check(short+"Limit=1", []string{history[0].ID.String()}, 1, 2)
	check(short+"StartIndex=8&Limit=0", nil, 0, 0)
	check(short+"StartIndex=-1&Limit=1", []string{history[0].ID.String()}, 1, 2)
}

func TestSeriesHistoryKeepsUsersAndPlaybackStatesSeparate(t *testing.T) {
	t.Parallel()
	x := newAddonShows(t, 2, 3)
	now := time.Now().UTC()
	x.played(t, "Show 0", "S1E1", now)
	x.started(t, "Show 0", "S1E2", now)
	x.started(t, "Show 1", "S1E1", now)
	other := x
	other.member = x.user("other", nil)
	other.token = x.signIn("other", "tv")
	other.started(t, "Show 0", "S1E3", now)
	parent := "&ParentId=" + x.series["Show 0"]
	for _, tc := range []struct {
		path, want string
	}{
		{"/Items?IsPlayed=true&Recursive=true&IncludeItemTypes=Episode", "Show 0 S1E1"},
		{"/Items?Filters=IsResumable&Recursive=true&IncludeItemTypes=Episode", "Show 0 S1E2"},
		{"/UserItems/Resume?Limit=10", "Show 0 S1E2"},
	} {
		if got, total := x.list(t, tc.path+parent); total != 1 || len(got) != 1 || got[0] != tc.want {
			t.Errorf("%s: %v, total %d, want only %s", tc.path, got, total, tc.want)
		}
	}
}

func TestHistoryUsesCurrentEpisodeFolder(t *testing.T) {
	t.Parallel()
	x := newAddonShows(t, 2, 4)
	ep := x.episode(t, "Show 0", "S1E2")
	now := time.Now().UTC()
	stale := userdata.Item{ID: mustID(t, ep.Id), Series: mustID(t, x.series["Show 1"])}
	if _, err := x.handler.UserData.Change(t.Context(), x.member.ID, []userdata.Item{stale}, func(d *userdata.Data) {
		d.Position, d.Runtime, d.LastPlayed = 10*time.Minute, 45*time.Minute, &now
	}); err != nil {
		t.Fatal(err)
	}
	for _, parent := range []string{x.series["Show 0"], ep.SeasonId, x.library} {
		got, total := x.list(t, "/UserItems/Resume?ParentId="+parent)
		if total != 1 || !slices.Equal(got, []string{"Show 0 S1E2"}) {
			t.Errorf("current folder %s: %v, total %d", parent, got, total)
		}
	}
	if got, total := x.list(t, "/UserItems/Resume?ParentId="+x.series["Show 1"]); total != 0 || len(got) != 0 {
		t.Errorf("stale folder: %v, total %d", got, total)
	}
}
