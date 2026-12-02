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
 caps:=videoConversionCaps{h264:true,toneMap:true,deinterlace:true,setParams:true}
 var a analysis
 a.Format.Name="mov";a.Format.BitRate="5000000"
 a.Streams=[]probeStream{{Index:0,Type:"video",Codec:"hevc",Width:1920,Height:1080,Pixel:"yuv420p",FPS:"25/1",FieldOrder:"progressive",Transfer:"bt709",BitRate:"4500000"},{Index:1,Type:"audio",Codec:"aac",Channels:2,BitRate:"128000"}}
 p:=&deviceProfile{TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Container:"ts",VideoCodec:"h264",AudioCodec:"aac"}}}
 if _,ok:=copyVideoPlan(p,&a,playbackRequest{},0);ok{t.Fatal("HEVC copied to H.264-only profile")}
 plan,ok:=convertVideoPlan(p,&a,playbackRequest{},8000000,caps)
 if !ok||plan.encode==nil||plan.encode.width!=1920||plan.encode.height!=1080||plan.encode.peak+128000>8000000||plan.convertAudio{t.Fatal("incorrect video conversion")}
 if _,ok=convertVideoPlan(p,&a,playbackRequest{},200000,caps);ok{t.Fatal("impossible bitrate accepted")}
 v:=&a.Streams[0]
 v.Transfer="smpte2084";v.ColorPrimaries="bt2020";v.ColorSpace="bt2020nc";v.ColorRange="tv";v.Pixel="yuv420p10le"
 if _,ok=convertVideoPlan(p,&a,playbackRequest{},0,videoConversionCaps{h264:true});ok{t.Fatal("HDR advertised without tone mapping")}
 hdr,ok:=convertVideoPlan(p,&a,playbackRequest{},0,caps)
 if !ok||!hdr.encode.toneMap||hdr.encode.width!=1280||hdr.encode.height!=720||!strings.Contains(hdr.encode.filters(),"tonemap=tonemap=hable"){t.Fatal("CPU HDR rung or filter not inherited")}
 v.Transfer="bt709";v.ColorPrimaries="bt709";v.ColorSpace="bt709";v.Pixel="yuv420p";v.FieldOrder="tt"
 if _,ok=convertVideoPlan(p,&a,playbackRequest{},0,videoConversionCaps{h264:true,setParams:true});ok{t.Fatal("interlace advertised without deinterlacing")}
 interlaced,ok:=convertVideoPlan(p,&a,playbackRequest{},0,caps)
 if !ok||!interlaced.encode.deinterlace||!strings.HasPrefix(interlaced.encode.filters(),"yadif,"){t.Fatal("YADIF not selected")}
 // Regression: the stream-level field order may be missing in HEVC TS.
 // Do not falsely classify the input as progressive; negotiate a
 // progressive output by checking the decoded frames.
 for _,order:=range []string{"","unknown"}{
  v.FieldOrder=order
  if _,ok=convertVideoPlan(p,&a,playbackRequest{},0,videoConversionCaps{h264:true,setParams:true});ok{t.Fatal("unknown field order without frame-aware deinterlacer accepted")}
  automatic,ok:=convertVideoPlan(p,&a,playbackRequest{},0,caps)
  if !ok||automatic.encode==nil||!automatic.encode.autoDeinterlace||!strings.HasPrefix(automatic.encode.filters(),"yadif=deint=interlaced,"){t.Fatal("missing frame-aware deinterlacer")}
  if _,known:=property("IsInterlaced",*v,a.Streams[1],0);known{t.Fatal("unknown source order was guessed")}
 }
 v.ColorSpace="bt709,maliciousfilter"
 if strings.Contains(videoColorTags(*v),"maliciousfilter"){t.Fatal("untrusted color metadata entered filtergraph")}
}

