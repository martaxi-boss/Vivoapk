package bridge

import(
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)
func realTools(t *testing.T)(string,string){
 t.Helper();if os.Getenv("VIVOAPK_MEDIA_TEST")!="1"{t.Skip("real FFmpeg integration is run separately in CI")}
 ff,e:=exec.LookPath("ffmpeg");if e!=nil{t.Fatal("ffmpeg unavailable")}
 fp,e:=exec.LookPath("ffprobe");if e!=nil{t.Fatal("ffprobe unavailable")}
 return ff,fp
}
func generatedTS(t *testing.T,ff,audio string)[]byte{
 t.Helper()
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,ff,"-hide_banner","-loglevel","error","-f","lavfi","-i","testsrc2=size=320x180:rate=25","-f","lavfi","-i","sine=frequency=1000:sample_rate=48000","-t","10","-c:v","libx264","-preset","ultrafast","-threads","1","-pix_fmt","yuv420p","-g","50","-sc_threshold","0","-c:a",audio,"-b:a","128k","-f","mpegts","pipe:1")
 raw,e:=cmd.Output();if e!=nil||len(raw)<188{t.Fatalf("generate authorized synthetic media: %v",e)};return raw
}
func inspectTS(t *testing.T,fp string,data []byte)(string,string,int,int){
 t.Helper()
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,fp,"-v","error","-show_entries","stream=codec_type,codec_name,width,height","-of","json","-f","mpegts","-i","pipe:0")
 cmd.Stdin=bytes.NewReader(data);raw,e:=cmd.Output();if e!=nil{t.Fatal("cannot read generated output")}
 var a analysis;if json.Unmarshal(raw,&a)!=nil{t.Fatal("codec report")}
 var v,c string;var width,height int
 for _,s:=range a.Streams{if s.Type=="video"{v,width,height=s.Codec,s.Width,s.Height};if s.Type=="audio"{c=s.Codec}}
 return v,c,width,height
}
func TestRealMediaDirectAndHLSFallback(t *testing.T){
 ff,fp:=realTools(t)
 for _,tc:=range []struct{name,codec string;fallback,forceAudio bool}{{"direct_h264_aac","aac",false,false},{"remux_h264_aac","aac",true,false},{"audio_only_conversion","ac3",true,false},{"requested_audio_conversion","aac",true,true}}{
  t.Run(tc.name,func(t *testing.T){
   original:=generatedTS(t,ff,tc.codec)
   var streamRequests atomic.Int32
   f:=&fixture{}
   f.server=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    if r.URL.Path=="/live/alice/correct-password/1.ts"{
     streamRequests.Add(1);w.Header().Set("Content-Type","video/mp2t");_,_=w.Write(original);return
    }
    q:=r.URL.Query()
    if r.URL.Path!="/player_api.php"||q.Get("password")!="correct-password"{w.WriteHeader(403);return}
    switch q.Get("action"){
    case "":fmt.Fprint(w,"{\"user_info\":{\"auth\":1,\"status\":\"Active\",\"exp_date\":null,\"max_connections\":1,\"allowed_output_formats\":[\"ts\"]}}")
    case "get_live_categories":fmt.Fprint(w,"[]")
    case "get_live_streams":fmt.Fprint(w,"[{\"stream_id\":1,\"name\":\"Authorized synthetic channel\",\"num\":1}]")
    case "get_vod_categories","get_series_categories","get_vod_streams","get_series":fmt.Fprint(w,"[]")
    default:w.WriteHeader(400)
    }
   }))
   defer f.server.Close()
   p,e:=NewProvider(f.server.URL,true);if e!=nil{t.Fatal(e)}
   f.b,e=New(p,[]byte(strings.Repeat("x",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
   if e=f.b.ConfigureProbe(fp);e!=nil{t.Fatal(e)}
   if e=f.b.ConfigureRemux(ff);e!=nil{t.Fatal(e)}
   a:=signIn(t,f,"alice","d1")
   w:=call(f.b,"GET","/LiveTv/Channels","","",a.AccessToken)
   var list struct{Items []struct{Id string}}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&list)!=nil||len(list.Items)!=1{t.Fatal("channel list")}
   id:=list.Items[0].Id
   profile:=deviceProfile{DirectPlayProfiles:[]directProfile{{Type:"Video",Container:"ts",VideoCodec:"h264",AudioCodec:"aac"}},TranscodingProfiles:[]transcodeProfile{{Type:"Video",Container:"ts",Protocol:"hls",Context:"Streaming",VideoCodec:"h264",AudioCodec:"aac",MaxAudioChannels:"2"}}}
   if tc.fallback&&tc.codec=="aac"{profile.DirectPlayProfiles[0].Container="mp4"}
   body,_:=json.Marshal(playbackRequest{DeviceProfile:&profile,IsPlayback:true})
   started:=time.Now()
   endpoint:="/Items/"+id+"/PlaybackInfo"
   if tc.fallback{endpoint+="?EnableDirectStream=false"}
   if tc.forceAudio{endpoint+="&AllowAudioStreamCopy=false"}
   w=call(f.b,"POST",endpoint,string(body),"",a.AccessToken)
   var reply struct{PlaySessionId string;MediaSources []struct{Path,TranscodingUrl string;SupportsDirectPlay,SupportsTranscoding bool}}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.MediaSources)!=1{t.Fatalf("real analysis rejected %d: %s",w.Code,w.Body.String())}
   src:=reply.MediaSources[0];if strings.Contains(w.Body.String(),"correct-password")||strings.Contains(w.Body.String(),f.server.URL){t.Fatal("source credential leak")}
   if !tc.fallback{
    if !src.SupportsDirectPlay||src.SupportsTranscoding{t.Fatal("direct source was converted")}
    w=call(f.b,"GET",strings.TrimPrefix(src.Path,"https://bridge.invalid"),"","","")
    if w.Code!=200||!bytes.Equal(w.Body.Bytes(),original){t.Fatal("direct media bytes changed")}
    v,c,width,height:=inspectTS(t,fp,w.Body.Bytes())
    if v!="h264"||c!="aac"||width!=320||height!=180{t.Fatal("direct codec/dimensions")}
   }else{
    if src.SupportsDirectPlay||!src.SupportsTranscoding||src.TranscodingUrl==""{t.Fatal("fallback negotiation")}
    f.b.media.mu.Lock();g:=f.b.media.grants[reply.PlaySessionId];f.b.media.mu.Unlock()
    if g==nil||g.remux.convertAudio!=(tc.forceAudio||tc.codec!="aac"){t.Fatal("requested audio-copy behavior was ignored")}
    w=call(f.b,"GET",src.TranscodingUrl,"","","")
    if w.Code!=200{
     f.b.media.mu.Lock();grant:=f.b.media.grants[reply.PlaySessionId];f.b.media.mu.Unlock()
     if grant!=nil&&grant.live!=nil{
      l:=grant.live;l.mu.Lock();t.Logf("HLS state: finished=%t closed=%t completed_segments=%d pending=%t published=%t",l.finished,l.closed,len(l.segments),l.pending!=nil,l.published!=nil);l.mu.Unlock()
     }
     t.Fatalf("real HLS manifest status=%d",w.Code)
    }
    var segment string
    for _,line:=range strings.Split(w.Body.String(),"\n"){if strings.HasPrefix(line,"/Videos/"){segment=line}}
    if segment==""||strings.Contains(w.Body.String(),"127.0.0.1")||strings.Contains(w.Body.String(),"correct-password"){t.Fatal("invalid private HLS playlist")}
    w=call(f.b,"GET",segment,"","","")
    if w.Code!=200{t.Fatalf("actual HLS segment missing: %d",w.Code)}
    v,c,width,height:=inspectTS(t,fp,w.Body.Bytes())
    if v!="h264"||c!="aac"||width!=320||height!=180{t.Fatal("fallback changed video resolution or wrong audio")}
    // Decode the actual segment, not just its advertised MIME/codec.
    ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
    cmd:=exec.CommandContext(ctx,ff,"-hide_banner","-loglevel","error","-xerror","-f","mpegts","-i","pipe:0","-map","0:v:0","-map","0:a:0","-f","null","-")
    cmd.Stdin=bytes.NewReader(w.Body.Bytes());cmd.Stdout=bytes.NewBuffer(nil);e=cmd.Run();cancel()
    if e!=nil{t.Fatal("HLS video/audio decode failed")}
   }
   elapsed:=time.Since(started).Milliseconds()
   stop,_:=json.Marshal(map[string]string{"PlaySessionId":reply.PlaySessionId,"ItemId":id})
   if call(f.b,"POST","/Sessions/Playing/Stopped",string(stop),"",a.AccessToken).Code!=204{t.Fatal("stop")}
   if tc.fallback&&call(f.b,"GET",src.TranscodingUrl,"","","").Code!=401{t.Fatal("revoked manifest access")}
   deadline:=time.Now().Add(5*time.Second)
   for{f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock();if active==0{break};if time.Now().After(deadline){t.Fatal("media connection leaked")};time.Sleep(10*time.Millisecond)}
   t.Logf("REAL_MEDIA_TEST case=%s input_audio=%s output=h264+aac size=320x180 generated_bytes=%d requests=%d elapsed_ms=%d",tc.name,tc.codec,len(original),streamRequests.Load(),elapsed)
  })
 }
}
func TestLiveRemuxProfileAndBoundedRing(t *testing.T){
 var a analysis
 a.Format.Name="mpegts";a.Format.BitRate="5000000";a.Streams=[]probeStream{{Index:0,Type:"video",Codec:"h264",Width:1920,Height:1080,Pixel:"yuv420p"},{Index:1,Type:"audio",Codec:"ac3",Channels:6}}
 p:=&deviceProfile{TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Container:"ts",VideoCodec:"h264",AudioCodec:"aac",MaxAudioChannels:"2"}}}
 plan,ok:=copyVideoPlan(p,&a,playbackRequest{},6000000)
 if !ok||!plan.convertAudio||plan.channels!=2||plan.video!=0{t.Fatal("audio-only fallback")}
 if _,ok=copyVideoPlan(p,&a,playbackRequest{},4000000);ok{t.Fatal("bitrate cap ignored")}
 a.Streams[0].Codec="hevc";if _,ok=copyVideoPlan(p,&a,playbackRequest{},0);ok{t.Fatal("unimplemented video conversion accepted")}
 l:=newLiveRemux()
 for i:=0;i<20;i++{
  name:=fmt.Sprintf("seg%09d.ts",i)
  if !l.store(name,[]byte("synthetic segment")){t.Fatal("ring refused valid segment")}
  if !l.store("index.m3u8",[]byte("#EXTM3U\n#EXTINF:2,\n"+name+"\n")){t.Fatal("ring refused valid playlist")}
 }
 if len(l.segments)!=remuxRing||l.bytes>remuxBudget{t.Fatal("ring unbounded")}
 if l.store("../outside",[]byte("x"))||l.store("index.m3u8",[]byte("#EXTM3U\n#EXT-X-KEY:URI=\"private\"\n")){t.Fatal("unsafe output")}
}

