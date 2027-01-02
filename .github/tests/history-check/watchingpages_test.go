package jellyfin

import (
 "fmt"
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
func (c *statementCounter) resumeCount(fragment string) int {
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
		var durations []int64
		for range 11 {
		counter.reset()
		started := time.Now()
		var page QueryResult
		status := s.get(t, "/UserItems/Resume?"+query, x.token, &page)
		durations=append(durations,time.Since(started).Microseconds())
		if status != http.StatusOK || page.TotalRecordCount != total || !slices.Equal(itemIDs(page.Items), want) {
			t.Fatalf("%s: status %d, items %v, total %d", query, status, itemIDs(page.Items), page.TotalRecordCount)
		}
        }
        slices.Sort(durations)
        reads := counter.resumeCount("SELECT id, key, data FROM items WHERE id = ANY")
        t.Logf("HISTORY_CASE query=%s rows=%d reads=%d statements=%d median_us=%d p95_us=%d upstream_budget=%d", query,len(want), reads,counter.statements.Load(),durations[5],durations[10],budget)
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

}