func TestRealMediaIndexedVODVideoConversion(t *testing.T){testIndexedVODConversion(t,"hevc")}
func TestRealMediaIndexedVODHDRConversion(t *testing.T){testIndexedVODConversion(t,"hdr")}
func TestRealMediaIndexedVODDeinterlace(t *testing.T){testIndexedVODConversion(t,"interlace")}
func TestRealMediaIndexedVODFrameCaps(t *testing.T){testIndexedVODConversion(t,"frame")}
// Reuse the same end-to-end fixture and seek assertions for CPU modes.
func testIndexedVODConversion(t *testing.T,mode string){
 t.Helper()
 ff,fp:=realTools(t)
 dir:=t.TempDir();mp4:=filepath.Join(dir,"movie.mp4");mkv:=filepath.Join(dir,"episode.mkv")
 run:=func(args ...string){t.Helper();ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel();cmd:=exec.CommandContext(ctx,ff,args...);if raw,e:=cmd.CombinedOutput();e!=nil{t.Fatalf("fixture: %v %s",e,raw)}}
 base:=[]string{"-v","error","-f","lavfi","-i","testsrc2=size=320x240:rate=24","-f","lavfi","-i","sine=frequency=440:sample_rate=48000","-t","12"}
 if mode=="interlace"{base[5]="testsrc2=size=320x240:rate=48";base=append(base,"-vf","tinterlace=interleave_top","-c:v","libx264","-preset","ultrafast","-flags","+ilme+ildct","-x264-params","tff=1:keyint=48:min-keyint=48:scenecut=0:open-gop=0")}else{
  params:="pools=none:frame-threads=1:log-level=error:keyint=48:min-keyint=48:scenecut=0:open-gop=0"
  if mode=="hdr"{base=append(base,"-vf","format=yuv420p10le,setparams=range=tv:color_primaries=bt2020:color_trc=smpte2084:colorspace=bt2020nc");params+=":colorprim=bt2020:transfer=smpte2084:colormatrix=bt2020nc"}
  base=append(base,"-c:v","libx265","-preset","ultrafast","-x265-params",params)
 }
 run(append(base,"-c:a","aac",mp4)...)
 run("-v","error","-i",mp4,"-map","0:v:0","-map","0:a:0","-c:v","copy","-c:a","ac3","-b:a","192k",mkv)
 movie,e:=os.ReadFile(mp4);if e!=nil{t.Fatal(e)}
 episode,e:=os.ReadFile(mkv);if e!=nil{t.Fatal(e)}
 f,a,movieID,episodeID:=vodFixture(t,fp,movie,episode,"mkv",nil)
 if e=f.b.ConfigureRemux(ff);e!=nil{t.Fatal(e)}
 for _,tc:=range []struct{kind,id,path string;audio bool}{{"Movie",movieID,mp4,false},{"Episode",episodeID,mkv,true}}{
  t.Run(tc.kind,func(t *testing.T){
   reference:=videoHashes(t,ff,tc.path,nil)
   p:=deviceProfile{DirectPlayProfiles:[]directProfile{{Type:"Video",Container:"webm",VideoCodec:"vp9",AudioCodec:"opus"}},TranscodingProfiles:[]transcodeProfile{{Type:"Video",Container:"ts",Protocol:"hls",Context:"Streaming",VideoCodec:"h264",AudioCodec:"aac",MaxAudioChannels:"2"}}}
   if mode=="interlace"{p.TranscodingProfiles[0].Conditions=[]condition{{Property:"IsInterlaced",Condition:"Equals",Value:"false",IsRequired:true}}}
   if mode=="hdr"{p.TranscodingProfiles[0].Conditions=[]condition{{Property:"VideoRange",Condition:"Equals",Value:"SDR",IsRequired:true}}}
   wantW,wantH:=320,240
   if mode=="frame"{
    wantW,wantH=240,180
    p.CodecProfiles=[]codecProfile{{Type:"Video",Codec:"h264",Container:"ts",Conditions:[]condition{
     {Property:"Width",Condition:"LessThanEqual",Value:"240",IsRequired:true},
     {Property:"Height",Condition:"LessThanEqual",Value:"180",IsRequired:true},
    }}}
   }
   body,_:=json.Marshal(playbackRequest{DeviceProfile:&p,IsPlayback:true})
   w:=call(f.b,"POST","/Items/"+tc.id+"/PlaybackInfo",string(body),"",a.AccessToken)
   var reply struct{PlaySessionId string;MediaSources []struct{TranscodingUrl string;SupportsTranscoding,SupportsDirectPlay bool}}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.MediaSources)!=1{t.Fatalf("HEVC conversion negotiation %d %s",w.Code,w.Body.String())}
   src:=reply.MediaSources[0];if !src.SupportsTranscoding||src.SupportsDirectPlay{t.Fatal("incorrect playback decision")}
   f.b.media.mu.Lock();g:=f.b.media.grants[reply.PlaySessionId];f.b.media.mu.Unlock()
   if g==nil||g.meta.vod==nil||g.remux.encode==nil||g.remux.convertAudio!=tc.audio||g.remux.encode.toneMap!=(mode=="hdr")||g.remux.encode.deinterlace!=(mode=="interlace"){t.Fatal("missing conversion plan")}
   if g.remux.encode.width!=wantW||g.remux.encode.height!=wantH{t.Fatal("wrong negotiated frame")}
   plan:=g.meta.vod
   w=call(f.b,"GET",src.TranscodingUrl,"","","")
   if w.Code!=200||!strings.HasSuffix(w.Body.String(),"#EXT-X-ENDLIST\n"){t.Fatal("not finite HLS")}
   var urls []string;for _,line:=range strings.Split(w.Body.String(),"\n"){if strings.HasPrefix(line,"/Videos/"){urls=append(urls,line)}}
   if len(urls)!=len(plan.starts)||len(urls)<3{t.Fatal("incorrect playlist")}
   for _,n:=range []int{0,len(urls)-1,1}{
    w=call(f.b,"GET",urls[n],"","","");if w.Code!=200{t.Fatalf("converted segment %d HTTP %d",n,w.Code)}
    segment:=w.Body.Bytes()
    v,c,width,height:=inspectTS(t,fp,segment);if v!="h264"||c!="aac"||width!=wantW||height!=wantH{t.Fatal("incorrect converted codec or size")}
    if mode!="hevc"{
     ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
     cmd:=exec.CommandContext(ctx,fp,"-v","error","-f","mpegts","-select_streams","v:0","-show_entries",probeEntries,"-of","json","-i","pipe:0");cmd.Stdin=bytes.NewReader(segment)
     raw,e:=cmd.Output();cancel();var info analysis
     if e!=nil||json.Unmarshal(raw,&info)!=nil||len(info.Streams)!=1{t.Fatal("could not inspect output")}
     st:=info.Streams[0]
     if st.FieldOrder!="progressive"||bitDepth(st)!=8{t.Fatal("output not progressive 8-bit")}
     if mode=="hdr"&&(st.Transfer!="bt709"||st.ColorPrimaries!="bt709"||st.ColorSpace!="bt709"||st.ColorRange!="tv"){t.Fatal("HDR not tagged SDR BT.709")}
    }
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
   t.Logf("INDEXED_VOD_CONVERSION kind=%s mode=%s output=h264 size=%dx%d frame_counts=verified seek=true audio_conversion=%t",tc.kind,mode,wantW,wantH,tc.audio)
  })
 }
}


