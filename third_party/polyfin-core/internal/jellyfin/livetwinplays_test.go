package jellyfin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/playback"
	"github.com/moodiness/polyfin/internal/stremio"
)

// twinsGuide is an XMLTV guide airing "<id> Tonight" now on each guide
// channel of ids, named after it.
func twinsGuide(ids []string) string {
	now := time.Now().UTC()
	start, stop := now.Add(-time.Hour).Format("20060102150405 -0700"), now.Add(time.Hour).Format("20060102150405 -0700")
	var b strings.Builder
	b.WriteString("<tv>")
	for _, id := range ids {
		fmt.Fprintf(&b, `<channel id="%s.zz"><display-name>%s</display-name></channel>`, id, id)
	}
	for _, id := range ids {
		fmt.Fprintf(&b, `<programme channel="%s.zz" start="%s" stop="%s"><title>%s Tonight</title></programme>`, id, start, stop, id)
	}
	return b.String() + "</tv>"
}

// twinsSource adds an IPTV source of list ("{URL}" its server's address),
// with twinsGuide(ids) as its guide, whose streams answer status(path),
// 404 without it. Stream health is recorded as the server records it.
func twinsSource(t *testing.T, s testServer, list string, ids []string, merged bool, status func(path string) int) addons.Addon {
	t.Helper()
	return twinsSourceServing(t, s, list, ids, merged, func(w http.ResponseWriter, r *http.Request) {
		code := http.StatusNotFound
		if status != nil {
			code = status(r.URL.Path)
		}
		http.Error(w, "no", code)
	})
}

// twinsSourceServing is twinsSource whose streams stream serves.
func twinsSourceServing(t *testing.T, s testServer, list string, ids []string, merged bool, stream http.HandlerFunc) addons.Addon {
	t.Helper()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/get.php":
			_, _ = fmt.Fprint(w, strings.ReplaceAll(list, "{URL}", server.URL))
		case "/epg.xml":
			_, _ = fmt.Fprint(w, twinsGuide(ids))
		default:
			stream(w, r)
		}
	}))
	t.Cleanup(server.Close)
	s.handler.Playback.LiveSources(s.iptv.Connections, func(ctx context.Context, v library.Version, failure string) {
		_ = s.iptv.ReportStream(ctx, v.Origin.Addon, v.Origin.ID, v.URL, failure)
	})
	source := iptv.NewSource{Name: "Provider", Guide: server.URL + "/epg.xml", Account: iptv.Account{Kind: addons.KindM3U, URL: server.URL + "/get.php"}}
	if merged {
		channels := iptv.ChannelsMerged
		source.Options = &iptv.OptionsPatch{Channels: &channels}
	}
	addon, err := s.iptv.Add(t.Context(), addons.Shared(), source, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.library.RefreshGuide(t.Context(), addons.Shared(), addons.LibraryKey{AddonID: addon.ID, CatalogType: "tv", CatalogID: "channels"}); err != nil {
		t.Fatal(err)
	}
	return addon
}

// twinsOnNow is what airs now for the user of token, as "title on number
// name", and its count.
func twinsOnNow(t *testing.T, s testServer, token, query string) ([]string, int) {
	t.Helper()
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	names := map[string]string{}
	for _, c := range channels.Items {
		names[c.Id] = c.Number + " " + c.Name
	}
	var programs QueryResult
	s.get(t, "/LiveTv/Programs/Recommended?isAiring=true&fields=ChannelInfo"+query, token, &programs)
	var got []string
	for _, p := range programs.Items {
		got = append(got, p.Name+" on "+names[*p.ChannelId])
	}
	return got, programs.TotalRecordCount
}

// playsNothing reports whether PlaybackInfo of channel, for the user of
// token, finds no stream that plays.
func playsNothing(t *testing.T, s testServer, token, channel string, body map[string]any) bool {
	t.Helper()
	status, answer := s.call(http.MethodPost, "/Items/"+channel+"/PlaybackInfo", app("tv", token), body)
	return status == http.StatusOK && strings.Contains(string(answer), `"ErrorCode":"NoCompatibleStream"`)
}