func TestLiveRemuxPublishesOnlyCompleteWindows(t *testing.T){
 l:=newLiveRemux()
 manifest:=func(names ...string)[]byte{
  return []byte("#EXTM3U\n"+strings.Join(names,"\n")+"\n")
 }
 s0,s1,s2:="seg000000000.ts","seg000000001.ts","seg000000002.ts"
 if !l.store("index.m3u8",manifest(s0,s1)){t.Fatal("valid pending playlist refused")}
 if l.published!=nil||l.pending==nil{t.Fatal("incomplete playlist published")}
 if !l.store(s1,[]byte("second"))||l.published!=nil{t.Fatal("partial window published")}
 if !l.store(s0,[]byte("first"))||l.published==nil||l.pending!=nil||l.published.last!=1{t.Fatal("complete out-of-order window not published")}
 if !l.store("index.m3u8",manifest(s1,s2))||l.published.last!=1||l.pending==nil{t.Fatal("previous complete window lost")}
 if !l.store("index.m3u8",manifest(s0))||l.pending.last!=2{t.Fatal("delayed old playlist replaced newer window")}
 if !l.store(s2,[]byte("third"))||l.published.last!=2||l.pending!=nil{t.Fatal("next complete window not published")}
 if !l.store("index.m3u8",[]byte("#EXTM3U\n"+s1+"\n"+s2+"\n#EXT-X-ENDLIST\n"))||!l.published.end{t.Fatal("final playlist lost")}
 if !l.store("index.m3u8",manifest(s1,s2))||!l.published.end{t.Fatal("stale update removed ENDLIST")}
 if l.store("index.m3u8",manifest(s0,s2))||l.store("index.m3u8",[]byte("#EXTM3U\n#EXT-X-KEY:URI=\"private\"\n"+s2+"\n")){t.Fatal("unsafe or discontinuous manifest accepted")}
 l.finish()
 if l.pending!=nil||!l.finished||l.published.last!=2{t.Fatal("finish discarded completed media")}
}
