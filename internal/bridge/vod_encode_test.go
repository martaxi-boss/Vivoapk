package bridge

import (
 "bytes"
 "context"
 "encoding/json"
 "io"
 "math"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestVODVideoConversionNegotiation(t *testing.T){
 var a analysis
 a.Format.Name="mov";a.Format.BitRate="5000000"
 a.Streams=[]probeStream{{Index:0,Type:"video",Codec:"hevc",Width:1920,Height:1080,Pixel:"yuv420p",FPS:"25/1",FieldOrder:"progressive",Transfer:"bt709",BitRate:"4500000"},{Index:1,Type:"audio",Codec:"aac",Channels:2,BitRate:"128000"}}
 p:=&deviceProfile{TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Container:"ts",VideoCodec:"h264",AudioCodec:"aac"}}}
 if _,ok:=copyVideoPlan(p,&a,playbackRequest{},0);ok{t.Fatal("HEVC copied to H.264-only profile")}
 plan,ok:=convertVODVideoPlan(p,&a,playbackRequest{},8000000)
 if !ok||plan.encode==nil||plan.encode.width!=1920||plan.encode.height!=1080||plan.encode.peak+128000>8000000||plan.convertAudio{t.Fatal("incorrect video conversion")}
 if _,ok=convertVODVideoPlan(p,&a,playbackRequest{},200000);ok{t.Fatal("impossible bitrate accepted")}
 a.Streams[0].Transfer="smpte2084"
 if _,ok=convertVODVideoPlan(p,&a,playbackRequest{},0);ok{t.Fatal("HDR advertised without tone mapping")}
 a.Streams[0].Transfer="bt709";a.Streams[0].FieldOrder="tt"
 if _,ok=convertVODVideoPlan(p,&a,playbackRequest{},0);ok{t.Fatal("interlace advertised without deinterlacing")}
}

func TestRealMediaIndexedVODVideoConversion(t *testing.T){
 ff,fp:=realTools(t)
 dir:=t.TempDir();mp4:=filepath.Join(dir,"movie.mp4");mkv:=filepath.Join(dir,"episode.mkv")
 run:=func(args ...string){t.Helper();ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel();cmd:=exec.CommandContext(ctx,ff,args...);if raw,e:=cmd.CombinedOutput();e!=nil{t.Fatalf("fixture: %v %s",e,raw)}}
 run("-v","error","-f","lavfi","-i","testsrc2=size=320x240:rate=24","-f","lavfi","-i","sine=frequency=440:sample_rate=48000","-t","12","-c:v","libx265","-preset","ultrafast","-x265-params","pools=none:frame-threads=1:log-level=error:keyint=48:min-keyint=48:scenecut=0:open-gop=0","-c:a","aac",mp4)
 run("-v","error","-i",mp4,"-map","0:v:0","-map","0:a:0","-c:v","copy","-c:a","ac3","-b:a","192k",mkv)
 movie,e:=os.ReadFile(mp4);if e!=nil{t.Fatal(e)}
 episode,e:=os.ReadFile(mkv);if e!=nil{t.Fatal(e)}
 f,a,movieID,episodeID:=vodFixture(t,fp,movie,episode,"mkv",nil)
 if e=f.b.ConfigureRemux(ff);e!=nil{t.Fatal(e)}
 for _,tc:=range []struct{kind,id,path string;audio bool}{{"Movie",movieID,mp4,false},{"Episode",episodeID,mkv,true}}{
  t.Run(tc.kind,func(t *testing.T){
   reference:=videoHashes(t,ff,tc.path,nil)
   p:=deviceProfile{DirectPlayProfiles:[]directProfile{{Type:"Video",Container:"webm",VideoCodec:"vp9",AudioCodec:"opus"}},TranscodingProfiles:[]transcodeProfile{{Type:"Video",Container:"ts",Protocol:"hls",Context:"Streaming",VideoCodec:"h264",AudioCodec:"aac",MaxAudioChannels:"2"}}}
   body,_:=json.Marshal(playbackRequest{DeviceProfile:&p,IsPlayback:true})
   w:=call(f.b,"POST","/Items/"+tc.id+"/PlaybackInfo",string(body),"",a.AccessToken)
   var reply struct{PlaySessionId string;MediaSources []struct{TranscodingUrl string;SupportsTranscoding,SupportsDirectPlay bool}}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.MediaSources)!=1{t.Fatalf("HEVC conversion negotiation %d %s",w.Code,w.Body.String())}
   src:=reply.MediaSources[0];if !src.SupportsTranscoding||src.SupportsDirectPlay{t.Fatal("incorrect playback decision")}
   f.b.media.mu.Lock();g:=f.b.media.grants[reply.PlaySessionId];f.b.media.mu.Unlock()
   if g==nil||g.meta.vod==nil||g.remux.encode==nil||g.remux.convertAudio!=tc.audio{t.Fatal("missing conversion plan")}
   plan:=g.meta.vod
   w=call(f.b,"GET",src.TranscodingUrl,"","","")
   if w.Code!=200||!strings.HasSuffix(w.Body.String(),"#EXT-X-ENDLIST\n"){t.Fatal("not finite HLS")}
   var urls []string;for _,line:=range strings.Split(w.Body.String(),"\n"){if strings.HasPrefix(line,"/Videos/"){urls=append(urls,line)}}
   if len(urls)!=len(plan.starts)||len(urls)<3{t.Fatal("incorrect playlist")}
   for _,n:=range []int{0,len(urls)-1,1}{
    w=call(f.b,"GET",urls[n],"","","");if w.Code!=200{t.Fatalf("converted segment %d HTTP %d",n,w.Code)}
    segment:=w.Body.Bytes()
    v,c,width,height:=inspectTS(t,fp,segment);if v!="h264"||c!="aac"||width!=320||height!=240{t.Fatal("incorrect converted codec or size")}
    got:=videoHashes(t,ff,"",segment)
    first:=0;if n>0{first=int(math.Round((plan.starts[n]-plan.firstKey).Seconds()*24))}
    end:=len(reference);if n+1<len(plan.starts){end=int(math.Round((plan.end(n)-plan.firstKey).Seconds()*24))}
    if len(got)!=end-first{t.Fatalf("converted segment %d frames=%d expected=%d",n,len(got),end-first)}
    ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
    decode:=exec.CommandContext(ctx,ff,"-v","error","-xerror","-f","mpegts","-i","pipe:0","-map","0:v:0","-map","0:a:0","-f","null","-")
    decode.Stdin=bytes.NewReader(segment);decode.Stdout=io.Discard;e:=decode.Run();cancel();if e!=nil{t.Fatalf("converted decode: %v",e)}
   }
   if call(f.b,"DELETE","/Videos/ActiveEncodings?PlaySessionId="+reply.PlaySessionId,"","",a.AccessToken).Code!=204||call(f.b,"GET",urls[0],"","","").Code!=401{t.Fatal("conversion not revoked")}
   f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock();if active!=0{t.Fatal("origin slot leaked")}
   t.Logf("INDEXED_VOD_CONVERSION kind=%s codec=hevc_to_h264 size=320x240 frame_counts=verified seek=true audio_conversion=%t",tc.kind,tc.audio)
  })
 }
}
