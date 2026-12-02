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
 "strconv"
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
func TestRealMediaIndexedVODMain(t *testing.T){testIndexedVODConversion(t,"main")}
func TestRealMediaIndexedVODBaseline(t *testing.T){testIndexedVODConversion(t,"baseline")}
func TestRealMediaIndexedVODFPSCap(t *testing.T){testIndexedVODConversion(t,"fps")}
// Reuse the same end-to-end fixture and seek assertions for CPU modes.
func TestRealMediaIndexedVODFMP4Conversion(t *testing.T){testIndexedVODConversionFormat(t,"hevc","mp4")}
func TestRealMediaIndexedVODFMP4HEVCCopy(t *testing.T){testIndexedVODConversionFormat(t,"copy","mp4")}
func TestRealMediaIndexedVODFMP4FPSCap(t *testing.T){testIndexedVODConversionFormat(t,"fps","mp4")}
func testIndexedVODConversion(t *testing.T,mode string){testIndexedVODConversionFormat(t,mode,"ts")}
func testIndexedVODConversionFormat(t *testing.T,mode,output string){
 t.Helper()
 format,wantVideo:="mpegts","h264"
 if output=="mp4"{format="mp4"}
 copyVideo:=mode=="copy";if copyVideo{wantVideo="hevc"}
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
   p:=deviceProfile{DirectPlayProfiles:[]directProfile{{Type:"Video",Container:"webm",VideoCodec:"vp9",AudioCodec:"opus"}},TranscodingProfiles:[]transcodeProfile{{Type:"Video",Container:output,Protocol:"hls",Context:"Streaming",VideoCodec:wantVideo,AudioCodec:"aac",MaxAudioChannels:"2"}}}
   if mode=="interlace"{p.TranscodingProfiles[0].Conditions=[]condition{{Property:"IsInterlaced",Condition:"Equals",Value:"false",IsRequired:true}}}
   if mode=="hdr"{p.TranscodingProfiles[0].Conditions=[]condition{{Property:"VideoRange",Condition:"Equals",Value:"SDR",IsRequired:true}}}
   wantW,wantH:=320,240
   if mode=="frame"{
    wantW,wantH=240,180
    p.CodecProfiles=[]codecProfile{{Type:"Video",Codec:"h264",Container:output,Conditions:[]condition{
     {Property:"Width",Condition:"LessThanEqual",Value:"240",IsRequired:true},
     {Property:"Height",Condition:"LessThanEqual",Value:"180",IsRequired:true},
    }}}
   }
   wantProfile:="";wantLevel:=0
   if mode=="main"{wantProfile,wantLevel="Main",31}
   if mode=="baseline"{wantProfile,wantLevel="Constrained Baseline",30}
   if wantProfile!=""{
    p.CodecProfiles=[]codecProfile{{Type:"Video",Codec:"h264",Container:output,Conditions:[]condition{
     {Property:"VideoProfile",Condition:"Equals",Value:wireText(wantProfile),IsRequired:true},
     {Property:"VideoLevel",Condition:"Equals",Value:wireText(strconv.Itoa(wantLevel)),IsRequired:true},
    }}}
   }
   wantFPS:=float64(24)
   if mode=="fps"{
    wantFPS=12
    p.CodecProfiles=[]codecProfile{{Type:"Video",Codec:"h264",Container:output,Conditions:[]condition{
     {Property:"VideoFramerate",Condition:"LessThanEqual",Value:"12",IsRequired:true},
    }}}
   }
   body,_:=json.Marshal(playbackRequest{DeviceProfile:&p,IsPlayback:true})
   w:=call(f.b,"POST","/Items/"+tc.id+"/PlaybackInfo",string(body),"",a.AccessToken)
   var reply struct{PlaySessionId string;MediaSources []struct{TranscodingUrl string;SupportsTranscoding,SupportsDirectPlay bool}}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.MediaSources)!=1{t.Fatalf("HEVC conversion negotiation %d %s",w.Code,w.Body.String())}
   src:=reply.MediaSources[0];if !src.SupportsTranscoding||src.SupportsDirectPlay{t.Fatal("incorrect playback decision")}
   f.b.media.mu.Lock();g:=f.b.media.grants[reply.PlaySessionId];f.b.media.mu.Unlock()
   if g==nil||g.meta.vod==nil||(g.remux.encode==nil)!=copyVideo||g.remux.convertAudio!=tc.audio||g.remux.outputContainer()!=output{t.Fatal("missing conversion/copy plan")}
   if !copyVideo{
    if g.remux.encode.toneMap!=(mode=="hdr")||g.remux.encode.deinterlace!=(mode=="interlace"){t.Fatal("wrong conversion filters")}
    if g.remux.encode.width!=wantW||g.remux.encode.height!=wantH{t.Fatal("wrong negotiated frame")}
    if mode=="fps"&&(g.remux.encode.fps!=wantFPS||!g.remux.encode.rateReduced){t.Fatal("frame rate cap not negotiated")}
   }
   plan:=g.meta.vod
   w=call(f.b,"GET",src.TranscodingUrl,"","","")
   if w.Code!=200||!strings.HasSuffix(w.Body.String(),"#EXT-X-ENDLIST\n"){t.Fatal("not finite HLS")}
   init,initURL:=vodTestInit(t,f,w.Body.String(),output)
   var urls []string;for _,line:=range strings.Split(w.Body.String(),"\n"){if strings.HasPrefix(line,"/Videos/"){urls=append(urls,line)}}
   if len(urls)!=len(plan.starts)||len(urls)<3{t.Fatal("incorrect playlist")}
   order:=[]int{0,len(urls)-1,1}
   if mode=="fps"||output=="mp4"{for n:=2;n<len(urls)-1;n++{order=append(order,n)}}
   for _,n:=range order{
    segment:=vodTestMedia(t,f,urls[n],output,init)
    v,c,width,height:=inspectRemuxMedia(t,fp,segment,format);if v!=wantVideo||c!="aac"||width!=wantW||height!=wantH{t.Fatal("incorrect converted codec or size")}
    if mode!="hevc"||output=="mp4"{
     ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
     cmd:=exec.CommandContext(ctx,fp,"-v","error","-f",format,"-select_streams","v:0","-show_entries",probeEntries,"-of","json","-i","pipe:0");cmd.Stdin=bytes.NewReader(segment)
     raw,e:=cmd.Output();cancel();var info analysis
     if e!=nil||json.Unmarshal(raw,&info)!=nil||len(info.Streams)!=1{t.Fatal("could not inspect output")}
     st:=info.Streams[0]
     if !copyVideo&&(st.FieldOrder!="progressive"||bitDepth(st)!=8){t.Fatal("output not progressive 8-bit")}
     if output=="mp4"{tag:="avc1";if copyVideo{tag="hvc1"};if st.CodecTag!=tag{t.Fatal("incorrect fMP4 video tag")}}
     if wantProfile!=""&&(st.Profile!=wantProfile||st.Level!=wantLevel){t.Fatalf("VOD profile/level mismatch: %s/%d",st.Profile,st.Level)}
     if mode=="fps"&&st.sourceFrameRate()!=wantFPS{t.Fatalf("VOD FPS mismatch: %v",st.sourceFrameRate())}
     if mode=="hdr"&&(st.Transfer!="bt709"||st.ColorPrimaries!="bt709"||st.ColorSpace!="bt709"||st.ColorRange!="tv"){t.Fatal("HDR not tagged SDR BT.709")}
    }
    got:=videoHashesFormat(t,ff,"",segment,format)
    first:=0;if n>0{first=int(math.Round((plan.starts[n]-plan.firstKey).Seconds()*24))}
    end:=len(reference);if n+1<len(plan.starts){end=int(math.Round((plan.end(n)-plan.firstKey).Seconds()*24))}
    if mode=="fps"||output=="mp4"{
     // CFR resampling rounds at segment/file boundaries. Verify the
     // actual decoded frame count within one output frame and the
     // independently decodable first keyframe at the planned time.
     expected:=int(math.Round(float64(end-first)*wantFPS/24))
     if expected<=0||math.Abs(float64(len(got)-expected))>1||mode!="fps"&&len(got)!=expected{t.Fatalf("segment %d frames=%d expected=%d",n,len(got),expected)}
     if copyVideo{
      for i,hash:=range got{if first+i>=len(reference)||hash!=reference[first+i]{t.Fatal("original HEVC image changed")}}
     }
     ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
     probe:=exec.CommandContext(ctx,fp,"-v","error","-f",format,"-select_streams","v:0","-show_packets","-show_entries","packet=pts_time,flags","-of","json","-i","pipe:0")
     probe.Stdin=bytes.NewReader(segment);raw,err:=probe.Output();cancel()
     var packets struct{Packets []struct{PTS string `json:"pts_time"`;Flags string}}
     if err!=nil||json.Unmarshal(raw,&packets)!=nil||len(packets.Packets)==0||!strings.Contains(packets.Packets[0].Flags,"K"){t.Fatal("FPS segment missing start keyframe")}
     pts,err:=strconv.ParseFloat(packets.Packets[0].PTS,64)
     start:=plan.starts[n];if n==0{start=plan.firstKey}
     if err!=nil||math.Abs(pts-timestampOffset.Seconds()-start.Seconds())>1/wantFPS+0.02{t.Fatalf("FPS segment timestamp %f at %v",pts,start)}
     lastPTS:=pts
     for _,packet:=range packets.Packets{
      at,err:=strconv.ParseFloat(packet.PTS,64)
      if err!=nil||math.IsNaN(at)||math.IsInf(at,0){t.Fatal("invalid FPS packet timestamp")}
      lastPTS=max(lastPTS,at)
     }
     // The final decoded frame must end within one output frame of
     // the planned cut. Reject tail padding as well as truncated video.
     if math.Abs(lastPTS-timestampOffset.Seconds()+1/wantFPS-plan.end(n).Seconds())>1/wantFPS+0.02{
      t.Fatalf("FPS segment %d extends or ends early: last=%f end=%v",n,lastPTS,plan.end(n))
     }
    }else if len(got)!=end-first{t.Fatalf("converted segment %d frames=%d expected=%d",n,len(got),end-first)}
    ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
    decode:=exec.CommandContext(ctx,ff,"-v","error","-xerror","-f",format,"-i","pipe:0","-map","0:v:0","-map","0:a:0","-f","null","-")
    decode.Stdin=bytes.NewReader(segment);decode.Stdout=io.Discard;e:=decode.Run();cancel();if e!=nil{t.Fatalf("converted decode: %v",e)}
   }
   if call(f.b,"DELETE","/Videos/ActiveEncodings?PlaySessionId="+reply.PlaySessionId,"","",a.AccessToken).Code!=204||call(f.b,"GET",urls[0],"","","").Code!=401{t.Fatal("conversion not revoked")}
   f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock();if active!=0{t.Fatal("origin slot leaked")}
   if initURL!=""{
    if call(f.b,"GET",initURL,"","","").Code!=401||g.meta.vod.getInit()!=nil{t.Fatal("fMP4 init not released")}
    t.Logf("VOD_FMP4_CHECK kind=%s mode=%s video=%s seek=true frame_counts=true decoded_video_audio=true",tc.kind,mode,wantVideo)
   }
   t.Logf("INDEXED_VOD_CONVERSION kind=%s mode=%s output=%s size=%dx%d frame_counts=verified seek=true audio_conversion=%t",tc.kind,mode,wantVideo,wantW,wantH,tc.audio)
   if wantProfile!=""{t.Logf("VOD_H264_PROFILE_CHECK kind=%s profile=%s level=%d seek=true decoded_video_audio=true",tc.kind,wantProfile,wantLevel)}
   if mode=="fps"{t.Logf("VOD_FPS_CAP_CHECK kind=%s source=24 output=%g seek=true frame_counts=true decoded_video_audio=true",tc.kind,wantFPS)}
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
 check(0,852,480)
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


