package jellyfin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/tmdb"
	"github.com/moodiness/polyfin/internal/trackers"
)

// The titles of the lookup tests: two movies and a series listed, and a
// movie and a series only described, each also as "tmdb:<id>"; a movie
// only described, which another user's own addon lists in the tests of
// reach; and Ashen Lane as TMDB numbers it, its second episode the
// first of a second season (the addon describes "tmdb:1366" so, as
// metadata addons number TMDB's titles).
var (
	lookupQuarry = stremio.Meta{ID: "tt0120000", Type: "movie", Name: "The Quarry Letters", ImdbID: "tt0120000", TmdbID: "313",
		Extras: &stremio.Extras{Certification: "R"}}
	lookupFamily = stremio.Meta{ID: "tt0000010", Type: "movie", Name: "Family Movie", ImdbID: "tt0000010", TmdbID: "10",
		Extras: &stremio.Extras{Certification: "PG"}}
	lookupAshen = stremio.Meta{ID: "tt0910000", Type: "series", Name: "Ashen Lane", ImdbID: "tt0910000", TmdbID: "1366", TvdbID: "81818",
		Extras: &stremio.Extras{Certification: "PG"},
		Videos: []stremio.Video{
			{ID: "tt0910000:1:1", Title: "Pilot", Season: 1, Episode: 1, TvdbID: "343434", Released: "2008-01-20T00:00:00.000Z"},
			{ID: "tt0910000:1:2", Title: "Dog's in the Yard", Season: 1, Episode: 2, TvdbID: "343435", Released: "2008-01-27T00:00:00.000Z"},
		}}
	lookupCaptain = stremio.Meta{ID: "tt0070000", Type: "movie", Name: "The Old Captain", ImdbID: "tt0070000", TmdbID: "232",
		Extras: &stremio.Extras{Certification: "PG"}}
	lookupEmbers = stremio.Meta{ID: "tt0940000", Type: "series", Name: "Crown of Embers", ImdbID: "tt0940000", TmdbID: "1377", TvdbID: "121212",
		Extras: &stremio.Extras{Certification: "PG"},
		Videos: []stremio.Video{
			{ID: "tt0940000:1:1", Title: "The First Frost", Season: 1, Episode: 1, TvdbID: "3232323", Released: "2011-04-17T00:00:00.000Z"},
		}}
	lookupShadowed = stremio.Meta{ID: "tt0000777", Type: "movie", Name: "Shown Elsewhere", ImdbID: "tt0000777",
		Extras: &stremio.Extras{Certification: "PG"}}
	lookupAshenTMDB = stremio.Meta{ID: "tmdb:1366", Type: "series", Name: "Ashen Lane", TmdbID: "1366",
		Videos: []stremio.Video{
			{ID: "tmdb:1366:1:1", Title: "Pilot", Season: 1, Episode: 1, Released: "2008-01-20T00:00:00.000Z"},
			{ID: "tmdb:1366:2:1", Title: "Dog's in the Yard", Season: 2, Episode: 1, Released: "2008-01-27T00:00:00.000Z"},
		}}
)