// What airs now counts and pages each shared programme once, on the
// channel that carries it, also once it moved to a twin.
func TestOnNowCountsASharedProgrammeOnce(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	member := s.user("member", nil)
	token := s.signIn("member", "tv")
	addon := twinsSource(t, s, "#EXTM3U\n"+
		"#EXTINF:-1 tvg-id=\"a.zz\" group-title=\"FHD\",A FHD\n{URL}/live/a-fhd.ts\n"+
		"#EXTINF:-1 tvg-id=\"b.zz\" group-title=\"FHD\",B FHD\n{URL}/live/b-fhd.ts\n"+
		"#EXTINF:-1 tvg-id=\"a.zz\" group-title=\"HD\",A HD\n{URL}/live/a-hd.ts\n"+
		"#EXTINF:-1 tvg-id=\"b.zz\" group-title=\"HD\",B HD\n{URL}/live/b-hd.ts\n"+
		"#EXTINF:-1 tvg-id=\"c.zz\" group-title=\"HD\",C\n{URL}/live/c.ts\n", []string{"a", "b", "c"}, false, nil)
	want := []string{"a Tonight on 1 A FHD", "b Tonight on 2 B FHD", "c Tonight on 5 C"}
	if all, total := twinsOnNow(t, s, token, "&limit=24"); !slices.Equal(all, want) || total != 3 {
		t.Errorf("all: %q %d, want %q 3", all, total, want)
	}
	var paged []string
	for start := range 4 {
		page, total := twinsOnNow(t, s, token, fmt.Sprintf("&limit=1&startIndex=%d", start))
		if total != 3 {
			t.Errorf("page %d: total %d", start, total)
		}
		paged = append(paged, page...)
	}
	if !slices.Equal(paged, want) {
		t.Errorf("pages: %q", paged)
	}
	if page, _ := twinsOnNow(t, s, token, "&limit=2&startIndex=1&enableTotalRecordCount=false"); !slices.Equal(page, want[1:]) {
		t.Errorf("the second page of two: %q", page)
	}
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	for _, c := range channels.Items[:2] {
		id, _ := accounts.ParseID(c.Id)
		versions, err := s.library.Versions(t.Context(), member, id)
		if err != nil || len(versions) != 1 {
			t.Fatalf("streams of %s: %v %v", c.Name, versions, err)
		}
		if err := s.iptv.ReportStream(t.Context(), addon.ID, versions[0].Origin.ID, versions[0].URL, iptv.FailureDead); err != nil {
			t.Fatal(err)
		}
	}
	moved := []string{"a Tonight on 3 A HD", "b Tonight on 4 B HD", "c Tonight on 5 C"}
	if got, total := twinsOnNow(t, s, token, "&limit=24"); !slices.Equal(got, moved) || total != 3 {
		t.Errorf("both FHD dead: %q %d, want %q 3", got, total, moved)
	}
	var guide QueryResult
	s.get(t, "/LiveTv/Programs?isAiring=true", token, &guide)
	if guide.TotalRecordCount != 5 {
		t.Errorf("the guide lists %d programmes, want 5", guide.TotalRecordCount)
	}
}

