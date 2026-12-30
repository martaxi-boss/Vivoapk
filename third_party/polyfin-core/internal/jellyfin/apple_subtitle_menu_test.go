package jellyfin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/playback"
)

func TestAppleNativeSubtitleMenu(t *testing.T) {
	h := &Handler{Options: Options{SubscriptionUser: func(accounts.User) bool { return true }}}
	a := androidCoveredMP4()
	source := playback.MediaSource{Container: playback.Container(a), Bitrate: a.Bitrate, Streams: playback.MediaStreams(a, nil, "en")}
	for _, fixture := range []string{"jellyfin-expo-native", "jellyfin-expo-native-fmp4"} {
		t.Run(fixture, func(t *testing.T) {
			var raw playback.DeviceProfile
			if err := json.Unmarshal(deviceProfile(t, fixture), &raw); err != nil {
				t.Fatal(err)
			}
			profile := iosNativeOverHLS(&raw)
			req := playbackInfoRequest{DeviceProfile: profile}
			r := httptest.NewRequest(http.MethodPost, "/PlaybackInfo", nil)
			r.Header.Set("Authorization", iosHeader("Jellyfin iOS", "fixture"))
			if !h.appleTextMenu(r, req) {
				t.Fatal("expected a native Apple menu")
			}
			r.Header.Set("Authorization", iosHeader("Jellyfin Web", "fixture"))
			if h.appleTextMenu(r, req) {
				t.Fatal("changed the web player")
			}
			for _, index := range []*int{nil, new(-1)} {
				opts := playback.Options{EnableDirectPlay: true, EnableDirectStream: true, SubtitleStreamIndex: index}
				direct := playback.Decide(profile, source, opts)
				menu, ok := appleMenuRemux(profile, source, opts, direct, a)
				if !ok || !direct.DirectPlay || !menu.HLS || menu.Audio != nil || menu.Video != nil ||
					menu.SubtitleStreamIndex != -1 || menu.AudioStreamIndex != 2 || menu.Subtitles[21].Method != "Hls" {
					t.Fatalf("menu=%t direct=%t audio=%d subtitle=%d HLS=%v", ok, direct.DirectPlay, menu.AudioStreamIndex, menu.SubtitleStreamIndex, menu.HLS)
				}
				disabled := opts
				disabled.EnableDirectStream = false
				if _, ok := appleMenuRemux(profile, source, disabled, direct, a); ok {
					t.Fatal("ignored disabled stream copy")
				}
				selected := direct
				selected.SubtitleStreamIndex = 22
				if _, ok := appleMenuRemux(profile, source, opts, selected, a); ok {
					t.Fatal("changed explicit selection")
				}
				plain := source
				plain.Streams = source.Streams[:6]
				if _, ok := appleMenuRemux(profile, plain, opts, direct, a); ok {
					t.Fatal("remuxed video without subtitles")
				}
			}
		})
	}
}
