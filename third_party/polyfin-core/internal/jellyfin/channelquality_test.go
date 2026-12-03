package jellyfin

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/stremio"
)

// streamsAddon serves a live TV catalog of channels, each with the
// streams given, in that order, by the channel's name; every stream
// answers the same live playlist.
func streamsAddon(t *testing.T, channels map[string][]stremio.Stream) string {
	t.Helper()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.EscapedPath()
		var metas []stremio.Meta
		for name := range channels {
			metas = append(metas, stremio.Meta{ID: "tv:" + strings.ToLower(name), Type: "tv", Name: name})
		}
		switch {
		case path == "/manifest.json":
			_ = json.NewEncoder(w).Encode(stremio.Manifest{ID: "streams", Name: "Streams", Version: "1", Types: []string{"tv"},
				Resources: []stremio.Resource{{Name: "catalog"}, {Name: "stream"}},
				Catalogs:  []stremio.Catalog{{Type: "tv", ID: "channels", Name: "Channels"}}})
		case path == "/catalog/tv/channels.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"metas": metas})
		case strings.HasPrefix(path, "/stream/tv/"):
			id, _ := url.PathUnescape(strings.TrimSuffix(strings.TrimPrefix(path, "/stream/tv/"), ".json"))
			for name, streams := range channels {
				if id == "tv:"+strings.ToLower(name) {
					listed := make([]stremio.Stream, len(streams))
					for i, stream := range streams {
						listed[i] = stream
						listed[i].URL = server.URL + stream.URL
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"streams": listed})
					return
				}
			}
			http.NotFound(w, r)
		case strings.HasPrefix(path, "/live/"):
			// The playlist names its stream, as a comment players skip.
			_, _ = io.WriteString(w, "#EXTM3U\n#EXT-X-TARGETDURATION:2\n#EXT-X-MEDIA-SEQUENCE:7\n#EXTINF:2,\nseg7.ts\n# "+path+"\n")
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL + "/manifest.json"
}

// channelIDs lists the channels by name, with the streams of each.
func channelIDs(t *testing.T, s testServer, user accounts.User, token string) (map[string]string, map[string][]library.Version) {
	t.Helper()
	var channels QueryResult
	if status := s.get(t, "/LiveTv/Channels", token, &channels); status != http.StatusOK {
		t.Fatalf("channels: %d", status)
	}
	ids, versions := map[string]string{}, map[string][]library.Version{}
	for _, channel := range channels.Items {
		ids[channel.Name] = channel.Id
		id, _ := accounts.ParseID(channel.Id)
		listed, err := s.library.Versions(t.Context(), user, id)
		if err != nil {
			t.Fatal(err)
		}
		versions[channel.Name] = listed
	}
	return ids, versions
}

// playChannel asks PlaybackInfo of a channel for the test app on device,
// naming the stream source when it is not empty, and returns its one
// source and its play session.
func playChannel(t *testing.T, s testServer, device, token, channel, source string) (MediaSourceInfo, string) {
	t.Helper()
	profile, err := os.ReadFile(filepath.Join(playbackFixtures, "profiles", "jellyfin-web-chrome.json"))
	if err != nil {
		t.Fatal(err)
	}
	request := map[string]any{"DeviceProfile": json.RawMessage(profile), "IsPlayback": true, "AutoOpenLiveStream": true}
	if source != "" {
		request["MediaSourceId"] = source
	}
	status, body := s.call(http.MethodPost, "/Items/"+channel+"/PlaybackInfo", app(device, token), request)
	var info playbackInfoResponse
	if status != http.StatusOK || json.Unmarshal(body, &info) != nil || len(info.MediaSources) != 1 {
		t.Fatalf("PlaybackInfo of a channel: %d %s", status, body)
	}
	return info.MediaSources[0], info.PlaySessionId
}

