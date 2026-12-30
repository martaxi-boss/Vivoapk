package jellyfin

import (
	"net/http"
	"strings"

	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
)

// AVPlayer builds its language menu from the HLS master at open time.
// "Off" must leave the renditions available but select none of them.
// A WebView, a download and a player without HLS WebVTT keep the native
// Polyfin decision. Swiftfin's file player keeps its own embedded tracks.
func (h *Handler) appleTextMenu(r *http.Request, request playbackInfoRequest) bool {
	profile := request.DeviceProfile
	if profile == nil || request.filePlayer || request.progressive ||
		h.SubscriptionUser == nil || !h.SubscriptionUser(request.viewer) {
		return false
	}
	if !iosNativePlayer(r, profile) && !strings.EqualFold(readCredentials(r, true).Client, "Swiftfin") {
		return false
	}
	for _, sub := range profile.SubtitleProfiles {
		if sub.Method == "Hls" && sub.Format == "vtt" && sub.Language == "" && sub.Container == "" {
			return true
		}
	}
	return false
}

// A copy-only HLS alternative can preserve the menu when the direct file
// would drop every text option. Do not select a track to manufacture this
// alternative, change the selected audio, transcode sound or video, or
// override an app that has disabled stream copy.
func appleMenuRemux(profile *playback.DeviceProfile, source playback.MediaSource, options playback.Options, direct playback.Decision, analysis media.Analysis) (playback.Decision, bool) {
	if !direct.DirectPlay || direct.SubtitleStreamIndex >= 0 || !options.EnableDirectStream ||
		options.Progressive || options.ConvertVideo || options.ConvertAudio || options.DirectPlayOff {
		return playback.Decision{}, false
	}
	files := subtitleFiles(source.Streams)
	text := false
	for _, stream := range source.Streams {
		if stream.Type != "Subtitle" || !stream.IsTextSubtitleStream {
			continue
		}
		method := direct.Subtitles[stream.Index].Method
		if method == "Embed" || method == "External" {
			return playback.Decision{}, false
		}
		if stream.IsExternal || playback.ExtractableSubtitle(analysis, stream.Index-files) {
			text = true
		}
	}
	if !text {
		return playback.Decision{}, false
	}
	options.EnableDirectPlay = false
	copy := playback.Decide(profile, source, options)
	if copy.HLS && copy.Video == nil && copy.Audio == nil && copy.AudioStreamIndex == direct.AudioStreamIndex &&
		copy.SubtitleStreamIndex == direct.SubtitleStreamIndex && hasHLSMenu(copy) {
		return copy, true
	}
	return playback.Decision{}, false
}

func hasHLSMenu(decision playback.Decision) bool {
	if decision.HLS && decision.SubtitleStreamIndex < 0 {
		for _, sub := range decision.Subtitles {
			if sub.Method == "Hls" {
				return true
			}
		}
	}
	return false
}
