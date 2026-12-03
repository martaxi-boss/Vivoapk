package jellyfin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/cache"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/stremio"
)

// rowsCatalog is a catalog of catalogsAddon.
type rowsCatalog struct {
	kind, id, name string
	titles         []stremio.Meta
}

// catalogsAddon serves catalogs, each on one page, and the descriptions of
// their titles, each after delay, counting those it serves in described.
func catalogsAddon(t *testing.T, id string, catalogs []rowsCatalog, described *atomic.Int32, delay time.Duration) string {
	t.Helper()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimSuffix(r.URL.EscapedPath(), ".json")
		switch {
		case path == "/manifest":
			manifest := stremio.Manifest{ID: id, Name: id, Version: "1", Types: []string{"movie", "series"},
				Resources: []stremio.Resource{{Name: "catalog"}, {Name: "meta"}}}
			for _, c := range catalogs {
				manifest.Catalogs = append(manifest.Catalogs, stremio.Catalog{Type: c.kind, ID: c.id, Name: c.name})
			}
			_ = json.NewEncoder(w).Encode(manifest)
		case strings.HasPrefix(path, "/poster/"):
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(tinyPNG)
		case strings.Contains(path, "skip="):
			_ = json.NewEncoder(w).Encode(map[string]any{"metas": []stremio.Meta{}})
		case strings.HasPrefix(path, "/catalog/"):
			for _, c := range catalogs {
				if path == "/catalog/"+c.kind+"/"+c.id {
					metas := make([]stremio.Meta, len(c.titles))
					for i, m := range c.titles {
						metas[i] = withPoster(m, server.URL)
						metas[i].Videos = nil
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"metas": metas})
					return
				}
			}
			http.NotFound(w, r)
		case strings.HasPrefix(path, "/meta/"):
			wanted := path[strings.LastIndex(path, "/")+1:]
			for _, c := range catalogs {
				for _, m := range c.titles {
					if m.ID == wanted {
						described.Add(1)
						time.Sleep(delay)
						_ = json.NewEncoder(w).Encode(map[string]any{"meta": withPoster(m, server.URL)})
						return
					}
				}
			}
			http.NotFound(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL + "/manifest.json"
}

// tinyPNG is a 1x1 PNG image.
var tinyPNG = []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00,
	0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x44, 0x41, 0x54,
	0x78, 0x9c, 0x63, 0x60, 0x00, 0x02, 0x00, 0x00, 0x05, 0x00, 0x01, 0xe9, 0xfa, 0xdc, 0xd8, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e,
	0x44, 0xae, 0x42, 0x60, 0x82}

// withPoster gives m its poster on the addon's server, unless it has
// none: a poster "none" stands for none.
func withPoster(m stremio.Meta, base string) stremio.Meta {
	if m.Poster == "none" {
		m.Poster = ""
	} else {
		m.Poster = base + "/poster/" + m.ID + ".png"
	}
	return m
}

// rowsMovies are count movies named after name, numbered from 1, rated
// 5 to 9 in turn (the first 6), out a year apart from year, two hours
// long. The seventh has no poster.
func rowsMovies(name, idBase string, count, year int) []stremio.Meta {
	var movies []stremio.Meta
	for i := 1; i <= count; i++ {
		m := stremio.Meta{ID: fmt.Sprintf("tt%s%02d", idBase, i), Type: "movie", Name: fmt.Sprintf("%s %02d", name, i),
			Released: fmt.Sprintf("%d-01-01T00:00:00.000Z", year+i), ReleaseInfo: stremio.Text(fmt.Sprint(year + i)),
			ImdbRating: stremio.Text(fmt.Sprintf("%d.0", 5+i%5)), Runtime: "120 min", Genres: []string{"Drama"},
			Extras: &stremio.Extras{Certification: "PG"}}
		if i == 7 {
			m.Poster = "none"
		}
		movies = append(movies, m)
	}
	return movies
}

// rowsShows are count series, each with a special, three episodes in its
// first season and two in its second.
func rowsShows(count int) []stremio.Meta {
	var shows []stremio.Meta
	for i := 1; i <= count; i++ {
		id := fmt.Sprintf("tt20000%02d", i)
		m := stremio.Meta{ID: id, Type: "series", Name: fmt.Sprintf("Show %02d", i), Released: fmt.Sprintf("%d-01-01T00:00:00.000Z", 2000+i),
			ReleaseInfo: stremio.Text(fmt.Sprint(2000 + i)), ImdbRating: "7.0", Genres: []string{"Drama"}, Extras: &stremio.Extras{Certification: "TV-PG"}}
		if i == 3 {
			m.Extras.Certification = "TV-MA"
		}
		for _, place := range [][2]int{{0, 1}, {1, 1}, {1, 2}, {1, 3}, {2, 1}, {2, 2}} {
			m.Videos = append(m.Videos, stremio.Video{ID: fmt.Sprintf("%s:%d:%d", id, place[0], place[1]), Title: fmt.Sprintf("Episode %d.%d", place[0], place[1]),
				Season: stremio.Number(place[0]), Episode: stremio.Number(place[1]), Released: fmt.Sprintf("2001-%02d-%02dT00:00:00.000Z", place[0]+1, place[1])})
		}
		shows = append(shows, m)
	}
	return shows
}

// rowsLibraries are the shared libraries the tests of listings without a
// folder read: 20 movies, 8 series and 10 more movies, in that order.
func rowsLibraries() []rowsCatalog {
	top := rowsMovies("Top movie", "10000", 20, 1990)
	top[1].Genres = []string{"Crime"}
	top[2].Extras.Certification = "R"
	return []rowsCatalog{
		{"movie", "top", "Top movies", top},
		{"series", "shows", "Top series", rowsShows(8)},
		{"movie", "more", "More movies", rowsMovies("More movie", "30000", 10, 2010)},
	}
}

// rows is a server with rowsLibraries, a member signed in, and the
// identifiers of the libraries and their titles by name. Every title is
// described (see learn).
type rows struct {
	testServer
	member accounts.User
	token  string
	ids    map[string]string
	views  map[string]string
}

func newRows(t *testing.T) rows {
	t.Helper()
	s := newTestServer(t, 10)
	s.waitForEveryLookup()
	r := rows{testServer: s, member: s.user("member", nil), ids: map[string]string{}}
	if _, err := s.addons.Install(t.Context(), addons.Shared(), catalogsAddon(t, "rows", rowsLibraries(), &atomic.Int32{}, 0), false); err != nil {
		t.Fatal(err)
	}
	r.token = s.signIn("member", "tv")
	r.views = s.viewIDs(t, r.token)
	r.learn(t, r.token, "Top movies", "Top series", "More movies")
	return r
}

