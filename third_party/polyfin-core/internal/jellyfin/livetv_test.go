package jellyfin

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/stremio"
)

// tvAddon serves a live TV catalog of two channels, the first of which
// streams the HLS files in dir (a fixed playlist when dir is empty), and,
// when guide is set, a Native EPG guide for today: a programme airing now
// and the next. guides counts the guide pages asked for.
type tvAddon struct {
	url    string
	guides atomic.Int32
}

func newTVAddon(t *testing.T, guide bool, dir string) *tvAddon {
	t.Helper()
	a := &tvAddon{}
	var server *httptest.Server
	now := time.Now().UTC()
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.EscapedPath()
		channels := []stremio.Meta{
			{ID: "tv:one", Type: "tv", Name: "One", Poster: server.URL + "/logo.png"},
			{ID: "tv:two", Type: "tv", Name: "Two", Logo: server.URL + "/logo.png"},
		}
		switch {
		case path == "/manifest.json":
			manifest := stremio.Manifest{ID: "tv", Name: "TV", Version: "1", Types: []string{"tv"},
				Resources: []stremio.Resource{{Name: "catalog"}, {Name: "stream"}},
				Catalogs:  []stremio.Catalog{{Type: "tv", ID: "channels", Name: "Channels", Extra: []stremio.Extra{{Name: "date"}}}}}
			manifest.BehaviorHints.EpgProvider = guide
			_ = json.NewEncoder(w).Encode(manifest)
		case strings.HasPrefix(path, "/catalog/tv/channels/date="):
			a.guides.Add(1)
			if strings.Contains(path, now.Format(time.DateOnly)) {
				channels[0].Videos = []stremio.Video{
					{ID: "now", Title: "Now", Overview: "The news.", Genres: []string{"News"}, StartTime: now.Add(-time.Hour).Format(time.RFC3339), EndTime: now.Add(time.Hour).Format(time.RFC3339)},
					{ID: "next", Title: "Next", Genres: []string{"Movie"}, StartTime: now.Add(time.Hour).Format(time.RFC3339), EndTime: now.Add(3 * time.Hour).Format(time.RFC3339)},
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"metasDetailed": channels})
		case path == "/catalog/tv/channels.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"metas": channels})
		case path == "/stream/tv/tv%3Aone.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"streams": []stremio.Stream{{Name: "Live", URL: server.URL + "/live/one.m3u8"}}})
		case path == "/live/one.m3u8" && dir == "":
			_, _ = io.WriteString(w, "#EXTM3U\n#EXT-X-TARGETDURATION:2\n#EXT-X-MEDIA-SEQUENCE:7\n#EXTINF:2,\nseg7.ts\n")
		case path == "/live/seg7.ts" && dir == "":
			http.ServeContent(w, r, "seg7.ts", time.Time{}, strings.NewReader("segment bytes"))
		case strings.HasPrefix(path, "/live/") && dir != "":
			http.ServeFile(w, r, filepath.Join(dir, strings.TrimPrefix(path, "/live/")))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	a.url = server.URL + "/manifest.json"
	return a
}

// tuned installs a TV addon, whose live TV catalog the installation
// enables, and signs a member in.
func tuned(t *testing.T, addon *tvAddon) (testServer, string, accounts.User) {
	t.Helper()
	s := newTestServer(t, 10)
	user := s.user("member", nil)
	if _, err := s.addons.Install(t.Context(), addons.Shared(), addon.url, false); err != nil {
		t.Fatal(err)
	}
	return s, s.signIn("member", "tv"), user
}

// Of the users Live TV is enabled for, a member's apps are told of the
// member alone, of no other user, shown or hidden; an administrator's,
// of every one.
func TestLiveTvInfoNamesOnlyTheMemberToAMember(t *testing.T) {
	t.Parallel()
	s, token, member := tuned(t, newTVAddon(t, false, ""))
	hidden := s.user("hidden", nil)
	shown := s.user("shown", func(c *accounts.UserChanges) { c.IsHidden = new(false) })
	admin := s.user("admin", func(c *accounts.UserChanges) { c.IsAdministrator = new(true) })
	enabled := func(token string) []string {
		t.Helper()
		var info LiveTvInfo
		if status := s.get(t, "/LiveTv/Info", token, &info); status != http.StatusOK {
			t.Fatalf("Live TV info: %d", status)
		}
		slices.Sort(info.EnabledUsers)
		return info.EnabledUsers
	}
	if got := enabled(token); !slices.Equal(got, []string{member.ID.String()}) {
		t.Errorf("enabled users told to a member: %v", got)
	}
	everyone := []string{member.ID.String(), hidden.ID.String(), shown.ID.String(), admin.ID.String()}
	slices.Sort(everyone)
	if got := enabled(s.signIn("admin", "dashboard")); !slices.Equal(got, everyone) {
		t.Errorf("enabled users told to an administrator: %v, want %v", got, everyone)
	}
}

var liveShapes = shapeRules{
	dynamic: []string{"ImageTags", "ImageBlurHashes", "ProviderIds", "RequiredHttpHeaders"},
	absent: map[string][]string{
		// Polyfin's views and channels have no path, and Jellyfin's sort
		// name of its own views is not Polyfin's to give.
		"Path": {"*"}, "ForcedSortName": {"*"},
		// Jellyfin's views have a null parent, which Polyfin leaves out.
		"ParentId": {"livetv-view"},
		// The recorded channel played as a transcoding, the test one as it
		// is; Polyfin relays the headers sources need instead of naming them.
		"TranscodingUrl": {"livetv-playback-info"}, "TranscodingContainer": {"livetv-playback-info"},
		// Polyfin opens nothing ahead of playback (RequiresOpening is
		// false), and has no tuner settings.
		"LiveStreamId": {"*"}, "AnalyzeDurationMs": {"*"}, "FallbackMaxStreamingBitrate": {"*"}, "Size": {"*"},
		// Polyfin's analysis gave no profile level for the seeded stream.
		"DefaultAudioStreamIndex": {"*"},
	},
	returned: map[string][]string{
		// The recorded channel had no guide, and Polyfin sends what every
		// item carries.
		"CurrentProgram": {"*"},
		"Name":           {"*"}, "ETag": {"*"}, "VideoType": {"*"},
		// Jellyfin leaves these out of programmes; Polyfin sends them on
		// every item, and images whether asked or not but in programme
		// listings, which leave them out without EnableImages as Jellyfin
		// does (livetv-guided-programs asks for none).
		"IsFolder":          {"livetv-program", "livetv-guided-programs", "livetv-guided-recommended"},
		"LocationType":      {"livetv-program", "livetv-guided-programs", "livetv-guided-recommended"},
		"BackdropImageTags": {"livetv-channels"},
		// The Live TV view has an image of Polyfin's, its emblem, which is
		// wide; Jellyfin's has none.
		"PrimaryImageAspectRatio": {"livetv-channel-items", "livetv-view"}, "Container": {"livetv-channel"},
		// The recorded stream had no language and its bitrate was unknown.
		"BitRate": {"livetv-playback-info"}, "IsAVC": {"livetv-playback-info"}, "Language": {"livetv-playback-info"},
	},
}

func compareLive(t *testing.T, fixture string, body []byte) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(jellyfinFixtures, fixture+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var want, got any
	_ = json.Unmarshal(raw, &want)
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("%s: %v in %s", fixture, err, body)
	}
	for _, difference := range compareShapes(fixture, want, got, liveShapes) {
		t.Error(difference)
	}
}