func TestH264ProfileAndLevelNegotiation(t *testing.T){
 caps:=videoConversionCaps{h264:true,toneMap:true,deinterlace:true,setParams:true}
 var a analysis
 a.Format.Name="mov";a.Format.BitRate="16000000"
 a.Streams=[]probeStream{
  {Index:0,Type:"video",Codec:"hevc",Width:1920,Height:1080,Pixel:"yuv420p",FPS:"25/1",FieldOrder:"progressive",Transfer:"bt709",BitRate:"15000000"},
  {Index:1,Type:"audio",Codec:"aac",Channels:2,BitRate:"128000"},
 }
 p:=&deviceProfile{TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Container:"ts",VideoCodec:"h264",AudioCodec:"aac"}}}
 for _,tc:=range []struct{allowed,profile string;level string;wantLevel,w,h int}{
  {"high|main|baseline","high","41",41,1920,1080},
  {"main|baseline","main","31",31,1280,720},
  {"baseline","baseline","30",30,852,480},
  {"constrainedbaseline","baseline","30",30,852,480},
 }{
  p.CodecProfiles=[]codecProfile{{Type:"Video",Codec:"h264",Container:"ts",Conditions:[]condition{
   {Property:"VideoProfile",Condition:"EqualsAny",Value:wireText(tc.allowed),IsRequired:true},
   {Property:"VideoLevel",Condition:"LessThanEqual",Value:wireText(tc.level),IsRequired:true},
  }}}
  plan,ok:=convertVideoPlan(p,&a,playbackRequest{},0,caps)
  if !ok||plan.encode==nil{t.Fatalf("profile %s level %s rejected",tc.allowed,tc.level)}
  e:=plan.encode
  if e.profile!=tc.profile||e.level!=tc.wantLevel||e.width!=tc.w||e.height!=tc.h||e.fps!=25{t.Fatalf("profile/level %s: %+v",tc.allowed,e)}
  if !strings.Contains(strings.Join(e.liveArgs()," "),"-profile:v "+tc.profile){t.Fatal("encoder profile ignored")}
  var factor int64=1000;if e.profile=="high"{factor=1250}
  for _,l:=range h264Levels{if l.level==e.level&&(e.peak>l.rate*factor||e.buffer>l.buffer*factor||e.bitrate>e.peak){t.Fatal("level rate/buffer exceeded")}}
 }
 // Equality pins the actual level even when a smaller one fits.
 p.CodecProfiles=nil
 p.TranscodingProfiles[0].Conditions=[]condition{
  {Property:"VideoProfile",Condition:"Equals",Value:"Main",IsRequired:true},
  {Property:"VideoLevel",Condition:"Equals",Value:"32",IsRequired:true},
 }
 a.Streams[0].Width=320;a.Streams[0].Height=240
 plan,ok:=convertVideoPlan(p,&a,playbackRequest{},0,caps)
 if !ok||plan.encode.profile!="main"||plan.encode.level!=32{t.Fatal("exact level condition not honored")}
 p.TranscodingProfiles[0].Conditions[1].Value="20"
 if _,ok=convertVideoPlan(p,&a,playbackRequest{},0,caps);ok{t.Fatal("unsupported level advertised")}
 p.TranscodingProfiles[0].Conditions[0].Value="High 10"
 p.TranscodingProfiles[0].Conditions[1].Value="41"
 if _,ok=convertVideoPlan(p,&a,playbackRequest{},0,caps);ok{t.Fatal("unsupported profile advertised")}
 // Conflicting conditions cannot be bypassed by choosing High.
 p.TranscodingProfiles[0].Conditions=[]condition{{Property:"VideoProfile",Condition:"Equals",Value:"High",IsRequired:true}}
 p.CodecProfiles=[]codecProfile{{Type:"Video",Codec:"h264",Conditions:[]condition{{Property:"VideoProfile",Condition:"Equals",Value:"Main",IsRequired:true}}}}
 if _,ok=convertVideoPlan(p,&a,playbackRequest{},0,caps);ok{t.Fatal("conflicting required profiles accepted")}
 // The compatible original H.264 can still pass without encoding.
 p.CodecProfiles=nil
 p.TranscodingProfiles[0].Conditions=[]condition{
  {Property:"VideoProfile",Condition:"Equals",Value:"baseline",IsRequired:true},
  {Property:"VideoLevel",Condition:"LessThanEqual",Value:"30",IsRequired:true},
 }
 a.Streams[0].Codec="h264";a.Streams[0].Profile="Constrained Baseline";a.Streams[0].Level=30
 plan,ok=copyVideoPlan(p,&a,playbackRequest{},0)
 if !ok||plan.encode!=nil{t.Fatal("compatible baseline copy lost")}
 a.Streams[0].Profile="Baseline"
 p.TranscodingProfiles[0].Conditions[0].Value="Constrained Baseline"
 if _,ok=copyVideoPlan(p,&a,playbackRequest{},0);ok{t.Fatal("unconstrained baseline treated as constrained")}
}