// A channel whose addon gives several streams plays the tallest first: by
// the height of its video once analyzed, else by its labels. The stream
// tried first stands for the channel, and a stream named by its own
// identifier still plays; a quality group keeps to the streams that fit.
func TestAChannelPlaysItsTallestStreamFirst(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	member := s.user("member", nil)
	token := s.signIn("member", "tv")
	if _, err := s.addons.Install(t.Context(), addons.Shared(), streamsAddon(t, map[string][]stremio.Stream{
		"Duo":  {{Name: "TV", Title: "Duo 720p", URL: "/live/duo-720.m3u8"}, {Name: "TV", Title: "Duo 1080p", URL: "/live/duo-1080.m3u8"}},
		"Solo": {{Name: "TV", Title: "Solo FHD", URL: "/live/solo-a.m3u8"}, {Name: "TV", Title: "Solo SD", URL: "/live/solo-b.m3u8"}},
		"Tall": {{Name: "TV", Title: "Tall 1080p", URL: "/live/tall-1080.m3u8"}, {Name: "TV", Title: "Tall 2160p", URL: "/live/tall-2160.m3u8"}},
	}), false); err != nil {
		t.Fatal(err)
	}
	ids, versions := channelIDs(t, s, member, token)
	duo, solo := versions["Duo"], versions["Solo"]
	if len(duo) != 2 || duo[0].Height != 720 || duo[1].Height != 1080 || len(solo) != 2 {
		t.Fatalf("streams in the addon's order: %+v %+v", duo, solo)
	}
	analyze(t, s, duo[0], 720)
	analyze(t, s, duo[1], 1080)
	// Labelled FHD, analyzed 576p; labelled SD, analyzed 1080p.
	analyze(t, s, solo[0], 576)
	analyze(t, s, solo[1], 1080)

	source, _ := playChannel(t, s, "tv", token, ids["Duo"], "")
	if source.ETag != duo[1].ID.String() || source.Id != ids["Duo"] {
		t.Errorf("Duo played %s as %s, want its 1080p stream %s as the channel %s", source.ETag, source.Id, duo[1].ID, ids["Duo"])
	}
	// The channel's own identifier at the stream route names the stream
	// PlaybackInfo listed under it: for the device it chose it for, and for
	// another, the first a start tries.
	for device, token := range map[string]string{"tv": token, "box": s.signIn("member", "box")} {
		status, body := s.call(http.MethodGet, "/Videos/"+ids["Duo"]+"/stream?static=true&mediaSourceId="+ids["Duo"], app(device, token), nil)
		if !strings.Contains(string(body), "duo-1080") {
			t.Errorf("the stream route on %s: %d %.300s, want the 1080p stream", device, status, body)
		}
	}
	if source, _ := playChannel(t, s, "tv", token, ids["Duo"], duo[0].ID.String()); source.ETag != duo[0].ID.String() {
		t.Errorf("the 720p stream named played %s", source.ETag)
	}
	// That device's last PlaybackInfo chose the 720p stream: the channel's
	// identifier at the stream route names it for the device.
	if status, body := s.call(http.MethodGet, "/Videos/"+ids["Duo"]+"/stream?static=true&mediaSourceId="+ids["Duo"], app("tv", token), nil); !strings.Contains(string(body), "duo-720") {
		t.Errorf("the stream route once the 720p stream was chosen: %d %.300s, want the 720p stream", status, body)
	}
	if source, _ := playChannel(t, s, "tv", token, ids["Solo"], ""); source.ETag != solo[1].ID.String() {
		t.Errorf("Solo played %s, want the stream analyzed 1080p %s", source.ETag, solo[1].ID)
	}
	height := 720
	smallUser := s.user("small", func(c *accounts.UserChanges) { c.QualityGroup = &height })
	small := s.signIn("small", "phone")
	if source, _ := playChannel(t, s, "phone", small, ids["Duo"], ""); source.ETag != duo[0].ID.String() {
		t.Errorf("the 720p group played %s, want %s", source.ETag, duo[0].ID)
	}
	// No stream fits the group: the closest plays, converted down, not the
	// tallest.
	if os.Getenv("POLYFIN_TEST_FFMPEG") == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set: Polyfin converts video with the encoders FFmpeg has")
	}
	s.permit(t, smallUser, true, true, false)
	tall := versions["Tall"]
	if len(tall) != 2 || tall[0].Height != 1080 {
		t.Fatalf("Tall's streams: %+v", tall)
	}
	analyze(t, s, tall[0], 1080)
	analyze(t, s, tall[1], 2160)
	if source, _ := playChannel(t, s, "phone", small, ids["Tall"], ""); source.ETag != tall[0].ID.String() {
		t.Errorf("the 720p group played %s, want the closest stream, 1080p %s", source.ETag, tall[0].ID)
	}
}