// A play that finds nothing only for what one user may play, the streams
// their quality group leaves out or one taller than it, moves the
// programme to a twin for that user alone: another user still finds it on
// the channel, which plays for them.
func TestAPlayRefusedToOneUserMovesTheirProgrammeOnly(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	member := s.user("member", nil)
	token := s.signIn("member", "tv")
	small := s.user("small", func(c *accounts.UserChanges) { c.MaxBitrate, c.QualityGroup = new(0), new(720) })
	smallToken := s.signIn("small", "tv")
	twinsSource(t, s, "#EXTM3U\n"+
		"#EXTINF:-1 tvg-id=\"zeb.zz\" group-title=\"FR\",Zeb FHD\n{URL}/live/zeb-fhd.ts\n"+
		"#EXTINF:-1 tvg-id=\"zeb.zz\" group-title=\"FR\",Zeb SD\n{URL}/live/zeb-sd.ts\n"+
		"#EXTINF:-1 tvg-id=\"orbe.zz\" group-title=\"UHD\",Orbe FHD\n{URL}/live/orbe-fhd.ts\n"+
		"#EXTINF:-1 tvg-id=\"zeb.zz\" group-title=\"HD\",Zeb HD\n{URL}/live/zeb-hd.ts\n"+
		"#EXTINF:-1 tvg-id=\"orbe.zz\" group-title=\"HD\",Orbe HD\n{URL}/live/orbe-hd.ts\n", []string{"zeb", "orbe"}, true, nil)
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	if names := programNames(channels); !slices.Equal(names, []string{"Zeb", "Orbe", "Zeb", "Orbe"}) {
		t.Fatalf("channels: %q", names)
	}
	// Zeb SD answers 404; the others play, as tall as their names say.
	heights := map[string]int{"zeb-fhd.ts": 1080, "orbe-fhd.ts": 1080, "zeb-hd.ts": 720, "orbe-hd.ts": 720}
	for _, c := range channels.Items {
		id, _ := accounts.ParseID(c.Id)
		versions, err := s.library.Versions(t.Context(), member, id)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range versions {
			if height, ok := heights[v.URL[strings.LastIndexByte(v.URL, '/')+1:]]; ok {
				analyze(t, s, v, height)
			}
		}
	}
	everyone := []string{"zeb Tonight on 1 Zeb", "orbe Tonight on 2 Orbe"}
	// Zeb's 1080p stream is left out by the small group, its SD one fails;
	// Orbe's only stream is taller than the group.
	for _, c := range channels.Items[:2] {
		if !playsNothing(t, s, smallToken, c.Id, map[string]any{"IsPlayback": true}) {
			t.Fatalf("%s %s played for the small group", c.Number, c.Name)
		}
	}
	if got, _ := twinsOnNow(t, s, smallToken, "&limit=24"); !slices.Equal(got, []string{"zeb Tonight on 3 Zeb", "orbe Tonight on 4 Orbe"}) {
		t.Errorf("the small group's: %q", got)
	}
	if got, _ := twinsOnNow(t, s, token, "&limit=24"); !slices.Equal(got, everyone) {
		t.Errorf("another user's: %q, want %q", got, everyone)
	}
	for _, c := range channels.Items[:2] {
		if source := livePlaybackInfo(t, s, token, c.Id, "jellyfin-web-chrome"); source.Id == "" {
			t.Errorf("%s %s does not play for another user", c.Number, c.Name)
		}
	}
	_ = small
}

// A refusal by the provider (a 429) tells nothing lasting of a channel, as
// stream health holds: what airs now stays on it.
func TestARefusedStreamMovesNoProgramme(t *testing.T) {
	t.Parallel()
	var refuse atomic.Bool
	refuse.Store(true)
	s := newTestServer(t, 10)
	s.user("member", nil)
	token := s.signIn("member", "tv")
	s.user("other", nil)
	other := s.signIn("other", "tv")
	twinsSource(t, s, "#EXTM3U\n"+
		"#EXTINF:-1 tvg-id=\"zeb.zz\" group-title=\"FHD\",Zeb FHD\n{URL}/live/fhd.ts\n"+
		"#EXTINF:-1 tvg-id=\"zeb.zz\" group-title=\"HD\",Zeb HD\n{URL}/live/hd.ts\n", []string{"zeb"}, false, func(path string) int {
		if path == "/live/fhd.ts" && refuse.Load() {
			return http.StatusTooManyRequests
		}
		return http.StatusNotFound
	})
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	if !playsNothing(t, s, token, channels.Items[0].Id, map[string]any{"IsPlayback": true}) {
		t.Fatal("the refused stream played")
	}
	want := []string{"zeb Tonight on 1 Zeb FHD"}
	for who, tok := range map[string]string{"the member": token, "another user": other} {
		if got, _ := twinsOnNow(t, s, tok, "&limit=24"); !slices.Equal(got, want) {
			t.Errorf("%s's, after a refusal: %q, want %q", who, got, want)
		}
	}
}

