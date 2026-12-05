package jellyfin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/cache"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/userdata"
)

// traileredAddon serves a catalog of count movies, and one of shows
// series, whose previews give no trailer, while their descriptions do:
// every third title a trailer on a video site and a link to a video, the
// next a trailer on a video site only, the next none. metas counts the
// descriptions it is asked for.
func traileredAddon(t *testing.T, count, shows int, metas *atomic.Int64) string {
	t.Helper()
	var server *httptest.Server
	title := func(kind string, i int, described bool) stremio.Meta {
		meta := stremio.Meta{ID: fmt.Sprintf("tt7%04d", i), Type: kind, Name: fmt.Sprintf("Movie %d", i), Year: "2015"}
		if kind == "series" {
			meta.ID, meta.Name = fmt.Sprintf("tt8%04d", i), fmt.Sprintf("Show %d", i)
			if described {
				meta.Videos = []stremio.Video{{ID: meta.ID + ":1:1", Title: "Pilot", Season: 1, Episode: 1, Released: "2015-01-01T00:00:00Z"}}
			}
		}
		if described && i%3 != 2 {
			meta.Trailers = []stremio.Trailer{{Source: fmt.Sprintf("trailer%04d", i), Type: "Trailer"}}
		}
		if described && i%3 == 0 {
			meta.TrailerStreams = []stremio.Stream{{Title: "Teaser", URL: server.URL + "/trailers/" + meta.ID + ".mp4"}}
		}
		return meta
	}
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch path := r.URL.EscapedPath(); {
		case path == "/manifest.json":
			catalogs, types := []stremio.Catalog{{Type: "movie", ID: "top", Name: "Top"}}, []string{"movie"}
			if shows > 0 {
				catalogs, types = append(catalogs, stremio.Catalog{Type: "series", ID: "shows", Name: "Shows"}), append(types, "series")
			}
			_ = json.NewEncoder(w).Encode(stremio.Manifest{ID: "trailered", Name: "Trailered", Version: "1", Types: types,
				Resources: []stremio.Resource{{Name: "catalog"}, {Name: "meta"}}, Catalogs: catalogs})
		case strings.HasPrefix(path, "/catalog/movie/top"), strings.HasPrefix(path, "/catalog/series/shows"):
			kind, n := "movie", count
			if strings.HasPrefix(path, "/catalog/series/") {
				kind, n = "series", shows
			}
			previews := make([]stremio.Meta, n)
			for i := range previews {
				previews[i] = title(kind, i, false)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"metas": previews})
		case strings.HasPrefix(path, "/meta/movie/tt7"), strings.HasPrefix(path, "/meta/series/tt8"):
			metas.Add(1)
			kind, prefix := "movie", "/meta/movie/tt7"
			if strings.HasPrefix(path, "/meta/series/") {
				kind, prefix = "series", "/meta/series/tt8"
			}
			i, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(path, prefix), ".json"))
			_ = json.NewEncoder(w).Encode(map[string]any{"meta": title(kind, i, true)})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL + "/manifest.json"
}

// trailerFields are the fields of an item's trailers and extras.
type trailerFields struct {
	remote            []MediaUrl
	local, features   int
	hasRemote, counts bool
}

func trailersOf(dto BaseItemDto) trailerFields {
	f := trailerFields{hasRemote: dto.RemoteTrailers != nil, counts: dto.LocalTrailerCount != nil && dto.SpecialFeatureCount != nil}
	if f.hasRemote {
		f.remote = *dto.RemoteTrailers
	}
	if f.counts {
		f.local, f.features = *dto.LocalTrailerCount, *dto.SpecialFeatureCount
	}
	return f
}

func (f trailerFields) equal(other trailerFields) bool {
	return f.hasRemote == other.hasRemote && f.counts == other.counts && slices.Equal(f.remote, other.remote) &&
		f.local == other.local && f.features == other.features
}

// trailersAsked are the fields a listing asks for its titles' trailers.
const trailersAsked = "RemoteTrailers,LocalTrailerCount,SpecialFeatureCount"

