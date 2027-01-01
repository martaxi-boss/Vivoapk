package jellyfin

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// convert has a device play a title converted, as jellyfin-web does when
// Play is pressed: PlaybackInfo with the browser's profile, the first
// segments read, the playback reported. It returns the play session.
func (p torrentTitles) convert(t *testing.T, device, token, name string) string {
	t.Helper()
	query := url.Values{"StartTimeTicks": {"0"}, "IsPlayback": {"true"}, "AutoOpenLiveStream": {"true"}, "MaxStreamingBitrate": {"120000000"},
		"MediaSourceId": {p.versions[name].ID.String()}}
	status, body := p.call(http.MethodPost, "/Items/"+p.movies[name]+"/PlaybackInfo?"+query.Encode(), app(device, token),
		map[string]any{"DeviceProfile": deviceProfile(t, "jellyfin-web-chrome")})
	var info playbackInfoResponse
	if status != http.StatusOK || json.Unmarshal(body, &info) != nil || len(info.MediaSources) != 1 || info.MediaSources[0].TranscodingUrl == "" {
		t.Fatalf("PlaybackInfo of %s: %d %s", name, status, body)
	}
	fetchSegments(t, p.testServer, info.MediaSources[0].TranscodingUrl, 0, 1)
	p.report(t, device, token, "/Sessions/Playing", name, map[string]any{"PlaySessionId": info.PlaySessionId, "PlayMethod": "Transcode"})
	return info.PlaySessionId
}

// converting reports whether a play session's remux or conversion runs.
func (p torrentTitles) converting(session string) bool {
	for _, running := range p.handler.Playback.Encodings() {
		if running.Key.Session == session {
			return true
		}
	}
	return false
}

// A device that moves on to another title without stopping the one it
// converted, as an app that sends no stop, ends that conversion, as the
// stop would have, and with it the torrent it read. A replay of the same
// title, and another device converting it, keep theirs.
func TestADeviceLeavingAConvertedTitleWithoutAStopEndsItsConversion(t *testing.T) {
	t.Parallel()
	ffmpeg, file := vodFile(t, "a-movie.mkv", "-c:v", "mpeg4")
	media, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	p := torrentTitlesOf(t, filepath.Join(filepath.Dir(ffmpeg), "ffprobe"), media)
	web, tv := p.signIn("member", "web"), p.signIn("member", "tv")
	left := p.convert(t, "web", web, "Copper Valley")
	other := p.convert(t, "tv", tv, "Copper Valley")

	// The same title again, as for another audio track: the app stops what
	// it leaves itself.
	p.report(t, "web", web, "/Sessions/Playing", "Copper Valley", map[string]any{"PlaySessionId": "replay", "PlayMethod": "Transcode"})
	if !p.converting(left) {
		t.Fatal("a replay of the same title stopped its conversion")
	}

	p.report(t, "web", web, "/Sessions/Playing", "Iron Coast", nil)
	if p.converting(left) {
		t.Fatal("the conversion of the title the device left without a stop runs on")
	}
	if !p.converting(other) || !p.running(t, "Copper Valley") {
		t.Fatal("another device's conversion of the title, or its torrent, stopped")
	}

	// Once the other device moves on too, nothing reads the torrent: it
	// stops.
	p.report(t, "tv", tv, "/Sessions/Playing", "Iron Coast", nil)
	if p.converting(other) {
		t.Fatal("the other device's conversion runs on once it left the title")
	}
	for deadline := time.Now().Add(time.Minute); p.running(t, "Copper Valley") || p.kept(t, "Copper Valley") != 0; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the torrent nobody reads any longer still runs")
		}
	}
}

