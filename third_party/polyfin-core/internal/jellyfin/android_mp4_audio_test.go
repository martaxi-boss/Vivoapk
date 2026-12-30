package jellyfin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
)

// Same stream counts, flags, order and codecs as the audited episode.
// No real user, supplier, media, identifiers or subtitle text.
func androidCoveredMP4() media.Analysis {
	a := media.Analysis{
		Format: "mov,mp4,m4a,3gp,3g2,mj2", Duration: 3264416 * time.Millisecond,
		Size: 2687233758, Bitrate: 6585517, Remote: true,
		Streams: []media.Stream{{Index: 0, ID: "0x1", Type: "video", Codec: "h264", CodecTag: "avc1",
			Profile: "High", Width: 1920, Height: 1080, Level: 40, FrameRate: 24, AverageRate: 24, PixelFormat: "yuv420p", BitDepth: 8}},
	}
	for i := 1; i <= 5; i++ {
		a.Streams = append(a.Streams, media.Stream{Index: i, ID: fmt.Sprintf("0x%x", i+1), Type: "audio",
			Codec: "eac3", CodecTag: "ec-3", Channels: 6, ChannelLayout: "5.1(side)", SampleRate: 48000, Default: i == 2})
	}
	for i := 6; i <= 35; i++ {
		lang := "eng"
		if i == 21 || i == 22 || i == 34 { lang = "por" }
		a.Streams = append(a.Streams, media.Stream{Index: i, ID: fmt.Sprintf("0x%x", i+1), Type: "subtitle",
			Codec: "mov_text", CodecTag: "tx3g", Language: lang})
	}
	a.Streams = append(a.Streams, media.Stream{Index: 36, ID: "0x0", Type: "video", Codec: "png", AttachedPicture: true})
	return a
}

func TestAndroidCoveredMP4ProfileGuards(t *testing.T) {
	h := &Handler{Options: Options{SubscriptionUser: func(accounts.User) bool { return true }}}
	r := httptest.NewRequest(http.MethodPost, "/PlaybackInfo", nil)
	r.Header.Set("Authorization", androidHeader("test-token"))
	var profile playback.DeviceProfile
	if err := json.Unmarshal(deviceProfile(t, "jellyfin-android-2.7.3-integrated"), &profile); err != nil { t.Fatal(err) }
	req := playbackInfoRequest{DeviceProfile: &profile}
	a := androidCoveredMP4()
	streams := playback.MediaStreams(a, nil, "en")
	source := playback.MediaSource{Container: playback.Container(a), Streams: streams, Bitrate: a.Bitrate}
	selected := 21
	options := playback.Options{EnableDirectPlay:true, EnableDirectStream:true, SubtitleStreamIndex:&selected}
	if playback.Decide(&profile, source, options).DirectPlay { t.Fatal("original profile unexpectedly plays ec-3 in mp4") }
	local := h.androidMP4Profile(r, req, a, streams)
	if !playback.Decide(local, source, options).DirectPlay || playback.Decide(&profile, source, options).DirectPlay { t.Fatal("profile not corrected locally") }
	options.MaxStreamingBitrate = 1000000
	if playback.Decide(local, source, options).DirectPlay { t.Fatal("ignored bitrate cap") }
	for _, change := range []func(*playbackInfoRequest){
		func(q *playbackInfoRequest) { q.EnableDirectPlay = new(false) },
		func(q *playbackInfoRequest) { q.directPlayOff = true },
		func(q *playbackInfoRequest) { q.convertSound = true },
		func(q *playbackInfoRequest) { q.progressive = true },
	} {
		q := req
		change(&q)
		if h.androidMP4Profile(r,q,a,streams) != &profile { t.Fatal("overrode caller preference") }
	}
	for _, i := range []int{0,3,21,36} {
		b := a
		b.Streams = slices.Clone(a.Streams)
		b.Streams[i].AttachedPicture = !b.Streams[i].AttachedPicture
		if nativeAndroidMP4Text(r,req,b,playback.MediaStreams(b,nil,"en")) { t.Fatalf("unverified image/video at %d",i) }
	}
	for _, entry := range []string{"fmp4","mkv"} {
		q := profile
		q.DirectPlayProfiles = slices.Clone(profile.DirectPlayProfiles)
		for i := range q.DirectPlayProfiles {
			if q.DirectPlayProfiles[i].Container==entry { q.DirectPlayProfiles[i].AudioCodec="aac" }
		}
		if h.androidMP4Profile(r, playbackInfoRequest{DeviceProfile:&q}, a, streams)!=&q { t.Fatal("missing E-AC-3 support",entry) }
	}
}