// A listing asked for RemoteTrailers, LocalTrailerCount and
// SpecialFeatureCount gives its titles those their details give, the
// addons' links to videos counted as local trailers: a listing by
// identifier, as Odin opens a title's page, and a library's listing.
// Without them in Fields, it gives none of them. Odin's listing gets the
// ExternalUrls and OriginalTitle it asks for too.
func TestListingsGiveTitlesTheirTrailers(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	user := s.user("member", nil)
	var metas atomic.Int64
	if _, err := s.addons.Install(t.Context(), addons.Shared(), traileredAddon(t, 3, 0, &metas), false); err != nil {
		t.Fatal(err)
	}
	token := s.signIn("member", "tv")
	views := s.viewIDs(t, token)
	var page QueryResult
	if s.get(t, "/Items?ParentId="+views["Top"], token, &page); len(page.Items) != 3 {
		t.Fatalf("the movies: %+v", page.Items)
	}
	details := map[string]trailerFields{}
	opened := map[string]BaseItemDto{}
	for _, movie := range page.Items {
		var dto BaseItemDto
		s.get(t, "/Users/"+user.ID.String()+"/Items/"+movie.Id, token, &dto)
		details[movie.Id], opened[movie.Id] = trailersOf(dto), dto
	}
	for _, movie := range page.Items {
		got := details[movie.Id]
		if !got.hasRemote || !got.counts {
			t.Fatalf("the details of %s: %+v", movie.Name, got)
		}
		i, _ := strconv.Atoi(strings.TrimPrefix(movie.Name, "Movie "))
		if want := []int{1, 0, 0}[i%3]; got.local != want || len(got.remote) != []int{1, 1, 0}[i%3] {
			t.Errorf("the details of %s: %+v", movie.Name, got)
		}
	}

	// As Odin opens a title's page.
	odinFields := "AirTime,ChildCount,DateCreated,ExternalUrls,Genres,OriginalTitle,Overview,People,PrimaryImageAspectRatio," +
		"ProductionLocations,ProviderIds,RemoteTrailers,SortName,Studios,Taglines,Tags"
	for _, movie := range page.Items {
		for _, fields := range []string{odinFields, odinFields + ",LocalTrailerCount,SpecialFeatureCount"} {
			var listed QueryResult
			s.get(t, "/Items?UserId="+user.ID.String()+"&Ids="+movie.Id+"&Fields="+url.QueryEscape(fields)+"&EnableUserData=true&Limit=1", token, &listed)
			if len(listed.Items) != 1 {
				t.Fatalf("%s by identifier: %+v", movie.Name, listed.Items)
			}
			want := details[movie.Id]
			if !strings.Contains(fields, "LocalTrailerCount") {
				want = trailerFields{remote: want.remote, hasRemote: true}
			}
			got := listed.Items[0]
			if !trailersOf(got).equal(want) {
				t.Errorf("%s by identifier with %s: %+v, its details %+v", movie.Name, fields, trailersOf(got), details[movie.Id])
			}
			if d := opened[movie.Id]; got.OriginalTitle != d.OriginalTitle || d.OriginalTitle == "" || got.ExternalUrls == nil ||
				d.ExternalUrls == nil || !slices.Equal(*got.ExternalUrls, *d.ExternalUrls) || len(*d.ExternalUrls) == 0 {
				t.Errorf("%s by identifier: %q %v, its details %q %v", movie.Name, got.OriginalTitle, got.ExternalUrls, d.OriginalTitle, d.ExternalUrls)
			}
		}
	}

	var shelf QueryResult
	s.get(t, "/Items?ParentId="+views["Top"]+"&Fields="+trailersAsked, token, &shelf)
	if len(shelf.Items) != 3 {
		t.Fatalf("the library: %+v", shelf.Items)
	}
	for _, movie := range shelf.Items {
		if got := trailersOf(movie); !got.equal(details[movie.Id]) {
			t.Errorf("%s in its library: %+v, its details %+v", movie.Name, got, details[movie.Id])
		}
	}
	// The other ways a listing describes its titles: together, with the
	// versions' fields (see versionFields); leaving out what the user
	// played (excludingListing); a playlist's entries.
	playlist := s.createPlaylist(t, token, map[string]any{"Name": "Trailered", "UserId": user.ID.String(),
		"Ids": []string{page.Items[0].Id, page.Items[1].Id}})
	for _, path := range []string{
		"/Items?ParentId=" + views["Top"] + "&Fields=MediaSources," + trailersAsked,
		"/Items?ParentId=" + views["Top"] + "&Filters=IsUnplayed&Fields=" + trailersAsked,
		"/Playlists/" + playlist + "/Items?UserId=" + user.ID.String() + "&Fields=" + trailersAsked,
	} {
		var listed QueryResult
		if s.get(t, path, token, &listed); len(listed.Items) < 2 {
			t.Fatalf("%s: %+v", path, listed.Items)
		}
		for _, movie := range listed.Items {
			if got := trailersOf(movie); !got.equal(details[movie.Id]) {
				t.Errorf("%s in %s: %+v, its details %+v", movie.Name, path, got, details[movie.Id])
			}
		}
	}
	// A playlist, which has no trailer, as in its details.
	var lists QueryResult
	s.get(t, "/Items?Ids="+playlist+"&Fields="+trailersAsked+",ExternalUrls", token, &lists)
	if len(lists.Items) != 1 || !trailersOf(lists.Items[0]).equal(trailerFields{hasRemote: true, counts: true}) ||
		lists.Items[0].ExternalUrls == nil || len(*lists.Items[0].ExternalUrls) != 0 {
		t.Errorf("the playlist by identifier: %+v", lists.Items)
	}

	var plain QueryResult
	s.get(t, "/Items?ParentId="+views["Top"]+"&Fields=Overview", token, &plain)
	for _, movie := range plain.Items {
		if got := trailersOf(movie); got.hasRemote || movie.LocalTrailerCount != nil || movie.SpecialFeatureCount != nil {
			t.Errorf("%s without the fields: %+v", movie.Name, got)
		}
	}
}