// A merged IPTV channel tries its streams in its line-up's order, best
// first by their names, whatever their analysis says.
func TestAMergedIPTVChannelKeepsItsStreamOrder(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	member := s.user("member", nil)
	token := s.signIn("member", "tv")
	merged := iptv.ChannelsMerged
	addon, err := s.iptv.Add(t.Context(), addons.Shared(), iptv.NewSource{Name: "Provider",
		Account: iptv.Account{Kind: addons.KindM3U, URL: lineupProvider(t)}, Options: &iptv.OptionsPatch{Channels: &merged}}, false)
	if err != nil {
		t.Fatal(err)
	}
	_, lineup, err := s.iptv.ListChannels(t.Context(), addons.Shared(), addon.ID, iptv.ChannelFilter{})
	if err != nil || len(lineup) == 0 {
		t.Fatalf("line-up: %+v %v", lineup, err)
	}
	zeb := lineup[0].ID
	versions, err := s.library.Versions(t.Context(), member, zeb)
	if err != nil || len(versions) != 3 {
		t.Fatalf("streams: %+v %v", versions, err)
	}
	// FHD fails; HD analyzed smaller than SD.
	analyze(t, s, versions[1], 480)
	analyze(t, s, versions[2], 1080)
	if source, _ := playChannel(t, s, "tv", token, zeb.String(), ""); source.ETag != versions[1].ID.String() {
		t.Errorf("played %s, want the HD stream %s, next in the line-up", source.ETag, versions[1].ID)
	}
}

// The web player's badges for a channel whose stream is an HLS master
// playlist tell the variant a live encoding reads, its tallest, whichever
// the playlist lists first. A play reported with the channel as its source
// and no play session, as jellyfin-web reports a stream it plays as it
// is, gets them from the stream its PlaybackInfo chose.
func TestAChannelsBadgesTellTheVariantPlayed(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	member := s.user("member", nil)
	token := s.signIn("member", "tv")
	if _, err := s.addons.Install(t.Context(), addons.Shared(), streamsAddon(t, map[string][]stremio.Stream{
		"Master": {{Name: "TV", Title: "Master", URL: "/live/master.m3u8"}},
	}), false); err != nil {
		t.Fatal(err)
	}
	ids, versions := channelIDs(t, s, member, token)
	storeMaster(t, s, versions["Master"][0].ID, nil)

	badges := func(device, token string, report map[string]any) string {
		t.Helper()
		if status, body := s.call(http.MethodPost, "/Sessions/Playing", app(device, token), report); status != http.StatusNoContent {
			t.Fatalf("playback report: %d %s", status, body)
		}
		status, body := s.call(http.MethodGet, "/Polyfin/Playback/Badges", app(device, token), nil)
		var answer playingBadgesJSON
		if status != http.StatusOK || json.Unmarshal(body, &answer) != nil {
			t.Fatalf("playing badges: %d %s", status, body)
		}
		return badgeTexts(answer.Badges)
	}
	source, session := playChannel(t, s, "tv", token, ids["Master"], "")
	report := map[string]any{"ItemId": ids["Master"], "MediaSourceId": source.Id, "PlaySessionId": session, "PlayMethod": "Transcode"}
	if texts := badges("tv", token, report); !strings.HasPrefix(texts, "1080p ") {
		t.Errorf("badges while the channel plays: %q, want 1080p first", texts)
	}
	web := s.signIn("member", "web")
	playChannel(t, s, "web", web, ids["Master"], "")
	report = map[string]any{"ItemId": ids["Master"], "MediaSourceId": ids["Master"], "PlaySessionId": "", "PlayMethod": "DirectPlay"}
	if texts := badges("web", web, report); !strings.HasPrefix(texts, "1080p ") {
		t.Errorf("badges while the channel plays as it is, reported without a play session: %q, want 1080p first", texts)
	}
	// Short version names tell that variant too.
	s.setting(t, func(settings *accounts.Settings) { settings.VersionNames = "short" })
	master := versions["Master"][0].ID
	if names := s.handler.versionNames(t.Context(), library.Item{Kind: library.KindMovie}, versions["Master"]); !strings.HasPrefix(names[master], "1080p") {
		t.Errorf("short name: %q, want 1080p first", names[master])
	}
}

