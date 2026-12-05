package jellyfin

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
)

// inPlace fails t unless every stream of source has its place in
// MediaStreams as its Index, as Jellyfin numbers them: jellyfin-web reads
// the subtitle a play starts with at the place DefaultSubtitleStreamIndex
// gives (htmlVideoPlayer plugin.js, line 613), and carries a subtitle to
// the next episode by its place.
func inPlace(t *testing.T, what string, source MediaSourceInfo) {
	t.Helper()
	indexes := make([]int, len(source.MediaStreams))
	for i, stream := range source.MediaStreams {
		indexes[i] = stream.Index
	}
	for i, index := range indexes {
		if index != i {
			t.Errorf("%s: indexes %v, want 0 to %d in order", what, indexes, len(indexes)-1)
			return
		}
	}
	if shown := source.DefaultSubtitleStreamIndex; shown != nil && *shown >= len(indexes) {
		t.Errorf("%s: default subtitle %d past the %d streams", what, *shown, len(indexes))
	}
}

// listedPlayback asks PlaybackInfo for the movie naming no version, without
// a device profile, and returns every media source listed.
func (p playbackSetup) listedPlayback(t *testing.T) []MediaSourceInfo {
	t.Helper()
	status, data := p.call(http.MethodPost, "/Items/"+p.movie+"/PlaybackInfo", app("tv", p.token), map[string]any{"UserId": p.user.ID.String()})
	var info playbackInfoResponse
	if err := json.Unmarshal(data, &info); status != http.StatusOK || err != nil || len(info.MediaSources) == 0 {
		t.Fatalf("PlaybackInfo: %d %s", status, data)
	}
	return info.MediaSources
}

// A file the subtitle addons give late, shown by default, is at the place
// DefaultSubtitleStreamIndex gives, past a picture track whose text copy
// is not read.
func TestALaterDefaultSubtitleIsAtItsPlace(t *testing.T) {
	t.Parallel()
	p := playing(t)
	p.remuxable(t, media.Stream{Index: 2, Type: "subtitle", Codec: "hdmv_pgs_subtitle", Language: "ger", Width: 64, Height: 64})
	if status := p.configure(t, "/Users/Configuration", p.token, map[string]any{"SubtitleLanguagePreference": "eng", "SubtitleMode": "Always"}); status != http.StatusNoContent {
		t.Fatalf("configuration: %d", status)
	}
	late := newSubtitleAddon(t)
	late.install(t, p, true)
	late.block.Store(true)
	p.versionPlayback(t, p.token, p.user, p.versions[0].ID)
	late.unblock()
	source := p.versionPlayback(t, p.token, p.user, p.versions[0].ID)
	shown := source.DefaultSubtitleStreamIndex
	if shown == nil || *shown < 0 || *shown >= len(source.MediaStreams) || source.MediaStreams[*shown].Index != *shown ||
		source.MediaStreams[*shown].Language != "eng" {
		t.Errorf("default subtitle %v, streams %+v", deref(shown), source.MediaStreams)
	}
}

// Every answer numbers its streams 0, 1, 2 and so on before and after a
// subtitle file comes late: for a version with a picture track and fonts,
// the text copies off, and for another without, in a list of every
// version, in item details and for jellyfin-web.
func TestStreamsStayNumberedInPlaceAsAFileComesLater(t *testing.T) {
	t.Parallel()
	p := playing(t)
	p.remuxable(t, media.Stream{Index: 2, Type: "subtitle", Codec: "hdmv_pgs_subtitle", Language: "ger", Width: 64, Height: 64},
		media.Stream{Index: 3, Type: "attachment", Codec: "ttf"})
	late := newSubtitleAddon(t)
	late.install(t, p, true)
	late.block.Store(true)
	check := func(step string) MediaSourceInfo {
		t.Helper()
		for _, source := range p.listedPlayback(t) {
			inPlace(t, step+", listed "+source.Name, source)
		}
		var details BaseItemDto
		p.get(t, "/Users/"+p.user.ID.String()+"/Items/"+p.movie, p.token, &details)
		if details.MediaSources == nil {
			t.Fatalf("%s: no media sources in item details", step)
		}
		for _, source := range *details.MediaSources {
			inPlace(t, step+", item details "+source.Name, source)
		}
		source := p.versionPlayback(t, p.token, p.user, p.versions[0].ID)
		inPlace(t, step+", jellyfin-web", source)
		return source
	}
	check("first")
	late.unblock()
	source := check("once the file came")
	// The French file, the audio, the video and the picture track, then the
	// late English file; the fonts are not listed.
	if i := slices.IndexFunc(source.MediaStreams, func(s playback.MediaStream) bool { return s.IsExternal && s.Language == "eng" }); i != 4 {
		t.Errorf("the late file at %d: %+v", i, source.MediaStreams)
	}
}

// With the text copies on, a picture file's copy and a file that came
// late are listed after the tracks in the order they came: neither moves,
// and the streams stay numbered in place, read or not.
func TestATextCopyAndALateFileKeepTheirPlaces(t *testing.T) {
	t.Parallel()
	p, local, _ := localPictureCopies(t)
	late := newSubtitleAddon(t)
	late.install(t, p, true)
	late.block.Store(true)
	chrome := p.profile(t, "jellyfin-web-chrome")
	// The addon's French file is 0, the PGS file 1, which Chrome cannot
	// draw: it is read into text.
	source := pictureInfo(t, p, local, chrome, 1)
	inPlace(t, "first", source)
	deadline := time.Now().Add(time.Minute)
	for len(textCopies(source)) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("no copy was read")
		}
		time.Sleep(50 * time.Millisecond)
		source = pictureInfo(t, p, local, chrome, 1)
		inPlace(t, "until the copy is read", source)
	}
	copied := textCopies(source)[0].Index
	late.unblock()
	source = pictureInfo(t, p, local, chrome, 1)
	inPlace(t, "once the file came", source)
	// The PGS file is English too.
	english := slices.IndexFunc(source.MediaStreams, func(s playback.MediaStream) bool { return s.Codec == "subrip" && s.Language == "eng" && s.Title == "" })
	if copies := textCopies(source); len(copies) != 1 || copies[0].Index != copied || english != copied+1 {
		t.Errorf("the copy at %d, then %+v, the late file at %d: %+v", copied, copies, english, source.MediaStreams)
	}
}

