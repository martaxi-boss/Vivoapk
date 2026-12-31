package jellyfin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/playback"
)

func TestVivoWebCaptionNegotiation(t *testing.T) {
	h := &Handler{Options: Options{SubscriptionUser: func(accounts.User) bool { return true }}}
	r := httptest.NewRequest(http.MethodPost, "/PlaybackInfo", nil)
	q := playbackInfoRequest{DeviceProfile: &playback.DeviceProfile{}}
	a := mkvWithVideoPNG()
	streams := playback.MediaStreams(a, nil, "en")
	d := playback.Decision{HLS: true, Subtitles: map[int]playback.SubtitleDelivery{
		2: {Method: "Hls", Format: "vtt"},
		3: {Method: "External", Format: "vtt"},
		4: {Method: "External", Format: "srt"},
	}}
	if h.windowCandidates(r, q, d, streams, a, true) != nil {
		t.Fatal("stock player must keep its normal route")
	}
	r.AddCookie(&http.Cookie{Name: "__Host-VivoText", Value: "1"})
	c := h.windowCandidates(r, q, d, streams, a, true)
	if len(c) != 1 || !c[3] || h.windowCandidates(r, q, d, streams, a, false) != nil {
		t.Fatal("wrong VTT candidates or unsupported delivery")
	}
	mp4 := androidCoveredMP4()
	d.Subtitles[21] = playback.SubtitleDelivery{Method: "External", Format: "vtt"}
	if !h.windowCandidates(r, q, d, playback.MediaStreams(mp4, nil, "en"), mp4, true)[21] {
		t.Fatal("missing TX3G")
	}
	d.HLS = false
	d.DirectPlay = true
	if h.windowCandidates(r, q, d, streams, a, true) != nil {
		t.Fatal("direct playback changed")
	}
}

func TestVivoWebCaptionWindows(t *testing.T) {
	p, token := androidSubtitleMovie(t, "")
	version := p.versions[0]
	a := androidCoveredMP4()
	p.storeAnalysis(t, version, a)
	if _, err := p.pool.Exec(t.Context(), "INSERT INTO media_subtitle_index(version_id,located,awaiting) VALUES ($1,'{34}','{21,22}')", version.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := p.pool.Exec(t.Context(), "INSERT INTO media_subtitles(version_id, extracted) VALUES ($1,$2)", version.ID,
		`{"covered":[[0,8000],[600000,635000]],"tracks":{"21":[{"s":1000,"e":2500,"t":"inicio"},{"s":605000,"e":609500,"t":"depois"}],"22":[{"s":603100,"e":609800,"t":"outra"}]}}`); err != nil {
		t.Fatal(err)
	}
	url := "/Videos/" + p.movie + "/" + version.ID.String() + "/Subtitles/21/0/Stream.js?vivoWindow=1"
	auth := androidHeader(token)
	get := func(path, header string, want int) string {
		t.Helper()
		status, data := p.call(http.MethodGet, path, header, nil)
		if status != want {
			t.Fatalf("GET %s: %d, want %d", path, status, want)
		}
		return string(data)
	}
	before := get(url+"&vivoAt=2000", auth, 200)
	after := get(url+"&vivoAt=606000", auth, 200)
	if !json.Valid([]byte(before)) || !strings.Contains(before, "inicio") || strings.Contains(before, "depois") ||
		!strings.Contains(after, "depois") || !strings.Contains(after, "6050000000") || strings.Contains(after, "inicio") || strings.Contains(after, "outra") {
		t.Fatal("caption time, track or bounds changed")
	}
	other := strings.Replace(url, "/21/", "/22/", 1)
	if !strings.Contains(get(other+"&vivoAt=606000", auth, 200), "outra") {
		t.Fatal("duplicate language streams were conflated")
	}
	get(url+"&vivoAt=2000", "", 404)
	get(url, auth, 404)
	get(url+"&vivoAt=-1", auth, 404)
	get(url+"&vivoAt=9223372036854775807", auth, 404)
	get(url+"&vivoAt=5000&vivoAt=0", auth, 404)
	get(strings.Replace(url, ".js?", ".srt?", 1)+"&vivoAt=2000", auth, 404)
}

func TestVivoTVSubtitleCapability(t *testing.T) {
	h := &Handler{Options: Options{SubscriptionUser: func(accounts.User) bool { return true }}}
	q := playbackInfoRequest{DeviceProfile: &playback.DeviceProfile{}}
	r := httptest.NewRequest(http.MethodPost, "/Items/fixture/PlaybackInfo?vivoText=tv1", nil)
	if !h.webTextWindows(r, q) {
		t.Fatal("explicit TV feature must work without third-party cookies")
	}
	for _, query := range []string{"", "?vivoText=1", "?vivoText=tv1&vivoText=tv1"} {
		bad := httptest.NewRequest(http.MethodPost, "/PlaybackInfo"+query, nil)
		if h.webTextWindows(bad, q) {
			t.Fatal("missing or ambiguous compatibility flag accepted")
		}
	}
	q.filePlayer = true
	if h.webTextWindows(r, q) {
		t.Fatal("native player treated as Web renderer")
	}
	q.filePlayer = false
	h.SubscriptionUser = func(accounts.User) bool { return false }
	if h.webTextWindows(r, q) || tvTextRequest(httptest.NewRequest(http.MethodGet, r.URL.String(), nil)) {
		t.Fatal("wrong account or request method")
	}
}

func TestVivoTVSubtitleAudioPlan(t *testing.T) {
	direct := playback.Decision{DirectPlay: true, AudioStreamIndex: 1, SubtitleStreamIndex: 6}
	stream := playback.Decision{HLS: true, AudioStreamIndex: 1, SubtitleStreamIndex: 6}
	none := accounts.Conversions{}
	allowed := accounts.Conversions{Audio: true}
	if !compatibleTextStream(stream, direct, none, false) {
		t.Fatal("copy-only Web route regressed")
	}
	stream.Audio = &playback.AudioConversion{}
	if !compatibleTextStream(stream, direct, allowed, true) ||
		compatibleTextStream(stream, direct, none, true) ||
		compatibleTextStream(stream, direct, allowed, false) {
		t.Fatal("only the opted-in TV may use the permitted audio adaptation")
	}
	for _, change := range []func(*playback.Decision){
		func(d *playback.Decision) { d.Video = &playback.VideoConversion{} },
		func(d *playback.Decision) { d.AudioStreamIndex = 2 },
		func(d *playback.Decision) { d.SubtitleStreamIndex = 2 },
		func(d *playback.Decision) { d.HLS = false },
		func(d *playback.Decision) { d.Progressive = true },
	} {
		other := stream
		change(&other)
		if compatibleTextStream(other, direct, allowed, true) {
			t.Fatal("unexpected format or track substitution")
		}
	}
}
