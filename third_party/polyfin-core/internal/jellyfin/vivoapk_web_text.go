package jellyfin

import (
	"net/http"
	"strconv"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
	"github.com/moodiness/polyfin/internal/subtitles"
)

// Only our hosted Web player signals support for refreshing TrackEvents.
// This session cookie is a feature flag, never proof of identity. All
// requests still use the existing stream grant and per-user version check.
func (h *Handler) webTextWindows(r *http.Request, request playbackInfoRequest) bool {
	c, err := r.Cookie("__Host-VivoText")
	return err == nil && c.Value == "1" && request.DeviceProfile != nil &&
		!request.filePlayer && h.SubscriptionUser != nil &&
		h.SubscriptionUser(request.viewer)
}

func windowText(s playback.MediaStream, d playback.SubtitleDelivery) bool {
	return s.Type == "Subtitle" && !s.IsExternal && s.IsTextSubtitleStream &&
		(s.Codec == "subrip" || s.Codec == "mov_text") &&
		d.Method == "External" && d.Format == "vtt"
}

// A direct file has no live extraction. Only for a selected, unavailable
// Web track, try the same stream-copy path used for the native Apple menu.
// A failed plan or a different audio/video choice leaves direct play intact.
func (h *Handler) webTextRemux(r *http.Request, req playbackInfoRequest, version library.Version, a media.Analysis,
	src playback.MediaSource, options playback.Options, direct playback.Decision) playback.Decision {
	i := direct.SubtitleStreamIndex
	if !direct.DirectPlay || options.Progressive || i < 0 || !options.EnableDirectStream || options.DirectPlayOff ||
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
		options.EnableDirectPlay = false
		copy := playback.Decide(req.DeviceProfile, src, options)
		if copy.HLS && copy.Audio == nil && copy.Video == nil && copy.AudioStreamIndex == direct.AudioStreamIndex &&
			copy.SubtitleStreamIndex == i && windowText(s, copy.Subtitles[i]) {
			if plan, err := h.Playback.Plan(ctx, version); err == nil && !plan.Grid() {
				return copy
			}
		}
		break
	}
	return direct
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
	if len(candidates) == 0 {
		return
	}
	for i := range streams {
		s := &streams[i]
		if !candidates[s.Index] || s.DeliveryMethod != "Drop" {
			continue
		}
		url := h.subtitleURL(r, item, version, s.Index, "vtt")
		if callerFrom(r.Context()).Token == "" {
			continue
		}
		s.DeliveryMethod, s.DeliveryUrl = "External", url+"&vivoWindow=1"
		s.IsExternalUrl = new(false)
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
