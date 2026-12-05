package jellyfin

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
)

// infuseHeader is the Authorization header of Infuse 8.5.11 under client,
// Infuse-Direct in its Direct Mode, as it sent it.
func infuseHeader(client, token string) string {
	header := `MediaBrowser Client="` + client + `", Device="iPhone", DeviceId="infuse-iphone", Version="8.5.11"`
	if token != "" {
		header += `, Token="` + token + `"`
	}
	return header
}

// infuseAsk posts Infuse's PlaybackInfo body (8.5.11) for item, with its
// credentials in the header named, at bitrate, 200000000 at its Original
// quality, mediaSourceID the version asked, the title's own identifier
// as Infuse sends it.
func (p playbackSetup) infuseAsk(t *testing.T, header, credentials, item, mediaSourceID string, bitrate int64) playbackAnswer {
	t.Helper()
	body, _ := json.Marshal(map[string]any{
		"MediaSourceId": mediaSourceID, "UserId": p.user.ID.String(), "IsPlayback": true, "MaxStreamingBitrate": bitrate,
		"AutoOpenLiveStream": true, "DeviceProfile": p.profile(t, "infuse-direct"), "EnableDirectPlay": true, "DirectPlayProtocols": []string{"Http"}})
	request, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, p.url+"/Items/"+item+"/PlaybackInfo?userId="+p.user.ID.String(),
		bytes.NewReader(body))
	request.Header.Set(header, credentials)
	request.Header.Set("Content-Type", "application/json")
	response, err := testClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	data, _ := io.ReadAll(response.Body)
	var answer playbackAnswer
	if err := json.Unmarshal(data, &answer); response.StatusCode != http.StatusOK || err != nil {
		t.Fatalf("PlaybackInfo: %d %s", response.StatusCode, data)
	}
	return answer
}

// answerShape is what an answer tells: the version, how it plays if not
// as it is, whether it does, and each subtitle's delivery.
func answerShape(answer playbackAnswer) string {
	if len(answer.MediaSources) == 0 {
		return "none: " + answer.ErrorCode
	}
	s := answer.MediaSources[0]
	target, _, _ := strings.Cut(s.TranscodingUrl, "?")
	described := s.Id + " " + target
	if s.SupportsDirectPlay {
		described += " direct"
	}
	for _, stream := range s.MediaStreams {
		if stream.Type == "Subtitle" {
			described += " " + stream.DeliveryMethod
		}
	}
	return described
}