// learn lists libraries for token, and notes their titles' identifiers.
func (r rows) learn(t *testing.T, token string, libraries ...string) {
	t.Helper()
	views := r.viewIDs(t, token)
	var titles []string
	for _, name := range libraries {
		var page QueryResult
		if status := r.get(t, "/Items?ParentId="+views[name]+"&Limit=100", token, &page); status != http.StatusOK || len(page.Items) == 0 {
			t.Fatalf("%s: %d %v", name, status, itemNames(page.Items))
		}
		for _, item := range page.Items {
			r.ids[item.Name] = item.Id
			titles = append(titles, item.Id)
		}
	}
	// Their ratings and genres are then known, as after any visit.
	var opened QueryResult
	if status := r.get(t, "/Items?Ids="+strings.Join(titles, ","), token, &opened); status != http.StatusOK || len(opened.Items) != len(titles) {
		t.Fatalf("opening %d titles: %d, %d", len(titles), status, len(opened.Items))
	}
}

// list answers path for token.
func (r rows) list(t *testing.T, path, token string) QueryResult {
	t.Helper()
	var page QueryResult
	if status, body := r.call(http.MethodGet, path, app("tv", token), nil); status != http.StatusOK {
		t.Fatalf("%s: %d %s", path, status, body)
	} else if err := json.Unmarshal(body, &page); err != nil {
		t.Fatalf("%s: %v in %s", path, err, body)
	}
	return page
}

// latest answers /Items/Latest at query for token.
func (r rows) latest(t *testing.T, query, token string) []BaseItemDto {
	t.Helper()
	var items []BaseItemDto
	if status, body := r.call(http.MethodGet, "/Items/Latest?"+query, app("tv", token), nil); status != http.StatusOK {
		t.Fatalf("latest %s: %d %s", query, status, body)
	} else if err := json.Unmarshal(body, &items); err != nil {
		t.Fatalf("latest %s: %v in %s", query, err, body)
	}
	return items
}

func (r rows) post(t *testing.T, path string, body any, want int) {
	t.Helper()
	if status, answer := r.call(http.MethodPost, path, app("tv", r.token), body); status != want {
		t.Fatalf("%s: %d %s", path, status, answer)
	}
}

// odinRequests are the listings Odin's home screen sends without a folder
// (fields and images left out), and the one of Swiftfin's Recently Added.
var odinRequests = []string{
	"/Items?IncludeItemTypes=Movie&Recursive=true&SortBy=DateCreated&SortOrder=Descending&Limit=100&Fields=DateCreated",
	"/Items?IncludeItemTypes=Series&Recursive=true&SortBy=DateCreated&SortOrder=Descending&Limit=100&Fields=DateCreated",
	"/Items?IncludeItemTypes=Movie,Series&Recursive=true&Filters=IsUnplayed&ImageTypes=Primary&SortBy=Random&SortOrder=Ascending&IsMissing=false&Limit=240&StartIndex=0",
	"/Items?IncludeItemTypes=Movie,Series&Recursive=true&Filters=IsUnplayed&ImageTypes=Primary&SortBy=DateCreated,SortName&SortOrder=Ascending&IsMissing=false&Limit=24&Fields=DateCreated",
	"/Items?IncludeItemTypes=Movie&Recursive=true&Filters=IsUnplayed&MinCommunityRating=6.8&SortBy=Random&IsMissing=false&Limit=80",
	"/Items?IncludeItemTypes=Episode&Recursive=true&ParentIndexNumber=1&IndexNumber=1&Filters=IsUnplayed&SortBy=Random&IsMissing=false&Limit=100",
	"/Items?IncludeItemTypes=Movie,Episode&Recursive=true&SortBy=DatePlayed&SortOrder=Descending&Limit=1000",
}

// swiftfinRecentlyAdded is what Swiftfin's Recently Added row asks.
const swiftfinRecentlyAdded = "/Items?enableUserData=true&includeItemTypes=Movie,Series&recursive=true&sortBy=DateCreated&sortOrder=Descending&limit=20&startIndex=0"