// An addon lists a channel under an identifier of its own in each of two
// sections, mapped by name to one guide channel, and answers no stream
// for the first: stream health knows nothing of it. A PlaybackInfo of one
// of its streams asked by identifier tells nothing of the others; one of
// the channel that finds no stream moves what airs now to its twin, which
// plays, for every user.
func TestAChannelWithoutStreamLeavesItsProgrammeToATwin(t *testing.T) {
	t.Parallel()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch path := r.URL.EscapedPath(); path {
		case "/manifest.json":
			_ = json.NewEncoder(w).Encode(stremio.Manifest{ID: "sections", Name: "Sections", Version: "1", Types: []string{"tv"},
				Resources: []stremio.Resource{{Name: "catalog"}, {Name: "stream"}},
				Catalogs:  []stremio.Catalog{{Type: "tv", ID: "channels", Name: "Channels"}}})
		case "/catalog/tv/channels.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"metas": []stremio.Meta{
				{ID: "tv:zeb-news", Type: "tv", Name: "zeb"}, {ID: "tv:orbe", Type: "tv", Name: "orbe"}, {ID: "tv:zeb-sport", Type: "tv", Name: "zeb"}}})
		case "/stream/tv/tv%3Azeb-news.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"streams": []stremio.Stream{}})
		case "/stream/tv/tv%3Azeb-sport.json", "/stream/tv/tv%3Aorbe.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"streams": []stremio.Stream{{Name: "Live", URL: server.URL + "/live" + path}}})
		case "/epg.xml":
			_, _ = fmt.Fprint(w, twinsGuide([]string{"zeb", "orbe"}))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	s := newTestServer(t, 10)
	member := s.user("member", nil)
	token := s.signIn("member", "tv")
	s.user("other", nil)
	other := s.signIn("other", "tv")
	addon, err := s.addons.Install(t.Context(), addons.Shared(), server.URL+"/manifest.json", false)
	if err != nil {
		t.Fatal(err)
	}
	key := addons.LibraryKey{AddonID: addon.ID, CatalogType: "tv", CatalogID: "channels"}
	if _, err := s.addons.SetGuide(t.Context(), addons.Shared(), key, server.URL+"/epg.xml"); err != nil {
		t.Fatal(err)
	}
	if err := s.library.RefreshGuide(t.Context(), addons.Shared(), key); err != nil {
		t.Fatal(err)
	}
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	if names := programNames(channels); !slices.Equal(names, []string{"zeb", "orbe", "zeb"}) {
		t.Fatalf("channels: %q", names)
	}
	news, sport := channels.Items[0], channels.Items[2]
	sportID, _ := accounts.ParseID(sport.Id)
	versions, err := s.library.Versions(t.Context(), member, sportID)
	if err != nil || len(versions) != 1 {
		t.Fatalf("streams of the second zeb: %v %v", versions, err)
	}
	seedLiveAnalysis(t, s, versions[0].ID)
	first, moved := []string{"zeb Tonight on 1 zeb", "orbe Tonight on 2 orbe"}, []string{"orbe Tonight on 2 orbe", "zeb Tonight on 3 zeb"}
	if got, _ := twinsOnNow(t, s, other, "&limit=24"); !slices.Equal(got, first) {
		t.Fatalf("at first: %q, want %q", got, first)
	}
	if !playsNothing(t, s, token, news.Id, map[string]any{"IsPlayback": true, "MediaSourceId": accounts.ID{7}.String()}) {
		t.Fatal("a stream the channel does not have played")
	}
	if got, _ := twinsOnNow(t, s, other, "&limit=24"); !slices.Equal(got, first) {
		t.Errorf("after a stream asked by identifier: %q, want %q", got, first)
	}
	if !playsNothing(t, s, token, news.Id, map[string]any{"IsPlayback": true}) {
		t.Fatal("the channel without stream played")
	}
	if got, _ := twinsOnNow(t, s, other, "&limit=24"); !slices.Equal(got, moved) {
		t.Errorf("after its play found no stream, another user's: %q, want %q", got, moved)
	}
	if source := livePlaybackInfo(t, s, other, sport.Id, "jellyfin-web-chrome"); source.Id == "" {
		t.Error("the twin carrying it does not play")
	}
}