// restartCounting is s restarted: a library and users' data of their own,
// on a pool whose statements the counter returned counts, made after
// configure, if any, readies the library with that pool.
func restartCounting(t *testing.T, s testServer, configure func(*library.Service, *pgxpool.Pool)) (testServer, *statementCounter) {
	t.Helper()
	counter := &statementCounter{}
	config := s.pool.Config()
	config.ConnConfig.Tracer = counter
	counted, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(counted.Close)
	options := s.handler.Options
	options.Library = library.New(counted, s.addons, options.Stremio, options.Logger, s.store.Settings)
	options.Library.SetFollowUps()
	if configure != nil {
		configure(options.Library, counted)
	}
	options.UserData = userdata.New(counted)
	server := httptest.NewServer(New(options))
	t.Cleanup(server.Close)
	restarted := s
	restarted.url, restarted.library = server.URL, options.Library
	return restarted, counter
}

// metaReads counts the statements on kept descriptions since the
// counter's last reset: those reading one (see library's loadMeta), and
// those reading a listing's ahead (see metasAhead).
func metaReads(c *statementCounter) (single, ahead int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for sql, n := range c.sent {
		switch {
		case strings.Contains(sql, "SELECT meta, fetched_at FROM metas"):
			single += n
		case strings.Contains(sql, "JOIN metas m"):
			ahead += n
		}
	}
	return single, ahead
}

// sentWith counts the statements sent since the counter's last reset
// whose text holds part.
func sentWith(c *statementCounter, part string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for sql, sends := range c.sent {
		if strings.Contains(sql, part) {
			n += sends
		}
	}
	return n
}

