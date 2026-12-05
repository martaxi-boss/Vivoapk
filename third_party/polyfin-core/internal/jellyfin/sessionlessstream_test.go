package jellyfin

import (
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/torrent/torrenttest"
)

// A stream request for the title alone, without a play session or a
// media source, plays the version the device's PlaybackInfo chose, not
// the title's first, and so does one naming the title's own identifier,
// which item details give the first version, with the item's Etag as its
// tag or none, as apps that build the address from item details send it.
// A version named by its own identifier keeps what it names, and another
// device, which chose nothing, gets the first.
func TestSessionlessStreamFollowsTheDevicesChoice(t *testing.T) {
	t.Parallel()
	p := playing(t)
	fetch := func(target string) string {
		t.Helper()
		request, _ := http.NewRequest(http.MethodGet, target, nil)
		request.Header.Set("Range", "bytes=0-3")
		response, err := testClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		_, _ = io.Copy(io.Discard, response.Body)
		if response.StatusCode != http.StatusPartialContent {
			t.Fatalf("%s: %d", target, response.StatusCode)
		}
		return response.Header.Get("Content-Type")
	}
	var movie BaseItemDto
	p.get(t, "/Users/"+p.user.ID.String()+"/Items/"+p.movie, p.token, &movie)
	stream := p.url + "/Videos/" + p.movie + "/stream?static=true"
	// The first version is Matroska, the second MP4.
	if got := fetch(stream + "&ApiKey=" + p.token); got != "video/x-matroska" {
		t.Fatalf("before any choice: %s", got)
	}
	if status, data := p.call(http.MethodPost, "/Items/"+p.movie+"/PlaybackInfo", app("tv", p.token),
		map[string]any{"MediaSourceId": p.versions[1].ID.String()}); status != http.StatusOK {
		t.Fatalf("playback info: %d %s", status, data)
	}
	for name, query := range map[string]string{
		"the title alone":                   "",
		"the title's own identifier":        "&mediaSourceId=" + p.movie,
		"the title's identifier and Etag":   "&mediaSourceId=" + p.movie + "&tag=" + movie.Etag,
		"the title's identifier as its tag": "&tag=" + p.movie,
	} {
		if got := fetch(stream + query + "&ApiKey=" + p.token); got != "video/mp4" {
			t.Errorf("%s: %s, want the version chosen", name, got)
		}
	}
	if got := fetch(stream + "&mediaSourceId=" + p.versions[0].ID.String() + "&ApiKey=" + p.token); got != "video/x-matroska" {
		t.Errorf("the first version named: %s", got)
	}
	phone := p.signIn("member", "phone")
	if got := fetch(stream + "&mediaSourceId=" + p.movie + "&ApiKey=" + phone); got != "video/x-matroska" {
		t.Errorf("another device: %s", got)
	}
}

// A static stream address an app builds itself, with the item's Etag or
// a value of its own as its tag and its token in the Authorization
// header, plays: a tag or media source id naming neither the title nor
// one of its versions is passed over for the other, then for the version
// the title stands for. A version of another title stays refused.
func TestStreamPassesOverNamesOfNoVersion(t *testing.T) {
	t.Parallel()
	p := playing(t)
	var movie BaseItemDto
	p.get(t, "/Users/"+p.user.ID.String()+"/Items/"+p.movie, p.token, &movie)
	if movie.Etag == "" {
		t.Fatal("item details carry no Etag")
	}
	other := p.versionsOf(t, p.remote)
	header := http.Header{"Authorization": {"MediaBrowser Token=" + p.token}, "Range": {"bytes=0-"}}
	stream := p.url + "/Videos/" + p.movie + "/stream?static=true&playSessionId=5d1f0c9ab47e4b6f8e2a7c3d9b1e6f40&"
	const unknown = "0f3c5a7e9b1d4c2a8e6f0b3d5a7c9e1f"
	for query, want := range map[string]string{
		"mediaSourceId=" + p.movie + "&tag=" + movie.Etag:                   "video/x-matroska",
		"mediaSourceId=" + p.versions[1].ID.String() + "&tag=" + movie.Etag: "video/mp4",
		"mediaSourceId=" + unknown + "&tag=" + p.versions[1].ID.String():    "video/mp4",
		"mediaSourceId=" + unknown + "&tag=" + unknown:                      "video/x-matroska",
	} {
		response, body := fetchURL(t, stream+query, header)
		if response.StatusCode != http.StatusPartialContent || response.Header.Get("Content-Type") != want {
			t.Errorf("%s: %d %s %.40q, want %s", query, response.StatusCode, response.Header.Get("Content-Type"), body, want)
		}
	}
	for _, query := range []string{
		"mediaSourceId=" + p.movie + "&tag=" + other[1].ID.String(),
		"mediaSourceId=" + other[0].ID.String() + "&tag=" + movie.Etag,
	} {
		if response, body := fetchURL(t, stream+query, header); response.StatusCode != http.StatusBadRequest {
			t.Errorf("another title's version, %s: %d %.40q", query, response.StatusCode, body)
		}
	}
}

