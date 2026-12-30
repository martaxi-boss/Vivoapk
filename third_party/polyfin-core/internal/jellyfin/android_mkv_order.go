package jellyfin

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
)

// Matroska can store a PNG as an actual V_MS/VFW/FOURCC video. Media3
// groups that track ahead of text, whereas ffprobe lists it last. The
// integrated Android 2.7.3 player selects an embedded subtitle by counting
// the preceding embedded streams (JellyfinMediaSource.getEmbeddedStreamIndex).
// It also requires MediaStreams[stream.Index] to be the very same object.
//
// Restrict the projection to the verified layout. Do not infer it from
// languages, title, size, number of subtitles or duplicate default flags.
func trailingMKVVideo(a media.Analysis, streams []playback.MediaStream) bool {
	last := len(a.Streams) - 1
	if last < 3 || a.Format != "matroska,webm" || len(streams) != last+1 {
		return false
	}
	for i, t := range a.Streams {
		s := streams[i]
		if t.Index != i || t.AttachedPicture || s.Index != i || s.IsExternal ||
			!strings.EqualFold(s.Type, t.Type) || !strings.EqualFold(s.Codec, t.Codec) {
			return false
		}
		switch i {
		case 0:
			if t.Type != "video" || t.Codec != "h264" {
				return false
			}
		case 1:
			if t.Type != "audio" || t.Codec != "eac3" {
				return false
			}
		case last:
			if t.Type != "video" || t.Codec != "png" || t.CodecTag != "MPNG" {
				return false
			}
		default:
			if t.Type != "subtitle" || t.Codec != "subrip" {
				return false
			}
		}
	}
	return true
}

func (h *Handler) androidMKVPlayer(r *http.Request, request playbackInfoRequest, a media.Analysis, streams []playback.MediaStream) bool {
	if h.SubscriptionUser == nil || request.DeviceProfile == nil || request.DeviceProfile.Name != androidApp ||
		!trailingMKVVideo(a, streams) || !h.SubscriptionUser(request.viewer) {
		return false
	}
	integrated, _ := integratedPlayer(r, request)
	return integrated && readCredentials(r, true).Version == "2.7.3"
}

// Item details and playback reports lack a profile. Use the same device's
// last profile and current authorization header. A WebView or external
// player using the same account must keep its own stream order.
func (h *Handler) knownAndroidMKVPlayer(ctx context.Context, a media.Analysis, streams []playback.MediaStream) bool {
	c := callerFrom(ctx)
	if h.SubscriptionUser == nil || c.APIKey != nil || c.ClientVersion != "2.7.3" ||
		!strings.EqualFold(c.Client, androidApp) || !trailingMKVVideo(a, streams) || !h.SubscriptionUser(c.User) {
		return false
	}
	play, ok := h.devicePlayOf(ctx, c.Device.ID)
	return ok && play.profile != nil && play.profile.Name == androidApp
}

// Keep video 0 and audio 1 stable. Put the additional video immediately
// before text. Only change the client DTO after extraction, synchronization
// and URL generation have used the original container indexes.
func projectAndroidMKV(source *MediaSourceInfo) {
	streams := slices.Clone(source.MediaStreams)
	last := len(streams) - 1
	image := streams[last]
	copy(streams[3:], streams[2:last])
	streams[2] = image
	for i := 2; i <= last; i++ {
		streams[i].Index = i
	}
	source.MediaStreams = streams
	if n := source.DefaultSubtitleStreamIndex; n != nil && *n >= 2 && *n < last {
		source.DefaultSubtitleStreamIndex = new(*n + 1)
	}
}

// A named selection from the projected menu goes back to ffprobe order
// before the decision. Missing and explicitly disabled are different.
func (h *Handler) androidMKVChoice(r *http.Request, request playbackInfoRequest, a media.Analysis, streams []playback.MediaStream) playbackInfoRequest {
	idx := request.SubtitleStreamIndex
	if idx.set && idx.value >= 3 && idx.value < int64(len(streams)) && h.androidMKVPlayer(r, request, a, streams) {
		request.SubtitleStreamIndex.value--
	}
	return request
}