// After a restart, a library's listing asked for its titles' trailers
// reads the descriptions kept of them, as their details would, without
// asking the addon, and in a few statements for the whole page rather
// than some for each title.
func TestListedTrailersAreReadForTheWholeListing(t *testing.T) {
	t.Parallel()
	const count = 30
	s := newTestServer(t, 10)
	user := s.user("member", nil)
	var metas atomic.Int64
	if _, err := s.addons.Install(t.Context(), addons.Shared(), traileredAddon(t, count, 0, &metas), false); err != nil {
		t.Fatal(err)
	}
	token := s.signIn("member", "tv")
	views := s.viewIDs(t, token)
	listing := "/Items?ParentId=" + views["Top"] + "&Limit=" + strconv.Itoa(count)
	var page QueryResult
	if s.get(t, listing, token, &page); len(page.Items) != count {
		t.Fatalf("%d movies", len(page.Items))
	}
	details := map[string]trailerFields{}
	for _, movie := range page.Items {
		var dto BaseItemDto
		s.get(t, "/Users/"+user.ID.String()+"/Items/"+movie.Id, token, &dto)
		details[movie.Id] = trailersOf(dto)
	}

	restarted, counter := restartCounting(t, s, nil)
	list := func(path string) (QueryResult, int64, time.Duration) {
		t.Helper()
		counter.reset()
		started := time.Now()
		var result QueryResult
		if status := restarted.get(t, path, token, &result); status != http.StatusOK || len(result.Items) != count {
			t.Fatalf("%s: %d, %d items", path, status, len(result.Items))
		}
		return result, counter.statements.Load(), time.Since(started)
	}
	list(listing)
	_, plain, plainTime := list(listing)
	if single, ahead := metaReads(counter); single+ahead != 0 {
		t.Errorf("the listing without the fields read descriptions: %d one by one, %d ahead", single, ahead)
	}
	asked := metas.Load()
	listed, withFields, fieldsTime := list(listing + "&Fields=" + trailersAsked)
	t.Logf("%d titles: %d statements in %v without the fields, %d in %v with them", count, plain, plainTime, withFields, fieldsTime)
	for _, movie := range listed.Items {
		if got := trailersOf(movie); !got.equal(details[movie.Id]) {
			t.Errorf("%s: %+v, its details %+v", movie.Name, got, details[movie.Id])
		}
	}
	if n := metas.Load() - asked; n != 0 {
		t.Errorf("the listing asked the addon for %d descriptions", n)
	}
	if single, ahead := metaReads(counter); withFields > plain+3 || single != 0 || ahead > 1 {
		t.Errorf("%d statements with the fields, %d without them, %d descriptions read one by one, %d ahead:\n%s",
			withFields, plain, single, ahead, counter.mostSent(5))
	}
	// The cache has room for the page: the descriptions read ahead are kept
	// there, and the next listing reads none of them.
	list(listing + "&Fields=" + trailersAsked)
	if single, ahead := metaReads(counter); single+ahead != 0 {
		t.Errorf("the listing again read %d descriptions one by one, %d ahead", single, ahead)
	}
}