func TestTVCatalogsListAsChannels(t *testing.T) {
	t.Parallel()
	addon := newTVAddon(t, true, "")
	s, token, _ := tuned(t, addon)

	var views QueryResult
	s.get(t, "/UserViews", token, &views)
	views.Items = libraryViews(views.Items)
	if len(views.Items) != 1 || views.Items[0].CollectionType != "livetv" || views.Items[0].Type != "UserView" {
		t.Fatalf("views: a live TV catalog must give the Live TV view and no library: %+v", views.Items)
	}
	_, view := s.call(http.MethodGet, "/Items/"+views.Items[0].Id, app("tv", token), nil)
	_, body := s.call(http.MethodGet, "/UserViews", app("tv", token), nil)
	var raw struct{ Items []json.RawMessage }
	_ = json.Unmarshal(body, &raw)
	compareLive(t, "livetv-view", raw.Items[0])
	if !strings.Contains(string(view), `"livetv"`) {
		t.Errorf("the Live TV view by id: %s", view)
	}

	status, body := s.call(http.MethodGet, "/LiveTv/Channels?fields=PrimaryImageAspectRatio&startIndex=0&enableImageTypes=Primary", app("tv", token), nil)
	var channels QueryResult
	if status != http.StatusOK || json.Unmarshal(body, &channels) != nil || channels.TotalRecordCount != 2 {
		t.Fatalf("channels: %d %s", status, body)
	}
	compareLive(t, "livetv-channels", body)
	one, two := channels.Items[0], channels.Items[1]
	if one.Name != "One" || one.Type != "TvChannel" || one.Number != "1" || two.ChannelNumber != "2" || one.MediaType != "Video" {
		t.Errorf("channels are numbered in catalog order: %+v / %+v", one, two)
	}
	// A channel's logo is its poster, or its logo when it has no poster.
	if one.ImageTags["Primary"] == "" || two.ImageTags["Primary"] == "" {
		t.Errorf("channel logos: %v %v", one.ImageTags, two.ImageTags)
	}
	if one.CurrentProgram == nil || one.CurrentProgram.Name != "Now" || two.CurrentProgram != nil {
		t.Errorf("current programmes: %+v %+v", one.CurrentProgram, two.CurrentProgram)
	}

	_, body = s.call(http.MethodGet, "/LiveTv/Channels/"+one.Id, app("tv", token), nil)
	compareLive(t, "livetv-channel", body)
	_, body = s.call(http.MethodGet, "/Items?recursive=true&includeItemTypes=TvChannel", app("tv", token), nil)
	compareLive(t, "livetv-channel-items", body)
	// The player's details of a channel, and listings of channels, carry
	// what it airs now, as Jellyfin's do.
	var listed QueryResult
	var detail BaseItemDto
	if json.Unmarshal(body, &listed) != nil || len(listed.Items) != 2 || listed.Items[0].CurrentProgram == nil {
		t.Errorf("channel items without their current programme: %s", body)
	}
	_, body = s.call(http.MethodGet, "/Items/"+one.Id, app("tv", token), nil)
	if json.Unmarshal(body, &detail) != nil || detail.CurrentProgram == nil || detail.CurrentProgram.Name != "Now" {
		t.Errorf("channel details without their current programme: %s", body)
	}

	minEnd := url.QueryEscape(time.Now().UTC().Format(time.RFC3339))
	status, body = s.call(http.MethodGet, "/LiveTv/Programs?channelIds="+one.Id+"&MinEndDate="+minEnd+"&SortBy=StartDate&EnableImages=false&EnableUserData=false", app("tv", token), nil)
	var programs QueryResult
	if status != http.StatusOK || json.Unmarshal(body, &programs) != nil || len(programs.Items) != 2 {
		t.Fatalf("programmes: %d %s", status, body)
	}
	compareLive(t, "livetv-guided-programs", body)
	if programs.Items[0].Name != "Now" || programs.Items[0].IsNews == nil || programs.Items[1].IsMovie == nil ||
		*programs.Items[0].ChannelId != one.Id {
		t.Errorf("programmes, by start time with their categories: %s", body)
	}
	_, body = s.call(http.MethodGet, "/LiveTv/Programs?IsMovie=true", app("tv", token), nil)
	if json.Unmarshal(body, &programs) != nil || len(programs.Items) != 1 || programs.Items[0].Name != "Next" {
		t.Errorf("movies: %s", body)
	}
	_, body = s.call(http.MethodGet, "/LiveTv/Programs/Recommended?IsAiring=true&Fields=ChannelInfo", app("tv", token), nil)
	if json.Unmarshal(body, &programs) != nil || len(programs.Items) != 1 || programs.Items[0].ChannelName != "One" {
		t.Errorf("airing now: %s", body)
	}
	compareLive(t, "livetv-guided-recommended", body)
	status, body = s.call(http.MethodGet, "/LiveTv/Programs/"+programs.Items[0].Id, app("tv", token), nil)
	if status != http.StatusOK {
		t.Fatalf("programme: %d %s", status, body)
	}
	compareLive(t, "livetv-program", body)
}