// The listings Odin's home screen sends without a folder are answered
// from the first page of each of the user's libraries, narrowed and
// sorted as asked: by date added (when Polyfin first saw a title in its
// catalog), unplayed, with a poster, rated at least, at random in pages
// that follow one draw; the first episode of each series whose episodes
// Polyfin knows, the others read in the background; what the user played
// or started, the last first; and the latest of each library in turn.
// Swiftfin's Recently Added row is answered too.
func TestOdinHomeRowsWithoutAFolderAreAnswered(t *testing.T) {
	t.Parallel()
	r := newRows(t)
	// The member played a movie, then the first episode of a series, then
	// started another movie.
	r.post(t, "/UserPlayedItems/"+r.ids["Top movie 01"], nil, http.StatusOK)
	firstEpisode := r.list(t, "/Shows/"+r.ids["Show 01"]+"/Episodes?season=1", r.token)
	if len(firstEpisode.Items) != 3 || firstEpisode.Items[0].Name != "Episode 1.1" {
		t.Fatalf("Show 01's first season: %v", itemNames(firstEpisode.Items))
	}
	time.Sleep(10 * time.Millisecond)
	r.post(t, "/UserPlayedItems/"+firstEpisode.Items[0].Id, nil, http.StatusOK)
	time.Sleep(10 * time.Millisecond)
	r.post(t, "/Sessions/Playing", map[string]any{"ItemId": r.ids["More movie 02"], "PositionTicks": 0}, http.StatusNoContent)
	r.post(t, "/Sessions/Playing/Stopped", map[string]any{"ItemId": r.ids["More movie 02"], "PositionTicks": int64(12_000_000_000)}, http.StatusNoContent)
	// More movie 10 came into its catalog after the others.
	waitForArrival(t, r.testServer, r.ids["More movie 10"])
	if _, err := r.pool.Exec(t.Context(), "UPDATE catalog_arrivals SET first_seen = now() + interval '1 hour' WHERE item_id = $1",
		mustID(t, r.ids["More movie 10"])); err != nil {
		t.Fatal(err)
	}

	// 1 and 2: by date added, newest first.
	// The dates added the titles tell go down, or up (see dateAdded).
	byDate := func(page QueryResult, descending bool) {
		t.Helper()
		for i := 1; i < len(page.Items); i++ {
			a, b := page.Items[i-1].DateCreated, page.Items[i].DateCreated
			if a == nil || b == nil {
				t.Fatalf("no date added: %v", itemNames(page.Items))
			}
			if later := time.Time(*b).After(time.Time(*a)); later == descending && !time.Time(*a).Equal(time.Time(*b)) {
				t.Errorf("%s (%v) then %s (%v)", page.Items[i-1].Name, time.Time(*a), page.Items[i].Name, time.Time(*b))
			}
		}
	}
	movies := r.list(t, odinRequests[0], r.token)
	if len(movies.Items) != 30 || movies.TotalRecordCount != 30 || movies.Items[0].Name != "More movie 10" {
		t.Errorf("movies by date added: %d of %d, %v", len(movies.Items), movies.TotalRecordCount, itemNames(movies.Items))
	}
	byDate(movies, true)
	if !slices.ContainsFunc(movies.Items, func(item BaseItemDto) bool { return item.Name == "Top movie 01" }) {
		t.Errorf("a played movie left out without a filter: %v", itemNames(movies.Items))
	}
	shows := r.list(t, odinRequests[1], r.token)
	if len(shows.Items) != 8 || shows.TotalRecordCount != 8 || slices.ContainsFunc(shows.Items, func(item BaseItemDto) bool { return item.Type != "Series" }) {
		t.Errorf("series by date added: %v", itemNames(shows.Items))
	}

	// 3: unplayed, with a poster, at random: the played movie and the two
	// without a poster are left out; a series one episode of which was
	// played stays.
	unplayed := r.list(t, odinRequests[2], r.token)
	names := itemNames(unplayed.Items)
	if len(names) != 35 || unplayed.TotalRecordCount != 35 || slices.Contains(names, "Top movie 01") || slices.Contains(names, "Top movie 07") ||
		slices.Contains(names, "More movie 07") || !slices.Contains(names, "Show 01") {
		t.Errorf("unplayed at random: %d of %d, %v", len(names), unplayed.TotalRecordCount, names)
	}
	// Its pages follow one draw.
	paged := strings.Replace(odinRequests[2], "&Limit=240&StartIndex=0", "", 1)
	first := itemNames(r.list(t, paged+"&Limit=10&StartIndex=0", r.token).Items)
	second := r.list(t, paged+"&Limit=10&StartIndex=10", r.token)
	both := append(slices.Clone(first), itemNames(second.Items)...)
	slices.Sort(both)
	if len(both) != 20 || len(slices.Compact(both)) != 20 || second.TotalRecordCount != 35 {
		t.Errorf("pages at random: %v then %v of %d", first, itemNames(second.Items), second.TotalRecordCount)
	}

	// 4: unplayed with a poster, added first first.
	oldest := r.list(t, odinRequests[3], r.token)
	if len(oldest.Items) != 24 || oldest.TotalRecordCount != 35 || slices.Contains(itemNames(oldest.Items), "Top movie 01") {
		t.Errorf("unplayed, oldest first: %d of %d, %v", len(oldest.Items), oldest.TotalRecordCount, itemNames(oldest.Items))
	}
	byDate(oldest, false)
	// Sorted pages follow each other.
	sorted := strings.Replace(odinRequests[3], "&Limit=24", "", 1)
	pages := append(itemNames(r.list(t, sorted+"&Limit=5&StartIndex=0", r.token).Items), itemNames(r.list(t, sorted+"&Limit=5&StartIndex=5", r.token).Items)...)
	if want := itemNames(oldest.Items)[:min(10, len(oldest.Items))]; len(want) != 10 || !slices.Equal(pages, want) {
		t.Errorf("sorted pages: %v, want %v", pages, want)
	}

	// 5: unplayed movies rated 6.8 or more.
	rated := r.list(t, odinRequests[4], r.token)
	if len(rated.Items) != 18 || rated.TotalRecordCount != 18 {
		t.Errorf("rated movies: %d of %d, %v", len(rated.Items), rated.TotalRecordCount, itemNames(rated.Items))
	}
	for _, item := range rated.Items {
		if item.Type != "Movie" || item.CommunityRating == nil || *item.CommunityRating < 6.8 {
			t.Errorf("%s (%s) rated %v", item.Name, item.Type, item.CommunityRating)
		}
	}

	// 6: the first episode of each series, unplayed: those of the series
	// whose episodes are known at once, the others once read in the
	// background. Show 01's was played.
	var episodes QueryResult
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		episodes = r.list(t, odinRequests[5], r.token)
		if len(episodes.Items) == 7 || time.Now().After(deadline) {
			break
		}
	}
	if len(episodes.Items) != 7 || episodes.TotalRecordCount != 7 {
		t.Fatalf("first episodes: %d of %d, %v", len(episodes.Items), episodes.TotalRecordCount, itemNames(episodes.Items))
	}
	for _, item := range episodes.Items {
		if item.Type != "Episode" || item.ParentIndexNumber == nil || *item.ParentIndexNumber != 1 || item.IndexNumber == nil || *item.IndexNumber != 1 ||
			item.SeriesName == "Show 01" {
			t.Errorf("first episodes: %s of %s (%s)", item.Name, item.SeriesName, item.Type)
		}
	}
	// Another place.
	seconds := r.list(t, "/Items?IncludeItemTypes=Episode&Recursive=true&ParentIndexNumber=2&IndexNumber=1&SortBy=Random&Limit=100", r.token)
	if len(seconds.Items) != 8 || slices.ContainsFunc(seconds.Items, func(item BaseItemDto) bool { return item.Name != "Episode 2.1" }) {
		t.Errorf("second seasons' first episodes: %v", itemNames(seconds.Items))
	}

	// 7: what the member played or started, the last played first.
	played := r.list(t, odinRequests[6], r.token)
	if got := itemNames(played.Items); !slices.Equal(got, []string{"More movie 02", "Episode 1.1", "Top movie 01"}) || played.TotalRecordCount != 3 {
		t.Errorf("by date played: %v of %d", got, played.TotalRecordCount)
	}

	// 8: the latest of each library in turn, without the played movie.
	var lists [][]string
	for _, name := range []string{"Top movies", "Top series", "More movies"} {
		lists = append(lists, itemNames(r.latest(t, "ParentId="+r.views[name]+"&Limit=24", r.token)))
	}
	var want []string
	for rank := 0; len(want) < 24 && rank < 100; rank++ {
		for _, list := range lists {
			if rank < len(list) && len(want) < 24 {
				want = append(want, list[rank])
			}
		}
	}
	latest := r.latest(t, "IncludeItemTypes=Movie,Series,Episode&GroupItems=true&Limit=24", r.token)
	if got := itemNames(latest); !slices.Equal(got, want) || slices.Contains(got, "Top movie 01") {
		t.Errorf("latest without a library: %v, want %v", got, want)
	}

	// Swiftfin's Recently Added row.
	recent := r.list(t, swiftfinRecentlyAdded, r.token)
	if len(recent.Items) != 20 || recent.TotalRecordCount != 38 || recent.Items[0].Name != "More movie 10" {
		t.Errorf("Swiftfin's Recently Added: %d of %d, %v", len(recent.Items), recent.TotalRecordCount, itemNames(recent.Items))
	}

	// Moonfin's Recently released bar: the titles released within the
	// bounds, the latest first.
	released := r.list(t, "/Items?IncludeItemTypes=Movie,Series&Recursive=true&SortBy=PremiereDate&SortOrder=Descending"+
		"&MinPremiereDate=2003-01-01T00:00:00.000Z&MaxPremiereDate=2005-06-01T00:00:00.000Z&Limit=40", r.token)
	if got := itemNames(released.Items); len(got) != 6 || released.TotalRecordCount != 6 || !slices.Contains(got, "Top movie 15") ||
		!slices.Contains(got, "Show 03") || slices.Contains(got, "Top movie 16") || slices.Contains(got, "Show 02") {
		t.Errorf("released within bounds: %v of %d", got, released.TotalRecordCount)
	}
	for i := 1; i < len(released.Items); i++ {
		if a, b := released.Items[i-1].PremiereDate, released.Items[i].PremiereDate; a == nil || b == nil || time.Time(*b).After(time.Time(*a)) {
			t.Errorf("released: %s then %s", released.Items[i-1].Name, released.Items[i].Name)
		}
	}
	// The first episodes are bounded the same way: theirs aired in 2001.
	if got := r.list(t, odinRequests[5]+"&MaxPremiereDate=2001-12-31", r.token); len(got.Items) != 7 {
		t.Errorf("first episodes aired by 2001: %v", itemNames(got.Items))
	}
	if got := r.list(t, odinRequests[5]+"&MinPremiereDate=2030-01-01", r.token); len(got.Items) != 0 {
		t.Errorf("first episodes aired from 2030: %v", itemNames(got.Items))
	}
}