// A favorite twin carries the programme it shares with a twin that is not
// a favorite, though the other one comes first by number and plays: what
// airs now lists the favorites' programmes first, and with Favorite
// channels only lists theirs alone.
func TestAFavoriteTwinCarriesTheProgramme(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	user := s.user("member", nil)
	token := s.signIn("member", "tv")
	twinsSource(t, s, "#EXTM3U\n"+
		"#EXTINF:-1 tvg-id=\"zeb.zz\" group-title=\"FHD\",Zeb FHD\n{URL}/live/fhd.ts\n"+
		"#EXTINF:-1 tvg-id=\"zeb.zz\" group-title=\"HD\",Zeb HD\n{URL}/live/hd.ts\n"+
		"#EXTINF:-1 tvg-id=\"orbe.zz\" group-title=\"HD\",Orbe\n{URL}/live/orbe.ts\n", []string{"zeb", "orbe"}, false, nil)
	if got, _ := twinsOnNow(t, s, token, "&limit=24"); !slices.Equal(got, []string{"zeb Tonight on 1 Zeb FHD", "orbe Tonight on 3 Orbe"}) {
		t.Errorf("without favorites: %q", got)
	}
	favoriteChannel(t, s, token, user.ID.String(), "Zeb HD")
	favoriteChannel(t, s, token, user.ID.String(), "Orbe")
	want := []string{"zeb Tonight on 2 Zeb HD", "orbe Tonight on 3 Orbe"}
	if got, _ := twinsOnNow(t, s, token, "&limit=24"); !slices.Equal(got, want) {
		t.Errorf("favorites first: %q, want %q", got, want)
	}
	onlyFavoriteChannels(t, s, user.ID.String())
	if got, _ := twinsOnNow(t, s, token, "&limit=24"); !slices.Equal(got, want) {
		t.Errorf("favorites only: %q, want %q", got, want)
	}
}