// A search finds the user's channels and the programmes of their guide by
// name, whatever the case and accents, under every name apps ask them by:
// jellyfin-web searches TvChannel among other types, and LiveTvProgram
// with the categories of its rows; Jellyfin's Android TV app searches
// LiveTvChannel and LiveTvProgram. Programmes are found only by a search
// that asks for them, by their type or a programme category.
func TestSearchFindsChannelsAndProgrammes(t *testing.T) {
	t.Parallel()
	addon := newTVAddon(t, true, "")
	s, token, user := tuned(t, addon)
	search := func(query string) QueryResult {
		t.Helper()
		var found QueryResult
		s.get(t, "/Items?recursive=true&"+query, token, &found)
		return found
	}
	// jellyfin-web 12.2's general search, opened from the home page, asks
	// for every video but movies, episodes and channels for its "Videos"
	// row, for programmes for its "Programs" row, and for channels among
	// other types, listing those under "Channels".
	fields := "&fields=PrimaryImageAspectRatio&fields=CanDelete&fields=MediaSourceCount"
	videos := "userId=" + user.ID.String() + "&limit=100&searchTerm=n" + fields +
		"&excludeItemTypes=Movie&excludeItemTypes=Episode&excludeItemTypes=TvChannel&mediaTypes=Video&imageTypeLimit=1&enableTotalRecordCount=false"
	programs := "userId=" + user.ID.String() + "&limit=100&searchTerm=n" + fields +
		"&includeItemTypes=LiveTvProgram&imageTypeLimit=1&enableTotalRecordCount=false"
	combined := "userId=" + user.ID.String() + "&isMissing=false&limit=800&searchTerm=one" + fields +
		"&includeItemTypes=Movie&includeItemTypes=Series&includeItemTypes=Episode&includeItemTypes=Playlist&includeItemTypes=MusicAlbum" +
		"&includeItemTypes=Audio&includeItemTypes=TvChannel&includeItemTypes=PhotoAlbum&includeItemTypes=Photo&includeItemTypes=AudioBook" +
		"&includeItemTypes=Book&includeItemTypes=BoxSet&imageTypeLimit=1&enableTotalRecordCount=false"
	for query, want := range map[string][]string{
		"searchTerm=one&includeItemTypes=Movie,Series,Episode,Playlist,MusicAlbum,Audio,TvChannel,PhotoAlbum,Photo,AudioBook,Book,BoxSet": {
			"TvChannel One"},
		combined: {"TvChannel One"},
		videos:   {},
		programs: {"Program Now", "Program Next"},
		"searchTerm=%C3%B3NE&includeItemTypes=LiveTvChannel":       {"TvChannel One"},
		"searchTerm=n&includeItemTypes=LiveTvProgram":              {"Program Now", "Program Next"},
		"searchTerm=n&includeItemTypes=LiveTvProgram&isMovie=true": {"Program Next"},
		"searchTerm=n&includeItemTypes=LiveTvProgram&isNews=true":  {"Program Now"},
		"searchTerm=n&includeItemTypes=TvProgram,TvChannel":        {"TvChannel One", "Program Now", "Program Next"},
		"searchTerm=n":                                 {"TvChannel One"},
		"searchTerm=n&isMovie=true":                    {"TvChannel One", "Program Next"},
		"searchTerm=one&includeItemTypes=Movie,Series": {},
	} {
		var got []string
		for _, item := range search(query).Items {
			got = append(got, item.Type+" "+item.Name)
		}
		if !slices.Equal(got, want) && len(got)+len(want) > 0 {
			t.Errorf("%s: %q, want %q", query, got, want)
		}
	}
	// A channel found carries what it airs now, as listings of channels do.
	if found := search("searchTerm=one&includeItemTypes=TvChannel"); len(found.Items) != 1 || found.Items[0].CurrentProgram == nil ||
		found.Items[0].CurrentProgram.Name != "Now" {
		t.Errorf("channel found: %+v", found.Items)
	}
	// A user without Live TV finds no channel from the general search.
	s.limit(t, user, func(c *accounts.UserChanges) { c.LiveTv = new(false) })
	if found := search(combined); len(found.Items) != 0 {
		t.Errorf("channels found by a user without Live TV: %+v", found.Items)
	}
}

// airingNow asks what airs now, as jellyfin-web's home does, until it
// lists want, the programmes' names: the first answer lacks the pages
// Polyfin does not keep yet, which it reads in the background meanwhile.
func airingNow(t *testing.T, s testServer, token string, want ...string) {
	t.Helper()
	var programs QueryResult
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		s.get(t, "/LiveTv/Programs/Recommended?IsAiring=true", token, &programs)
		if slices.Equal(programNames(programs), want) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("airing now: %q, want %q", programNames(programs), want)
		}
	}
}

// The On Now rows ask what airs now: only today's guide is read for it,
// not the week ahead.
func TestProgrammesAiringNowReadTodaysGuideOnly(t *testing.T) {
	t.Parallel()
	addon := newTVAddon(t, true, "")
	s, token, _ := tuned(t, addon)
	airingNow(t, s, token, "Now")
	if n := addon.guides.Load(); n > 2 {
		t.Errorf("%d guide pages read for what airs now", n)
	}
}