func TestVideoConversionPolyfinFrameAndBitrateCaps(t *testing.T){
 caps:=videoConversionCaps{h264:true,toneMap:true,deinterlace:true,setParams:true}
 var a analysis
 a.Format.Name="mov";a.Format.BitRate="16000000"
 a.Streams=[]probeStream{
  {Index:0,Type:"video",Codec:"hevc",Width:3840,Height:2160,Pixel:"yuv420p",FPS:"25/1",FieldOrder:"progressive",Transfer:"bt709",BitRate:"15000000"},
  {Index:1,Type:"audio",Codec:"aac",Channels:2,BitRate:"128000"},
 }
 p:=&deviceProfile{TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Container:"ts",VideoCodec:"h264",AudioCodec:"aac"}}}
 check:=func(cap int64,w,h int){
  t.Helper()
  plan,ok:=convertVideoPlan(p,&a,playbackRequest{},cap,caps)
  if !ok||plan.encode==nil||plan.encode.width!=w||plan.encode.height!=h{t.Fatalf("expected conversion %dx%d (cap=%d), got %+v",w,h,cap,plan.encode)}
  if cap>0&&plan.encode.peak+128000>cap{t.Fatal("total bitrate cap exceeded")}
 }
 check(0,1920,1080)
 check(3_200_000,1280,720)
 check(2_000_000,960,540)
 p.CodecProfiles=[]codecProfile{{Type:"Video",Codec:"h264",Container:"ts",Conditions:[]condition{
  {Property:"Width",Condition:"LessThanEqual",Value:"1000",IsRequired:true},
  {Property:"Height",Condition:"LessThanEqual",Value:"700",IsRequired:true},
 }}}
 check(0,1000,562)
 p.CodecProfiles[0].Conditions=append(p.CodecProfiles[0].Conditions,condition{Property:"VideoBitrate",Condition:"LessThanEqual",Value:"1000000",IsRequired:true})
 check(0,854,480)
 plan,ok:=convertVideoPlan(p,&a,playbackRequest{},0,caps)
 if !ok||plan.encode.peak>1_000_000{t.Fatal("codec video bitrate cap ignored")}
 p.CodecProfiles=nil
 p.TranscodingProfiles[0].Conditions=[]condition{{Property:"Width",Condition:"LessThanEqual",Value:"1",IsRequired:true}}
 if _,ok=convertVideoPlan(p,&a,playbackRequest{},0,caps);ok{t.Fatal("impossible frame accepted")}
 p.TranscodingProfiles[0].Conditions=nil
 a.Streams[0].Width=320;a.Streams[0].Height=240
 check(0,320,240)
 // A supported copied picture is not subject to the CPU conversion cap.
 a.Streams[0].Codec="h264";a.Streams[0].Width=3840;a.Streams[0].Height=2160
 copy,ok:=copyVideoPlan(p,&a,playbackRequest{},0)
 if !ok||copy.encode!=nil{t.Fatal("compatible 4K video unnecessarily converted")}
}