// A play of the title with no play session keeps, past its start, the
// version it started with, whatever happens to the versions meanwhile: a
// first version that failed and comes back does not take the play over,
// and a version that fails as it plays is not swapped for another partway
// through. A request from the start moves on from a version that failed.
func TestSessionlessPlaysKeepTheVersionTheyStartedWith(t *testing.T) {
	t.Parallel()
	p := playing(t)
	fetch := func(token, ranges string) string {
		t.Helper()
		response, body := fetchURL(t, p.url+"/Videos/"+p.movie+"/stream?static=true&mediaSourceId="+p.movie+"&ApiKey="+token,
			http.Header{"Range": {ranges}})
		if response.StatusCode != http.StatusPartialContent {
			t.Fatalf("%s: %d %.40q", ranges, response.StatusCode, body)
		}
		return response.Header.Get("Content-Type")
	}
	// The analysis of the first version, never analyzed, fails: ffprobe is
	// not installed in tests.
	fail := func(version library.Version) {
		t.Helper()
		if _, err := p.handler.Playback.Analyze(t.Context(), version); err == nil || !p.handler.Playback.Failed(version.ID) {
			t.Fatalf("the version did not fail: %v", err)
		}
	}

	// A device that chose nothing starts on the second version while the
	// first is failed, and keeps it once the first's failure is over.
	phone := p.signIn("member", "phone")
	fail(p.versions[0])
	if got := fetch(phone, "bytes=0-3"); got != "video/mp4" {
		t.Fatalf("the start while the first version is failed: %s", got)
	}
	p.handler.Playback.RetryVersion(p.versions[0])
	if got := fetch(phone, "bytes=4-7"); got != "video/mp4" {
		t.Errorf("further into the file once the first version is back: %s", got)
	}

	// A device whose PlaybackInfo chose the first version plays it; the
	// version failing as it plays does not move the play's next requests.
	// (PlaybackInfo would analyze it, which fails here.)
	movie, _ := accounts.ParseID(p.movie)
	p.handler.choseVersion(p.deviceOf(t, "tv-id").ID, movie, p.versions[0].ID)
	if got := fetch(p.token, "bytes=0-3"); got != "video/x-matroska" {
		t.Fatalf("the start: %s", got)
	}
	fail(p.versions[0])
	if got := fetch(p.token, "bytes=4-7"); got != "video/x-matroska" {
		t.Errorf("further into the file once the version failed: %s", got)
	}
	if got := fetch(p.token, "bytes=0-3"); got != "video/mp4" {
		t.Errorf("a new start once the version failed: %s", got)
	}
}