// jellyfin-web's home fills none of its rows before the request of its
// Live TV section, what airs now, answers (#1042). So what airs now never
// waits for an addon: it answers from the pages Polyfin keeps, with the
// programmes of the channels kept, while an addon whose live TV catalog
// does not answer is asked in the background, once however many requests
// come. The other requests the home waits for wait for no addon either.
// The stuck addon holds every request until the end of the test, or until
// Polyfin gives up on it: an answer that waited for it comes only once one
// of them ended, whatever the time the server takes under load.
func TestOnNowNeverWaitsForAnAddon(t *testing.T) {
	t.Parallel()
	addon := newTVAddon(t, true, "")
	s, token, user := tuned(t, addon)
	// The guide of the first addon, read in the background, is kept.
	airingNow(t, s, token, "Now")

	// A second addon whose channels and guide never answer, and a movie
	// catalog that does not either.
	var asked, ended atomic.Int32
	release := make(chan struct{})
	answer := sync.OnceFunc(func() { close(release) })
	stuck := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/manifest.json" {
			manifest := stremio.Manifest{ID: "stuck", Name: "Stuck", Version: "1", Types: []string{"tv", "movie"},
				Resources: []stremio.Resource{{Name: "catalog"}, {Name: "stream"}},
				Catalogs: []stremio.Catalog{{Type: "tv", ID: "sport", Name: "Sport", Extra: []stremio.Extra{{Name: "date"}}},
					{Type: "movie", ID: "films", Name: "Movies"}}}
			manifest.BehaviorHints.EpgProvider = true
			_ = json.NewEncoder(w).Encode(manifest)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/catalog/tv/") {
			asked.Add(1)
		}
		defer ended.Add(1)
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(stuck.Close)
	t.Cleanup(answer)
	if _, err := s.addons.Install(t.Context(), addons.Shared(), stuck.URL+"/manifest.json", false); err != nil {
		t.Fatal(err)
	}

	// What jellyfin-web's home asks before it fills its rows: the user, the
	// home's sections, the views, and its Live TV section's programme.
	id := user.ID.String()
	home := []string{
		"/Users/" + id,
		"/DisplayPreferences/usersettings?userId=" + id + "&client=emby",
		"/UserViews?userId=" + id,
		"/LiveTv/Programs/Recommended?userId=" + id + "&isAiring=true&limit=1&imageTypeLimit=1&enableImageTypes=Primary&enableImageTypes=Thumb" +
			"&enableImageTypes=Backdrop&enableTotalRecordCount=false&fields=ChannelInfo&fields=PrimaryImageAspectRatio",
	}
	for round := range 3 {
		for _, path := range home {
			status, body := s.call(http.MethodGet, path, app("tv", token), nil)
			// Every request to the stuck addon was still pending when the
			// answer came: it waited for none of them.
			if n := ended.Load(); status != http.StatusOK || n != 0 {
				t.Fatalf("round %d, %s: %d, after %d of the stuck addon's requests ended", round, path, status, n)
			}
			if strings.HasPrefix(path, "/LiveTv/") {
				var programs QueryResult
				if json.Unmarshal(body, &programs) != nil || !slices.Equal(programNames(programs), []string{"Now"}) ||
					programs.Items[0].ChannelName != "One" {
					t.Errorf("round %d, what airs now: %s", round, body)
				}
			}
		}
	}
	// Its channels and today's guide are asked once each, in the
	// background, the later requests sharing the fetches under way.
	for deadline := time.Now().Add(2 * time.Second); asked.Load() < 2 && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
	}
	if n := asked.Load(); n != 2 {
		t.Fatalf("the stuck catalog's pages were asked %d times, want 2", n)
	}
	// A listing that waits for the addon, as the Live TV page's channels
	// do, waits for those fetches rather than asking again, and lists the
	// channels once the addon answers.
	listed := make(chan int, 1)
	go func() {
		status, _ := s.call(http.MethodGet, "/LiveTv/Channels", app("tv", token), nil)
		listed <- status
	}()
	time.Sleep(200 * time.Millisecond)
	if n := asked.Load(); n != 2 {
		t.Errorf("the stuck catalog's pages were asked %d times by a listing that waits, want 2", n)
	}
	answer()
	if status := <-listed; status != http.StatusOK {
		t.Errorf("channels: %d", status)
	}
}

// jellyfin-web's guide posts its query once its page of channels makes a
// long URL, with the channels, the sort and the fields as comma-separated
// strings, which Jellyfin reads as lists.
func TestGuidePostsChannelsAsOneString(t *testing.T) {
	t.Parallel()
	addon := newTVAddon(t, true, "")
	s, token, _ := tuned(t, addon)
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	if len(channels.Items) != 2 {
		t.Fatalf("channels: %+v", channels.Items)
	}
	now := time.Now().UTC()
	status, body := s.call(http.MethodPost, "/LiveTv/Programs", app("web", token), map[string]any{
		"UserId":                 "",
		"MaxStartDate":           now.Add(24 * time.Hour).Format("2006-01-02T15:04:05.000Z"),
		"MinEndDate":             now.Format("2006-01-02T15:04:05.000Z"),
		"channelIds":             channels.Items[0].Id + "," + strings.Repeat("0", 32) + ",",
		"ImageTypeLimit":         1,
		"EnableImages":           false,
		"SortBy":                 "StartDate",
		"EnableTotalRecordCount": false,
		"EnableUserData":         false,
		"Fields":                 "IsHD",
	})
	var programs QueryResult
	if status != http.StatusOK || json.Unmarshal(body, &programs) != nil || !slices.Equal(programNames(programs), []string{"Now", "Next"}) {
		t.Fatalf("the guide's posted query: %d %s", status, body)
	}
	// Genres are separated by "|", as their names may hold commas.
	status, body = s.call(http.MethodPost, "/LiveTv/Programs", app("web", token), map[string]any{"Genres": "Talk, Late|News"})
	if status != http.StatusOK || json.Unmarshal(body, &programs) != nil || !slices.Equal(programNames(programs), []string{"Now"}) {
		t.Errorf("posted genres: %d %s", status, body)
	}
}

