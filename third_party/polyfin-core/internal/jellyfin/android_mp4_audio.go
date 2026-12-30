package jellyfin

import (
	"net/http"
	"slices"
	"strings"

	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
)

// androidMP4Profile narrows a profile inconsistency in the 2.7.3 integrated
// player. Its MP4 list lacks E-AC-3 even when the same player lists it for
// fMP4 and Matroska. Media3's Mp4Extractor reads ec-3 and tx3g together.
// A remux loses embedded subtitle groups and can only offer tracks already
// extractable in full. Keep the original decision engine and all its limits.
// This is a private copy for this version only. Never change a saved profile
// or the Android retry with EnableDirectPlay=false.
func (h *Handler) androidMP4Profile(r *http.Request, request playbackInfoRequest, analysis media.Analysis, streams []playback.MediaStream) *playback.DeviceProfile {
	profile := request.DeviceProfile
	if profile == nil || request.directPlayOff || request.convertSound || request.progressive ||
		(request.EnableDirectPlay != nil && !*request.EnableDirectPlay) ||
		(request.AllowAudioStreamCopy != nil && !*request.AllowAudioStreamCopy) ||
		(request.AllowVideoStreamCopy != nil && !*request.AllowVideoStreamCopy) ||
		h.SubscriptionUser == nil || !h.SubscriptionUser(request.viewer) ||
		!nativeAndroidMP4Text(r, request, analysis, streams) {
		return profile
	}
	audio := 0
	for _, track := range analysis.Streams {
		switch track.Type {
		case "video":
			if !track.AttachedPicture && (track.Codec != "h264" || track.CodecTag != "avc1") {
				return profile
			}
		case "audio":
			if track.Codec != "eac3" || track.CodecTag != "ec-3" {
				return profile
			}
			audio++
		}
	}
	if audio == 0 {
		return profile
	}
	mp4, fragmented, mkv := -1, false, false
	for i, entry := range profile.DirectPlayProfiles {
		if entry.Type != "Video" || !slices.Contains(strings.Split(entry.VideoCodec, ","), "h264") {
			continue
		}
		codecs := strings.Split(entry.AudioCodec, ",")
		hasEAC3 := slices.Contains(codecs, "eac3")
		switch entry.Container {
		case "mp4":
			if hasEAC3 || mp4 >= 0 || !slices.Contains(codecs, "ac3") {
				return profile
			}
			mp4 = i
		case "fmp4":
			fragmented = hasEAC3
		case "mkv":
			mkv = hasEAC3
		}
	}
	if mp4 < 0 || !fragmented || !mkv {
		return profile
	}
	local := *profile
	local.DirectPlayProfiles = slices.Clone(profile.DirectPlayProfiles)
	local.DirectPlayProfiles[mp4].AudioCodec += ",eac3"
	return &local
}
