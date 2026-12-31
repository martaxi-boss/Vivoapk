package jellyfin

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
	"github.com/moodiness/polyfin/internal/subtitles"
)

// A TV frame or a locally bundled Web client may not send the hosted
// page's first-party cookie. Only an updated consumer explicitly opts in
// on PlaybackInfo. Neither signal is authentication. The normal user,
// device, version and stream-grant checks still apply.
func tvTextRequest(r *http.Request) bool {
	values := r.URL.Query()["vivoText"]
	return r.Method == http.MethodPost && len(values) == 1 && values[0] == "tv1"
}

func (h *Handler) webTextWindows(r *http.Request, request playbackInfoRequest) bool {
	c, err := r.Cookie("__Host-VivoText")
	return (tvTextRequest(r) || (err == nil && c.Value == "1")) && request.DeviceProfile != nil &&
		!request.filePlayer && h.SubscriptionUser != nil &&
		h.SubscriptionUser(request.viewer)
}

func windowText(s playback.MediaStream, d playback.SubtitleDelivery) bool {
	return s.Type == "Subtitle" && !s.IsExternal && s.IsTextSubtitleStream &&
		(s.Codec == "subrip" || s.Codec == "mov_text") &&
		d.Method == "External" && d.Format == "vtt"
}

// A direct file has no live extraction. Only for a selected, unavailable
// Web track, try the native HLS decision. Keep the same sound track and
// original video. A TV can accept AAC 5.1 in MKV but only stereo in HLS.
// Allow only the audio adaptation the profile requires and the user may
// use. Never let a failed optional plan take away the playable file.
func (h *Handler) webTextRemux(r *http.Request, req playbackInfoRequest, version library.Version, a media.Analysis,
	src playback.MediaSource, options playback.Options, direct playback.Decision, allowed accounts.Conversions) playback.Decision {
	i := direct.SubtitleStreamIndex
	if !direct.DirectPlay || (options.Progressive && !tvTextRequest(r)) || i < 0 || !options.EnableDirectStream || options.DirectPlayOff ||
		options.ConvertAudio || options.ConvertVideo || !h.webTextWindows(r, req) {
		return direct
	}
	for _, s := range src.Streams {
		if s.Index != i || !windowText(s, direct.Subtitles[i]) {
			continue
		}
		index := i - subtitleFiles(src.Streams)
		ctx := r.Context()
		if !playback.ExtractableSubtitle(a, index) || h.Playback.SubtitlesExtracted(ctx, version.ID, a.Duration) ||
			h.Playback.SubtitlesLocated(ctx, version, a)[index] {
			return direct
		}
		// Progressive is a permission, not the selected delivery. The
		// optional TV route requires HLS and must never serve one file.
		options.Progressive = false
		options.EnableDirectPlay = false
		copy := playback.Decide(req.DeviceProfile, src, options)
		if compatibleTextStream(copy, direct, allowed, tvTextRequest(r)) &&
			windowText(s, copy.Subtitles[i]) && !unplayable(req, a, copy, allowed) {
			if plan, err := h.Playback.Plan(ctx, version); err == nil && !plan.Grid() {
				return copy
			}
		}
		break
	}
	return direct
}

func compatibleTextStream(next, direct playback.Decision, allowed accounts.Conversions, tv bool) bool {
	return next.HLS && !next.Progressive && next.Video == nil &&
		(next.Audio == nil || (tv && allowed.Audio)) && next.AudioStreamIndex == direct.AudioStreamIndex &&
		next.SubtitleStreamIndex == direct.SubtitleStreamIndex
}

// Remember only VTT deliveries originally negotiated as external. A remux
// extracts these tracks together with the video. A complete file, an
// embedded track and an HLS rendition always retain their original routes.
func (h *Handler) windowCandidates(r *http.Request, request playbackInfoRequest, d playback.Decision,
	streams []playback.MediaStream, a media.Analysis, streamed bool) map[int]bool {
	if !streamed || !d.HLS || d.Progressive || a.Duration <= 0 || !h.webTextWindows(r, request) {
		return nil
	}
	front := subtitleFiles(streams)
	out := make(map[int]bool)
	for _, s := range streams {
		if windowText(s, d.Subtitles[s.Index]) && playback.ExtractableSubtitle(a, s.Index-front) {
			out[s.Index] = true
		}
	}
	return out
}

func (h *Handler) offerWebWindows(r *http.Request, item, version accounts.ID, streams []playback.MediaStream, candidates map[int]bool) {
	tv := tvTextRequest(r)
	if len(candidates) == 0 && !tv {
		return
	}
	for i := range streams {
		s := &streams[i]
		if candidates[s.Index] && s.DeliveryMethod == "Drop" && callerFrom(r.Context()).Token != "" {
			address := h.subtitleURL(r, item, version, s.Index, "vtt")
			s.DeliveryMethod, s.DeliveryUrl = "External", address+"&vivoWindow=1"
			s.IsExternalUrl = new(false)
		}
		// A language badge is meaningful only on a delivered text track.
		// Leave external providers and other renderers' URLs unchanged.
		if tv && s.Type == "Subtitle" && s.DeliveryMethod == "External" &&
			strings.HasPrefix(s.DeliveryUrl, "/Videos/") && strings.Contains(s.DeliveryUrl, "/0/Stream.vtt?") {
			if lang := playback.LanguageTag(s.Language); lang != "" {
				s.DeliveryUrl += "&vivoLang=" + url.QueryEscape(lang)
			}
		}
	}
}

// Web 12.4 turns Stream.vtt into Stream.js and consumes TrackEvents.
// Only answer an explicit window request. Never pass a sparse extraction
// off as a full subtitle file. No seek, fetch, FFmpeg or additional hold.
func (h *Handler) webTextWindow(w http.ResponseWriter, r *http.Request, user accounts.User, version library.Version, index int, format string, start time.Duration) {
	q := r.URL.Query()
	ms, err := strconv.ParseInt(q.Get("vivoAt"), 10, 64)
	if err != nil || len(q["vivoAt"]) != 1 || ms < 0 || ms > (1<<63-1)/int64(time.Millisecond) ||
		q.Get("vivoWindow") != "1" || format != "js" || start != 0 || version.ID == (accounts.ID{}) ||
		h.SubscriptionUser == nil || !h.SubscriptionUser(user) {
		processingError(w, http.StatusNotFound)
		return
	}
	ctx := r.Context()
	at := time.Duration(ms) * time.Millisecond
	a, ok := h.Playback.Analyzed(ctx, version.ID)
	if !ok || at >= a.Duration || !playback.ExtractableSubtitle(a, index) {
		processingError(w, http.StatusNotFound)
		return
	}
	cues, ready := h.Playback.ExtractedWindow(ctx, version.ID, a.Duration, index, at)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Vivo-Ready", strconv.FormatBool(ready))
	w.Write(subtitles.TrackEvents(cues))
}