// TestGuideAnswersAsJellyfinWithoutData checks the answers of a live TV
// catalog that publishes no guide: empty lists, as Jellyfin gives without
// guide data, without asking the addon for a guide.
func TestGuideAnswersAsJellyfinWithoutData(t *testing.T) {
	t.Parallel()
	addon := newTVAddon(t, false, "")
	s, token, _ := tuned(t, addon)
	for fixture, path := range map[string]string{
		"livetv-guide-info":        "/LiveTv/GuideInfo",
		"livetv-recommended":       "/LiveTv/Programs/Recommended?IsAiring=true&limit=12&EnableTotalRecordCount=false&Fields=ChannelInfo,PrimaryImageAspectRatio",
		"livetv-programs":          "/LiveTv/Programs?HasAired=false&limit=9&IsMovie=true&EnableTotalRecordCount=false&Fields=ChannelInfo",
		"livetv-recordings":        "/LiveTv/Recordings?IsInProgress=true",
		"livetv-recording-folders": "/LiveTv/Recordings/Folders",
		"livetv-timers":            "/LiveTv/Timers?IsActive=false&IsScheduled=true",
		"livetv-series-timers":     "/LiveTv/SeriesTimers?SortBy=SortName&SortOrder=Ascending",
		"livetv-info":              "/LiveTv/Info",
	} {
		status, body := s.call(http.MethodGet, path, app("tv", token), nil)
		if status != http.StatusOK {
			t.Fatalf("%s: %d %s", path, status, body)
		}
		compareLive(t, fixture, body)
		if strings.HasPrefix(fixture, "livetv-programs") && strings.Contains(string(body), `"Id"`) {
			t.Errorf("%s lists programmes without a guide: %s", path, body)
		}
	}
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	if len(channels.Items) != 2 || channels.Items[0].CurrentProgram != nil {
		t.Errorf("channels without a guide: %+v", channels.Items)
	}
	if n := addon.guides.Load(); n != 0 {
		t.Errorf("an addon without a guide was asked for %d guide pages", n)
	}
}

// liveAnalysis seeds the analysis of a channel's HLS stream: H.264 and AAC,
// as ffprobe reads a live playlist.
func liveAnalysis(t *testing.T, s testServer, user accounts.User, channel string) {
	t.Helper()
	id, _ := accounts.ParseID(channel)
	versions, err := s.library.Versions(t.Context(), user, id)
	if err != nil || len(versions) != 1 {
		t.Fatalf("channel streams: %v %v", versions, err)
	}
	seedLiveAnalysis(t, s, versions[0].ID)
}

// seedLiveAnalysis seeds the analysis of a channel's HLS stream by its
// version (see liveAnalysis).
func seedLiveAnalysis(t *testing.T, s testServer, version accounts.ID) {
	t.Helper()
	probe, err := os.ReadFile(filepath.Join(playbackFixtures, "probes", "h264-aac-mp4.json"))
	if err != nil {
		t.Fatal(err)
	}
	analysis, err := media.Parse(probe)
	if err != nil {
		t.Fatal(err)
	}
	analysis.Format, analysis.Duration, analysis.Remote = "hls", 0, true
	data, _ := json.Marshal(analysis)
	if _, err := s.pool.Exec(t.Context(), "INSERT INTO media_analyses (version_id, analysis) VALUES ($1, $2)", version, data); err != nil {
		t.Fatal(err)
	}
}

func livePlaybackInfo(t *testing.T, s testServer, token, channel, profile string) MediaSourceInfo {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(playbackFixtures, "profiles", profile+".json"))
	if err != nil {
		t.Fatal(err)
	}
	status, body := s.call(http.MethodPost, "/Items/"+channel+"/PlaybackInfo", app("tv", token),
		map[string]any{"DeviceProfile": json.RawMessage(data), "IsPlayback": true, "AutoOpenLiveStream": true})
	var info playbackInfoResponse
	if status != http.StatusOK || json.Unmarshal(body, &info) != nil || len(info.MediaSources) != 1 {
		t.Fatalf("PlaybackInfo of a channel: %d %s", status, body)
	}
	raw, _ := os.ReadFile(filepath.Join(jellyfinFixtures, "livetv", "playback-info.json"))
	var recorded struct{ Opened json.RawMessage }
	_ = json.Unmarshal(raw, &recorded)
	var want, got any
	_ = json.Unmarshal(recorded.Opened, &want)
	_ = json.Unmarshal(body, &got)
	for _, difference := range compareShapes("livetv-playback-info", want, got, liveShapes) {
		t.Error(difference)
	}
	return info.MediaSources[0]
}

// Channels have no rating: a user under parental control lists and opens
// them as everyone does, from the server's TV catalogs.
func TestChannelsStayWithUsersUnderParentalControl(t *testing.T) {
	t.Parallel()
	addon := newTVAddon(t, true, "")
	s, _, _ := tuned(t, addon)
	s.user("child", func(c *accounts.UserChanges) {
		c.Parental = &accounts.ParentalControl{MaxRating: new(13), BlockUnrated: []string{"Movie", "Series"}}
	})
	token := s.signIn("child", "tablet")
	var channels QueryResult
	if status := s.get(t, "/LiveTv/Channels", token, &channels); status != http.StatusOK || channels.TotalRecordCount != 2 {
		t.Fatalf("channels of a user under parental control: %d %+v", status, channels)
	}
	if status, body := s.call(http.MethodGet, "/LiveTv/Channels/"+channels.Items[0].Id, app("tablet", token), nil); status != http.StatusOK {
		t.Errorf("a channel opened by a user under parental control: %d %s", status, body)
	}
}