// lookupAddon serves listed in its catalogs "top" (movies) and "shows"
// (series), and describes them and described by their identifier, else
// by "tmdb:<id>" of their TMDB one, for the identifier prefixes given. It
// counts in asked, when not nil, the requests for each description, by
// "<type>/<id>".
func lookupAddon(t *testing.T, id string, prefixes []string, listed, described []stremio.Meta, asked *sync.Map) string {
	t.Helper()
	all := slices.Concat(listed, described)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimSuffix(r.URL.Path, ".json")
		switch {
		case path == "/manifest":
			_ = json.NewEncoder(w).Encode(stremio.Manifest{ID: id, Name: id, Version: "1", Types: []string{"movie", "series"},
				IDPrefixes: prefixes, Resources: []stremio.Resource{{Name: "catalog"}, {Name: "meta"}},
				Catalogs: []stremio.Catalog{{Type: "movie", ID: "top", Name: "Top"}, {Type: "series", ID: "shows", Name: "Shows"}}})
		case strings.HasPrefix(path, "/catalog/"):
			kind := "movie"
			if strings.HasPrefix(path, "/catalog/series/") {
				kind = "series"
			}
			metas := []stremio.Meta{}
			for _, meta := range listed {
				if meta.Type == kind {
					meta.Videos = nil
					metas = append(metas, meta)
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"metas": metas})
		case strings.HasPrefix(path, "/meta/"):
			kind, wanted, _ := strings.Cut(strings.TrimPrefix(path, "/meta/"), "/")
			if asked != nil {
				count, _ := asked.LoadOrStore(kind+"/"+wanted, new(atomic.Int32))
				count.(*atomic.Int32).Add(1)
			}
			for _, by := range []func(stremio.Meta) bool{
				func(meta stremio.Meta) bool { return wanted == meta.ID },
				func(meta stremio.Meta) bool { return wanted == "tmdb:"+string(meta.TmdbID) },
			} {
				for _, meta := range all {
					if meta.Type == kind && by(meta) {
						_ = json.NewEncoder(w).Encode(map[string]any{"meta": meta})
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

// lookups is a server whose shared addon lists Quarry, Family Movie and
// Ashen Lane, and describes The Old Captain, Crown of Embers, Shown
// Elsewhere and Ashen Lane as TMDB numbers it, and a member signed in.
// asked counts the requests for the shared addon's descriptions.
type lookups struct {
	testServer
	member accounts.User
	token  string
	asked  *sync.Map
}

func newLookups(t *testing.T, configure ...func(*Options, *pgxpool.Pool)) lookups {
	t.Helper()
	s := newProbingServer(t, 10, "ffprobe-not-installed", configure...)
	asked := &sync.Map{}
	installed, err := s.addons.Install(t.Context(), addons.Shared(), lookupAddon(t, "lookup", []string{"tt", "tmdb:"},
		[]stremio.Meta{lookupQuarry, lookupFamily, lookupAshen},
		[]stremio.Meta{lookupCaptain, lookupEmbers, lookupShadowed, lookupAshenTMDB}, asked), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.addons.SetLibraries(t.Context(), addons.Shared(), []addons.LibraryChoice{
		{AddonID: installed.ID, CatalogType: "movie", CatalogID: "top"},
		{AddonID: installed.ID, CatalogType: "series", CatalogID: "shows"},
	}); err != nil {
		t.Fatal(err)
	}
	l := lookups{testServer: s, member: s.user("member", nil), asked: asked}
	l.token = s.signIn("member", "tv")
	l.browse(t, l.token)
	return l
}

// described is how many times the shared addon was asked to describe the
// title of kind and id.
func (l lookups) described(kind, id string) int32 {
	count, ok := l.asked.Load(kind + "/" + id)
	if !ok {
		return 0
	}
	return count.(*atomic.Int32).Load()
}

// browse lists the libraries of the user of token, as their apps do: the
// titles of their catalogs are then recorded.
func (l lookups) browse(t *testing.T, token string) {
	t.Helper()
	var views QueryResult
	l.get(t, "/UserViews", token, &views)
	for _, view := range views.Items {
		var page QueryResult
		if status := l.get(t, "/Items?ParentId="+view.Id, token, &page); status != http.StatusOK || len(page.Items) == 0 {
			t.Fatalf("library %s: %d %+v", view.Name, status, page)
		}
	}
}

// lookUp asks /Items for the values, with query's other parameters, as
// the user of token.
func (l lookups) lookUp(t *testing.T, token, values, query string) []BaseItemDto {
	t.Helper()
	var result QueryResult
	path := "/Items?AnyProviderIdEquals=" + url.QueryEscape(values)
	if query != "" {
		path += "&" + query
	}
	if status := l.get(t, path, token, &result); status != http.StatusOK {
		t.Fatalf("%s: %d", path, status)
	}
	if result.TotalRecordCount != len(result.Items) {
		t.Errorf("%s: %d items of %d", path, len(result.Items), result.TotalRecordCount)
	}
	return result.Items
}

func titleItemID(kind library.Kind, id string) string {
	return libraryItemID(string(kind) + "|" + id).String()
}

// Listed movies and series are found by their IMDb, TMDB and TVDB
// identifiers, TMDB's for the type asked; values that do not parse are
// skipped, and more than 50 refused.
func TestProviderIDsFindListedTitles(t *testing.T) {
	t.Parallel()
	l := newLookups(t)
	quarry, ashen := titleItemID(library.KindMovie, "tt0120000"), titleItemID(library.KindSeries, "tt0910000")
	ids := func(items []BaseItemDto) []string {
		result := make([]string, len(items))
		for i, item := range items {
			result[i] = item.Id
		}
		return result
	}
	for _, c := range []struct {
		name, values, query string
		want                []string
	}{
		{"a movie by IMDb", "imdb.tt0120000", "IncludeItemTypes=Movie", []string{quarry}},
		{"a provider in capitals", "IMDB.tt0120000", "", []string{quarry}},
		{"a series by TMDB", "tmdb.1366", "IncludeItemTypes=Series", []string{ashen}},
		{"a series' TMDB identifier asked as a movie's", "tmdb.1366", "IncludeItemTypes=Movie", []string{}},
		{"a series by the TVDB identifier its description gives", "tvdb.81818", "IncludeItemTypes=Series", []string{ashen}},
		{"each title once, in order", "imdb.tt0910000,tmdb.313,imdb.tt0120000,tvdb.81818", "IncludeItemTypes=Movie,Series",
			[]string{ashen, quarry}},
		{"values that do not parse skipped", "imdb.nope,tmdb.x,tvdb.-3,other.1,tt0120000,imdb.tt0120000", "", []string{quarry}},
		{"none that parse", "imdb.nope,other.1", "", []string{}},
		{"nothing asked", "", "", []string{}},
	} {
		if got := ids(l.lookUp(t, l.token, c.values, c.query)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	// Without a tracking service, a Trakt value tells that the server
	// cannot look Trakt up; other lookups tell nothing of it.
	if got := l.traktLookupField(t, "trakt.ashen-lane,imdb.tt0120000"); got != "false" {
		t.Errorf("TraktLookup with a Trakt value and no tracking service: %s", got)
	}
	if got := l.traktLookupField(t, "imdb.tt0120000"); got != "" {
		t.Errorf("TraktLookup without a Trakt value: %s", got)
	}

	// The user's route answers the same, with the fields and user data
	// asked.
	if status, _ := l.call(http.MethodPost, "/UserFavoriteItems/"+quarry, app("tv", l.token), nil); status != http.StatusOK {
		t.Fatalf("favorite: %d", status)
	}
	var result QueryResult
	l.get(t, "/Users/"+l.member.ID.String()+"/Items?AnyProviderIdEquals=imdb.tt0120000&Fields=ProviderIds&EnableUserData=true", l.token, &result)
	if len(result.Items) != 1 || result.Items[0].Type != "Movie" || !result.Items[0].UserData.IsFavorite ||
		result.Items[0].ProviderIds == nil || (*result.Items[0].ProviderIds)["Tmdb"] != "313" {
		t.Errorf("the user's route: %+v", result.Items)
	}

	// Values that are skipped count too.
	values := slices.Repeat([]string{"imdb.nope"}, 50)
	values = append(values, "imdb.tt0120000")
	status, body := l.call(http.MethodGet, "/Items?AnyProviderIdEquals="+strings.Join(values, ","), app("tv", l.token), nil)
	var problem problemDetails
	_ = json.Unmarshal(body, &problem)
	if status != http.StatusBadRequest || len(problem.Errors["AnyProviderIdEquals"]) != 1 {
		t.Errorf("51 values: %d %s", status, body)
	}
	if got := l.lookUp(t, l.token, strings.Join(values[1:], ","), ""); len(got) != 1 || got[0].Id != quarry {
		t.Errorf("50 values: %+v", got)
	}
}

// A title no catalog listed is found when one of the user's addons
// describes it, and then opens; one none describes is not, nor recorded.
func TestProviderIDsFindDescribedTitles(t *testing.T) {
	t.Parallel()
	l := newLookups(t)
	captain := titleItemID(library.KindMovie, "tt0070000")
	if status := l.get(t, "/Items/"+captain, l.token, nil); status != http.StatusNotFound {
		t.Fatalf("before the lookup, the movie answers %d", status)
	}
	if got := l.lookUp(t, l.token, "imdb.tt0070000", "IncludeItemTypes=Movie,Series"); len(got) != 1 || got[0].Id != captain ||
		got[0].Name != "The Old Captain" {
		t.Errorf("by IMDb: %+v", got)
	}
	var item BaseItemDto
	if status := l.get(t, "/Items/"+captain, l.token, &item); status != http.StatusOK || item.Name != "The Old Captain" {
		t.Errorf("the movie found: %d %+v", status, item)
	}
	var name string
	if err := l.pool.QueryRow(t.Context(), "SELECT data->'meta'->>'name' FROM items WHERE id = $1", captain).Scan(&name); err != nil ||
		name != "The Old Captain" {
		t.Errorf("the record of the movie found through a shared addon: %q, %v", name, err)
	}
	// By TMDB, the addon describing "tmdb:1377" as the series of its IMDb
	// identifier.
	if got := l.lookUp(t, l.token, "tmdb.1377", "IncludeItemTypes=Series"); len(got) != 1 ||
		got[0].Id != titleItemID(library.KindSeries, "tt0940000") {
		t.Errorf("by TMDB: %+v", got)
	}
	// The movie is no series, and an identifier nothing describes no title.
	if got := l.lookUp(t, l.token, "imdb.tt0070000,imdb.tt0000404", "IncludeItemTypes=Series"); len(got) != 0 {
		t.Errorf("as a series: %+v", got)
	}
	if got := l.lookUp(t, l.token, "imdb.tt0000404", ""); len(got) != 0 {
		t.Errorf("an identifier nothing describes: %+v", got)
	}
	for _, kind := range []library.Kind{library.KindMovie, library.KindSeries} {
		var recorded bool
		if err := l.pool.QueryRow(t.Context(), "SELECT EXISTS (SELECT FROM items WHERE key = $1)", string(kind)+"|tt0000404").Scan(&recorded); err != nil {
			t.Fatal(err)
		}
		if recorded {
			t.Errorf("the %s nothing describes was recorded", kind)
		}
	}
}

// Episodes are found by their series' identifier and numbers, and by
// their own IMDb or TVDB identifier: TVDB's among the episodes listed,
// else either through TMDB.
func TestProviderIDsFindEpisodes(t *testing.T) {
	t.Parallel()
	l := newLookups(t)
	pilot, second := library.EpisodeItemID("tt0910000:1:1").String(), library.EpisodeItemID("tt0910000:1:2").String()
	winter := library.EpisodeItemID("tt0940000:1:1").String()
	var episodes QueryResult
	l.get(t, "/Shows/"+titleItemID(library.KindSeries, "tt0910000")+"/Episodes", l.token, &episodes)
	if len(episodes.Items) != 2 {
		t.Fatalf("the listed series' episodes: %+v", episodes.Items)
	}
	check := func(name, values, query string, want ...string) {
		t.Helper()
		got := l.lookUp(t, l.token, values, query)
		ids := make([]string, len(got))
		for i, item := range got {
			ids[i] = item.Id
		}
		if !slices.Equal(ids, want) {
			t.Errorf("%s: %v, want %v", name, ids, want)
		}
	}
	check("by the series' IMDb identifier and numbers", "imdb.tt0910000:1:2", "IncludeItemTypes=Episode", second)
	check("by the series' TVDB identifier and numbers", "tvdb.81818:1:1", "", pilot)
	check("by numbers no episode has", "imdb.tt0910000:9:9", "IncludeItemTypes=Episode")
	check("numbers with episodes left out", "imdb.tt0910000:1:2", "IncludeItemTypes=Series")
	check("by its own TVDB identifier, listed", "tvdb.343435", "IncludeItemTypes=Episode", second)
	check("a TVDB identifier without episodes asked by name", "tvdb.343435", "")
	check("an unlisted series' episode by its numbers", "imdb.tt0940000:1:1", "IncludeItemTypes=Episode", winter)
	check("by its own IMDb identifier, without TMDB", "imdb.tt0960000", "IncludeItemTypes=Episode")

	// TMDB finds the episodes of the IMDb and TVDB identifiers, and gives
	// TMDB's numbers, which differ from the addon's from the second
	// episode of Ashen Lane (see lookupAshenTMDB).
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		episode := func(show, season, number int) {
			_ = json.NewEncoder(w).Encode(map[string]any{"movie_results": []any{}, "tv_results": []any{},
				"tv_episode_results": []any{map[string]any{"show_id": show, "season_number": season, "episode_number": number}}})
		}
		switch r.URL.Path + "?" + r.URL.Query().Get("external_source") {
		case "/3/find/tt0960000?imdb_id":
			episode(1366, 1, 1)
		case "/3/find/3232323?tvdb_id":
			episode(1377, 1, 1)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(fake.Close)
	l.library.UseTMDB(tmdb.New(fake.URL+"/3", fake.URL+"/img/", "test", l.store.Settings))
	l.setting(t, func(settings *accounts.Settings) { settings.TMDBKey = "k3y" })
	check("by its own IMDb identifier, through TMDB", "imdb.tt0960000", "IncludeItemTypes=Episode", pilot)
	check("by its own TVDB identifier, unlisted, through TMDB", "tvdb.3232323", "IncludeItemTypes=Episode", winter)
	check("by the series' TMDB identifier and TMDB's numbers", "tmdb.1366:2:1", "IncludeItemTypes=Episode", second)
	check("by the addon's numbers of a TMDB identifier", "tmdb.1366:1:2", "IncludeItemTypes=Episode")
	check("all of a page's identifiers at once", "imdb.tt0960000,imdb.tt0910000:1:1,tvdb.343434,tmdb.1366:1:1",
		"IncludeItemTypes=Episode", pilot)

	got := l.lookUp(t, l.token, "imdb.tt0910000:1:2", "IncludeItemTypes=Episode")
	if len(got) != 1 || got[0].Type != "Episode" || got[0].SeriesId != titleItemID(library.KindSeries, "tt0910000") ||
		got[0].ParentIndexNumber == nil || *got[0].ParentIndexNumber != 1 ||
		got[0].IndexNumber == nil || *got[0].IndexNumber != 2 {
		t.Errorf("the episode found: %+v", got)
	}
	if status := l.get(t, "/Items/"+winter, l.token, nil); status != http.StatusOK {
		t.Errorf("the unlisted series' episode found answers %d", status)
	}
}

// A lookup finds only what the user reaches: a title only another user's
// own addon lists is, to a member, as unknown as any, found as their own
// addons describe it; a title only one user's own addon describes is
// recorded as held by it, and none of another user's; a member whose
// addon describes a title another user's own addon holds finds it, and
// leaves its record as it is; nor is a title above their parental rating,
// or one they hid.
func TestProviderIDsStayWithinReach(t *testing.T) {
	t.Parallel()
	l := newLookups(t)
	quarry, family := titleItemID(library.KindMovie, "tt0120000"), titleItemID(library.KindMovie, "tt0000010")
	ownTitle := stremio.Meta{ID: "own:1", Type: "movie", Name: "Home Movie", ImdbID: "tt0000777"}
	private := stremio.Meta{ID: "tt0000888", Type: "movie", Name: "Private Find", ImdbID: "tt0000888"}
	held := stremio.Meta{ID: "tt0000774", Type: "movie", Name: "Held By Owner", ImdbID: "tt0000774"}
	// Installed while their owner is an administrator (see
	// episodeowners_test.go), who another administrator lets become a
	// member.
	l.user("admin", func(c *accounts.UserChanges) { c.IsAdministrator = new(true) })
	owner := l.user("owner", func(c *accounts.UserChanges) { c.IsAdministrator, c.UseSharedAddons = new(true), new(false) })
	installed, err := l.addons.Install(t.Context(), addons.Personal(owner.ID), lookupAddon(t, "own", []string{"own:"},
		[]stremio.Meta{ownTitle}, nil, nil), false)
	if err != nil {
		t.Fatal(err)
	}
	privateAddon, err := l.addons.Install(t.Context(), addons.Personal(owner.ID), lookupAddon(t, "private", []string{"tt"},
		[]stremio.Meta{held}, []stremio.Meta{private}, nil), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.addons.SetLibraries(t.Context(), addons.Personal(owner.ID), []addons.LibraryChoice{
		{AddonID: installed.ID, CatalogType: "movie", CatalogID: "top"},
		{AddonID: privateAddon.ID, CatalogType: "movie", CatalogID: "top"},
	}); err != nil {
		t.Fatal(err)
	}
	ownerToken := l.signIn("owner", "phone")
	l.browse(t, ownerToken)
	// The title only the owner's own addon describes, recorded by their
	// lookup with its name, while they are an administrator: a member's
	// own addon on a local address is not reached.
	privateID := titleItemID(library.KindMovie, "tt0000888")
	if got := l.lookUp(t, ownerToken, "imdb.tt0000888", "IncludeItemTypes=Movie"); len(got) != 1 || got[0].Id != privateID {
		t.Fatalf("the owner's lookup of the title their own addon describes: %+v", got)
	}
	if _, err := l.store.UpdateUser(t.Context(), owner.ID, accounts.UserChanges{IsAdministrator: new(false)}, nil); err != nil {
		t.Fatal(err)
	}
	if got := l.lookUp(t, ownerToken, "imdb.tt0000777", ""); len(got) != 1 || got[0].Id != titleItemID(library.KindMovie, "own:1") {
		t.Errorf("the owner's own title: %+v", got)
	}
	// The member's addon describes tt0000777, which the owner's own addon
	// lists: the member finds it as an unknown title, asking their addon
	// as for one nothing describes.
	if got := l.lookUp(t, l.token, "imdb.tt0000777", "IncludeItemTypes=Movie"); len(got) != 1 ||
		got[0].Id != titleItemID(library.KindMovie, "tt0000777") || got[0].Name != "Shown Elsewhere" {
		t.Errorf("a title another user's own addon lists, which the member's addon describes: %+v", got)
	}
	l.lookUp(t, l.token, "imdb.tt0000779", "IncludeItemTypes=Movie")
	if shadowed, unknown := l.described("movie", "tt0000777"), l.described("movie", "tt0000779"); shadowed != 1 || unknown != 1 {
		t.Errorf("the member's addon was asked %d times for the title another user's own addon lists, %d for an unknown one", shadowed, unknown)
	}

	// The owner's title is recorded with its name, and the member neither
	// finds nor opens it.
	var name string
	if err := l.pool.QueryRow(t.Context(), "SELECT data->'meta'->>'name' FROM items WHERE id = $1", privateID).Scan(&name); err != nil ||
		name != "Private Find" {
		t.Errorf("the record of the title found: %q, %v", name, err)
	}
	if got := l.lookUp(t, l.token, "imdb.tt0000888", "IncludeItemTypes=Movie"); len(got) != 0 {
		t.Errorf("the member finds the title only the owner's own addon describes: %+v", got)
	}
	if status := l.get(t, "/Items/"+privateID, l.token, nil); status != http.StatusNotFound {
		t.Errorf("the member opens the title only the owner's own addon describes: %d", status)
	}
	// A title an import recorded, which none of the member's addons
	// describes, is none of theirs either.
	if _, err := l.library.Resolve(t.Context(), []library.TitleRef{{IMDb: "tt0000999", Name: "Imported"}}); err != nil {
		t.Fatal(err)
	}
	if got := l.lookUp(t, l.token, "imdb.tt0000999", "IncludeItemTypes=Movie"); len(got) != 0 {
		t.Errorf("a title recorded by an import, which no addon of the member describes: %+v", got)
	}

	// A shared addon only the member uses describes the two titles the
	// owner's own addon holds: the member finds them, and their records
	// keep their holder and name, so that carol, who does not use that
	// addon, still neither finds nor opens them.
	describer, err := l.addons.Install(t.Context(), addons.Shared(), lookupAddon(t, "describer", []string{"tt"}, nil,
		[]stremio.Meta{{ID: "tt0000774", Type: "movie", Name: "Public Name", ImdbID: "tt0000774"},
			{ID: "tt0000888", Type: "movie", Name: "Public Name 2", ImdbID: "tt0000888"}}, nil), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.addons.SetUsedBy(t.Context(), describer.ID, addons.UsedBy{Listed: true, Users: []accounts.ID{l.member.ID}}); err != nil {
		t.Fatal(err)
	}
	l.user("carol", nil)
	carol := l.signIn("carol", "laptop")
	heldID := titleItemID(library.KindMovie, "tt0000774")
	if got := l.lookUp(t, l.token, "imdb.tt0000774,imdb.tt0000888", "IncludeItemTypes=Movie"); len(got) != 2 {
		t.Errorf("the member's lookup of the owner's titles their addon describes: %+v", got)
	}
	for id, want := range map[string]string{heldID: "Held By Owner", privateID: "Private Find"} {
		var holder, name *string
		if err := l.pool.QueryRow(t.Context(), "SELECT data->>'addon', data->'meta'->>'name' FROM items WHERE id = $1", id).Scan(&holder, &name); err != nil {
			t.Fatal(err)
		}
		if holder == nil || name == nil || *name != want {
			t.Errorf("the record of %s after the member's lookup: holder %v, name %v", want, holder, name)
		}
		if status := l.get(t, "/Items/"+id, carol, nil); status != http.StatusNotFound {
			t.Errorf("carol opens %s: %d", want, status)
		}
	}
	if got := l.lookUp(t, carol, "imdb.tt0000774,imdb.tt0000888", "IncludeItemTypes=Movie"); len(got) != 0 {
		t.Errorf("carol's lookup of the owner's titles: %+v", got)
	}

	// Rated R is above PG-13.
	l.user("child", func(c *accounts.UserChanges) { c.Parental = &accounts.ParentalControl{MaxRating: new(13)} })
	child := l.signIn("child", "tablet")
	if got := l.lookUp(t, l.token, "imdb.tt0120000,imdb.tt0000010", "IncludeItemTypes=Movie"); len(got) != 2 ||
		got[0].Id != quarry || got[1].Id != family {
		t.Errorf("the member's: %+v", got)
	}
	if got := l.lookUp(t, child, "imdb.tt0120000,imdb.tt0000010", "IncludeItemTypes=Movie"); len(got) != 1 || got[0].Id != family {
		t.Errorf("the child's: %+v", got)
	}

	// A title the member hid, and its episodes.
	ashen := titleItemID(library.KindSeries, "tt0910000")
	if status, _ := l.call(http.MethodPost, "/Polyfin/UserItems/"+ashen+"/Hidden", app("tv", l.token), nil); status != http.StatusNoContent {
		t.Fatalf("hiding: %d", status)
	}
	if got := l.lookUp(t, l.token, "tvdb.81818,tvdb.81818:1:1,imdb.tt0000010", ""); len(got) != 1 || got[0].Id != family {
		t.Errorf("with a series hidden: %+v", got)
	}
	if got := l.lookUp(t, child, "tvdb.81818,tvdb.81818:1:1", ""); len(got) != 2 || got[0].Id != ashen {
		t.Errorf("another user's, with the series hidden by the member: %+v", got)
	}
}

// Trakt slugs name the movies, shows and episodes whose identifiers the
// server's Trakt app gives, an episode by TMDB's numbers, as Trakt numbers
// them; each slug is asked once a day; without a Trakt app they are
// skipped, and a slug Trakt does not know names nothing.
func TestProviderIDsFindTraktSlugs(t *testing.T) {
	t.Parallel()
	var asked sync.Map
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count, _ := asked.LoadOrStore(r.URL.Path, new(atomic.Int32))
		count.(*atomic.Int32).Add(1)
		if r.Header.Get("trakt-api-key") != "trakt-app" || r.Header.Get("trakt-api-version") != "2" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/movies/the-quarry-letters-1994":
			_, _ = w.Write([]byte(`{"title":"The Quarry Letters","year":1994,"ids":{"trakt":212,"slug":"the-quarry-letters-1994","imdb":"tt0120000","tmdb":313}}`))
		case "/shows/ashen-lane":
			_, _ = w.Write([]byte(`{"title":"Ashen Lane","year":2008,"ids":{"trakt":1313,"slug":"ashen-lane","tvdb":81818,"imdb":null,"tmdb":null}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(fake.Close)
	times := func(path string) int32 {
		count, ok := asked.Load(path)
		if !ok {
			return 0
		}
		return count.(*atomic.Int32).Load()
	}
	var tracker *trackers.Service
	l := newLookups(t, func(options *Options, pool *pgxpool.Pool) {
		tracker = trackers.New(trackers.Options{DB: pool, Settings: options.Accounts.Settings, Version: "test", Logger: options.Logger,
			URLs: map[string]string{trackers.Trakt: fake.URL}})
		options.Trackers = tracker
	})
	t.Cleanup(tracker.Close)
	quarry, ashen := titleItemID(library.KindMovie, "tt0120000"), titleItemID(library.KindSeries, "tt0910000")
	second := library.EpisodeItemID("tt0910000:1:2").String()
	check := func(name, values, query string, want ...string) {
		t.Helper()
		got := l.lookUp(t, l.token, values, query)
		ids := make([]string, len(got))
		for i, item := range got {
			ids[i] = item.Id
		}
		if !slices.Equal(ids, want) {
			t.Errorf("%s: %v, want %v", name, ids, want)
		}
	}
	check("without a Trakt app", "trakt.the-quarry-letters-1994", "IncludeItemTypes=Movie")
	if n := times("/movies/the-quarry-letters-1994"); n != 0 {
		t.Errorf("without a Trakt app, Trakt was asked %d times", n)
	}
	if got := l.traktLookupField(t, "trakt.the-quarry-letters-1994"); got != "false" {
		t.Errorf("TraktLookup without a Trakt app: %s", got)
	}
	l.setting(t, func(settings *accounts.Settings) { settings.TraktClientID = "trakt-app" })
	if got := l.traktLookupField(t, "trakt.the-quarry-letters-1994"); got != "" {
		t.Errorf("TraktLookup with a Trakt app: %s", got)
	}
	check("a movie", "trakt.the-quarry-letters-1994", "IncludeItemTypes=Movie", quarry)
	check("a show, by its TVDB identifier", "trakt.ashen-lane", "IncludeItemTypes=Series", ashen)
	check("a show's episode, by TMDB's numbers", "trakt.ashen-lane:2:1", "IncludeItemTypes=Episode", second)
	check("a show's episode, by the addon's numbers", "trakt.ashen-lane:1:2", "IncludeItemTypes=Episode")
	check("a slug Trakt does not know", "trakt.no-such-title", "IncludeItemTypes=Movie,Series")
	check("a slug that does not parse", "trakt.Not A Slug", "IncludeItemTypes=Movie")
	check("again", "trakt.the-quarry-letters-1994,trakt.no-such-title", "IncludeItemTypes=Movie", quarry)
	for path, want := range map[string]int32{"/movies/the-quarry-letters-1994": 1, "/shows/ashen-lane": 1, "/movies/no-such-title": 1,
		"/shows/no-such-title": 1} {
		if n := times(path); n != want {
			t.Errorf("%s asked %d times, want %d", path, n, want)
		}
	}
	if !tracker.TraktLookup() {
		t.Error("TraktLookup is false with a Trakt app")
	}
}

// Trakt slugs are asked a few at a time, the lookup waiting 3 seconds at
// most for Trakt, the addons and TMDB in all; a slug Trakt failed to
// answer for is not asked again for a while.
func TestProviderIDsWaitForTraktAWhile(t *testing.T) {
	t.Parallel()
	var inFlight, most atomic.Int32
	var asked sync.Map
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count, _ := asked.LoadOrStore(r.URL.Path, new(atomic.Int32))
		count.(*atomic.Int32).Add(1)
		n := inFlight.Add(1)
		defer inFlight.Add(-1)
		for m := most.Load(); n > m && !most.CompareAndSwap(m, n); m = most.Load() {
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/stuck"):
			select {
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
			}
			http.NotFound(w, r)
		case strings.HasSuffix(r.URL.Path, "/broken"):
			w.WriteHeader(http.StatusBadGateway)
		case strings.Contains(r.URL.Path, "/late-"):
			time.Sleep(2 * time.Second)
			http.NotFound(w, r)
		default:
			time.Sleep(250 * time.Millisecond)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(fake.Close)
	var tracker *trackers.Service
	l := newLookups(t, func(options *Options, pool *pgxpool.Pool) {
		tracker = trackers.New(trackers.Options{DB: pool, Settings: options.Accounts.Settings, Version: "test", Logger: options.Logger,
			URLs: map[string]string{trackers.Trakt: fake.URL}})
		options.Trackers = tracker
	})
	t.Cleanup(tracker.Close)
	l.setting(t, func(settings *accounts.Settings) { settings.TraktClientID = "trakt-app" })
	timed := func(values string) time.Duration {
		t.Helper()
		start := time.Now()
		l.lookUp(t, l.token, values, "")
		return time.Since(start)
	}
	// 8 slugs, each as a movie and a show: 16 requests of 250 ms.
	values := make([]string, 8)
	for i := range values {
		values[i] = fmt.Sprintf("trakt.slug-%d", i)
	}
	if took := timed(strings.Join(values, ",")); took > 2*time.Second || most.Load() < 2 {
		t.Errorf("8 slugs took %v, %d asked at most at once", took, most.Load())
	}
	if took := timed("trakt.stuck,imdb.tt0120000"); took < 2500*time.Millisecond || took > 4*time.Second {
		t.Errorf("a slug Trakt does not answer for held the lookup %v", took)
	}
	timed("trakt.broken")
	timed("trakt.broken")
	for _, path := range []string{"/movies/broken", "/shows/broken"} {
		if count, _ := asked.Load(path); count == nil || count.(*atomic.Int32).Load() != 1 {
			t.Errorf("%s asked %v times, want once", path, count)
		}
	}
	// 20 slugs of 2 seconds, 40 requests: 4 at a time until the lookup's
	// 3 seconds, and none started after them. The stuck slug's request
	// ends first.
	time.Sleep(2100 * time.Millisecond)
	asked.Clear()
	most.Store(0)
	values = make([]string, 20)
	for i := range values {
		values[i] = fmt.Sprintf("trakt.late-%d", i)
	}
	if took := timed(strings.Join(values, ",")); took > 3500*time.Millisecond {
		t.Errorf("20 slugs of 2 seconds took %v", took)
	}
	time.Sleep(2500 * time.Millisecond)
	var started int32
	asked.Range(func(_, count any) bool {
		started += count.(*atomic.Int32).Load()
		return true
	})
	if started > 8 || most.Load() > traktFetches {
		t.Errorf("20 slugs of 2 seconds started %d requests, %d at most at once", started, most.Load())
	}
}

// traktLookupField is the TraktLookup of the lookup of values, as the
// member: its JSON, empty when the answer has none.
func (l lookups) traktLookupField(t *testing.T, values string) string {
	t.Helper()
	var answer map[string]json.RawMessage
	status, body := l.call(http.MethodGet, "/Items?AnyProviderIdEquals="+url.QueryEscape(values), app("tv", l.token), nil)
	if status != http.StatusOK || json.Unmarshal(body, &answer) != nil {
		t.Fatalf("%s: %d %s", values, status, body)
	}
	return string(answer["TraktLookup"])
}

// A TMDB value too large for an identifier is skipped; one TMDB does not
// know leaves nothing behind, neither a title nor TMDB's answer.
func TestProviderIDsKeepNothingOfUnknownTMDBValues(t *testing.T) {
	t.Parallel()
	l := newLookups(t)
	fake := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(fake.Close)
	l.library.UseTMDB(tmdb.New(fake.URL+"/3", fake.URL+"/img/", "test", l.store.Settings))
	l.setting(t, func(settings *accounts.Settings) { settings.TMDBKey = "k3y" })
	if got := l.lookUp(t, l.token, "tmdb.313,tmdb.99999999999,tmdb.900001,tmdb.900002", ""); len(got) != 1 ||
		got[0].Id != titleItemID(library.KindMovie, "tt0120000") {
		t.Errorf("found %+v", got)
	}
	var titles, answers int
	if err := l.pool.QueryRow(t.Context(), "SELECT count(*) FROM items WHERE key LIKE '%|tmdb:9000%'").Scan(&titles); err != nil {
		t.Fatal(err)
	}
	if err := l.pool.QueryRow(t.Context(), "SELECT count(*) FROM title_imdb_ids").Scan(&answers); err != nil {
		t.Fatal(err)
	}
	if titles != 0 || answers != 0 {
		t.Errorf("unknown TMDB values left %d titles and %d TMDB answers", titles, answers)
	}
}

// An addon that describes a title after 3 seconds leaves it unfound, and
// the next lookup finds it, the description kept meanwhile.
func TestProviderIDsWaitForTheAddonsAWhile(t *testing.T) {
	t.Parallel()
	l := newLookups(t)
	slow := stremio.Meta{ID: "tt0000555", Type: "movie", Name: "Slow", ImdbID: "tt0000555"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch path := strings.TrimSuffix(r.URL.Path, ".json"); path {
		case "/manifest":
			_ = json.NewEncoder(w).Encode(stremio.Manifest{ID: "slow", Name: "Slow", Version: "1", Types: []string{"movie"},
				IDPrefixes: []string{"tt"}, Resources: []stremio.Resource{{Name: "meta"}}})
		case "/meta/movie/tt0000555":
			time.Sleep(3600 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]any{"meta": slow})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	if _, err := l.addons.Install(t.Context(), addons.Shared(), server.URL+"/manifest.json", false); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if got := l.lookUp(t, l.token, "imdb.tt0000555", "IncludeItemTypes=Movie"); len(got) != 0 || time.Since(start) > 3500*time.Millisecond {
		t.Errorf("the first lookup: %+v after %v", got, time.Since(start))
	}
	time.Sleep(time.Second)
	if got := l.lookUp(t, l.token, "imdb.tt0000555", "IncludeItemTypes=Movie"); len(got) != 1 || got[0].Name != "Slow" {
		t.Errorf("the next lookup: %+v", got)
	}
}

// An episode an import or a lookup recorded alone of its series, with
// neither a day nor a name, leaves the series' numbering as TMDB's
// description made it: the next lookups by TMDB's numbers, and the next
// import, find the series' episodes, as they do once an app listed them.
func TestProviderIDsKeepTheNumberingOfASeries(t *testing.T) {
	t.Parallel()
	l := newLookups(t)
	pilot, second := library.EpisodeItemID("tt0910000:1:1").String(), library.EpisodeItemID("tt0910000:1:2").String()
	check := func(name, value string, want ...string) {
		t.Helper()
		got := l.lookUp(t, l.token, value, "IncludeItemTypes=Episode")
		ids := make([]string, len(got))
		for i, item := range got {
			ids[i] = item.Id
		}
		if !slices.Equal(ids, want) {
			t.Errorf("%s: %v, want %v", name, ids, want)
		}
	}
	imported := func(season, number int) []library.TitleTarget {
		t.Helper()
		found, err := l.library.Resolve(t.Context(), []library.TitleRef{{Episode: true, TMDB: 1366, Season: season, Number: number,
			TMDBNumbered: true}})
		if err != nil {
			t.Fatal(err)
		}
		return found[0]
	}
	if found := imported(1, 1); len(found) != 1 || found[0].ID.String() != pilot {
		t.Fatalf("the first import: %+v", found)
	}
	if found := imported(2, 1); len(found) != 1 || found[0].ID.String() != second {
		t.Errorf("the next import, after one recorded the pilot alone: %+v", found)
	}
	check("a lookup", "tmdb.1366:2:1", second)
	check("the same lookup again", "tmdb.1366:2:1", second)
	check("another episode", "tmdb.1366:1:1", pilot)
	var episodes QueryResult
	l.get(t, "/Shows/"+titleItemID(library.KindSeries, "tt0910000")+"/Episodes", l.token, &episodes)
	if len(episodes.Items) != 2 || episodes.Items[1].Name != "Dog's in the Yard" {
		t.Errorf("the series' episodes: %+v", episodes.Items)
	}
	check("once the episodes were listed", "tmdb.1366:2:1", second)
}

// TMDB answering in a second leaves the lookup within its 3 seconds, by
// TMDB values and by episodes' own identifiers.
func TestProviderIDsWaitForTMDBAWhile(t *testing.T) {
	t.Parallel()
	l := newLookups(t)
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Second)
		http.NotFound(w, r)
	}))
	t.Cleanup(fake.Close)
	l.library.UseTMDB(tmdb.New(fake.URL+"/3", fake.URL+"/img/", "test", l.store.Settings))
	l.setting(t, func(settings *accounts.Settings) { settings.TMDBKey = "k3y" })
	values := func(format string, from, n int) string {
		v := make([]string, n)
		for i := range v {
			v[i] = fmt.Sprintf(format, from+i)
		}
		return strings.Join(v, ",")
	}
	for _, c := range []struct{ name, values, query string }{
		{"12 TMDB values, 24 TMDB requests", values("tmdb.%d", 910001, 12), ""},
		{"24 episodes' own IMDb identifiers, 24 TMDB requests", values("imdb.tt%07d", 9100001, 24), "IncludeItemTypes=Episode"},
	} {
		start := time.Now()
		l.lookUp(t, l.token, c.values, c.query)
		if took := time.Since(start); took > 3500*time.Millisecond {
			t.Errorf("%s took %v", c.name, took)
		}
	}
}

// A series' numbering whose source answers after 3 seconds leaves the
// lookup by TMDB's numbers unfound within them, rather than guessed, and
// the next lookup finds the episode by the numbering kept meanwhile.
func TestProviderIDsWaitForTheNumberingAWhile(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	series := stremio.Meta{ID: "tt0000990", Type: "series", Name: "Slow Numbered", ImdbID: "tt0000990", TmdbID: "990",
		Videos: []stremio.Video{
			{ID: "tt0000990:1:1", Title: "One", Season: 1, Episode: 1, Released: "2010-01-01T00:00:00.000Z"},
			{ID: "tt0000990:1:2", Title: "Two", Season: 1, Episode: 2, Released: "2010-01-08T00:00:00.000Z"}}}
	byTMDB := stremio.Meta{ID: "tmdb:990", Type: "series", Name: "Slow Numbered", TmdbID: "990",
		Videos: []stremio.Video{
			{ID: "tmdb:990:1:1", Title: "One", Season: 1, Episode: 1, Released: "2010-01-01T00:00:00.000Z"},
			{ID: "tmdb:990:2:1", Title: "Two", Season: 2, Episode: 1, Released: "2010-01-08T00:00:00.000Z"}}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch path := strings.TrimSuffix(r.URL.Path, ".json"); {
		case path == "/manifest":
			_ = json.NewEncoder(w).Encode(stremio.Manifest{ID: "numbered", Name: "Numbered", Version: "1", Types: []string{"series"},
				IDPrefixes: []string{"tt", "tmdb:"}, Resources: []stremio.Resource{{Name: "catalog"}, {Name: "meta"}},
				Catalogs: []stremio.Catalog{{Type: "series", ID: "shows", Name: "Shows"}}})
		case strings.HasPrefix(path, "/catalog/series/shows"):
			listed := series
			listed.Videos = nil
			_ = json.NewEncoder(w).Encode(map[string]any{"metas": []stremio.Meta{listed}})
		case path == "/meta/series/tt0000990":
			_ = json.NewEncoder(w).Encode(map[string]any{"meta": series})
		case path == "/meta/series/tmdb:990":
			time.Sleep(4500 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]any{"meta": byTMDB})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	installed, err := s.addons.Install(t.Context(), addons.Shared(), server.URL+"/manifest.json", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.addons.SetLibraries(t.Context(), addons.Shared(), []addons.LibraryChoice{
		{AddonID: installed.ID, CatalogType: "series", CatalogID: "shows"},
	}); err != nil {
		t.Fatal(err)
	}
	l := lookups{testServer: s, member: s.user("viewer", nil), asked: &sync.Map{}}
	l.token = s.signIn("viewer", "tv")
	l.browse(t, l.token)
	start := time.Now()
	if got := l.lookUp(t, l.token, "tmdb.990:2:1", "IncludeItemTypes=Episode"); len(got) != 0 || time.Since(start) > 3500*time.Millisecond {
		t.Errorf("the first lookup: %+v after %v", got, time.Since(start))
	}
	time.Sleep(2 * time.Second)
	if got := l.lookUp(t, l.token, "tmdb.990:2:1", "IncludeItemTypes=Episode"); len(got) != 1 || got[0].Name != "Two" {
		t.Errorf("the next lookup: %+v", got)
	}
}

// Once the server stops, a lookup's late finds of episodes by their own
// identifiers start no more TMDB requests: those under way end, and the
// others are not asked.
func TestProviderIDsStopAskingTMDBWithTheServer(t *testing.T) {
	t.Parallel()
	lifetime, stop := context.WithCancel(context.Background())
	defer stop()
	l := newLookups(t, func(options *Options, _ *pgxpool.Pool) { options.Library.EndWith(lifetime) })
	var asked atomic.Int32
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		time.Sleep(time.Second)
		http.NotFound(w, r)
	}))
	t.Cleanup(fake.Close)
	l.library.UseTMDB(tmdb.New(fake.URL+"/3", fake.URL+"/img/", "test", l.store.Settings))
	l.setting(t, func(settings *accounts.Settings) { settings.TMDBKey = "k3y" })
	values := make([]string, 24)
	for i := range values {
		values[i] = fmt.Sprintf("imdb.tt%07d", 9200001+i)
	}
	l.lookUp(t, l.token, strings.Join(values, ","), "IncludeItemTypes=Episode")
	// Between two rounds of 4 finds, a second each.
	time.Sleep(500 * time.Millisecond)
	stop()
	atStop := asked.Load()
	time.Sleep(2500 * time.Millisecond)
	if more := asked.Load() - atStop; more != 0 || atStop >= 24 {
		t.Errorf("%d TMDB finds by the stop, %d more after it", atStop, more)
	}
}