// waitForArrival waits until Polyfin noted when it first saw a title in
// its catalog.
func waitForArrival(t *testing.T, s testServer, id string) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		var noted bool
		if err := s.pool.QueryRow(t.Context(), "SELECT EXISTS (SELECT 1 FROM catalog_arrivals WHERE item_id = $1)", mustID(t, id)).Scan(&noted); err != nil {
			t.Fatal(err)
		}
		if noted {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s was never noted in its catalog", id)
		}
	}
}

// The listings without a folder answered from the user's libraries keep
// to what the user may see, as their libraries do: within parental control
// and blocked genres, without the titles and libraries they hid, with
// their own addons' libraries but those of no one else, and none for a
// user under parental control. The latest without a library leave out the
// libraries the user left out of their home screen sections.
func TestListingsWithoutAFolderKeepToWhatTheUserMaySee(t *testing.T) {
	t.Parallel()
	r := newRows(t)
	child := r.user("child", func(c *accounts.UserChanges) {
		c.Parental = &accounts.ParentalControl{MaxRating: new(13)}
		c.BlockedGenres = &[]string{"crime"}
	})
	// An administrator's own addon may be on the local network, as the
	// tests' addons are; a member's stays on public addresses.
	owner := r.user("owner", func(c *accounts.UserChanges) { c.IsAdministrator = new(true) })
	r.user("other", nil)
	mine := []rowsCatalog{{"movie", "mine", "My movies", rowsMovies("Mine movie", "50000", 3, 2020)}}
	for _, id := range []accounts.ID{owner.ID, child.ID} {
		if _, err := r.addons.Install(t.Context(), addons.Personal(id), catalogsAddon(t, "mine", mine, &atomic.Int32{}, 0), false); err != nil {
			t.Fatal(err)
		}
	}
	tokens := map[string]string{"member": r.token, "child": r.signIn("child", "phone"), "owner": r.signIn("owner", "phone"),
		"other": r.signIn("other", "phone")}
	r.learn(t, tokens["owner"], "My movies")
	r.post(t, "/Polyfin/UserItems/"+r.ids["Top movie 04"]+"/Hidden", nil, http.StatusNoContent)
	more, err := accounts.ParseID(r.views["More movies"])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.store.UpdateUser(t.Context(), r.member.ID, accounts.UserChanges{HiddenLibraries: &[]accounts.ID{more}}, nil); err != nil {
		t.Fatal(err)
	}

	listings := []string{
		odinRequests[0],
		strings.Replace(odinRequests[0], "IncludeItemTypes=Movie&", "IncludeItemTypes=Movie,Series&", 1),
		odinRequests[2],
		odinRequests[4],
	}
	for name, token := range tokens {
		for _, path := range listings {
			got := itemNames(r.list(t, path, token).Items)
			if len(got) == 0 {
				t.Errorf("%s, %s: none", name, path)
			}
			hasMine := slices.ContainsFunc(got, func(title string) bool { return strings.HasPrefix(title, "Mine movie") })
			hasMore := slices.ContainsFunc(got, func(title string) bool { return strings.HasPrefix(title, "More movie") })
			switch name {
			case "member":
				if slices.Contains(got, "Top movie 04") || hasMore || hasMine {
					t.Errorf("member, %s: %v", path, got)
				}
			case "child":
				if slices.Contains(got, "Top movie 03") || slices.Contains(got, "Show 03") || slices.Contains(got, "Top movie 02") || hasMine || !hasMore {
					t.Errorf("child, %s: %v", path, got)
				}
			case "owner":
				if !hasMine || !slices.Contains(got, "Top movie 04") || !hasMore {
					t.Errorf("owner, %s: %v", path, got)
				}
			case "other":
				if hasMine || !slices.Contains(got, "Top movie 04") || !hasMore {
					t.Errorf("other, %s: %v", path, got)
				}
			}
		}
	}
	// The owner's rated movies are their own addon's too: those rated 7
	// and 8 there.
	rated := itemNames(r.list(t, odinRequests[4], tokens["owner"]).Items)
	if !slices.Contains(rated, "Mine movie 02") || !slices.Contains(rated, "Mine movie 03") || slices.Contains(rated, "Mine movie 01") {
		t.Errorf("owner's rated movies: %v", rated)
	}

	latest := func(token string) []string {
		return itemNames(r.latest(t, "IncludeItemTypes=Movie,Series&Limit=50", token))
	}
	if got := latest(r.token); !slices.Contains(got, "Show 01") || slices.Contains(got, "Top movie 04") ||
		slices.ContainsFunc(got, func(title string) bool {
			return strings.HasPrefix(title, "More movie") || strings.HasPrefix(title, "Mine movie")
		}) {
		t.Errorf("member's latest: %v", got)
	}
	if got := latest(tokens["owner"]); !slices.Contains(got, "Mine movie 01") {
		t.Errorf("owner's latest: %v", got)
	}
	if got := latest(tokens["child"]); slices.Contains(got, "Top movie 03") || slices.Contains(got, "Show 03") || slices.Contains(got, "Mine movie 01") {
		t.Errorf("child's latest: %v", got)
	}
	if status := r.configure(t, "/Users/Configuration", r.token, map[string]any{"LatestItemsExcludes": []string{r.views["Top series"]}}); status != http.StatusNoContent {
		t.Fatalf("configuring: %d", status)
	}
	if got := latest(r.token); slices.ContainsFunc(got, func(title string) bool { return strings.HasPrefix(title, "Show") }) || !slices.Contains(got, "Top movie 01") {
		t.Errorf("member's latest without Top series: %v", got)
	}
	// Listings of titles keep them, as Jellyfin's do.
	if got := itemNames(r.list(t, odinRequests[1], r.token).Items); len(got) != 8 {
		t.Errorf("member's series without Top series in their sections: %v", got)
	}
}