func TestChannelPlaysItsHLSStreamDirectly(t *testing.T) {
	t.Parallel()
	addon := newTVAddon(t, false, "")
	s, token, user := tuned(t, addon)
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	channel := channels.Items[0].Id
	liveAnalysis(t, s, user, channel)

	source := livePlaybackInfo(t, s, token, channel, "jellyfin-web-chrome")
	if !source.IsInfiniteStream || !source.SupportsDirectPlay || source.RunTimeTicks != nil || source.RequiresOpening {
		t.Fatalf("a live source the app plays as it is: %+v", source)
	}
	// The test addon is on a local address: the playlist is relayed, its
	// segments named through Polyfin.
	response, err := testClient.Get(source.Path)
	if err != nil {
		t.Fatal(err)
	}
	playlist, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if !strings.Contains(string(playlist), "#EXT-X-MEDIA-SEQUENCE:7") || !strings.Contains(string(playlist), "/Videos/"+channel+"/live/seg7.ts?") {
		t.Fatalf("relayed playlist: %s", playlist)
	}
	var segment string
	for line := range strings.Lines(string(playlist)) {
		if strings.HasPrefix(line, "http") {
			segment = strings.TrimSpace(line)
		}
	}
	response, err = testClient.Get(segment)
	if err != nil {
		t.Fatal(err)
	}
	bytes, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != http.StatusOK || string(bytes) != "segment bytes" {
		t.Errorf("relayed segment: %d %q", response.StatusCode, bytes)
	}
	// Parts of a file, as EXT-X-BYTERANGE asks them, are relayed as parts.
	request, _ := http.NewRequest(http.MethodGet, segment, nil)
	request.Header.Set("Range", "bytes=0-6")
	if response, err := testClient.Do(request); err != nil {
		t.Error(err)
	} else {
		part, _ := io.ReadAll(response.Body)
		response.Body.Close()
		if response.StatusCode != http.StatusPartialContent || string(part) != "segment" || response.Header.Get("Content-Range") != "bytes 0-6/13" {
			t.Errorf("relayed byte range: %d %q %v", response.StatusCode, part, response.Header)
		}
	}
	// A link Polyfin did not sign relays nothing.
	forged := strings.Replace(segment, "target=", "target=aHR0cDovL2V4YW1wbGUuY29tLw", 1)
	if response, err := testClient.Get(forged); err != nil || response.StatusCode != http.StatusUnauthorized {
		t.Errorf("forged link: %v %v", response, err)
	}

	// A playing channel appears in the device's session.
	report := map[string]any{"ItemId": channel, "MediaSourceId": source.Id, "PlayMethod": "DirectPlay"}
	if status, body := s.call(http.MethodPost, "/Sessions/Playing", app("tv", token), report); status != http.StatusNoContent {
		t.Fatalf("playback report: %d %s", status, body)
	}
	var sessions []SessionInfo
	s.get(t, "/Sessions", token, &sessions)
	if len(sessions) != 1 || sessions[0].NowPlayingItem == nil || sessions[0].NowPlayingItem.Type != "TvChannel" {
		t.Errorf("sessions while a channel plays: %+v", sessions)
	}

	// A channel plays only while the user has the live TV catalog that
	// lists it.
	if _, err := s.addons.SetLibraries(t.Context(), addons.Shared(), nil); err != nil {
		t.Fatal(err)
	}
	if status, _ := s.call(http.MethodPost, "/Items/"+channel+"/PlaybackInfo", app("tv", token), map[string]any{}); status != http.StatusNotFound {
		t.Errorf("PlaybackInfo of a channel whose catalog was removed: %d", status)
	}
	if response, err := testClient.Get(segment); err != nil || response.StatusCode != http.StatusNotFound {
		t.Errorf("a segment of a channel whose catalog was removed: %v %v", response, err)
	}
}

func TestChannelPlaysThroughFFmpeg(t *testing.T) {
	t.Parallel()
	ffmpeg := os.Getenv("POLYFIN_TEST_FFMPEG")
	if ffmpeg == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set")
	}
	dir := t.TempDir()
	// The channel streams a live playlist of six seconds, without an
	// EXT-X-ENDLIST: FFmpeg reads it at once, then waits for a next
	// segment. It cuts six segments of a second at most, fewer than the
	// eleven that follow a segment before the live window deletes it, so
	// the first segment the playlist lists stays until the app leaves. A
	// finished playlist, read whole at once, could lose it to the window
	// before the app asks for it.
	cmd := exec.Command(ffmpeg, "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=size=320x180:rate=24:duration=6",
		"-f", "lavfi", "-i", "sine=duration=6", "-c:v", "libx264", "-g", "24", "-pix_fmt", "yuv420p", "-c:a", "aac",
		"-f", "hls", "-hls_time", "2", "-hls_list_size", "0", "-hls_flags", "omit_endlist", filepath.Join(dir, "one.m3u8"))
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	addon := newTVAddon(t, false, dir)
	s, token, user := tuned(t, addon)
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	channel := channels.Items[0].Id
	liveAnalysis(t, s, user, channel)

	// Swiftfin's AVPlayer profile lists no HLS direct play: FFmpeg remuxes
	// the stream into fragmented MP4 segments.
	source := livePlaybackInfo(t, s, token, channel, "swiftfin-native")
	if source.SupportsDirectPlay || source.TranscodingUrl == "" || source.TranscodingContainer != "mp4" {
		t.Fatalf("a live source remuxed: %+v", source)
	}
	get := func(path string) (int, string) {
		status, body := s.call(http.MethodGet, path, "", nil)
		return status, string(body)
	}
	status, master := get(source.TranscodingUrl)
	if status != http.StatusOK || !strings.Contains(master, "live.m3u8?") {
		t.Fatalf("master playlist: %d %s", status, master)
	}
	// A channel keeps one variant, converted or not, whatever Several
	// qualities when converting says.
	s.setting(t, func(settings *accounts.Settings) { settings.AdaptiveQuality = accounts.AdaptiveQualityAlways })
	for _, target := range []string{source.TranscodingUrl, source.TranscodingUrl + "&allowVideoStreamCopy=false"} {
		if status, master := get(target); status != http.StatusOK || strings.Count(master, "#EXT-X-STREAM-INF:") != 1 {
			t.Errorf("a channel's master playlist: %d %s", status, master)
		}
	}
	base := source.TranscodingUrl[:strings.Index(source.TranscodingUrl, "master.m3u8")]
	query := source.TranscodingUrl[strings.Index(source.TranscodingUrl, "?"):]
	status, media := get(base + "live.m3u8" + query)
	if status != http.StatusOK || !strings.Contains(media, "#EXTINF") || !strings.Contains(media, `URI="hls/live/init.mp4?`) {
		t.Fatalf("live playlist: %d %s", status, media)
	}
	var first string
	for line := range strings.Lines(media) {
		if strings.HasPrefix(line, "hls/live/") {
			first = strings.TrimSpace(line)
			break
		}
	}
	if status, segment := get(base + first); status != http.StatusOK || len(segment) == 0 {
		t.Fatalf("live segment %s: %d", first, status)
	}
	// Leaving stops FFmpeg: its segments are gone.
	session := source.TranscodingUrl[strings.Index(source.TranscodingUrl, "PlaySessionId=")+len("PlaySessionId="):]
	session = session[:strings.Index(session, "&")]
	if status, _ := s.call(http.MethodDelete, "/Videos/ActiveEncodings?playSessionId="+session, app("tv", token), nil); status != http.StatusNoContent {
		t.Fatalf("stopping: %d", status)
	}
	if status, _ := get(base + first); status != http.StatusNotFound {
		t.Errorf("a segment after the app left: %d", status)
	}
}