// A report of a play session a device already left, arriving after it
// started another title, as a progress timer still running or a slow
// network sends it, stops nothing: the title the device plays is the one
// of its latest play session. Nor does the late progress of a title the
// device stopped before playing another.
func TestALateReportOfATitleTheDeviceLeftKeepsTheConversionItPlays(t *testing.T) {
	t.Parallel()
	ffmpeg, file := vodFile(t, "a-movie.mkv", "-c:v", "mpeg4")
	media, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	p := torrentTitlesOf(t, filepath.Join(filepath.Dir(ffmpeg), "ffprobe"), media)
	web := p.signIn("member", "web")
	first := p.convert(t, "web", web, "Copper Valley")
	second := p.convert(t, "web", web, "Iron Coast")
	if p.converting(first) {
		t.Fatal("the conversion of the title the device left runs on")
	}
	late := map[string]any{"PlaySessionId": first, "PlayMethod": "Transcode", "PositionTicks": 600_000_000}
	p.report(t, "web", web, "/Sessions/Playing/Progress", "Copper Valley", late)
	p.report(t, "web", web, "/Sessions/Playing", "Copper Valley", late)
	if !p.converting(second) {
		t.Fatal("a late report of the title the device left stopped the conversion it plays")
	}
	p.report(t, "web", web, "/Sessions/Playing/Progress", "Iron Coast", map[string]any{"PlaySessionId": second, "PlayMethod": "Transcode"})
	if !p.converting(second) {
		t.Fatal("a progress of the title the device plays stopped its conversion")
	}

	// A clean stop, another title, then a late progress of the one stopped.
	p.report(t, "web", web, "/Sessions/Playing/Stopped", "Iron Coast", map[string]any{"PlaySessionId": second})
	third := p.convert(t, "web", web, "Copper Valley")
	p.report(t, "web", web, "/Sessions/Playing/Progress", "Iron Coast", map[string]any{"PlaySessionId": second, "PlayMethod": "Transcode"})
	if !p.converting(third) {
		t.Fatal("a late progress of the title the device stopped stopped the conversion it plays")
	}

	// Moving on for real still ends it.
	p.convert(t, "web", web, "Iron Coast")
	if p.converting(third) {
		t.Fatal("the conversion of the title the device left runs on")
	}
}

// A player can reopen a movie (for example to change audio tracks)
// before the last reports from the previous stream reach the server.
func TestLatePlaybackReportsKeepTheNewSessionAndResumePoint(t *testing.T) {
	t.Parallel()
	tr := newTracking(t)
	report := func(path, session string, seconds int64) {
		t.Helper()
		tr.report(t, "/Sessions/Playing"+path, map[string]any{
			"ItemId": tr.movie, "PlaySessionId": session, "PositionTicks": seconds * 10_000_000, "IsPaused": true,
		})
	}
	check := func(playing bool, seconds int64) {
		t.Helper()
		sessions := tr.sessions(t, tr.token, "")
		if len(sessions) != 1 {
			t.Fatalf("sessions: %+v", sessions)
		}
		s := sessions[0]
		want := seconds * 10_000_000
		if playing {
			if s.NowPlayingItem == nil || s.NowPlayingItem.Id != tr.movie || !s.PlayState.IsPaused ||
				s.PlayState.PositionTicks == nil || *s.PlayState.PositionTicks != want {
				t.Errorf("lost the paused playback at %d seconds", seconds)
			}
		} else if s.NowPlayingItem != nil {
			t.Error("a report after stop brought the playback back")
		}
		if got := tr.userData(t, tr.movie).PlaybackPositionTicks; got != want {
			t.Errorf("resume point %d ticks, want %d", got, want)
		}
	}

	report("", "first", 0)
	report("/Progress", "first", 600)
	report("", "second", 600)
	report("/Progress", "second", 1800)
	report("", "first", 0)
	check(true, 1800)
	report("/Progress", "first", 605)
	check(true, 1800)
	report("/Stopped", "first", 607)
	check(true, 1800)
	// A rewind within the current session is still a real seek.
	report("/Progress", "second", 900)
	tr.report(t, "/Sessions/Playing/Stopped", map[string]any{"ItemId": tr.movie, "PlaySessionId": "second"})
	check(false, 900)
	report("/Progress", "second", 1700)
	check(false, 900)
	// A fresh session may have no start report.
	report("/Progress", "third", 700)
	check(true, 700)
	// The older API follows the same ordering, including when a stop
	// names a play that never reported a start on this server.
	if status := tr.send(t, http.MethodDelete, "/PlayingItems/"+tr.movie+"?playSessionId=older&positionTicks=5000000000", nil); status != http.StatusNoContent {
		t.Fatalf("legacy stop: %d", status)
	}
	check(true, 700)
	// A new play may leave out its ID even though the old one gave one.
	report("", "", 700)
	report("/Progress", "", 800)
	report("/Stopped", "third", 700)
	check(true, 800)
	report("/Stopped", "", 805)
	check(false, 805)
}