// A channel's master playlist whose 720p variant carries AAC and its 1080p
// one AC-3 5.1 keeps its direct play, decided on the track asked: the
// app's player picks a variant it decodes. Through FFmpeg, which reads the
// 1080p variant, its AC-3 is copied for an app that takes it, else
// converted for a user who may have audio converted; for one who may not,
// the 720p variant's AAC asked is copied.
func TestAChannelsAudioIsCheckedOnTheVariantRead(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	member := s.user("member", nil)
	token := s.signIn("member", "tv")
	if _, err := s.addons.Install(t.Context(), addons.Shared(), streamsAddon(t, map[string][]stremio.Stream{
		"Master": {{Name: "TV", Title: "Master", URL: "/live/master.m3u8"}},
	}), false); err != nil {
		t.Fatal(err)
	}
	ids, versions := channelIDs(t, s, member, token)
	storeMaster(t, s, versions["Master"][0].ID, func(audio *media.Stream) { audio.Codec, audio.Channels = "ac3", 6 })
	quiet := s.user("quiet", nil)
	s.permit(t, quiet, true, false, false)
	profile, err := os.ReadFile(filepath.Join(playbackFixtures, "profiles", "jellyfin-web-chrome.json"))
	if err != nil {
		t.Fatal(err)
	}
	// playlist asks PlaybackInfo for a play through FFmpeg, then the master
	// playlist of the live encoding it answers, at its URL as edit has it.
	playlist := func(device, token string, edit *strings.Replacer) string {
		t.Helper()
		request := map[string]any{"DeviceProfile": json.RawMessage(profile), "IsPlayback": true, "AutoOpenLiveStream": true,
			"EnableDirectPlay": false, "EnableDirectStream": false}
		status, body := s.call(http.MethodPost, "/Items/"+ids["Master"]+"/PlaybackInfo", app(device, token), request)
		var info playbackInfoResponse
		if status != http.StatusOK || json.Unmarshal(body, &info) != nil || len(info.MediaSources) != 1 || info.MediaSources[0].TranscodingUrl == "" {
			t.Fatalf("PlaybackInfo through FFmpeg on %s: %d %s", device, status, body)
		}
		status, body = s.call(http.MethodGet, edit.Replace(info.MediaSources[0].TranscodingUrl), app(device, token), nil)
		if status != http.StatusOK {
			t.Fatalf("master playlist on %s: %d %s", device, status, body)
		}
		return string(body)
	}
	for device, token := range map[string]string{"tv": token, "phone": s.signIn("quiet", "phone")} {
		if source, _ := playChannel(t, s, device, token, ids["Master"], ""); !source.SupportsDirectPlay || source.TranscodingUrl != "" {
			t.Errorf("as it is on %s: direct play %v, transcoding %q", device, source.SupportsDirectPlay, source.TranscodingUrl)
		}
		if got := playlist(device, token, strings.NewReplacer()); strings.Contains(got, "ac-3") || !strings.Contains(got, "mp4a.40.2") {
			t.Errorf("through FFmpeg on %s: %s, want AAC", device, got)
		}
	}
	takesAC3 := strings.NewReplacer("AudioCodec=aac", "AudioCodec=ac3%2Caac", "TranscodingMaxAudioChannels=2", "TranscodingMaxAudioChannels=6")
	if got := playlist("tv", token, takesAC3); !strings.Contains(got, "ac-3") {
		t.Errorf("through FFmpeg for an app that takes AC-3: %s, want the 1080p variant's AC-3", got)
	}
	// The same for a user who may not have audio converted: a copy needs
	// no conversion.
	if got := playlist("phone", s.signIn("quiet", "phone"), takesAC3); !strings.Contains(got, "ac-3") {
		t.Errorf("through FFmpeg for an app that takes AC-3, for a user who may not have audio converted: %s, want the 1080p variant's AC-3", got)
	}
}

// storeMaster keeps for version the analysis of a live HLS master playlist
// listing a 720p variant, then a 1080p one, each with its audio; tall,
// unless nil, changes the 1080p variant's.
func storeMaster(t *testing.T, s testServer, version accounts.ID, tall func(*media.Stream)) {
	t.Helper()
	probe, err := os.ReadFile(filepath.Join(playbackFixtures, "probes", "h264-aac-mp4.json"))
	if err != nil {
		t.Fatal(err)
	}
	analysis, err := media.Parse(probe)
	if err != nil {
		t.Fatal(err)
	}
	var video, audio media.Stream
	for _, stream := range analysis.Streams {
		switch stream.Type {
		case "video":
			video = stream
		case "audio":
			audio = stream
		}
	}
	variant := func(first int, width, height int, bandwidth int64) []media.Stream {
		v, a := video, audio
		v.Index, v.Width, v.Height, v.Variant = first, width, height, bandwidth
		a.Index, a.Variant = first+1, bandwidth
		return []media.Stream{v, a}
	}
	analysis.Streams = append(variant(0, 1280, 720, 2_890_800), variant(2, 1920, 1080, 5_640_800)...)
	if tall != nil {
		tall(&analysis.Streams[3])
	}
	analysis.Format, analysis.Duration, analysis.Remote = "hls", 0, true
	data, _ := json.Marshal(analysis)
	if _, err := s.pool.Exec(t.Context(), "INSERT INTO media_analyses (version_id, analysis) VALUES ($1, $2)", version, data); err != nil {
		t.Fatal(err)
	}
}