// A server addon that only some users use lists the streams of a channel
// another addon lists none of: a user without it finds nothing, which
// tells nothing of what the others find. What airs now moves to the twin
// for that user alone; another user still finds it on the channel, which
// plays for them.
func TestAPlayWithoutAnAddonOthersUseMovesTheirProgrammeOnly(t *testing.T) {
	t.Parallel()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch path := r.URL.EscapedPath(); path {
		case "/manifest.json":
			_ = json.NewEncoder(w).Encode(stremio.Manifest{ID: "sections", Name: "Sections", Version: "1", Types: []string{"tv"},
				Resources: []stremio.Resource{{Name: "catalog"}, {Name: "stream"}},
				Catalogs:  []stremio.Catalog{{Type: "tv", ID: "channels", Name: "Channels"}}})
		case "/catalog/tv/channels.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"metas": []stremio.Meta{
				{ID: "tv:zeb-news", Type: "tv", Name: "zeb"}, {ID: "tv:orbe", Type: "tv", Name: "orbe"}, {ID: "tv:zeb-sport", Type: "tv", Name: "zeb"}}})
		case "/stream/tv/tv%3Azeb-news.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"streams": []stremio.Stream{}})
		case "/stream/tv/tv%3Azeb-sport.json", "/stream/tv/tv%3Aorbe.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"streams": []stremio.Stream{{Name: "Live", URL: server.URL + "/live" + path}}})
		case "/extra/manifest.json":
			manifest := stremio.Manifest{ID: "extra", Name: "Extra", Version: "1", Types: []string{"tv"},
				Resources: []stremio.Resource{{Name: "stream"}}, IDPrefixes: []string{"tv:zeb-news"}}
			_ = json.NewEncoder(w).Encode(manifest)
		case "/extra/stream/tv/tv%3Azeb-news.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"streams": []stremio.Stream{{Name: "Extra", URL: server.URL + "/live/extra.ts"}}})
		case "/epg.xml":
			_, _ = fmt.Fprint(w, twinsGuide([]string{"zeb", "orbe"}))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	s := newTestServer(t, 10)
	s.user("member", nil)
	token := s.signIn("member", "tv")
	other := s.user("other", nil)
	otherToken := s.signIn("other", "tv")
	addon, err := s.addons.Install(t.Context(), addons.Shared(), server.URL+"/manifest.json", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.addons.InstallFor(t.Context(), addons.Shared(), server.URL+"/extra/manifest.json", false,
		addons.UsedBy{Listed: true, Users: []accounts.ID{other.ID}}); err != nil {
		t.Fatal(err)
	}
	key := addons.LibraryKey{AddonID: addon.ID, CatalogType: "tv", CatalogID: "channels"}
	if _, err := s.addons.SetGuide(t.Context(), addons.Shared(), key, server.URL+"/epg.xml"); err != nil {
		t.Fatal(err)
	}
	if err := s.library.RefreshGuide(t.Context(), addons.Shared(), key); err != nil {
		t.Fatal(err)
	}
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	if names := programNames(channels); !slices.Equal(names, []string{"zeb", "orbe", "zeb"}) {
		t.Fatalf("channels: %q", names)
	}
	news := channels.Items[0]
	newsID, _ := accounts.ParseID(news.Id)
	versions, err := s.library.Versions(t.Context(), other, newsID)
	if err != nil || len(versions) != 1 {
		t.Fatalf("the other user's streams of the first zeb: %v %v", versions, err)
	}
	seedLiveAnalysis(t, s, versions[0].ID)
	first, moved := []string{"zeb Tonight on 1 zeb", "orbe Tonight on 2 orbe"}, []string{"orbe Tonight on 2 orbe", "zeb Tonight on 3 zeb"}
	if !playsNothing(t, s, token, news.Id, map[string]any{"IsPlayback": true}) {
		t.Fatal("the channel played without the addon that streams it")
	}
	if got, _ := twinsOnNow(t, s, token, "&limit=24"); !slices.Equal(got, moved) {
		t.Errorf("the member's: %q, want %q", got, moved)
	}
	if got, _ := twinsOnNow(t, s, otherToken, "&limit=24"); !slices.Equal(got, first) {
		t.Errorf("the other user's: %q, want %q", got, first)
	}
	if source := livePlaybackInfo(t, s, otherToken, news.Id, "jellyfin-web-chrome"); source.Id == "" {
		t.Error("the first zeb does not play for the other user")
	}
}