// A description given up while the copies of a version cannot be told,
// as a request an app gives up, moves nothing: the copy is listed at the
// next answer, and a file that comes late follows it. With the copies
// off, the late file takes the copy's index while it is gone; with them
// on again, each is back at its place.
func TestACopyKeepsItsPlaceThroughAnAnswerLackingIt(t *testing.T) {
	t.Parallel()
	p, local, _ := localPictureCopies(t)
	late := newSubtitleAddon(t)
	late.install(t, p, true)
	late.block.Store(true)
	chrome := p.profile(t, "jellyfin-web-chrome")
	// The PGS file, 1, which Chrome cannot draw, is read into text.
	inPlace(t, "first", pictureInfo(t, p, local, chrome, 1))
	deadline := time.Now().Add(time.Minute)
	for read := 0; read == 0; {
		if time.Now().After(deadline) {
			t.Fatal("no copy was read")
		}
		time.Sleep(50 * time.Millisecond)
		if err := p.pool.QueryRow(t.Context(), "SELECT count(*) FROM subtitle_ocr WHERE text <> ''").Scan(&read); err != nil {
			t.Fatal(err)
		}
	}
	// A description given up before anything told the copies read.
	movie, _ := accounts.ParseID(p.movie)
	version := localVersion(t, p, local)
	titles, _ := p.handler.keptSubtitles(p.user, movie)
	analysis, _ := p.handler.Playback.Analyzed(t.Context(), version.ID)
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	p.handler.tailItems(canceled, movie, version, p.handler.versionFiles(t.Context(), titles, version), analysis, true, true)

	source := pictureInfo(t, p, local, chrome, 1)
	inPlace(t, "after the description given up", source)
	copies := textCopies(source)
	if len(copies) != 1 {
		t.Fatalf("copies after the description given up: %+v", source.MediaStreams)
	}
	copied := copies[0].Index
	late.unblock()
	lateFile := func(source MediaSourceInfo) int {
		// The PGS file is English too.
		return slices.IndexFunc(source.MediaStreams, func(s playback.MediaStream) bool { return s.Codec == "subrip" && s.Language == "eng" && s.Title == "" })
	}
	check := func(step string, copy, file int) {
		t.Helper()
		source := pictureInfo(t, p, local, chrome, 1)
		inPlace(t, step, source)
		at := -1
		if copies := textCopies(source); len(copies) == 1 {
			at = copies[0].Index
		}
		if got := lateFile(source); at != copy || got != file {
			t.Errorf("%s: the copy at %d, the late file at %d, want %d and %d", step, at, got, copy, file)
		}
	}
	check("once the file came", copied, copied+1)
	setOCR := func(mode string) {
		settings := p.store.Settings()
		settings.SubtitleOCR = mode
		if _, err := p.store.UpdateSettings(t.Context(), settings); err != nil {
			t.Fatal(err)
		}
	}
	setOCR("off")
	check("the copies off", -1, copied)
	setOCR("played")
	check("the copies on again", copied, copied+1)
}

// The address of a file that came late names its version: it serves the
// file still once the title's identifier stands for another version.
func TestALateFilesAddressNamesItsVersion(t *testing.T) {
	t.Parallel()
	p := playing(t)
	p.remuxable(t, media.Stream{Index: 2, Type: "subtitle", Codec: "hdmv_pgs_subtitle", Language: "ger", Width: 64, Height: 64})
	late := newSubtitleAddon(t)
	late.install(t, p, true)
	late.block.Store(true)
	// As an app asks from a title's page, by the title's identifier.
	ask := func() MediaSourceInfo {
		t.Helper()
		status, data := p.call(http.MethodPost, "/Items/"+p.movie+"/PlaybackInfo", app("tv", p.token), map[string]any{
			"UserId": p.user.ID.String(), "MediaSourceId": p.movie})
		var info playbackInfoResponse
		if err := json.Unmarshal(data, &info); status != http.StatusOK || err != nil || len(info.MediaSources) != 1 {
			t.Fatalf("PlaybackInfo: %d %s", status, data)
		}
		return info.MediaSources[0]
	}
	ask()
	late.unblock()
	source := ask()
	inPlace(t, "once the file came", source)
	i := slices.IndexFunc(source.MediaStreams, func(s playback.MediaStream) bool { return s.IsExternal && s.Language == "eng" })
	if i != 4 || !strings.Contains(source.MediaStreams[i].DeliveryUrl, "/"+p.versions[0].ID.String()+"/Subtitles/4/") {
		t.Fatalf("the late file: %+v", source.MediaStreams)
	}
	movie, _ := accounts.ParseID(p.movie)
	if err := p.handler.PinVersion(t.Context(), p.user, p.user, movie, p.versions[1].ID); err != nil {
		t.Fatal(err)
	}
	if status, text := p.subtitleText(t, source.MediaStreams[i].DeliveryUrl); status != http.StatusOK || !strings.Contains(text, "Hello") {
		t.Errorf("the late file once the other version is first: %d %q", status, text)
	}
}