// A device whose last PlaybackInfo chose a torrent that then did not start
// moves on, at its next try for the title alone, to the next version, as a
// play picking no version passes such torrents over.
func TestSessionlessStreamsPassOverAChosenTorrentThatDidNotStart(t *testing.T) {
	t.Parallel()
	var tors []*torrenttest.Torrent
	var trackers []string
	// Two torrents whose trackers know no peer.
	for _, name := range []string{"Dead One", "Dead Two"} {
		tors = append(tors, torrenttest.Build(name, 64<<10, torrenttest.File{Name: "dead.mkv", Data: torrenttest.Bytes(300 << 10)}))
		trackers = append(trackers, torrenttest.HTTPTracker(t, "127.0.0.1").URL())
	}
	p := newTorrentPlay(t, "ffprobe-not-installed", 2*time.Second, tors, trackers)
	devices, err := p.store.Devices(t.Context(), p.user.ID)
	if err != nil || len(devices) != 1 {
		t.Fatalf("devices: %+v %v", devices, err)
	}
	// The device chose the second torrent: its first try plays it, its
	// next one the first torrent, rather than the second again.
	movie, _ := accounts.ParseID(p.movie)
	p.handler.choseVersion(devices[0].ID, movie, p.versions[1].ID)
	header := http.Header{"Authorization": {"MediaBrowser Token=" + p.token}, "Range": {"bytes=0-"}}
	stream := p.url + "/Videos/" + p.movie + "/stream?static=true&mediaSourceId=" + p.movie
	unstarted := func() (first, second bool) {
		return p.handler.Playback.Unstarted(p.versions[0].ID), p.handler.Playback.Unstarted(p.versions[1].ID)
	}
	for try, want := range [][2]bool{{false, true}, {true, true}} {
		if response, body := fetchURL(t, stream, header); response.StatusCode != http.StatusBadGateway {
			t.Fatalf("try %d: %d %.40q", try+1, response.StatusCode, body)
		}
		if first, second := unstarted(); first != want[0] || second != want[1] {
			t.Fatalf("after try %d, the torrents kept as not started: %v and %v, want %v", try+1, first, second, want)
		}
	}
}

// A device's choice above a bitrate limit set since is passed over at the
// next start, which plays the version the title stands for, rather than
// keeping the device on a version the stream route refuses.
func TestSessionlessStartsPassOverAChoiceAboveTheLimit(t *testing.T) {
	t.Parallel()
	p := playing(t)
	light := p.remuxable(t)
	light.Bitrate = 1_000_000
	p.storeAnalysis(t, p.versions[0], light)
	p.withBitrate(t, p.versions[1], "h264-aac-mp4", 3_000_000)
	if status, data := p.call(http.MethodPost, "/Items/"+p.movie+"/PlaybackInfo", app("tv", p.token),
		map[string]any{"MediaSourceId": p.versions[1].ID.String()}); status != http.StatusOK {
		t.Fatalf("playback info: %d %s", status, data)
	}
	limit := 2_000_000
	p.limit(t, p.user, func(c *accounts.UserChanges) { c.MaxBitrate = &limit })
	for _, play := range []string{"the first start", "the next start"} {
		response, body := fetchURL(t, p.url+"/Videos/"+p.movie+"/stream?static=true&mediaSourceId="+p.movie+"&ApiKey="+p.token,
			http.Header{"Range": {"bytes=0-3"}})
		if response.StatusCode != http.StatusPartialContent || response.Header.Get("Content-Type") != "video/x-matroska" {
			t.Errorf("%s after the limit: %d %s %.40q, want the lighter version", play, response.StatusCode, response.Header.Get("Content-Type"), body)
		}
	}
}

// A device's play of another title keeps its choice for the first: the
// first play's next request further into the file reads the same file.
func TestSessionlessPlaysKeepTheirVersionAcrossTitles(t *testing.T) {
	t.Parallel()
	p := playing(t)
	fetch := func(title, ranges string) string {
		t.Helper()
		response, body := fetchURL(t, p.url+"/Videos/"+title+"/stream?static=true&ApiKey="+p.token, http.Header{"Range": {ranges}})
		if response.StatusCode != http.StatusPartialContent {
			t.Fatalf("%s %s: %d %.40q", title, ranges, response.StatusCode, body)
		}
		return response.Header.Get("Content-Type")
	}
	if status, data := p.call(http.MethodPost, "/Items/"+p.movie+"/PlaybackInfo", app("tv", p.token),
		map[string]any{"MediaSourceId": p.versions[1].ID.String()}); status != http.StatusOK {
		t.Fatalf("playback info: %d %s", status, data)
	}
	if got := fetch(p.movie, "bytes=0-3"); got != "video/mp4" {
		t.Fatalf("the movie's start: %s", got)
	}
	if got := fetch(p.remote, "bytes=0-3"); got != "video/x-matroska" {
		t.Fatalf("the other title's start: %s", got)
	}
	if got := fetch(p.movie, "bytes=4-7"); got != "video/mp4" {
		t.Errorf("further into the movie after the other title started: %s", got)
	}
}