// A play refused only because the server converts as many videos as it
// may tells nothing lasting of the channel: what airs now stays on it.
func TestAPlayRefusedWhileTheServerConvertsAllItMayMovesNoProgramme(t *testing.T) {
	if os.Getenv("POLYFIN_TEST_FFMPEG") == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set: Polyfin converts video with the encoders FFmpeg has")
	}
	t.Parallel()
	p := playing(t)
	p.remuxable(t)
	guest := p.testServer.user("guest", nil)
	guestToken := p.signIn("guest", "phone")
	twinsSource(t, p.testServer, "#EXTM3U\n"+
		"#EXTINF:-1 tvg-id=\"zeb.zz\" group-title=\"FHD\",Zeb FHD\n{URL}/live/fhd.ts\n"+
		"#EXTINF:-1 tvg-id=\"zeb.zz\" group-title=\"HD\",Zeb HD\n{URL}/live/hd.ts\n", []string{"zeb"}, false, nil)
	var channels QueryResult
	p.get(t, "/LiveTv/Channels", guestToken, &channels)
	if len(channels.Items) != 2 {
		t.Fatalf("channels: %+v", channels.Items)
	}
	for _, c := range channels.Items {
		id, _ := accounts.ParseID(c.Id)
		versions, err := p.library.Versions(t.Context(), guest, id)
		if err != nil || len(versions) != 1 {
			t.Fatalf("streams of %s: %v %v", c.Name, versions, err)
		}
		seedLiveAnalysis(t, p.testServer, versions[0].ID)
	}
	want := []string{"zeb Tonight on 1 Zeb FHD"}
	if got, _ := twinsOnNow(t, p.testServer, guestToken, "&limit=24"); !slices.Equal(got, want) {
		t.Fatalf("at first: %q, want %q", got, want)
	}
	// The member's play converts the one video the server may convert.
	p.setting(t, func(settings *accounts.Settings) { settings.MaxConversions = 1 })
	answer := p.ask(t, p.token, p.movie, p.profile(t, "jellyfin-web-chrome"),
		map[string]any{"MediaSourceId": p.movie, "EnableDirectPlay": false, "AllowVideoStreamCopy": false})
	if len(answer.MediaSources) == 0 || !strings.Contains(answer.MediaSources[0].TranscodingUrl, "allowVideoStreamCopy=false") {
		t.Fatalf("the member's conversion: %+v", answer)
	}
	base, query, _ := strings.Cut(answer.MediaSources[0].TranscodingUrl, "master.m3u8?")
	if status, _, _ := fetchText(t, p.url+base+"hls1/main/0.mp4?"+query); status != http.StatusOK {
		t.Fatalf("the member's first segment: %d", status)
	}
	if !p.ask(t, guestToken, channels.Items[0].Id, p.profile(t, "minimal"), map[string]any{"AllowVideoStreamCopy": false}).refused() {
		t.Fatal("the channel was converted past the limit")
	}
	if got, _ := twinsOnNow(t, p.testServer, guestToken, "&limit=24"); !slices.Equal(got, want) {
		t.Errorf("after a play refused at the limit: %q, want %q", got, want)
	}
}

// Twins over two parts of a listing by channel number (the first part
// is the first 200 channels): a group is resolved in the first part that
// holds one of its channels, from the health of all its channels, those
// of later parts included.
func TestOnNowChoosesTwinsAcrossParts(t *testing.T) {
	t.Parallel()
	var list strings.Builder
	list.WriteString("#EXTM3U\n")
	entry := func(id, group, name, path string) {
		tvg := ""
		if id != "" {
			tvg = fmt.Sprintf(" tvg-id=\"%s.zz\"", id)
		}
		fmt.Fprintf(&list, "#EXTINF:-1%s group-title=\"%s\",%s\n{URL}/live/%s.ts\n", tvg, group, name, path)
	}
	entry("a", "G1", "A FHD", "a-fhd")
	entry("b", "G1", "B FHD", "b-fhd")
	for i := 3; i <= 200; i++ {
		entry("", "G1", fmt.Sprintf("Filler %03d", i), fmt.Sprintf("f%d", i))
	}
	entry("a", "G2", "A HD", "a-hd")
	entry("b", "G2", "B HD", "b-hd")
	entry("b", "G3", "B SD", "b-sd")
	s := newTestServer(t, 10)
	member := s.user("member", nil)
	token := s.signIn("member", "tv")
	addon := twinsSource(t, s, list.String(), []string{"a", "b"}, false, nil)
	if got, _ := twinsOnNow(t, s, token, "&limit=24"); !slices.Equal(got, []string{"a Tonight on 1 A FHD", "b Tonight on 2 B FHD"}) {
		t.Errorf("at first: %q", got)
	}
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	for _, c := range channels.Items {
		if c.Name != "A FHD" && c.Name != "B FHD" && c.Name != "B HD" {
			continue
		}
		id, _ := accounts.ParseID(c.Id)
		versions, err := s.library.Versions(t.Context(), member, id)
		if err != nil || len(versions) != 1 {
			t.Fatalf("streams of %s: %v %v", c.Name, versions, err)
		}
		if err := s.iptv.ReportStream(t.Context(), addon.ID, versions[0].Origin.ID, versions[0].URL, iptv.FailureDead); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"a Tonight on 201 A HD", "b Tonight on 203 B SD"}
	if got, total := twinsOnNow(t, s, token, "&limit=24"); !slices.Equal(got, want) || total != 2 {
		t.Errorf("the first ones dead: %q %d, want %q 2", got, total, want)
	}
}

