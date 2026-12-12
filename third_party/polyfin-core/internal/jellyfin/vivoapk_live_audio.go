package jellyfin

import (
	"strconv"
	"strings"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/playback"
)

// Select an actual HLS profile supplied by the device and narrow it to
// AAC stereo. This uses the native HLS remux, signed session and physical
// connection quota. Do not change the supplied profile or encode video
// merely to repair audio; clients that cannot take this path stay on
// the normal native decision.
func commercialLiveAudioDecision(profile *playback.DeviceProfile, source playback.MediaSource, options playback.Options, usual playback.Decision, allowed accounts.Conversions) (playback.Decision,bool) {
	if profile==nil || usual.AudioStreamIndex<0 {return usual,false}
	var track *playback.MediaStream
	for i:=range source.Streams {
		if source.Streams[i].Type=="Audio" && source.Streams[i].Index==usual.AudioStreamIndex {track=&source.Streams[i];break}
	}
	if track==nil {return usual,false}
	narrowed:=*profile
	narrowed.TranscodingProfiles=nil
	for _,p:=range profile.TranscodingProfiles {
		if !strings.EqualFold(p.Type,"Video") || !strings.EqualFold(p.Protocol,"hls") ||
			!strings.EqualFold(p.Context,"Streaming") || !playback.StreamCarries(&p,"aac") {continue}
		p.AudioCodec="aac"
		if n,err:=strconv.Atoi(p.MaxAudioChannels);err!=nil || n<=0 || n>2 {p.MaxAudioChannels="2"}
		narrowed.TranscodingProfiles=append(narrowed.TranscodingProfiles,p)
	}
	if len(narrowed.TranscodingProfiles)==0 {return usual,false}
	options.EnableDirectPlay,options.DirectPlayOff,options.EnableDirectStream=false,false,false
	options.AudioStreamIndex=new(usual.AudioStreamIndex)
	// AAC may be copied when compatible. AC-3 and other codecs are
	// converted by the existing Polyfin audio decision; video stays intact.
	candidate:=playback.Decide(&narrowed,source,options)
	if !candidate.HLS || candidate.Video!=nil || candidate.AudioStreamIndex!=usual.AudioStreamIndex || !permitted(allowed,candidate) {
		return usual,false
	}
	return candidate,true
}