func TestProgressMayResumeAfterTheLastReportExpires(t *testing.T) {
	t.Parallel()
	tr := newTracking(t)
	advance := idleClock(tr.testServer)
	// After a server restart, the first report received can be a stop.
	body := map[string]any{"ItemId": tr.movie, "PlaySessionId": "tv", "PositionTicks": int64(9_000_000_000)}
	tr.report(t, "/Sessions/Playing/Stopped", body)
	body["PositionTicks"] = int64(12_000_000_000)
	tr.report(t, "/Sessions/Playing/Progress", body)
	if got := tr.userData(t, tr.movie).PlaybackPositionTicks; got != 9_000_000_000 {
		t.Errorf("trailing progress changed the stopped position to %d ticks", got)
	}
	advance(time.Minute)
	tr.report(t, "/Sessions/Playing/Progress", body)
	if got := tr.userData(t, tr.movie).PlaybackPositionTicks; got != 12_000_000_000 {
		t.Errorf("progress did not restart playback after a minute: %d ticks", got)
	}
}

// Some players report only the stop of a version they selected. Offering
// the new stream cannot stop the one on screen. Its own stop can.
func TestAStopAloneCanConfirmANewPlaybackInfo(t *testing.T) {
	t.Parallel()
	p := playing(t)
	profile := p.profile(t, "jellyfin-web-chrome")
	offer := func() string {
		t.Helper()
		return p.ask(t, p.token, p.movie, profile, nil).PlaySessionId
	}
	started := offer()
	tr := tracking{testServer: p.testServer, token: p.token}
	tr.report(t, "/Sessions/Playing", map[string]any{"ItemId": p.movie, "PlaySessionId": started})
	skipped, selected := offer(), offer()
	if started == "" || skipped == "" || selected == "" || started == skipped || skipped == selected {
		t.Fatal("expected three play sessions")
	}
	stop := func(session string, at int64) {
		t.Helper()
		tr.report(t, "/Sessions/Playing/Stopped", map[string]any{
			"ItemId": p.movie, "PlaySessionId": session, "PositionTicks": at * 10_000_000,
		})
	}
	stop(skipped, 600)
	if len(p.playingDevices(t)) != 1 {
		t.Error("the unused offer stopped the active stream")
	}
	stop(selected, 1200)
	if len(p.playingDevices(t)) != 0 || p.resumePoint(t) != 20*time.Minute {
		t.Error("the selected stream's only report was lost")
	}
}

// Some players report no play session ID. A timer can outlive both
// the title that started it and a short playback of another title.
func TestLateProgressWithoutSessionKeepsStoppedTitlesStopped(t *testing.T) {
	t.Parallel()
	tr := newTracking(t)
	advance := idleClock(tr.testServer)
	report := func(action, title string, seconds int64) {
		t.Helper()
		tr.report(t, "/Sessions/Playing"+action, map[string]any{"ItemId": title, "PositionTicks": seconds * 10_000_000})
	}
	report("", tr.movie, 0)
	report("/Stopped", tr.movie, 600)
	advance(10 * time.Second)
	episode := tr.episodes[0]
	report("", episode, 0)
	report("/Stopped", episode, 300)
	check := func(title string, seconds int64) {
		t.Helper()
		report("/Progress", title, seconds+90)
		if got := tr.userData(t, title).PlaybackPositionTicks; got != seconds*10_000_000 {
			t.Errorf("late progress moved the saved position to %d ticks, want %d seconds", got, seconds)
		}
		for _, s := range tr.sessions(t, tr.token, "") {
			if s.NowPlayingItem != nil {
				t.Error("a late report restarted playback")
			}
		}
	}
	check(tr.movie, 600)
	check(episode, 300)
	// Each title's window expires independently.
	advance(50 * time.Second)
	check(episode, 300)
	report("/Progress", tr.movie, 720)
	if got := tr.userData(t, tr.movie).PlaybackPositionTicks; got != 7_200_000_000 {
		t.Errorf("progress did not restart playback after a minute: %d ticks", got)
	}
	// An explicit start is unambiguous, even inside that window.
	report("", episode, 300)
	report("/Progress", episode, 420)
	if got := tr.userData(t, episode).PlaybackPositionTicks; got != 4_200_000_000 {
		t.Errorf("a new playback lost its progress: %d ticks", got)
	}
}