// Infuse in its Direct Mode and its Library Mode plays a version's file as
// it is, at its Original quality, whatever PlaybackInfo answers, and shows
// the file's own subtitle tracks. Its PlaybackInfo, as it sent it, is
// answered so in both modes: direct play, each embedded track Embed, the
// subtitle file beside the version External, no subtitle track read into
// the source cache, no encoding started ahead; its details, opened once
// its profile is known, start no play early and name the versions as
// played directly. The app is the one the request's own header names,
// Authorization or X-Emby-Authorization, whatever its token signed in as,
// and the log names it. Another app sending the same profile gets what it
// got before, an HLS play; so does Infuse at a lower quality in either
// mode, its downloads, and a user above their bitrate limit or quality
// group, or who has their sound converted.
func TestInfuseDirectPlaysTheFileWithItsSubtitlesEmbedded(t *testing.T) {
	t.Parallel()
	p := playing(t)
	p.warnings.all.Store(true)
	analysis := media.Analysis{Format: "matroska,webm", Duration: 15 * time.Second, Size: 12_000_000, Bitrate: 6_400_000, Remote: true,
		Streams: []media.Stream{
			{Index: 0, Type: "video", Codec: "h264", Profile: "High", Level: 40, Width: 1920, Height: 1080, FrameRate: 24, AverageRate: 24,
				PixelFormat: "yuv420p", BitDepth: 8},
			{Index: 1, Type: "audio", Codec: "eac3", Default: true, Channels: 6, SampleRate: 48000, ChannelLayout: "5.1(side)", Bitrate: 640_000},
			{Index: 2, Type: "subtitle", Codec: "ass", Language: "fra", Title: "FR Forced", Forced: true, Default: true},
			{Index: 3, Type: "subtitle", Codec: "subrip", Language: "fra", Title: "FR Full"},
			{Index: 4, Type: "subtitle", Codec: "hdmv_pgs_subtitle", Language: "eng"},
		}}
	p.storeAnalysis(t, p.versions[0], analysis)
	p.keyframed(t, p.versions[0])
	// The index of the version located no track yet, its SRT track awaiting
	// a fill: a play taking it as a file has the version's tracks read.
	if _, err := p.pool.Exec(t.Context(), "INSERT INTO media_subtitle_index (version_id, located, awaiting) VALUES ($1, '{}', '{3}')",
		p.versions[0].ID); err != nil {
		t.Fatal(err)
	}
	p.setting(t, func(settings *accounts.Settings) { settings.PrepareAhead, settings.NameHowVersionsPlay = true, true })
	const (
		original      = 200_000_000
		queued        = "Subtitle tracks of a version are to be read into the source cache while nothing plays"
		startedAhead  = "Started an encoding ahead of its play"
		startedEarly  = "Started a play early"
		playsAsItIs   = "A version plays as it is"
		authorization = "Authorization"
	)
	// device is Infuse's header under client on the device named, whose
	// sign-in keeps the other devices'.
	device := func(name, client, token string) string {
		return strings.Replace(infuseHeader(client, token), `DeviceId="infuse-iphone"`, `DeviceId="infuse-`+name+`"`, 1)
	}
	// Each mode on a device signed in under the other client name: the
	// header of each request tells the app.
	infuse := map[string]string{}
	for _, mode := range []struct{ device, client, signedIn string }{
		{"iphone", "Infuse-Direct", "Infuse-Library"},
		{"ipad", "Infuse-Library", "Infuse-Direct"},
	} {
		header := device(mode.device, mode.client, p.signInAs(t, "member", device(mode.device, mode.signedIn, "")))
		infuse[mode.client] = header

		// Infuse tells its profile playing another title, then opens the
		// movie.
		p.infuseAsk(t, authorization, header, p.remote, p.remote, original)
		var details BaseItemDto
		status, body := p.call(http.MethodGet, "/Users/"+p.user.ID.String()+"/Items/"+p.movie, header, nil)
		if err := json.Unmarshal(body, &details); status != http.StatusOK || err != nil || details.MediaSources == nil {
			t.Fatalf("%s details: %d %s", mode.client, status, body)
		}
		for _, source := range *details.MediaSources {
			if !strings.HasSuffix(source.Name, "(direct play)") {
				t.Errorf("%s: version named %q in details, want it played directly", mode.client, source.Name)
			}
		}
		time.Sleep(300 * time.Millisecond)
		if slices.Contains(p.warnings.logged(), startedEarly) {
			t.Errorf("%s's details started a play early", mode.client)
		}

		answer := p.infuseAsk(t, authorization, header, p.movie, p.movie, original)
		if len(answer.MediaSources) != 1 {
			t.Fatalf("%s: %+v", mode.client, answer)
		}
		source := answer.MediaSources[0]
		if source.Id != p.movie || !source.SupportsDirectPlay || !source.SupportsDirectStream || source.TranscodingUrl != "" || source.Container != "mkv" ||
			!strings.HasSuffix(source.Name, "(direct play)") {
			t.Errorf("%s's version %s %q: direct play %v, direct stream %v, container %s, %s", mode.client, source.Id, source.Name,
				source.SupportsDirectPlay, source.SupportsDirectStream, source.Container, source.TranscodingUrl)
		}
		embedded := 0
		for _, stream := range source.MediaStreams {
			switch {
			case stream.Type != "Subtitle":
			case stream.IsExternal:
				if stream.DeliveryMethod != "External" || stream.DeliveryUrl == "" {
					t.Errorf("%s: subtitle file %d: %s %s", mode.client, stream.Index, stream.DeliveryMethod, stream.DeliveryUrl)
				}
			default:
				embedded++
				if stream.DeliveryMethod != "Embed" || stream.DeliveryUrl != "" {
					t.Errorf("%s: embedded track %d (%s): %s %s", mode.client, stream.Index, stream.Codec, stream.DeliveryMethod, stream.DeliveryUrl)
				}
			}
		}
		if embedded != 3 {
			t.Errorf("%s: embedded tracks: %d, want 3: %+v", mode.client, embedded, source.MediaStreams)
		}
		// The log names the app the decision went by, not the one the
		// token signed in as.
		if got := p.warnings.attrsOf(playsAsItIs); len(got) == 0 || got[len(got)-1]["app"] != mode.client {
			t.Errorf("%s: logged %v, want app %s", mode.client, got, mode.client)
		}
		time.Sleep(300 * time.Millisecond)
		if logged := p.warnings.logged(); slices.Contains(logged, queued) || slices.Contains(logged, startedAhead) || slices.Contains(logged, startedEarly) {
			t.Errorf("%s's play read subtitle tracks or started an encoding: %v", mode.client, logged)
		}
		if running := p.handler.Playback.Encodings(); len(running) != 0 {
			t.Errorf("%s: encodings: %+v", mode.client, running)
		}
		// Its credentials in X-Emby-Authorization, as Firecore documents
		// them, which the legacy headers setting accepts, tell the same app.
		p.setting(t, func(settings *accounts.Settings) { settings.LegacyAuthorization = true })
		if got, want := answerShape(p.infuseAsk(t, "X-Emby-Authorization", header, p.movie, p.movie, original)), answerShape(answer); got != want {
			t.Errorf("%s with X-Emby-Authorization: %s, want %s", mode.client, got, want)
		}
	}

	// Another app with Infuse's profile plays over HLS, as before; so does
	// Infuse at a lower quality than Original in either mode, even above
	// the version's bitrate, and its downloads, whatever their token
	// signed in as.
	version := p.versions[0].ID.String()
	other := answerShape(p.infuseAsk(t, authorization, app("tv", p.token), p.movie, version, original))
	if !strings.Contains(other, "/master.m3u8") || strings.Contains(other, "direct") || strings.Contains(other, "Embed") {
		t.Errorf("another app: %s", other)
	}
	downloads := device("mac", "Infuse-Download", p.signInAs(t, "member", device("mac", "Infuse-Direct", "")))
	for name, got := range map[string]string{
		"Infuse at 20 Mb/s":                 answerShape(p.infuseAsk(t, authorization, infuse["Infuse-Direct"], p.movie, version, 20_000_000)),
		"Infuse in Library Mode at 20 Mb/s": answerShape(p.infuseAsk(t, authorization, infuse["Infuse-Library"], p.movie, version, 20_000_000)),
		"Infuse's downloads":                answerShape(p.infuseAsk(t, authorization, downloads, p.movie, version, original)),
	} {
		if got != other {
			t.Errorf("%s: %s, want %s as another app", name, got, other)
		}
	}

	// Limits decide Infuse's play as another app's: converted down to the
	// bitrate limit, or with the sound converted; a version taller than
	// the quality group is not offered. Converting the video down needs
	// FFmpeg's encoders: a run without FFmpeg, as the macOS job is, has
	// none, and every app is then told no stream plays.
	converted := "/master.m3u8"
	if os.Getenv("POLYFIN_TEST_FFMPEG") == "" {
		converted = "none: NoCompatibleStream"
	}
	for _, limit := range []struct {
		name, want string
		change     func(*accounts.UserChanges)
	}{
		{"above the user's bitrate limit", converted, func(c *accounts.UserChanges) { c.MaxBitrate = new(2_000_000) }},
		{"above the user's quality group", "none: NoCompatibleStream", func(c *accounts.UserChanges) { c.MaxBitrate, c.QualityGroup = new(0), new(720) }},
		{"sound converted", "/master.m3u8", func(c *accounts.UserChanges) { c.QualityGroup, c.ConvertSound = new(0), new(true) }},
	} {
		p.limit(t, p.user, limit.change)
		usual := answerShape(p.infuseAsk(t, authorization, app("tv", p.token), p.movie, version, original))
		for client, header := range infuse {
			limited := answerShape(p.infuseAsk(t, authorization, header, p.movie, version, original))
			if limited != usual || !strings.Contains(limited, limit.want) || strings.Contains(limited, "direct") {
				t.Errorf("%s: %s %s, another app %s", limit.name, client, limited, usual)
			}
		}
	}
}