// A listing asked for its titles' trailers reads their descriptions for
// itself, whatever the description cache holds: with a cache far smaller
// than its page, it reads none of them one by one, together with its
// versions' fields too, a page of movies and series included, and a
// description the details read before stays in memory for them.
//
//nolint:paralleltest // sets the share of their budgets the memory caches of the whole test binary take
func TestListedTrailersLeaveTheDescriptionCache(t *testing.T) {
	const count, shows = 60, 20
	s := newTestServer(t, 10)
	user := s.user("member", nil)
	var metas atomic.Int64
	if _, err := s.addons.Install(t.Context(), addons.Shared(), traileredAddon(t, count, shows, &metas), false); err != nil {
		t.Fatal(err)
	}
	token := s.signIn("member", "tv")
	views := s.viewIDs(t, token)
	listing := "/Items?ParentId=" + views["Top"] + "&Limit=" + strconv.Itoa(count)
	var page, series QueryResult
	if s.get(t, listing, token, &page); len(page.Items) != count {
		t.Fatalf("%d movies", len(page.Items))
	}
	if s.get(t, "/Items?ParentId="+views["Shows"], token, &series); len(series.Items) != shows {
		t.Fatalf("%d series", len(series.Items))
	}
	details := map[string]trailerFields{}
	for _, title := range append(slices.Clone(page.Items), series.Items...) {
		var dto BaseItemDto
		s.get(t, "/Users/"+user.ID.String()+"/Items/"+title.Id, token, &dto)
		details[title.Id] = trailersOf(dto)
	}

	// A restart with a description cache of about 10 KB, a few
	// descriptions.
	cache.SetBudgetShare(1e-4)
	restarted, counter := restartCounting(t, s, nil)
	cache.SetBudgetShare(1)
	opened := "/Users/" + user.ID.String() + "/Items/" + page.Items[0].Id
	restarted.get(t, opened, token, nil)
	restarted.get(t, listing, token, nil)
	counter.reset()
	var listed QueryResult
	restarted.get(t, listing+"&StartIndex=1&Fields="+trailersAsked, token, &listed)
	if len(listed.Items) != count-1 {
		t.Fatalf("%d movies listed", len(listed.Items))
	}
	for _, movie := range listed.Items {
		if got := trailersOf(movie); !got.equal(details[movie.Id]) {
			t.Errorf("%s: %+v, its details %+v", movie.Name, got, details[movie.Id])
		}
	}
	if single, ahead := metaReads(counter); single != 0 || ahead > 1 {
		t.Errorf("the listing read %d descriptions one by one, %d ahead:\n%s", single, ahead, counter.mostSent(3))
	}
	// Asked for its versions too, the listing reads the descriptions ahead
	// once, for both.
	counter.reset()
	restarted.get(t, listing+"&StartIndex=1&Fields=MediaSources,"+trailersAsked, token, &listed)
	for _, movie := range listed.Items {
		if got := trailersOf(movie); !got.equal(details[movie.Id]) {
			t.Errorf("%s with MediaSources: %+v, its details %+v", movie.Name, got, details[movie.Id])
		}
	}
	if single, ahead := metaReads(counter); single != 0 || ahead != 1 {
		t.Errorf("the listing with MediaSources read %d descriptions one by one, %d ahead:\n%s", single, ahead, counter.mostSent(3))
	}
	// A page of movies and series: the series' descriptions are read ahead
	// after the movies' versions, which the listing still finds.
	counter.reset()
	var mixed QueryResult
	restarted.get(t, "/Items?Recursive=true&IncludeItemTypes=Movie,Series&SortBy=DateCreated&SortOrder=Descending&Limit=200&Fields=MediaSources,"+
		trailersAsked, token, &mixed)
	kinds := map[string]int{}
	for _, title := range mixed.Items {
		kinds[title.Type]++
		if got := trailersOf(title); !got.equal(details[title.Id]) {
			t.Errorf("%s among movies and series: %+v, its details %+v", title.Name, got, details[title.Id])
		}
	}
	if kinds["Movie"] == 0 || kinds["Series"] == 0 {
		t.Fatalf("the movies and series: %v", kinds)
	}
	if single, ahead := metaReads(counter); single != 0 || ahead > 2 {
		t.Errorf("the listing of movies and series read %d descriptions one by one, %d ahead:\n%s", single, ahead, counter.mostSent(3))
	}
	counter.reset()
	restarted.get(t, opened, token, nil)
	if single, ahead := metaReads(counter); single+ahead != 0 {
		t.Errorf("the details read their description again after the listing: %d", single+ahead)
	}
}

// vodTrailers is an Xtream account (user / secret) of two movies, both
// with a TMDB identifier: Zeb Quest, whose details give no trailer, and
// Orb Tale, whose details give one.
func vodTrailers(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if r.URL.Path != "/player_api.php" || query.Get("username") != "user" || query.Get("password") != "secret" {
			http.NotFound(w, r)
			return
		}
		var answer any = []any{}
		switch query.Get("action") {
		case "":
			answer = map[string]any{"user_info": map[string]any{"auth": 1, "allowed_output_formats": []string{"ts"}}}
		case "get_vod_categories":
			answer = []any{map[string]any{"category_id": "1", "category_name": "Action"}}
		case "get_vod_streams":
			answer = []any{
				map[string]any{"name": "EN - Zeb Quest (2019)", "stream_id": 41, "category_id": "1", "container_extension": "mkv",
					"added": "1700000000", "tmdb": "1000"},
				map[string]any{"name": "EN - Orb Tale (2001)", "stream_id": 42, "category_id": "1", "container_extension": "mkv",
					"added": "1600000000", "tmdb": "2000"},
			}
		case "get_vod_info":
			info := map[string]any{"description": "The provider's plot.", "duration_secs": 6000}
			if query.Get("vod_id") == "42" {
				info["youtube_trailer"] = "orbtrailer42"
			}
			answer = map[string]any{"info": info, "movie_data": map[string]any{"container_extension": "mkv"}}
		}
		_ = json.NewEncoder(w).Encode(answer)
	}))
	t.Cleanup(server.Close)
	return server.URL
}