// A stream that answers, then sends nothing while it is analyzed, is
// silent for the moment: the play that finds it so, and the next one,
// which finds it left out as it failed lately, move nothing, as stream
// health holds one silence against no stream.
func TestASilentStreamMovesNoProgramme(t *testing.T) {
	ffmpeg := os.Getenv("POLYFIN_TEST_FFMPEG")
	if ffmpeg == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set: the analysis needs its ffprobe")
	}
	t.Parallel()
	packet := append([]byte{0x47, 0x1F, 0xFF, 0x10}, []byte(strings.Repeat("\xff", 184))...)
	s := newProbingServer(t, 10, filepath.Join(filepath.Dir(ffmpeg), "ffprobe"))
	member := s.user("member", nil)
	token := s.signIn("member", "tv")
	s.user("other", nil)
	other := s.signIn("other", "phone")
	twinsSourceServing(t, s, "#EXTM3U\n"+
		"#EXTINF:-1 tvg-id=\"zeb.zz\" group-title=\"FHD\",Zeb FHD\n{URL}/live/fhd.ts\n"+
		"#EXTINF:-1 tvg-id=\"zeb.zz\" group-title=\"HD\",Zeb HD\n{URL}/live/hd.ts\n", []string{"zeb"}, false,
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/live/fhd.ts" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "video/mp2t")
			for range 22 {
				_, _ = w.Write(packet)
			}
			w.(http.Flusher).Flush()
			select {
			case <-r.Context().Done():
			case <-time.After(40 * time.Second):
			}
		})
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	fhd, hd := channels.Items[0], channels.Items[1]
	hdID, _ := accounts.ParseID(hd.Id)
	versions, err := s.library.Versions(t.Context(), member, hdID)
	if err != nil || len(versions) != 1 {
		t.Fatalf("streams of %s: %v %v", hd.Name, versions, err)
	}
	seedLiveAnalysis(t, s, versions[0].ID)
	want := []string{"zeb Tonight on 1 Zeb FHD"}
	for play := 1; play <= 2; play++ {
		if !playsNothing(t, s, token, fhd.Id, map[string]any{"IsPlayback": true}) {
			t.Fatalf("play %d: the silent stream played", play)
		}
		if got, _ := twinsOnNow(t, s, other, "&limit=24"); !slices.Equal(got, want) {
			t.Errorf("after play %d, another user's: %q, want %q", play, got, want)
		}
	}
}

// A channel's stream fails for the moment only when its source refused
// it, sent nothing in time, or the start was stopped or replaced as the
// stream opened or was analyzed: none of these is noted against the
// channel, as stream health holds none against the stream. A stream that
// answered no live stream is at fault.
func TestPassingFailuresOfAChannelsStream(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name    string
		err     error
		passing bool
	}{
		{"refused", fmt.Errorf("%w: HTTP 429", playback.ErrLiveRefused), true},
		{"connections in use", playback.ErrSlotsInUse, true},
		{"replaced as it was analyzed", fmt.Errorf("%w: the stream was closed as it was analyzed: %w", playback.ErrSlotsInUse, context.Canceled), true},
		{"stopped as it opened", fmt.Errorf("the stream was closed as it opened: %w", context.Canceled), true},
		{"silent", fmt.Errorf("%w: no answer in 20s", playback.ErrLiveTimeout), true},
		{"no live stream", fmt.Errorf("%w: HTTP 404", playback.ErrLiveDead), false},
		{"unknown", errors.New("ffprobe: invalid data"), false},
	} {
		if got := passingFailure(c.err); got != c.passing {
			t.Errorf("%s: passing %v, want %v", c.name, got, c.passing)
		}
	}
}