func TestAndroidCoveredMP4PlaybackInfo(t *testing.T) {
	file := os.Getenv("VIVOAPK_SYNTHETIC_TX3G")
	p, token := androidSubtitleMovie(t, file)
	a := androidCoveredMP4()
	if file != "" {
		raw, err := exec.CommandContext(t.Context(), "ffprobe", "-v", "error", "-show_format", "-show_streams", "-of", "json", file).Output()
		if err != nil { t.Fatal(err) }
		a, err = media.Parse(raw)
		if err != nil { t.Fatal(err) }
		a.Remote = true
	}
	id := p.versions[0].ID
	data, err := json.Marshal(a)
	if err != nil { t.Fatal(err) }
	if _, err := p.pool.Exec(t.Context(), "INSERT INTO media_analyses(version_id,analysis) VALUES ($1,$2)",id,data); err != nil { t.Fatal(err) }
	if _, err := p.pool.Exec(t.Context(), "INSERT INTO media_subtitle_index(version_id,located,awaiting) VALUES ($1,'{34}','{21,22}')",id); err != nil { t.Fatal(err) }
	if _, err := p.pool.Exec(t.Context(), "INSERT INTO media_subtitles(version_id,extracted) VALUES ($1,$2)",id,
		`{"covered":[[0,8000]],"tracks":{"21":[{"s":1000,"e":2500,"t":"Partial"}]}}`); err != nil { t.Fatal(err) }
	for _, index := range []int{21,22,-1,34,21} {
		body := map[string]any{"DeviceProfile":deviceProfile(t,"jellyfin-android-2.7.3-integrated"),
			"MediaSourceId":id.String(),"MaxStreamingBitrate":120000000,"AudioStreamIndex":2,"SubtitleStreamIndex":index}
		status, raw := p.call(http.MethodPost,"/Items/"+p.movie+"/PlaybackInfo",androidHeader(token),body)
		var answer playbackInfoResponse
		if status!=200 || json.Unmarshal(raw,&answer)!=nil || len(answer.MediaSources)==0 { t.Fatalf("playback status %d",status) }
		m := answer.MediaSources[0]
		if !m.SupportsDirectPlay || m.Protocol!="File" || len(m.MediaStreams)!=37 ||
			m.DefaultAudioStreamIndex==nil || *m.DefaultAudioStreamIndex!=2 ||
			m.DefaultSubtitleStreamIndex==nil || *m.DefaultSubtitleStreamIndex!=index {
			t.Fatalf("selection %d direct=%v protocol=%s tracks=%d",index,m.SupportsDirectPlay,m.Protocol,len(m.MediaStreams))
		}
		if file != "" && index == 22 {
			want, err := os.ReadFile(file)
			if err != nil { t.Fatal(err) }
			playsAsFile(t, p.url, p.movie, authorized(androidHeader(token)), answer, want)
			t.Log("MP4_EAC3_TX3G_FILE_AND_RANGE_EXACT")
		}
		for i := 6; i <= 35; i++ {
			track := m.MediaStreams[i]
			if track.Index!=i || track.Codec!="mov_text" || track.DeliveryMethod!="Embed" || track.DeliveryUrl!="" {
				t.Fatalf("selection %d changed track %d to %s/%s",index,i,track.Codec,track.DeliveryMethod)
			}
		}
	}
}