// twoLanguageChannel installs the TV addon, lists its channels and seeds
// the analysis of the first one's stream with two AAC tracks, French
// (index 1) then English (index 2), neither flagged default, as MPEG-TS
// flags none; english, when set, changes the English track.
func twoLanguageChannel(t *testing.T, english func(*media.Stream)) (testServer, string) {
	t.Helper()
	s, token, user := tuned(t, newTVAddon(t, false, ""))
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	channel := channels.Items[0].Id
	id, _ := accounts.ParseID(channel)
	versions, err := s.library.Versions(t.Context(), user, id)
	if err != nil || len(versions) != 1 {
		t.Fatalf("channel streams: %v %v", versions, err)
	}
	probe, err := os.ReadFile(filepath.Join(playbackFixtures, "probes", "h264-aac-mp4.json"))
	if err != nil {
		t.Fatal(err)
	}
	analysis, err := media.Parse(probe)
	if err != nil {
		t.Fatal(err)
	}
	analysis.Format, analysis.Duration, analysis.Remote = "hls", 0, true
	i := slices.IndexFunc(analysis.Streams, func(s media.Stream) bool { return s.Type == "audio" })
	french := analysis.Streams[i]
	french.Language, french.Default = "fre", false
	second := french
	second.Index, second.Language = len(analysis.Streams), "eng"
	if english != nil {
		english(&second)
	}
	analysis.Streams[i] = french
	analysis.Streams = append(analysis.Streams, second)
	data, _ := json.Marshal(analysis)
	if _, err := s.pool.Exec(t.Context(), "INSERT INTO media_analyses (version_id, analysis) VALUES ($1, $2)", versions[0].ID, data); err != nil {
		t.Fatal(err)
	}
	return s, channel
}

// channelAsker signs user in with client and returns what PlaybackInfo
// of channel answers it with profile and the body's other fields, as the
// app posts them.
func channelAsker(t *testing.T, s testServer, user, client, channel, profile string) func(fields map[string]any) MediaSourceInfo {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(playbackFixtures, "profiles", profile+".json"))
	if err != nil {
		t.Fatal(err)
	}
	device := strings.ReplaceAll(strings.ToLower(user+" "+client), " ", "-")
	as := func(token string) string {
		return strings.Replace(app(device, token), `Client="Test App"`, `Client="`+client+`"`, 1)
	}
	status, body := s.call(http.MethodPost, "/Users/AuthenticateByName", as(""), map[string]string{"Username": user, "Pw": "correct horse"})
	var signedIn AuthenticationResult
	if status != http.StatusOK || json.Unmarshal(body, &signedIn) != nil {
		t.Fatalf("sign-in of %s with %s: %d %s", user, client, status, body)
	}
	return func(fields map[string]any) MediaSourceInfo {
		t.Helper()
		request := map[string]any{"DeviceProfile": json.RawMessage(data), "IsPlayback": true, "AutoOpenLiveStream": true}
		maps.Copy(request, fields)
		status, body := s.call(http.MethodPost, "/Items/"+channel+"/PlaybackInfo", as(signedIn.AccessToken), request)
		var answer playbackInfoResponse
		if status != http.StatusOK || json.Unmarshal(body, &answer) != nil || len(answer.MediaSources) != 1 {
			t.Fatalf("PlaybackInfo of a channel for %s: %d %s", client, status, body)
		}
		return answer.MediaSources[0]
	}
}

// copiedTrack is the audio track a source's HLS copy carries, "" when the
// source plays as it is.
func copiedTrack(source MediaSourceInfo) string {
	if source.SupportsDirectPlay || source.TranscodingUrl == "" {
		return ""
	}
	parsed, err := url.Parse(source.TranscodingUrl)
	if err != nil {
		return ""
	}
	return parsed.Query().Get("AudioStreamIndex")
}

func defaultTrack(source MediaSourceInfo) int {
	if source.DefaultAudioStreamIndex == nil {
		return -1
	}
	return *source.DefaultAudioStreamIndex
}

// With the pause buffer on, the apps that cannot switch a channel's
// audio track in their player ask PlaybackInfo again with the track:
// the new answer's copy carries it, and the HLS requests of its URL make
// a new copy of that track (see playback.Remux), at the live edge.
func TestChannelAudioSwitchCopiesTheNewTrack(t *testing.T) {
	t.Parallel()
	s, channel := twoLanguageChannel(t, nil)
	s.setting(t, func(settings *accounts.Settings) { settings.LiveTvBufferMinutes = 30 })
	for _, app := range []struct{ client, profile string }{
		{"Jellyfin Web", "jellyfin-web-chrome"},
		{"Android TV", "androidtv"},
		{"Jellyfin Android", "jellyfin-android-integrated"},
	} {
		ask := channelAsker(t, s, "member", app.client, channel, app.profile)
		start := ask(nil)
		if copiedTrack(start) != "1" || defaultTrack(start) != 1 {
			t.Fatalf("%s starts: %+v", app.client, start)
		}
		// jellyfin-web, Android and Android TV name the source played.
		switched := ask(map[string]any{"AudioStreamIndex": 2, "MediaSourceId": start.Id})
		if copiedTrack(switched) != "2" || defaultTrack(switched) != 2 {
			t.Errorf("%s switched to English: %+v", app.client, switched)
		}
	}
	ask := channelAsker(t, s, "member", "Jellyfin Web", channel, "jellyfin-web-chrome")
	// Swiftfin names no source when it plays a channel again.
	if source := ask(map[string]any{"AudioStreamIndex": 2}); copiedTrack(source) != "2" {
		t.Errorf("a switch naming no source: %+v", source)
	}
	// A track the stream does not have leaves the user's.
	if source := ask(map[string]any{"AudioStreamIndex": 7}); copiedTrack(source) != "1" {
		t.Errorf("a switch to a track the stream lacks: %+v", source)
	}
}