// trailerMetadataAddon describes TMDB movies 1000, with a trailer on a
// video site, and 2000, without one.
func trailerMetadataAddon(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/manifest.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "test.metadata", "version": "1.0.0", "name": "Metadata", "types": []string{"movie"},
				"resources": []any{map[string]any{"name": "meta", "types": []string{"movie"}, "idPrefixes": []string{"tmdb:"}}}, "catalogs": []any{}})
		case "/meta/movie/tmdb:1000.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"meta": map[string]any{"id": "tmdb:1000", "type": "movie", "name": "Zeb Quest",
				"description": "The metadata addon's overview.", "trailers": []any{map[string]any{"source": "zebtrailer1", "type": "Trailer"}}}})
		case "/meta/movie/tmdb:2000.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"meta": map[string]any{"id": "tmdb:2000", "type": "movie", "name": "Orb Tale",
				"description": "The metadata addon's overview."}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL + "/manifest.json"
}

// An IPTV movie whose description a metadata addon completes with a
// trailer gives that trailer in its library's listing, as in its details;
// one whose provider's details give the trailer, the addon none, gives it
// listed by Ids, as in its details. After a restart, the listing reads
// the addon's descriptions for the whole page, none one by one.
func TestListedIPTVTitlesGiveTheirDetailsTrailers(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	user := s.user("member", nil)
	token := s.signIn("member", "tv")
	if _, err := s.addons.Install(t.Context(), addons.Shared(), trailerMetadataAddon(t), false); err != nil {
		t.Fatal(err)
	}
	on := true
	if _, err := s.iptv.Add(t.Context(), addons.Shared(), iptv.NewSource{Name: "Box", Account: iptv.Account{Kind: addons.KindXtream,
		Server: vodTrailers(t), Username: "user", Password: "secret"}, Options: &iptv.OptionsPatch{Movies: &on}}, false); err != nil {
		t.Fatal(err)
	}
	movies := s.viewsByType(t, token)["movies"]
	listing := "/Items?ParentId=" + movies + "&Fields=" + trailersAsked
	var page QueryResult
	if s.get(t, listing, token, &page); len(page.Items) != 2 {
		t.Fatalf("the movies: %+v", page.Items)
	}
	details := map[string]trailerFields{}
	for _, movie := range page.Items {
		var dto BaseItemDto
		s.get(t, "/Users/"+user.ID.String()+"/Items/"+movie.Id, token, &dto)
		details[movie.Name] = trailersOf(dto)
	}
	zeb := []MediaUrl{{Url: "https://www.youtube.com/watch?v=zebtrailer1", Name: "Trailer"}}
	orb := []MediaUrl{{Url: "https://www.youtube.com/watch?v=orbtrailer42", Name: "Trailer"}}
	if !slices.Equal(details["Zeb Quest"].remote, zeb) || !slices.Equal(details["Orb Tale"].remote, orb) {
		t.Fatalf("the details: %+v", details)
	}
	check := func(server testServer, path, name string) {
		t.Helper()
		var listed QueryResult
		server.get(t, path, token, &listed)
		for _, movie := range listed.Items {
			if movie.Name == name {
				if got := trailersOf(movie); !got.equal(details[name]) {
					t.Errorf("%s in %s: %+v, its details %+v", name, path, got, details[name])
				}
				return
			}
		}
		t.Errorf("%s not in %s: %+v", name, path, listed.Items)
	}
	check(s, listing, "Zeb Quest")
	for _, movie := range page.Items {
		if movie.Name == "Orb Tale" {
			check(s, "/Items?Ids="+movie.Id+"&Fields="+trailersAsked, "Orb Tale")
		}
	}

	restarted, counter := restartCounting(t, s, func(lib *library.Service, _ *pgxpool.Pool) { lib.UseIPTV(s.iptv) })
	restarted.get(t, "/Items?ParentId="+movies, token, nil)
	counter.reset()
	check(restarted, listing, "Zeb Quest")
	if single, ahead := metaReads(counter); single != 0 || ahead > 1 {
		t.Errorf("the listing read %d descriptions one by one, %d ahead:\n%s", single, ahead, counter.mostSent(3))
	}
}
