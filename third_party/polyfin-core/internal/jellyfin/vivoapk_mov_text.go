package jellyfin

import (
	"net/http"
	"strings"

	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
)

// Correct the missing embedded TX3G capability of the verified integrated
// Android 2.7.3 player on compatible direct MP4 files. Its pinned Media3
// 1.8.0 BoxParser recognizes tx3g and DefaultSubtitleParserFactory uses
// Tx3gParser. TrackSelectionHelper selects embedded streams by their
// native position; announcing each as External instead makes QueueManager
// attach every sidecar even with subtitles disabled. Keep the existing
// external conversion for other versions/layouts, and native negotiation
// for other clients. Never change video/audio decisions or source bytes.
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
	// Only the audited app version and a native layout whose positions
	// are not shifted by cover pictures, data or unsupported subtitle
	// tracks use the embedded path. This needs no subtitle index, fill,
	// provider request or alternate media pipeline.
	if nativeAndroidMP4Text(r,request,analysis,streams) {
		if decision.Subtitles==nil {decision.Subtitles=map[int]playback.SubtitleDelivery{}}
		for _,stream:=range streams {
			if stream.Type=="Subtitle"&&!stream.IsExternal&&strings.EqualFold(stream.Codec,"mov_text") {
				decision.Subtitles[stream.Index]=playback.SubtitleDelivery{Method:"Embed",Format:stream.Codec}
			}
		}
		return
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

// nativeAndroidMP4Text limits the profile correction to the original
// Jellyfin 2.7.3 / Media3 1.8.0 implementation that was inspected.
// Android selects groups by embedded index. Do not guess positions for
// data, attachments, non-TX3G subtitles or noncontiguous tracks. A final
// attached PNG is a cover (EmbeddedImage), not a second video. It cannot
// shift the position of any preceding text group, even when ignored.
func nativeAndroidMP4Text(r *http.Request, request playbackInfoRequest, analysis media.Analysis, streams []playback.MediaStream) bool {
	if request.DeviceProfile==nil||request.DeviceProfile.Name!=androidApp||readCredentials(r,true).Version!="2.7.3"||analysis.Duration<=0 {return false}
	integrated,_:=integratedPlayer(r,request)
	if !integrated||!playback.MP4TimedText(analysis) {return false}
	video,text:=0,0
	for i,track:=range analysis.Streams {
		if track.Index != i { return false }
		if track.AttachedPicture {
			if i != len(analysis.Streams)-1 || text == 0 || track.Type != "video" || track.Codec != "png" {
				return false
			}
			continue
		}
		switch track.Type {
		case "video":
			if i != 0 { return false }
			video++
		case "audio":
			if text != 0 { return false }
		case "subtitle":
			if !strings.EqualFold(track.Codec,"mov_text")||!strings.EqualFold(track.CodecTag,"tx3g") {return false}
			text++
		default:
			return false
		}
	}
	embedded:=0
	for i,stream:=range streams {
		if stream.Index!=i {return false}
		if stream.IsExternal {continue}
		if embedded>=len(analysis.Streams) {return false}
		track:=analysis.Streams[embedded]
		kind := track.Type
		if track.AttachedPicture { kind = "EmbeddedImage" }
		if !strings.EqualFold(stream.Type, kind) || !strings.EqualFold(stream.Codec, track.Codec) { return false }
		embedded++
	}
	return video==1&&text>0&&embedded==len(analysis.Streams)
}

// A prepared SubRip file is selected by its stable external ID in the
// integrated player, even when Media3 groups differ from container order.
func (h *Handler) preferPreparedAndroidText(r *http.Request, request playbackInfoRequest, version library.Version, analysis media.Analysis, streams []playback.MediaStream, decision *playback.Decision) {
	if !decision.DirectPlay || h.SubscriptionUser == nil || !h.SubscriptionUser(request.viewer) {
		return
	}
	integrated, _ := integratedPlayer(r, request)
	if !integrated || readCredentials(r, true).Version != "2.7.3" {
		return
	}
	for _, profile := range request.DeviceProfile.SubtitleProfiles {
		if profile.Method != "External" || profile.Language != "" || profile.Container != "" ||
			(profile.Format != "srt" && profile.Format != "subrip") {
			continue
		}
		var ready map[int]bool
		offset := subtitleFiles(streams)
		for _, track := range streams {
			if track.Type != "Subtitle" || track.IsExternal ||
				(track.Codec != "subrip" && track.Codec != "mov_text") {
				continue
			}
			if ready == nil {
				ready = h.Playback.PreparedTextStreams(r.Context(), version.ID, analysis.Duration)
				if len(ready) == 0 { return }
			}
			if !ready[track.Index-offset] { continue }
			if decision.Subtitles == nil {
				decision.Subtitles = make(map[int]playback.SubtitleDelivery)
			}
			decision.Subtitles[track.Index] = playback.SubtitleDelivery{Method: "External", Format: "srt"}
		}
		return
	}
}
