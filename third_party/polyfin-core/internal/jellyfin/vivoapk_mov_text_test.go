package jellyfin

import (
    "net/http"
    "net/http/httptest"
    "testing"
    "time"

    "github.com/moodiness/polyfin/internal/accounts"
    "github.com/moodiness/polyfin/internal/library"
    "github.com/moodiness/polyfin/internal/media"
    "github.com/moodiness/polyfin/internal/playback"
)

func TestVivoAPKAndroidNativeTX3G(t *testing.T) {
    req:=httptest.NewRequest(http.MethodPost,"/PlaybackInfo",nil)
    req.Header.Set("Authorization",androidHeader("test-token"))
    request:=playbackInfoRequest{DeviceProfile:&playback.DeviceProfile{Name:androidApp,
        SubtitleProfiles:[]playback.SubtitleProfile{{Format:"srt",Method:"External"}}}}
    analysis:=media.Analysis{Format:"mov,mp4,m4a,3gp,3g2,mj2",Duration:time.Hour,Streams:[]media.Stream{
        {Index:0,ID:"0x1",Type:"video",Codec:"h264"},
        {Index:1,ID:"0x2",Type:"audio",Codec:"aac"},
        {Index:2,ID:"0x3",Type:"subtitle",Codec:"mov_text",CodecTag:"tx3g"},
        {Index:3,ID:"0x4",Type:"subtitle",Codec:"mov_text",CodecTag:"tx3g"},
    }}
    streams:=playback.MediaStreams(analysis,nil,"en")
    if !nativeAndroidMP4Text(req,request,analysis,streams){t.Fatal("verified native player layout declined")}
    // No Playback service is installed. An attempt to index, prefetch
    // or extract any subtitle would panic rather than pass this test.
    h:=&Handler{Options:Options{SubscriptionUser:func(accounts.User)bool{return true}}}
    for _,selected:=range []int{-1,2,3}{
        decision:=playback.Decision{DirectPlay:true,AudioStreamIndex:1,SubtitleStreamIndex:selected}
        h.preferCommercialAndroidMP4Text(req,request,library.Version{},analysis,streams,&decision)
        if !decision.DirectPlay||decision.AudioStreamIndex!=1||decision.SubtitleStreamIndex!=selected||len(decision.Subtitles)!=2{t.Fatal("native playback decision changed")}
        for _,index:=range []int{2,3}{
            if got:=decision.Subtitles[index];got.Method!="Embed"||got.Format!="mov_text"{t.Fatalf("TX3G track %d: %+v",index,got)}
        }
    }
    for _,test:=range []struct{name,client,version,profile string}{
        {"web",androidApp,"2.7.3",""},
        {"external",androidApp,"2.7.3",androidApp+" External Player"},
        {"other version",androidApp,"2.7.2",androidApp},
        {"other client","Other App","2.7.3",androidApp},
    }{
        t.Run(test.name,func(t *testing.T){
            r:=httptest.NewRequest(http.MethodPost,"/PlaybackInfo",nil)
            r.Header.Set("Authorization",androidHeaderOf(test.client,test.version,""))
            other:=request
            profile:=*request.DeviceProfile
            profile.Name=test.profile
            other.DeviceProfile=&profile
            if nativeAndroidMP4Text(r,other,analysis,streams){t.Fatal("unverified client accepted")}
        })
    }
    for _,test:=range []struct{name string;change func(*media.Analysis)}{
        {"cover",func(a *media.Analysis){a.Streams[0].AttachedPicture=true}},
        {"wrong container",func(a *media.Analysis){a.Format="matroska"}},
        {"unsupported text",func(a *media.Analysis){a.Streams[3].Codec="ass"}},
        {"wrong tag",func(a *media.Analysis){a.Streams[3].CodecTag="text"}},
        {"noncontiguous",func(a *media.Analysis){a.Streams[3].Index=9}},
        {"data",func(a *media.Analysis){a.Streams[1].Type="data"}},
        // FFmpeg can legally write video, subtitle, audio, subtitle.
        // Media3's TrackSelectionUtil builds groups by renderer instead.
        // The indices are contiguous, but the first subtitle would point
        // at the audio group. Do not advertise this layout as verified.
        {"interleaved audio",func(a *media.Analysis){
            a.Streams[1],a.Streams[2]=a.Streams[2],a.Streams[1]
            for i:=range a.Streams {a.Streams[i].Index=i}
        }},
        {"audio before video",func(a *media.Analysis){
            a.Streams[0],a.Streams[1]=a.Streams[1],a.Streams[0]
            for i:=range a.Streams {a.Streams[i].Index=i}
        }},
        {"subtitle before video",func(a *media.Analysis){
            a.Streams[0],a.Streams[2]=a.Streams[2],a.Streams[0]
            for i:=range a.Streams {a.Streams[i].Index=i}
        }},
    }{
        t.Run(test.name,func(t *testing.T){
            changed:=analysis
            changed.Streams=append([]media.Stream(nil),analysis.Streams...)
            test.change(&changed)
            if nativeAndroidMP4Text(req,request,changed,playback.MediaStreams(changed,nil,"en")){t.Fatal("ambiguous layout accepted")}
        })
    }
    nonCommercial:=&Handler{}
    d:=playback.Decision{DirectPlay:true,AudioStreamIndex:1,SubtitleStreamIndex:2}
    nonCommercial.preferCommercialAndroidMP4Text(req,request,library.Version{},analysis,streams,&d)
    if d.Subtitles!=nil{t.Fatal("noncommercial decision changed")}
    d=playback.Decision{DirectPlay:false,AudioStreamIndex:1,SubtitleStreamIndex:2}
    h.preferCommercialAndroidMP4Text(req,request,library.Version{},analysis,streams,&d)
    if d.Subtitles!=nil{t.Fatal("non-direct decision changed")}
}
