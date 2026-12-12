package jellyfin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
)

func TestVivoAPKCommercialTSAudioDecision(t *testing.T) {
	data,err:=os.ReadFile(filepath.Join(playbackFixtures,"profiles","jellyfin-web-chrome.json"))
	if err!=nil {t.Fatal(err)}
	var profile playback.DeviceProfile
	if err=json.Unmarshal(data,&profile);err!=nil {t.Fatal(err)}
	original,_:=json.Marshal(profile)
	for _,codec:=range []string{"aac","ac3"} {
		analysis:=media.Analysis{Format:"mpegts",Streams:[]media.Stream{
			{Index:0,Type:"video",Codec:"h264",Profile:"High",Level:31,Width:640,Height:360,FrameRate:25,AverageRate:25,PixelFormat:"yuv420p",BitDepth:8},
			{Index:1,Type:"audio",Codec:codec,Channels:2,SampleRate:48000,ChannelLayout:"stereo",Default:true},
		}}
		source:=playback.MediaSource{Container:playback.Container(analysis),Streams:playback.MediaStreams(analysis,nil,"")}
		options:=playback.Options{EnableDirectPlay:true,EnableDirectStream:true,SubtitleStreamIndex:new(-1),Can:playback.Capabilities{Encoders:[]string{"libx264","aac"}}}
		usual:=playback.Decide(&profile,source,options)
		allowed:=accounts.Conversions{Audio:true,Video:true}
		got,ok:=commercialLiveAudioDecision(&profile,source,options,usual,allowed)
		if !ok||!got.HLS||got.DirectPlay||got.Video!=nil||got.AudioStreamIndex!=1||got.Transcoding.AudioCodec!="aac" {t.Fatalf("compatible live TS %s: %+v",codec,got)}
		if codec=="aac" && got.Audio!=nil {t.Fatal("compatible AAC should be copied")}
		if codec=="ac3" {
			if got.Audio==nil||got.Audio.Codec!="aac"||got.Audio.Channels!=2 {t.Fatal("AC-3 did not convert to AAC stereo")}
			if _,ok:=commercialLiveAudioDecision(&profile,source,options,usual,accounts.Conversions{});ok {t.Fatal("audio conversion permission bypassed")}
		}
		noHLS:=profile;noHLS.TranscodingProfiles=nil
		if _,ok:=commercialLiveAudioDecision(&noHLS,source,options,usual,allowed);ok {t.Fatal("invented device HLS support")}
	}
	after,_:=json.Marshal(profile)
	if string(original)!=string(after) {t.Fatal("device profile mutated")}
	t.Log("COMMERCIAL_NATIVE_TS_AUDIO_DECISION=PASS")
}