// Other listings without a folder stay empty: sorted by name, as A to Z
// grids ask, the pool would pass for the whole catalog; without a limit,
// types or recursion, or of episodes at no place, they ask for what no
// catalog lists. The same listings with a sort, a limit, types and
// recursion are answered.
func TestListingsWithoutAFolderStayEmptyOutsideTheirRules(t *testing.T) {
	t.Parallel()
	r := newRows(t)
	answered := "/Items?includeItemTypes=Movie,Series&recursive=true&sortBy=DateCreated&limit=20"
	if page := r.list(t, answered, r.token); len(page.Items) != 20 {
		t.Fatalf("%s: %v", answered, itemNames(page.Items))
	}
	for _, path := range []string{
		"/Items?includeItemTypes=Movie&recursive=true&sortBy=SortName&sortOrder=Ascending&limit=50&startIndex=0",
		"/Items?includeItemTypes=Series&recursive=true&sortBy=SortName&sortOrder=Ascending&limit=50&nameStartsWith=S",
		"/Items?includeItemTypes=Movie,Series&recursive=true&sortBy=Name&limit=20",
		"/Items?includeItemTypes=Movie,Series&recursive=true&limit=20",
		"/Items?includeItemTypes=Movie,Series&recursive=true&sortBy=DateCreated",
		"/Items?includeItemTypes=Movie,Series&recursive=true&filters=IsUnplayed&sortBy=Random",
		"/Items?includeItemTypes=Movie,Series&sortBy=DateCreated&limit=20",
		"/Items?recursive=true&sortBy=DateCreated&limit=20",
		"/Items?sortBy=Random&limit=20&recursive=true",
		"/Items?sortBy=Random&includeItemTypes=Movie,Episode&limit=20&recursive=true",
		"/Items?sortBy=IsFavoriteOrLiked&sortBy=Random&includeItemTypes=Movie,Series&limit=20",
		"/Items?includeItemTypes=Episode&recursive=true&sortBy=Random&limit=20",
		"/Items?includeItemTypes=Episode&recursive=true&parentIndexNumber=1&sortBy=Random&limit=20",
		"/Items?includeItemTypes=Episode&recursive=true&parentIndexNumber=1&indexNumber=1&limit=20",
		"/Items?includeItemTypes=Episode&recursive=true&parentIndexNumber=1&indexNumber=1&sortBy=SortName&limit=20",
		"/Items?includeItemTypes=Movie&recursive=true&filters=IsUnplayed&genres=Crime&sortBy=Random&limit=50",
		"/Items?includeItemTypes=Movie&recursive=true&isPlayed=false&years=1995&sortBy=DateCreated&limit=50",
		"/Items?includeItemTypes=Movie,Series&recursive=true&isFavorite=false&studios=Studio&sortBy=Random&limit=50",
		"/Items?includeItemTypes=Movie,Episode&recursive=true&filters=IsUnplayed&sortBy=DatePlayed&limit=20",
		"/Items?includeItemTypes=Movie,Episode&recursive=true&sortBy=DatePlayed",
	} {
		if page := r.list(t, path, r.token); len(page.Items) != 0 || page.TotalRecordCount != 0 {
			t.Errorf("%s: %d %v", path, page.TotalRecordCount, itemNames(page.Items))
		}
	}
	if got := r.latest(t, "Limit=0", r.token); len(got) != 0 {
		t.Errorf("latest of none: %v", itemNames(got))
	}
	// Without a state filter, a genre is answered as before (see
	// narrowedListing).
	if got := itemNames(r.list(t, "/Items?includeItemTypes=Movie&recursive=true&genres=Crime&sortBy=Random&limit=50", r.token).Items); !slices.Equal(got, []string{"Top movie 02"}) {
		t.Errorf("movies of a genre: %v", got)
	}
	// A number or a date Polyfin cannot read narrows nothing, as before
	// these listings were answered, and never fails a listing.
	all := r.list(t, "/Items?includeItemTypes=Movie&recursive=true&sortBy=DateCreated&limit=100", r.token)
	for _, query := range []string{"minCommunityRating=6,8", "minCommunityRating=high", "minPremiereDate=soon", "maxPremiereDate=2001-13-45"} {
		if page := r.list(t, "/Items?includeItemTypes=Movie&recursive=true&sortBy=DateCreated&limit=100&"+query, r.token); page.TotalRecordCount != all.TotalRecordCount ||
			len(page.Items) != len(all.Items) {
			t.Errorf("%s: %d of %d, want %d", query, len(page.Items), page.TotalRecordCount, all.TotalRecordCount)
		}
	}
	for _, query := range []string{"minCommunityRating=6,8", "parentIndexNumber=first", "indexNumber=x"} {
		if page := r.list(t, "/Items?ParentId="+r.views["Top movies"]+"&limit=5&"+query, r.token); len(page.Items) != 5 {
			t.Errorf("a library with %s: %v", query, itemNames(page.Items))
		}
	}
}

// The pages of a listing at random without a folder follow its draw,
// which keeps the identifiers drawn alone: a draw of 36 titles, which
// would take tens of kilobytes encoded, is kept within a cache of 4 KiB.
func TestRandomPagesWithoutAFolderFollowTheirDrawInASmallCache(t *testing.T) {
	t.Parallel()
	r := newRows(t)
	r.handler.draws = cache.NewLasting[drawKey, draw](1000, func() time.Duration { return drawLife }, time.Now).Sized(4<<10, drawSize)
	path := strings.Replace(odinRequests[2], "&Limit=240&StartIndex=0", "&Limit=10", 1)
	for range 3 {
		var names []string
		total := 0
		for start := 0; start < 30; start += 10 {
			page := r.list(t, fmt.Sprintf("%s&StartIndex=%d", path, start), r.token)
			names, total = append(names, itemNames(page.Items)...), page.TotalRecordCount
		}
		slices.Sort(names)
		// 38 titles, two of which have no poster.
		if len(names) != 30 || len(slices.Compact(names)) != 30 || total != 36 {
			t.Errorf("three pages at random: %v of %d", names, total)
		}
	}
}

// First episodes never wait for an addon. The first listing of series
// Polyfin never described lists none; the descriptions are read in the
// background, the libraries' top series first, those the user dropped on
// a tracking service left out, and a later listing lists the first
// episodes of the first 50 series.
func TestFirstEpisodesWithoutAFolderNeverWaitForAnAddon(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	member := s.user("member", nil)
	described := &atomic.Int32{}
	catalog := []rowsCatalog{{"series", "many", "Many series", rowsShows(60)}}
	if _, err := s.addons.Install(t.Context(), addons.Shared(), catalogsAddon(t, "many", catalog, described, 50*time.Millisecond), false); err != nil {
		t.Fatal(err)
	}
	token := s.signIn("member", "tv")
	var listed QueryResult
	if status := s.get(t, "/Items?ParentId="+s.viewIDs(t, token)["Many series"]+"&Limit=100", token, &listed); status != http.StatusOK || len(listed.Items) != 60 {
		t.Fatalf("the series: %d %v", status, itemNames(listed.Items))
	}
	top := map[string]bool{}
	for i, item := range listed.Items {
		switch {
		case item.Name == "Show 02":
			s.drop(t, member.ID.String(), "trakt", item.Id, time.Now())
		case i < 51:
			top[item.Name] = true
		}
	}
	if n := described.Load(); n != 0 {
		t.Fatalf("%d series described before", n)
	}
	var first QueryResult
	if status := s.get(t, odinRequests[5], token, &first); status != http.StatusOK || len(first.Items) != 0 || first.TotalRecordCount != 0 {
		t.Fatalf("the first listing: %d %v of %d", status, itemNames(first.Items), first.TotalRecordCount)
	}
	var page QueryResult
	for deadline := time.Now().Add(60 * time.Second); ; time.Sleep(250 * time.Millisecond) {
		page = QueryResult{}
		if status := s.get(t, odinRequests[5], token, &page); status != http.StatusOK || len(page.Items) > 50 {
			t.Fatalf("first episodes: %d, %d of them", status, len(page.Items))
		}
		if len(page.Items) == 50 || time.Now().After(deadline) {
			break
		}
	}
	if len(page.Items) != 50 || page.TotalRecordCount != 50 {
		t.Fatalf("first episodes: %d of %d", len(page.Items), page.TotalRecordCount)
	}
	for _, item := range page.Items {
		if item.Type != "Episode" || item.ParentIndexNumber == nil || *item.ParentIndexNumber != 1 || item.IndexNumber == nil || *item.IndexNumber != 1 ||
			!top[item.SeriesName] {
			t.Errorf("first episodes: %s of %s, not among the top series but the dropped one", item.Name, item.SeriesName)
		}
	}
	if n := described.Load(); n > 59 {
		t.Errorf("%d series described for 59", n)
	}
}