// A picture subtitle file beside a local file, which the user's
// preferences pick, is one Infuse's profile takes neither embedded nor as
// a file: it is left out, and Infuse plays the file as it is, rather than
// over HLS with the subtitle burned in. Another app with the same profile
// gets the subtitle picked.
func TestInfuseDirectLeavesOutAPictureSubtitleFile(t *testing.T) {
	t.Parallel()
	file, err := os.ReadFile(filepath.Join("..", "container", "testdata", "forced.mkv"))
	if err != nil {
		t.Fatal(err)
	}
	p, _, local := localPictureFiles(t, "ffprobe-not-installed", file)
	p.analyzed(t, localVersion(t, p, local), "h264-aac-mp4")
	p.keyframed(t, localVersion(t, p, local))
	if status := p.configure(t, "/Users/Configuration", p.token, map[string]any{"SubtitleLanguagePreference": "eng", "SubtitleMode": "Always"}); status != http.StatusNoContent {
		t.Fatalf("subtitle preferences: %d", status)
	}
	picture := func(answer playbackAnswer) bool {
		s := answer.MediaSources[0]
		if s.DefaultSubtitleStreamIndex == nil {
			return false
		}
		i := slices.IndexFunc(s.MediaStreams, func(stream playback.MediaStream) bool { return stream.Index == *s.DefaultSubtitleStreamIndex })
		return i >= 0 && s.MediaStreams[i].IsExternal && !s.MediaStreams[i].IsTextSubtitleStream
	}
	other := p.infuseAsk(t, "Authorization", app("tv", p.token), p.movie, local.Id, 200_000_000)
	if len(other.MediaSources) != 1 || !picture(other) {
		t.Fatalf("another app: %+v", other)
	}
	token := p.signInAs(t, "member", infuseHeader("Infuse-Direct", ""))
	answer := p.infuseAsk(t, "Authorization", infuseHeader("Infuse-Direct", token), p.movie, local.Id, 200_000_000)
	if len(answer.MediaSources) != 1 {
		t.Fatalf("Infuse: %+v", answer)
	}
	if source := answer.MediaSources[0]; !source.SupportsDirectPlay || source.TranscodingUrl != "" || picture(answer) {
		t.Errorf("Infuse: direct play %v, subtitle %v, %s", source.SupportsDirectPlay, source.DefaultSubtitleStreamIndex, source.TranscodingUrl)
	}
}
