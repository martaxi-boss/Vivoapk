package jellyfin

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
)

func mkvWithVideoPNG() media.Analysis {
	return media.Analysis{Format: "matroska,webm", Duration: 15008 * time.Millisecond, Remote: true, Bitrate: 2000000,
		Streams: []media.Stream{
			{Index: 0, Type: "video", Codec: "h264", Profile: "High", Width: 1280, Height: 720, Level: 31, Default: true, PixelFormat: "yuv420p"},
			{Index: 1, Type: "audio", Codec: "eac3", Language: "eng", Default: true, Channels: 6, SampleRate: 48000},
			{Index: 2, Type: "subtitle", Codec: "subrip", Language: "pol", Default: true},
			{Index: 3, Type: "subtitle", Codec: "subrip", Language: "por", Default: true},
			{Index: 4, Type: "subtitle", Codec: "subrip", Language: "rum", Default: true},
			{Index: 5, Type: "video", Codec: "png", CodecTag: "MPNG", Width: 1920, Height: 1080},
		}}
}

func TestAndroidMKVOrderGuards(t *testing.T) {
	a := mkvWithVideoPNG()
	streams := playback.MediaStreams(a, nil, "en")
	if !trailingMKVVideo(a, streams) {
		t.Fatal("verified layout not recognized")
	}
	for i, change := range []func(*media.Analysis){
		func(x *media.Analysis) { x.Format = "mov,mp4,m4a,3gp,3g2,mj2" },
		func(x *media.Analysis) { x.Streams[5].AttachedPicture = true },
		func(x *media.Analysis) { x.Streams[5].CodecTag = "" },
		func(x *media.Analysis) { x.Streams[4].Codec = "ass" },
		func(x *media.Analysis) { x.Streams[4].Index++ },
		func(x *media.Analysis) { x.Streams = x.Streams[:5] },
	} {
		b := a
		b.Streams = slices.Clone(a.Streams)
		change(&b)
		if trailingMKVVideo(b, playback.MediaStreams(b, nil, "en")) {
			t.Errorf("unexpected projection %d", i)
		}
	}
	withFile := playback.MediaStreams(a, []playback.ExternalSubtitle{{Language: "eng", Codec: "subrip"}}, "en")
	if trailingMKVVideo(a, withFile) {
		t.Fatal("sidecar must not enter this layout")
	}
	for _, sel := range []int{-1, 2, 3, 4} {
		src := MediaSourceInfo{MediaStreams: streams, DefaultAudioStreamIndex: new(1), DefaultSubtitleStreamIndex: new(sel)}
		projectAndroidMKV(&src)
		want := sel
		if want >= 0 {
			want++
		}
		if *src.DefaultSubtitleStreamIndex != want || *src.DefaultAudioStreamIndex != 1 || streams[2].Language != "pol" {
			t.Fatalf("selection %d changed or input mutated", sel)
		}
		for i, physical := range []int{0, 1, 5, 2, 3, 4} {
			got := src.MediaStreams[i]
			if got.Index != i || got.Codec != streams[physical].Codec || got.Language != streams[physical].Language {
				t.Fatalf("bad client track %d", i)
			}
		}
	}
}

func TestAndroidMKVOrderRoundTrip(t *testing.T) {
	p, token := androidSubtitleMovie(t, "")
	version := p.versions[0]
	p.storeAnalysis(t, version, mkvWithVideoPNG())
	// Seed before the first read. The extraction cache is kept per version.
	if _, err := p.pool.Exec(t.Context(), "INSERT INTO media_subtitles (version_id, extracted) VALUES ($1, $2)", version.ID,
		`{"covered":[[0,15008]],"tracks":{"3":[{"s":1000,"e":2500,"t":"Teste PT"}]}}`); err != nil {
		t.Fatal(err)
	}
	auth := androidHeader(token)
	if status, _ := p.call(http.MethodPost, "/Users/Configuration", auth, map[string]any{
		"SubtitleMode": "Always", "SubtitleLanguagePreference": "por", "RememberSubtitleSelections": true,
	}); status != http.StatusNoContent {
		t.Fatalf("preferences %d", status)
	}
	const profile = "jellyfin-android-2.7.3-integrated"
	ask := func(header string, index *int) MediaSourceInfo {
		t.Helper()
		params := map[string]any{"DeviceProfile": deviceProfile(t, profile), "MaxStreamingBitrate": 120000000,
			"MediaSourceId": version.ID.String(), "AutoOpenLiveStream": true, "SubtitleStreamIndex": index}
		status, data := p.call(http.MethodPost, "/Items/"+p.movie+"/PlaybackInfo", header, params)
		var response playbackInfoResponse
		if status != http.StatusOK || json.Unmarshal(data, &response) != nil || len(response.MediaSources) != 1 {
			t.Fatalf("PlaybackInfo %d", status)
		}
		return response.MediaSources[0]
	}
	check := func(m MediaSourceInfo, want int) {
		t.Helper()
		if !m.SupportsDirectPlay || len(m.MediaStreams) != 6 || m.MediaStreams[2].Codec != "png" ||
			m.MediaStreams[4].Language != "por" || m.DefaultSubtitleStreamIndex == nil || *m.DefaultSubtitleStreamIndex != want {
			t.Fatalf("unexpected Android tracks for %d, got default %v, direct=%v", want, deref(m.DefaultSubtitleStreamIndex), m.SupportsDirectPlay)
		}
	}
	first := ask(auth, nil)
	check(first, 4)
	if first.MediaStreams[3].DeliveryMethod != "Embed" || first.MediaStreams[5].DeliveryMethod != "Embed" {
		t.Fatal("neighbouring tracks without saved cues must remain embedded")
	}
	for _, index := range []int{3, 4, 5, -1} {
		check(ask(auth, &index), index)
	}
	// The last client index is a subtitle, even though the last physical
	// index is the PNG. The saved choice should resume in Romanian.
	if status, _ := p.call(http.MethodPost, "/Sessions/Playing", auth, map[string]any{
		"ItemId": p.movie, "MediaSourceId": version.ID.String(), "AudioStreamIndex": 1, "SubtitleStreamIndex": 5,
	}); status != http.StatusNoContent {
		t.Fatalf("play report %d", status)
	}
	check(ask(auth, nil), 5)
	status, data := p.call(http.MethodGet, "/Users/"+p.user.ID.String()+"/Items/"+p.movie, auth, nil)
	var item BaseItemDto
	if status != http.StatusOK || json.Unmarshal(data, &item) != nil || item.MediaSources == nil || len(*item.MediaSources) != 1 {
		t.Fatalf("details %d", status)
	}
	check((*item.MediaSources)[0], 5)
	// Once extracted, this stays a physical stream 3 URL even though
	// Android selects it from slot 4.
	pt := ask(auth, new(4)).MediaStreams[4]
	if pt.DeliveryMethod != "External" || !strings.Contains(pt.DeliveryUrl, "/Subtitles/3/0/Stream.srt") {
		t.Fatalf("prepared track lost its physical identity: method=%s", pt.DeliveryMethod)
	}
	if status, _, text := fetchText(t, p.url+pt.DeliveryUrl); status != http.StatusOK || !strings.Contains(text, "Teste PT") {
		t.Fatalf("physical delivery %d", status)
	}
	other := ask(androidHeaderOf(androidApp, "2.7.4", token), new(3))
	if other.MediaStreams[3].Language != "por" || other.MediaStreams[5].Codec != "png" {
		t.Fatal("unverified client changed")
	}
}