// Sorted by date added, a title comes by the date it tells (see
// dateAdded), the exact date: a catalog title's first-seen day, its hour
// following its release (see library.AddedOn), whatever the hour it was
// first seen at; another title's own date, else its release date; a
// title to come as one of no date, last in descending order.
func TestDateCreatedSortsByDateAddedThenPremiereDate(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	date := func(y, m, d, hour int) *time.Time {
		at := time.Date(y, time.Month(m), d, hour, 0, 0, 0, time.UTC)
		return &at
	}
	added := func(seen, release *time.Time) *time.Time { at := library.AddedOn(*seen, release, now); return &at }
	items := []library.Item{
		{Name: "Same day, older release", Kind: library.KindMovie, PremiereDate: date(1990, 1, 1, 0), Added: added(date(2026, 1, 5, 23), date(1990, 1, 1, 0))},
		{Name: "To come", Kind: library.KindMovie, PremiereDate: date(2999, 1, 1, 0)},
		{Name: "Earlier day", Kind: library.KindMovie, PremiereDate: date(2020, 1, 1, 0), Added: added(date(2026, 1, 2, 12), date(2020, 1, 1, 0))},
		{Name: "Same day, newer release", Kind: library.KindMovie, PremiereDate: date(2010, 1, 1, 0), Added: added(date(2026, 1, 5, 1), date(2010, 1, 1, 0))},
		{Name: "Unknown, by release", Kind: library.KindMovie, PremiereDate: date(2026, 1, 4, 0)},
	}
	request := httptest.NewRequest(http.MethodGet, "/Items?"+url.Values{"SortBy": {"DateCreated"}, "SortOrder": {"Descending"}}.Encode(), nil)
	sortItems(request, items, userState{})
	var got []string
	for _, item := range items {
		got = append(got, item.Name)
	}
	if want := []string{"Same day, newer release", "Same day, older release", "Unknown, by release", "Earlier day", "To come"}; !slices.Equal(got, want) {
		t.Errorf("by date added: %v, want %v", got, want)
	}
}

// On a new server, the titles of a first read of the catalogs, page after
// page seconds apart, count as added together: sorted by date added, they
// come by release date, the newest first, after a title first seen a day
// later. Each title tells one DateCreated, on the day Polyfin first saw
// it, in every listing without a folder, in its library's listings and
// in its details; within that day, the time follows its release date, so
// that an app sorting the titles by DateCreated itself gets the newest
// releases first.
func TestDateAddedWithoutAFolderCountsAFirstReadAsOneMoment(t *testing.T) {
	t.Parallel()
	r := newRows(t)
	for _, name := range []string{"Top movie 01", "Show 01", "More movie 01"} {
		waitForArrival(t, r.testServer, r.ids[name])
	}
	titles := func(prefix string) []accounts.ID {
		var ids []accounts.ID
		for name, id := range r.ids {
			if strings.HasPrefix(name, prefix) {
				ids = append(ids, mustID(t, id))
			}
		}
		return ids
	}
	seen := func(at time.Time, ids []accounts.ID) {
		t.Helper()
		if _, err := r.pool.Exec(t.Context(), "UPDATE catalog_arrivals SET first_seen = $1 WHERE item_id = ANY($2)", at, ids); err != nil {
			t.Fatal(err)
		}
	}
	// The newer releases' page was read first, the older ones' 5 seconds
	// later; one title came into its catalog the next day.
	read := time.Date(2026, 1, 10, 9, 0, 0, 0, time.UTC)
	seen(read, titles("More movie"))
	seen(read.Add(3*time.Second), titles("Show"))
	seen(read.Add(5*time.Second), titles("Top movie"))
	seen(read.AddDate(0, 0, 1), []accounts.ID{mustID(t, r.ids["More movie 03"])})
	firstSeen := map[string]time.Time{"More movie 03": read.AddDate(0, 0, 1)}
	for name := range r.ids {
		switch {
		case name == "More movie 03":
		case strings.HasPrefix(name, "More movie"):
			firstSeen[name] = read
		case strings.HasPrefix(name, "Show"):
			firstSeen[name] = read.Add(3 * time.Second)
		case strings.HasPrefix(name, "Top movie"):
			firstSeen[name] = read.Add(5 * time.Second)
		}
	}

	byDate := r.list(t, "/Items?IncludeItemTypes=Movie&Recursive=true&SortBy=DateCreated&SortOrder=Descending&Limit=100&Fields=DateCreated", r.token)
	want := []string{"More movie 03"}
	for i := 10; i >= 1; i-- {
		if i != 3 {
			want = append(want, fmt.Sprintf("More movie %02d", i))
		}
	}
	for i := 20; i >= 1; i-- {
		want = append(want, fmt.Sprintf("Top movie %02d", i))
	}
	if got := itemNames(byDate.Items); !slices.Equal(got, want) {
		t.Errorf("by date added: %v, want %v", got, want)
	}
	// One date added for each title, on the day it was first seen.
	told := map[string]time.Time{}
	sameDates := func(where string, items []BaseItemDto) {
		t.Helper()
		if len(items) == 0 {
			t.Errorf("%s: none", where)
		}
		for _, item := range items {
			first, ok := firstSeen[item.Name]
			if !ok || item.DateCreated == nil {
				t.Errorf("%s: %s added %v", where, item.Name, item.DateCreated)
				continue
			}
			added := time.Time(*item.DateCreated)
			if day := first.Truncate(24 * time.Hour); !added.Truncate(24 * time.Hour).Equal(day) {
				t.Errorf("%s: %s added %v, first seen %v", where, item.Name, added, first)
			}
			if before, ok := told[item.Name]; ok && !before.Equal(added) {
				t.Errorf("%s: %s added %v, elsewhere %v", where, item.Name, added, before)
			}
			told[item.Name] = added
		}
	}
	sameDates("by date added", byDate.Items)
	random := r.list(t, "/Items?IncludeItemTypes=Movie,Series&Recursive=true&SortBy=Random&Limit=100&Fields=DateCreated", r.token)
	sameDates("at random", random.Items)
	sameDates("unplayed at random", r.list(t, odinRequests[2]+"&Fields=DateCreated", r.token).Items)
	sameDates("latest", r.latest(t, "IncludeItemTypes=Movie,Series&Limit=50&Fields=DateCreated", r.token))
	for _, name := range []string{"Top movies", "Top series", "More movies"} {
		sameDates(name, r.list(t, "/Items?ParentId="+r.views[name]+"&Limit=100&Fields=DateCreated", r.token).Items)
		sameDates(name+" by date added", r.list(t, "/Items?ParentId="+r.views[name]+
			"&IncludeItemTypes=Movie,Series&Recursive=true&SortBy=DateCreated&SortOrder=Descending&Limit=100&Fields=DateCreated", r.token).Items)
	}
	for _, name := range []string{"Top movie 05", "Show 02", "More movie 03"} {
		var details BaseItemDto
		if status := r.get(t, "/Users/"+r.member.ID.String()+"/Items/"+r.ids[name], r.token, &details); status != http.StatusOK {
			t.Fatalf("%s: %d", name, status)
		}
		sameDates("details", []BaseItemDto{details})
	}
	// An app sorting the movies by DateCreated itself gets them newest
	// release first, after the title first seen the next day.
	movies := slices.DeleteFunc(slices.Clone(random.Items), func(item BaseItemDto) bool { return item.Type != "Movie" })
	slices.SortStableFunc(movies, func(a, b BaseItemDto) int { return time.Time(*b.DateCreated).Compare(time.Time(*a.DateCreated)) })
	if got := itemNames(movies); !slices.Equal(got, want) {
		t.Errorf("sorted by DateCreated by the app: %v, want %v", got, want)
	}
}

