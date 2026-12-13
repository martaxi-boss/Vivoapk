package jellyfin

import (
	"net/http"
	"strings"

	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
)

// Prefer the actual supported external text format only for the affected
// commercial integrated Android client. The original captured profile
// v2.7.3 does not advertise MOV_TEXT Embed and its external MIME mapping
// only recognizes SRT/WebVTT. Do not change any video/audio decision or
// the direct file bytes, or apply this override to other client profiles.
// The normal native deliverable/URL/authorization path remains in charge.
func (h *Handler) preferCommercialAndroidMP4Text(r *http.Request, request playbackInfoRequest, version library.Version, analysis media.Analysis, streams []playback.MediaStream, decision *playback.Decision) {
	if !decision.DirectPlay || h.SubscriptionUser==nil || !h.SubscriptionUser(request.viewer) || !playback.MP4TimedText(analysis) {
		return
	}
	integrated,_:=integratedPlayer(r,request)
	if !integrated {return}
	format:=""
	for _,p:=range request.DeviceProfile.SubtitleProfiles {
		if strings.EqualFold(p.Method,"Embed")&&strings.EqualFold(p.Format,"mov_text") {
			return // preserve a future client's explicit support
		}
		if strings.EqualFold(p.Method,"External")&&p.Language==""&&p.Container=="" {
			if strings.EqualFold(p.Format,"srt")||strings.EqualFold(p.Format,"subrip") {
				format="srt"
			}
		}
	}
	if format=="" {return}
	files:=subtitleFiles(streams)
	whole:=h.Playback.SubtitlesExtracted(r.Context(),version.ID,analysis.Duration)
	var located map[int]bool
	if !whole {located=h.Playback.SubtitlesLocated(r.Context(),version,analysis)}
	awaited:=false
	for _,stream:=range streams {
		if stream.Type!="Subtitle"||stream.IsExternal||!strings.EqualFold(stream.Codec,"mov_text") {continue}
		index:=stream.Index-files
		if !playback.ExtractableSubtitle(analysis,index) {continue}
		if whole||located[index] {
			if decision.Subtitles==nil {decision.Subtitles=map[int]playback.SubtitleDelivery{}}
			decision.Subtitles[stream.Index]=playback.SubtitleDelivery{Method:"External",Format:format}
		} else {
			// The native idle fill, if the index has awaiting tracks,
			// observes all its original byte/host/cache limits.
			awaited=true
		}
	}
	if awaited {h.Playback.FillSubtitles(version,analysis)}
}