// With the pause buffer off, jellyfin-web in Chrome plays an HLS channel
// as it is, and cannot switch its audio track: Chrome has no
// HTMLMediaElement.audioTracks, and its profile takes no secondary audio
// as it is. Asked for the second track, PlaybackInfo has the channel
// copied with it.
func TestChannelPlayedAsItIsSwitchesIntoACopy(t *testing.T) {
	t.Parallel()
	s, channel := twoLanguageChannel(t, nil)
	s.setting(t, func(settings *accounts.Settings) { settings.LiveTvBufferMinutes = 0 })
	ask := channelAsker(t, s, "member", "Jellyfin Web", channel, "jellyfin-web-chrome")
	start := ask(nil)
	if !start.SupportsDirectPlay || defaultTrack(start) != 1 {
		t.Fatalf("jellyfin-web starts: %+v", start)
	}
	if switched := ask(map[string]any{"AudioStreamIndex": 2, "MediaSourceId": start.Id}); copiedTrack(switched) != "2" || defaultTrack(switched) != 2 {
		t.Errorf("jellyfin-web switched to English: %+v", switched)
	}
}

// A channel starts in the user's audio language, else the server's
// default one, else on the track flagged default, else on the first, as a
// video does. While the user's PlayDefaultAudioTrack is on, as it is for
// new users, the flagged track comes before their own language.
func TestChannelStartsInTheUsersAudioLanguage(t *testing.T) {
	t.Parallel()
	start := func(s testServer, user, channel string) int {
		t.Helper()
		return defaultTrack(channelAsker(t, s, user, "Test App", channel, "jellyfin-web-chrome")(nil))
	}
	configured := func(s testServer, name string, configuration map[string]any) {
		t.Helper()
		s.user(name, nil)
		if status := s.configure(t, "/Users/Configuration", s.signIn(name, "phone"), configuration); status != http.StatusNoContent {
			t.Fatalf("configuration of %s: %d", name, status)
		}
	}
	s, channel := twoLanguageChannel(t, nil)
	if track := start(s, "member", channel); track != 1 {
		t.Errorf("no language, no track flagged: %d", track)
	}
	configured(s, "english", map[string]any{"AudioLanguagePreference": "eng"})
	configured(s, "french", map[string]any{"AudioLanguagePreference": "fre"})
	if track := start(s, "english", channel); track != 2 {
		t.Errorf("the user's language, English: %d", track)
	}
	s.setting(t, func(settings *accounts.Settings) { settings.DefaultAudioLanguage = "eng" })
	if track := start(s, "member", channel); track != 2 {
		t.Errorf("the server's language, English: %d", track)
	}
	if track := start(s, "french", channel); track != 1 {
		t.Errorf("the user's language, French, over the server's: %d", track)
	}

	flagged, channel := twoLanguageChannel(t, func(english *media.Stream) { english.Default = true })
	if track := start(flagged, "member", channel); track != 2 {
		t.Errorf("the track flagged default, English: %d", track)
	}
	configured(flagged, "french", map[string]any{"AudioLanguagePreference": "fre"})
	configured(flagged, "strict", map[string]any{"AudioLanguagePreference": "fre", "PlayDefaultAudioTrack": false})
	if track := start(flagged, "french", channel); track != 2 {
		t.Errorf("the flagged track, English, over the user's French while PlayDefaultAudioTrack is on: %d", track)
	}
	if track := start(flagged, "strict", channel); track != 1 {
		t.Errorf("the user's language, French, with PlayDefaultAudioTrack off: %d", track)
	}
	flagged.setting(t, func(settings *accounts.Settings) { settings.DefaultAudioLanguage = "fre" })
	if track := start(flagged, "member", channel); track != 1 {
		t.Errorf("the server's language, French, over the flagged track: %d", track)
	}
}

// A track the preferences chose that would need a conversion the server
// does not make gives way to the stream's own: the channel plays, as it
// did before. A track the app names is the app's choice, and is refused.
func TestChannelPreferredTrackGivesWayWhenItCannotPlay(t *testing.T) {
	t.Parallel()
	s, channel := twoLanguageChannel(t, func(english *media.Stream) { english.Codec, english.Channels = "ac3", 6 })
	s.setting(t, func(settings *accounts.Settings) { settings.Transcoding, settings.DefaultAudioLanguage = false, "eng" })
	ask := channelAsker(t, s, "member", "Jellyfin Web", channel, "jellyfin-web-chrome")
	for _, buffer := range []int{30, 0} {
		s.setting(t, func(settings *accounts.Settings) { settings.LiveTvBufferMinutes = buffer })
		if source := ask(nil); defaultTrack(source) != 1 {
			t.Errorf("buffer %d: English AC-3 preferred, conversions off: %+v", buffer, source)
		}
	}
	data, err := os.ReadFile(filepath.Join(playbackFixtures, "profiles", "jellyfin-web-chrome.json"))
	if err != nil {
		t.Fatal(err)
	}
	token := s.signIn("member", "named")
	status, body := s.call(http.MethodPost, "/Items/"+channel+"/PlaybackInfo", app("named", token),
		map[string]any{"DeviceProfile": json.RawMessage(data), "IsPlayback": true, "AudioStreamIndex": 2})
	var answer playbackInfoResponse
	if status != http.StatusOK || json.Unmarshal(body, &answer) != nil || len(answer.MediaSources) != 0 {
		t.Errorf("English AC-3 named by the app, conversions off: %d %s", status, body)
	}
}