// A title released after today ranks as one without a release date: it
// leads no listing sorted by date added, and takes the start of its
// first-seen day as its date added, after the titles of that day out
// already.
func TestDateAddedPutsTitlesToComeAfterThoseOut(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	s.user("member", nil)
	now := time.Now().UTC()
	out := func(at time.Time) string { return at.Format("2006-01-02") + "T00:00:00.000Z" }
	movies := []stremio.Meta{
		{ID: "tt7000001", Type: "movie", Name: "Next year", Released: out(now.AddDate(1, 0, 0))},
		{ID: "tt7000002", Type: "movie", Name: "Last week", Released: out(now.AddDate(0, 0, -7))},
		{ID: "tt7000003", Type: "movie", Name: "Last year", Released: out(now.AddDate(-1, 0, 0))},
	}
	if _, err := s.addons.Install(t.Context(), addons.Shared(), catalogsAddon(t, "soon", []rowsCatalog{{"movie", "soon", "Soon", movies}}, &atomic.Int32{}, 0), false); err != nil {
		t.Fatal(err)
	}
	token := s.signIn("member", "tv")
	var listed QueryResult
	if status := s.get(t, "/Items?ParentId="+s.viewIDs(t, token)["Soon"]+"&Limit=10", token, &listed); status != http.StatusOK || len(listed.Items) != 3 {
		t.Fatalf("the movies: %d %v", status, itemNames(listed.Items))
	}
	var ids []accounts.ID
	for _, item := range listed.Items {
		waitForArrival(t, s, item.Id)
		ids = append(ids, mustID(t, item.Id))
	}
	day := now.Truncate(24 * time.Hour)
	if _, err := s.pool.Exec(t.Context(), "UPDATE catalog_arrivals SET first_seen = $1 WHERE item_id = ANY($2)", day.Add(time.Minute), ids); err != nil {
		t.Fatal(err)
	}
	var page QueryResult
	if status := s.get(t, "/Items?IncludeItemTypes=Movie&Recursive=true&SortBy=DateCreated&SortOrder=Descending&Limit=10&Fields=DateCreated", token, &page); status != http.StatusOK {
		t.Fatalf("by date added: %d", status)
	}
	if got, want := itemNames(page.Items), []string{"Last week", "Last year", "Next year"}; !slices.Equal(got, want) {
		t.Errorf("by date added: %v, want %v", got, want)
	}
	start := library.AddedOn(day, nil, now)
	for _, item := range page.Items {
		added := time.Time(*item.DateCreated)
		if item.Name == "Next year" && !added.Equal(start) || item.Name != "Next year" && !added.After(start) {
			t.Errorf("%s added %v, a title of no release %v", item.Name, added, start)
		}
	}
	// Seen in no catalog of the user's libraries, the title to come tells
	// no date added, as it sorts.
	if _, err := s.pool.Exec(t.Context(), "DELETE FROM catalog_arrivals WHERE item_id = $1", mustID(t, listed.Items[slices.IndexFunc(listed.Items, func(item BaseItemDto) bool {
		return item.Name == "Next year"
	})].Id)); err != nil {
		t.Fatal(err)
	}
	page = QueryResult{}
	if status := s.get(t, "/Items?IncludeItemTypes=Movie&Recursive=true&SortBy=DateCreated&SortOrder=Descending&Limit=10&Fields=DateCreated", token, &page); status != http.StatusOK {
		t.Fatalf("by date added: %d", status)
	}
	if n := len(page.Items); n != 3 || page.Items[n-1].Name != "Next year" || page.Items[n-1].DateCreated != nil {
		t.Errorf("a title to come seen in no catalog: %v, last added %v", itemNames(page.Items), page.Items[len(page.Items)-1].DateCreated)
	}
}

// AddedOn keeps the day a title was first seen, and spreads the titles of
// a day by release week around noon UTC: each week its own second, a
// later week a later one, the titles of one week on one second; none, or
// one to come, the second before the first week's.
func TestAddedOnSpreadsADayByReleaseDate(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	first := time.Date(2026, 11, 30, 1, 4, 59, 0, time.UTC)
	day := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	from, to := day.Add(10*time.Hour+16*time.Minute+57*time.Second), day.Add(13*time.Hour+43*time.Minute+3*time.Second)
	date := func(y, m, d int) *time.Time { at := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC); return &at }
	last := from.Add(-time.Second)
	for _, release := range []*time.Time{date(1900, 2, 1), date(1999, 12, 24), date(2000, 1, 3), date(2026, 11, 23)} {
		added := library.AddedOn(first, release, now)
		if added.Before(from) || added.After(to) || !added.After(last) {
			t.Errorf("released %v: added %v, after %v, within %v to %v", release, added, last, from, to)
		}
		last = added
	}
	if a, b := library.AddedOn(first, date(2000, 1, 3), now), library.AddedOn(first, date(2000, 1, 4), now); !a.Equal(b) {
		t.Errorf("one release week: %v and %v", a, b)
	}
	if a, b := library.AddedOn(first, date(1899, 5, 1), now), library.AddedOn(first, date(1900, 1, 1), now); !a.Equal(from) || !b.Equal(from) {
		t.Errorf("released before 1900: %v and %v, want %v", a, b, from)
	}
	for _, release := range []*time.Time{nil, date(2027, 1, 1)} {
		if added := library.AddedOn(first, release, now); !added.Equal(from.Add(-time.Second)) {
			t.Errorf("released %v: added %v, want %v", release, added, from.Add(-time.Second))
		}
	}
}