func TestVideoFrameRateNegotiation(t *testing.T){
 caps:=videoConversionCaps{h264:true,toneMap:true,deinterlace:true,setParams:true,fpsFilter:true}
 var a analysis
 a.Format.Name="mpegts";a.Format.BitRate="5000000"
 a.Streams=[]probeStream{
  {Index:0,Type:"video",Codec:"h264",Width:1920,Height:1080,Pixel:"yuv420p",FPS:"50/1",RealFPS:"50/1",FieldOrder:"progressive",Transfer:"bt709",BitRate:"4500000"},
  {Index:1,Type:"audio",Codec:"aac",Channels:2,BitRate:"128000"},
 }
 p:=&deviceProfile{DirectPlayProfiles:[]directProfile{{Type:"Video",Container:"ts",VideoCodec:"h264",AudioCodec:"aac"}},TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Container:"ts",VideoCodec:"h264",AudioCodec:"aac"}}}
 plan,ok:=convertVideoPlan(p,&a,playbackRequest{},0,caps)
 if !ok||plan.encode.fps!=50||plan.encode.rateReduced||strings.Contains(plan.encode.filters(),"fps="){t.Fatal("original cadence lost")}
 if _,ok=copyVideoPlan(p,&a,playbackRequest{},0);!ok{t.Fatal("compatible original copy lost")}
 p.CodecProfiles=[]codecProfile{{Type:"Video",Codec:"h264",Container:"ts",Conditions:[]condition{
  {Property:"VideoFramerate",Condition:"LessThanEqual",Value:"30",IsRequired:true},
  {Property:"VideoLevel",Condition:"LessThanEqual",Value:"41",IsRequired:true},
 }}}
 p.TranscodingProfiles[0].Conditions=[]condition{{Property:"VideoFramerate",Condition:"LessThanEqual",Value:"25",IsRequired:true}}
 if profileAccepts(p,&a,"ts",0,nil,nil){t.Fatal("over-rate direct play accepted")}
 if _,ok=copyVideoPlan(p,&a,playbackRequest{},0);ok{t.Fatal("over-rate remux accepted")}
 plan,ok=convertVideoPlan(p,&a,playbackRequest{},0,caps)
 if !ok||plan.encode.fps!=25||!plan.encode.rateReduced||plan.encode.width!=1920||plan.encode.height!=1080||plan.encode.level>41||!strings.Contains(strings.Join(plan.encode.liveArgs()," "),"-r 25 ")||!strings.Contains(plan.encode.filters(),"fps=fps=25,"){t.Fatal("frame rate and level constraints not combined")}
 withoutFPS:=caps;withoutFPS.fpsFilter=false
 if _,ok=convertVideoPlan(p,&a,playbackRequest{},0,withoutFPS);ok{t.Fatal("reduced cadence advertised without FFmpeg fps filter")}
 p.TranscodingProfiles[0].Conditions[0].Condition="Equals"
 p.TranscodingProfiles[0].Conditions[0].Value="12.5"
 plan,ok=convertVideoPlan(p,&a,playbackRequest{},0,caps)
 if !ok||plan.encode.fps!=12.5||!strings.Contains(plan.encode.filters(),"fps=fps=12.5,"){t.Fatal("fractional FPS equality or filter rejected")}
 p.TranscodingProfiles[0].Conditions[0].Value="60"
 if _,ok=convertVideoPlan(p,&a,playbackRequest{},0,caps);ok{t.Fatal("conflicting cadence constraints accepted")}
 p.CodecProfiles=nil
 p.TranscodingProfiles[0].Conditions[0].Value="60"
 if _,ok=convertVideoPlan(p,&a,playbackRequest{},0,caps);ok{t.Fatal("cadence unnecessarily increased")}
 p.TranscodingProfiles[0].Conditions=nil
 v:=&a.Streams[0]
 v.FPS="0/0";v.RealFPS="30000/1001"
 plan,ok=convertVideoPlan(p,&a,playbackRequest{},0,caps)
 if !ok||math.Abs(plan.encode.fps-30000.0/1001)>0.000001{t.Fatal("reference rate not used")}
 if _,exists:=v.dto()["AverageFrameRate"];exists{t.Fatal("unknown average was invented")}
 if v.dto()["RealFrameRate"]!=30000.0/1001{t.Fatal("reference rate not reported")}
 for _,bad:=range []string{"0/0","90000/1","NaN/1","1/NaN","Inf/1","1/0"}{
  v.FPS=bad;v.RealFPS=bad
  if _,ok=convertVideoPlan(p,&a,playbackRequest{},0,caps);ok{t.Fatalf("unknown cadence accepted: %s",bad)}
 }
 v.FPS="50/1";v.RealFPS="50/1"
 p.TranscodingProfiles[0].Conditions=[]condition{{Property:"VideoFramerate",Condition:"LessThanEqual",Value:"0.1",IsRequired:true}}
 if _,ok=convertVideoPlan(p,&a,playbackRequest{},0,caps);ok{t.Fatal("impossible cadence for HLS accepted")}
}


// The regression from CI #46868568640 was a test sending the TS
// codec restriction to an MP4 output. Ensure scoped restrictions apply
// only to their own format, including the HLS SubContainer spelling.
func TestHLSFrameRateCapsAreContainerScoped(t *testing.T){
 caps:=videoConversionCaps{h264:true,toneMap:true,deinterlace:true,setParams:true,fpsFilter:true,fmp4:true}
 var a analysis
 a.Format.Name="mov";a.Format.BitRate="5000000"
 a.Streams=[]probeStream{
  {Index:0,Type:"video",Codec:"hevc",Width:320,Height:240,Pixel:"yuv420p",FPS:"24/1",RealFPS:"24/1",FieldOrder:"progressive",Transfer:"bt709",BitRate:"4500000"},
  {Index:1,Type:"audio",Codec:"aac",Channels:2,BitRate:"128000"},
 }
 p:=&deviceProfile{TranscodingProfiles:[]transcodeProfile{
  {Type:"Video",Protocol:"hls",Container:"ts",VideoCodec:"h264",AudioCodec:"aac"},
  {Type:"Video",Protocol:"hls",Container:"mp4",VideoCodec:"h264",AudioCodec:"aac"},
 },CodecProfiles:[]codecProfile{
  {Type:"Video",Codec:"h264",Container:"ts",Conditions:[]condition{{Property:"VideoFramerate",Condition:"LessThanEqual",Value:"18",IsRequired:true}}},
  {Type:"Video",Codec:"h264",Container:"mp4",Conditions:[]condition{{Property:"VideoFramerate",Condition:"LessThanEqual",Value:"12",IsRequired:true}}},
 }}
 check:=func(output string,want float64){
  t.Helper()
  plan,ok:=hlsTrackPlan(p,&a,playbackRequest{},0,true,caps,output)
  if !ok||plan.encode==nil||plan.outputContainer()!=output{t.Fatalf("missing %s conversion plan",output)}
  if plan.encode.fps!=want||plan.encode.rateReduced!=(want<24){t.Fatalf("%s cadence=%v want=%v",output,plan.encode.fps,want)}
 }
 check("ts",18);check("mp4",12)
 p.CodecProfiles[1].Container="hls";p.CodecProfiles[1].SubContainer="mp4"
 check("ts",18);check("mp4",12)
 p.CodecProfiles=p.CodecProfiles[:1]
 check("ts",18);check("mp4",24)
}