// A listing sorted in memory by date added, as the favorites are, sorts by
// the dates it tells: a title first seen later comes first though it was
// released earlier, and the dates go down. So do series sorted by their
// latest episode, DateCreated ordering those of one episode date.
func TestSortsByDateAddedFollowTheDatesTheyTell(t *testing.T) {
	t.Parallel()
	r := newRows(t)
	for _, name := range []string{"Top movie 01", "Top movie 20"} {
		waitForArrival(t, r.testServer, r.ids[name])
		r.post(t, "/UserFavoriteItems/"+r.ids[name], nil, http.StatusOK)
	}
	now := time.Now().UTC()
	for name, seen := range map[string]time.Time{"Top movie 01": now.AddDate(0, 0, -1), "Top movie 20": now.AddDate(0, 0, -11)} {
		if _, err := r.pool.Exec(t.Context(), "UPDATE catalog_arrivals SET first_seen = $1 WHERE item_id = $2", seen, mustID(t, r.ids[name])); err != nil {
			t.Fatal(err)
		}
	}
	page := r.list(t, "/Items?Filters=IsFavorite&IncludeItemTypes=Movie&Recursive=true&SortBy=DateCreated&SortOrder=Descending&Fields=DateCreated", r.token)
	if got := itemNames(page.Items); !slices.Equal(got, []string{"Top movie 01", "Top movie 20"}) {
		t.Fatalf("favorites by date added: %v", got)
	}
	if a, b := page.Items[0].DateCreated, page.Items[1].DateCreated; a == nil || b == nil || !time.Time(*a).After(time.Time(*b)) {
		t.Errorf("favorites by date added: %v then %v", a, b)
	}

	// Every series' episodes aired on the same days: DateCreated orders
	// them all. The oldest release, first seen yesterday, and the newest,
	// 11 days ago, come after those first seen today.
	for name, seen := range map[string]time.Time{"Show 01": now.AddDate(0, 0, -1), "Show 08": now.AddDate(0, 0, -11)} {
		waitForArrival(t, r.testServer, r.ids[name])
		if _, err := r.pool.Exec(t.Context(), "UPDATE catalog_arrivals SET first_seen = $1 WHERE item_id = $2", seen, mustID(t, r.ids[name])); err != nil {
			t.Fatal(err)
		}
	}
	series := r.list(t, "/Items?ParentId="+r.views["Top series"]+"&IncludeItemTypes=Series&Recursive=true"+
		"&SortBy=DateLastContentAdded,DateCreated&SortOrder=Descending&Limit=10&Fields=DateCreated", r.token)
	names := itemNames(series.Items)
	if len(names) != 8 || !slices.Equal(names[6:], []string{"Show 01", "Show 08"}) {
		t.Errorf("series by latest episode, then date added: %v", names)
	}
	for i := 1; i < len(series.Items); i++ {
		if a, b := series.Items[i-1].DateCreated, series.Items[i].DateCreated; a == nil || b == nil || time.Time(*b).After(time.Time(*a)) {
			t.Errorf("series by latest episode, then date added: %s (%v) then %s (%v)", series.Items[i-1].Name, a, series.Items[i].Name, b)
		}
	}
}

// A title two catalogs list tells one date added, the earliest day either
// saw it, in each library's listing sorted by date added, in its own
// order, without a library and in its details.
func TestATitleInTwoCatalogsTellsOneDateAdded(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	member := s.user("member", nil)
	shared := stremio.Meta{ID: "tt8000001", Type: "movie", Name: "Shared movie", Released: "2001-06-01T00:00:00.000Z"}
	first := append([]stremio.Meta{shared}, rowsMovies("First movie", "80001", 3, 1990)...)
	second := append([]stremio.Meta{shared}, rowsMovies("Second movie", "80002", 3, 2000)...)
	if _, err := s.addons.Install(t.Context(), addons.Shared(), catalogsAddon(t, "two", []rowsCatalog{{"movie", "first", "First", first},
		{"movie", "second", "Second", second}}, &atomic.Int32{}, 0), false); err != nil {
		t.Fatal(err)
	}
	token := s.signIn("member", "tv")
	views := s.viewIDs(t, token)
	for _, name := range []string{"First", "Second"} {
		var page QueryResult
		if status := s.get(t, "/Items?ParentId="+views[name]+"&Limit=10", token, &page); status != http.StatusOK || len(page.Items) != 4 {
			t.Fatalf("%s: %d %v", name, status, itemNames(page.Items))
		}
	}
	var titles QueryResult
	if status := s.get(t, "/Items?ParentId="+views["First"]+"&Limit=10", token, &titles); status != http.StatusOK {
		t.Fatal(status)
	}
	sharedID := titles.Items[slices.IndexFunc(titles.Items, func(item BaseItemDto) bool { return item.Name == "Shared movie" })].Id
	id := mustID(t, sharedID)
	waitForArrival(t, s, sharedID)
	now := time.Now().UTC()
	earliest := now.AddDate(0, 0, -10)
	for catalog, seen := range map[string]time.Time{"first": earliest, "second": now.AddDate(0, 0, -1)} {
		if _, err := s.pool.Exec(t.Context(), "UPDATE catalog_arrivals SET first_seen = $1 WHERE item_id = $2 AND catalog_id = $3", seen, id, catalog); err != nil {
			t.Fatal(err)
		}
	}
	want := library.AddedOn(earliest, new(time.Date(2001, 6, 1, 0, 0, 0, 0, time.UTC)), now)
	told := func(where, path string) {
		t.Helper()
		var page QueryResult
		if status := s.get(t, path, token, &page); status != http.StatusOK {
			t.Fatalf("%s: %d", where, status)
		}
		at := slices.IndexFunc(page.Items, func(item BaseItemDto) bool { return item.Name == "Shared movie" })
		if at < 0 || page.Items[at].DateCreated == nil || !time.Time(*page.Items[at].DateCreated).Equal(want) {
			t.Errorf("%s: %v, want %v", where, page.Items, want)
		}
	}
	for _, name := range []string{"First", "Second"} {
		told(name+" by date added", "/Items?ParentId="+views[name]+"&IncludeItemTypes=Movie&Recursive=true&SortBy=DateCreated&SortOrder=Descending&Limit=10&Fields=DateCreated")
		told(name, "/Items?ParentId="+views[name]+"&Limit=10&Fields=DateCreated")
	}
	told("without a library", "/Items?IncludeItemTypes=Movie&Recursive=true&SortBy=Random&Limit=10&Fields=DateCreated")
	var details BaseItemDto
	if status := s.get(t, "/Users/"+member.ID.String()+"/Items/"+sharedID, token, &details); status != http.StatusOK || details.DateCreated == nil ||
		!time.Time(*details.DateCreated).Equal(want) {
		t.Errorf("details: %d %v, want %v", status, details.DateCreated, want)
	}
}
