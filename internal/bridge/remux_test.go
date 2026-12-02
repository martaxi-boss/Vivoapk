package bridge

import(
 "bytes"
 "context"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "strings"
 "sync"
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
 return generatedLiveTS(t,ff,audio,"h264",10)
}
func generatedLiveTS(t *testing.T,ff,audio,video string,duration int)[]byte{
 t.Helper()
 return generatedLiveTSChannels(t,ff,audio,video,duration,1)
}
func generatedLiveTSChannels(t *testing.T,ff,audio,video string,duration,channels int)[]byte{
 t.Helper()
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 rate:="25";if video=="interlaced"{rate="50"}
 source,bitrate:="sine=frequency=1000:sample_rate=48000","128k"
 if channels==6{
  source="aevalsrc=0.1*sin(2*PI*440*t)|0.1*sin(2*PI*550*t)|0.1*sin(2*PI*660*t)|0.1*sin(2*PI*110*t)|0.1*sin(2*PI*770*t)|0.1*sin(2*PI*880*t):s=48000:c=5.1"
  bitrate="448k"
 }
 args:=[]string{"-hide_banner","-loglevel","error","-f","lavfi","-i","testsrc2=size=320x180:rate="+rate,"-f","lavfi","-i",source,"-t",fmt.Sprint(duration)}
 switch video{
 case "hevc":
  args=append(args,"-c:v","libx265","-preset","ultrafast","-pix_fmt","yuv420p","-x265-params","pools=none:frame-threads=1:log-level=error:keyint=50:min-keyint=50:scenecut=0:open-gop=0")
 case "interlaced":
  args=append(args,"-vf","tinterlace=interleave_top","-c:v","libx264","-preset","ultrafast","-threads","1","-pix_fmt","yuv420p","-flags","+ilme+ildct","-x264-params","tff=1:keyint=50:min-keyint=50:scenecut=0:open-gop=0")
 default:
  args=append(args,"-c:v","libx264","-preset","ultrafast","-threads","1","-pix_fmt","yuv420p","-g","50","-sc_threshold","0")
 }
 encoder:=audio;if audio=="mp3"{encoder="libmp3lame"}
 args=append(args,"-c:a",encoder,"-b:a",bitrate,"-f","mpegts","pipe:1")
 cmd:=exec.CommandContext(ctx,ff,args...)
 raw,e:=cmd.Output();if e!=nil||len(raw)<188{t.Fatalf("generate authorized synthetic media: %v",e)};return raw
}
func inspectTS(t *testing.T,fp string,data []byte)(string,string,int,int){
 t.Helper()
 return inspectRemuxMedia(t,fp,data,"mpegts")
}
func inspectRemuxMedia(t *testing.T,fp string,data []byte,format string)(string,string,int,int){
 t.Helper()
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,fp,"-v","error","-show_entries","stream=codec_type,codec_name,width,height","-of","json","-f",format,"-i","pipe:0")
 cmd.Stdin=bytes.NewReader(data);raw,e:=cmd.Output();if e!=nil{t.Fatal("cannot read generated output")}
 var a analysis;if json.Unmarshal(raw,&a)!=nil{t.Fatal("codec report")}
 var v,c string;var width,height int
 for _,s:=range a.Streams{if s.Type=="video"{v,width,height=s.Codec,s.Width,s.Height};if s.Type=="audio"{c=s.Codec}}
 return v,c,width,height
}
func TestRealMediaDirectAndHLSFallback(t *testing.T){
 ff,fp:=realTools(t)
 for _,tc:=range []struct{name,codec,video string;fallback,forceAudio,forceVideo,convertVideo,held,recovery,copyAudio,frameCap bool;sourceChannels,maxChannels int;h264Profile string;h264Level int;fpsCap string;fmp4,sourceHLS,sourceMaster,sourceFragmented,sourceRanged,sourceDirect,nativeAndroid bool;hlsVideo string;minSegments int}{
  {name:"direct_h264_aac",codec:"aac",video:"h264"},
  {name:"direct_hevc_aac",codec:"aac",video:"hevc"},
  {name:"remux_h264_aac",codec:"aac",video:"h264",fallback:true},
  {name:"android_native_live_ts_copy",codec:"aac",video:"h264",fallback:true,nativeAndroid:true},
  {name:"android_native_hls_direct",codec:"aac",video:"h264",sourceHLS:true,sourceDirect:true,nativeAndroid:true},
  {name:"audio_only_conversion",codec:"ac3",video:"h264",fallback:true},
  {name:"requested_audio_conversion",codec:"aac",video:"h264",fallback:true,forceAudio:true},
  {name:"live_hevc_conversion",codec:"aac",video:"hevc",fallback:true,convertVideo:true},
  {name:"live_hevc_ac3_held_open",codec:"ac3",video:"hevc",fallback:true,convertVideo:true,held:true},
  {name:"live_interlaced_conversion",codec:"aac",video:"interlaced",fallback:true,convertVideo:true},
  {name:"requested_video_conversion",codec:"aac",video:"h264",fallback:true,forceVideo:true,convertVideo:true},
  {name:"live_copy_recovery",codec:"aac",video:"h264",fallback:true,held:true,recovery:true},
  {name:"live_conversion_recovery",codec:"ac3",video:"hevc",fallback:true,convertVideo:true,held:true,recovery:true},
  {name:"live_ac3_surround_conversion",codec:"ac3",video:"h264",fallback:true,sourceChannels:6,maxChannels:6},
  {name:"live_ac3_stereo_conversion",codec:"ac3",video:"h264",fallback:true,sourceChannels:6,maxChannels:2},
  {name:"live_ac3_surround_copy",codec:"ac3",video:"h264",fallback:true,copyAudio:true,sourceChannels:6,maxChannels:6},
  {name:"live_eac3_copy",codec:"eac3",video:"h264",fallback:true,copyAudio:true},
  {name:"live_mp3_copy",codec:"mp3",video:"h264",fallback:true,copyAudio:true},
  {name:"live_frame_cap",codec:"aac",video:"h264",fallback:true,convertVideo:true,frameCap:true},
  {name:"live_main_level31",codec:"aac",video:"hevc",fallback:true,convertVideo:true,h264Profile:"Main",h264Level:31},
  {name:"live_baseline_level30",codec:"aac",video:"hevc",fallback:true,convertVideo:true,h264Profile:"Constrained Baseline",h264Level:30},
  {name:"live_fractional_fps_cap",codec:"aac",video:"h264",fallback:true,convertVideo:true,fpsCap:"12.5"},
  {name:"live_fmp4_h264_copy",codec:"aac",video:"h264",fallback:true,fmp4:true,hlsVideo:"h264"},
  {name:"live_fmp4_hevc_copy",codec:"aac",video:"hevc",fallback:true,fmp4:true,hlsVideo:"hevc"},
  {name:"live_fmp4_hevc_ac3_conversion",codec:"ac3",video:"hevc",fallback:true,fmp4:true,hlsVideo:"h264",convertVideo:true},
  {name:"live_fmp4_ac3_copy",codec:"ac3",video:"h264",fallback:true,fmp4:true,hlsVideo:"h264",copyAudio:true},
  {name:"live_fmp4_eac3_copy",codec:"eac3",video:"h264",fallback:true,fmp4:true,hlsVideo:"h264",copyAudio:true},
  {name:"live_fmp4_mp3_copy",codec:"mp3",video:"h264",fallback:true,fmp4:true,hlsVideo:"h264",copyAudio:true},
  {name:"live_fmp4_recovery",codec:"aac",video:"h264",fallback:true,fmp4:true,hlsVideo:"h264",held:true,recovery:true},
  {name:"source_hls_ts_copy",codec:"aac",video:"h264",fallback:true,sourceHLS:true},
  {name:"source_hls_ts_conversion",codec:"ac3",video:"hevc",fallback:true,sourceHLS:true,convertVideo:true},
  {name:"source_hls_master_copy",codec:"aac",video:"h264",fallback:true,sourceHLS:true,sourceMaster:true},
  {name:"source_hls_master_conversion",codec:"ac3",video:"hevc",fallback:true,sourceHLS:true,sourceMaster:true,convertVideo:true},
  {name:"source_hls_fmp4_copy",codec:"aac",video:"h264",fallback:true,sourceHLS:true,sourceFragmented:true},
  {name:"source_hls_fmp4_conversion",codec:"aac",video:"hevc",fallback:true,sourceHLS:true,sourceFragmented:true,convertVideo:true},
  {name:"source_hls_ts_byterange_copy",codec:"aac",video:"h264",fallback:true,sourceHLS:true,sourceRanged:true},
  {name:"source_hls_fmp4_byterange_copy",codec:"aac",video:"h264",fallback:true,sourceHLS:true,sourceFragmented:true,sourceRanged:true},
  {name:"source_hls_fmp4_byterange_conversion",codec:"aac",video:"hevc",fallback:true,sourceHLS:true,sourceFragmented:true,sourceRanged:true,convertVideo:true},
  {name:"source_hls_ts_byterange_direct",codec:"aac",video:"h264",sourceHLS:true,sourceRanged:true,sourceDirect:true},
  {name:"source_hls_fmp4_byterange_direct",codec:"aac",video:"h264",sourceHLS:true,sourceFragmented:true,sourceRanged:true,sourceDirect:true},
  {name:"source_hls_master_initial_window",codec:"aac",video:"h264",fallback:true,sourceHLS:true,sourceMaster:true,minSegments:3},
 }{
  t.Run(tc.name,func(t *testing.T){
   duration:=10;if tc.held{duration=16}
   original:=generatedLiveTSChannels(t,ff,tc.codec,tc.video,duration,max(tc.sourceChannels,1))
   var sourceInit,sourceFragment []byte
   if tc.sourceFragmented{
    // Use FFmpeg itself to create a finite, complete fMP4 init and media.
    // Test fixture only; the connector creates no media files.
    ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
    // MPEG-TS carries AAC in ADTS. MP4 requires AudioSpecificConfig;
    // delay_moov ensures the first packet supplies it before init is written.
    cmd:=exec.CommandContext(ctx,ff,"-hide_banner","-loglevel","error","-f","mpegts","-i","pipe:0","-c","copy","-bsf:a","aac_adtstoasc","-movflags","delay_moov+frag_keyframe+default_base_moof","-f","mp4","pipe:1")
    var diagnostics bytes.Buffer;cmd.Stderr=&diagnostics
    cmd.Stdin=bytes.NewReader(original);raw,e:=cmd.Output();cancel();if e!=nil{t.Fatalf("generate fMP4 input: %v: %s",e,diagnostics.String())}
    pos:=0
    for pos+8<=len(raw){
     n:=int(binary.BigEndian.Uint32(raw[pos:pos+4]));if n<8||n>len(raw)-pos{t.Fatal("bad fixture box")}
     if string(raw[pos+4:pos+8])=="moof"{break}
     pos+=n
    }
    sourceInit,sourceFragment=raw[:pos],raw[pos:]
    if !validLiveInit(sourceInit)||len(sourceFragment)<8{t.Fatal("invalid fixture initialization")}
   }
   var rangedSource []byte
   if tc.sourceRanged{
    if tc.sourceFragmented{rangedSource=append(append([]byte(nil),sourceInit...),sourceFragment...)}else{rangedSource=append(make([]byte,188),original...)}
   }
   var streamRequests atomic.Int32
   var originClosedOnce atomic.Bool
   releaseFixture:=make(chan struct{})
   originClosed:=make(chan struct{})
   f:=&fixture{}
   f.server=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    if tc.sourceMaster&&r.URL.Path=="/live/alice/correct-password/1.m3u8"{
     w.Header().Set("Content-Type","application/vnd.apple.mpegurl")
     fmt.Fprint(w,"#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=4000000,RESOLUTION=160x90\nlow\n#EXT-X-STREAM-INF:BANDWIDTH=2000000,RESOLUTION=320x180\nhigh\n")
     return
    }
    if tc.sourceHLS&&(!tc.sourceMaster&&r.URL.Path=="/live/alice/correct-password/1.m3u8"||tc.sourceMaster&&r.URL.Path=="/live/alice/correct-password/high"){
     w.Header().Set("Content-Type","application/vnd.apple.mpegurl")
     if tc.sourceRanged{
      if tc.sourceFragmented{
       fmt.Fprintf(w,"#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-TARGETDURATION:10\n#EXT-X-MEDIA-SEQUENCE:0\n#EXT-X-MAP:URI=\"combined\",BYTERANGE=\"%d@0\"\n#EXTINF:10,\n#EXT-X-BYTERANGE:%d@%d\ncombined\n#EXT-X-ENDLIST\n",len(sourceInit),len(sourceFragment),len(sourceInit))
      }else{
       fmt.Fprintf(w,"#EXTM3U\n#EXT-X-VERSION:4\n#EXT-X-TARGETDURATION:10\n#EXT-X-MEDIA-SEQUENCE:0\n#EXTINF:10,\n#EXT-X-BYTERANGE:%d@188\ncombined\n#EXT-X-ENDLIST\n",len(original))
      }
     }else if tc.sourceFragmented{
      fmt.Fprint(w,"#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-TARGETDURATION:10\n#EXT-X-MEDIA-SEQUENCE:0\n#EXT-X-MAP:URI=\"init\"\n#EXTINF:10,\nchunk\n#EXT-X-ENDLIST\n")
     }else{fmt.Fprint(w,"#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:10\n#EXT-X-MEDIA-SEQUENCE:0\n#EXTINF:10,\nsource.ts\n#EXT-X-ENDLIST\n")}
     return
    }
    if tc.sourceRanged&&r.URL.Path=="/live/alice/correct-password/combined"{
     streamRequests.Add(1)
     rg:=r.Header.Get("Range");span,ok:=requestedSpan(rg,int64(len(rangedSource)))
     if rg==""||!ok{w.WriteHeader(416);return}
     if tc.sourceFragmented{w.Header().Set("Content-Type","video/mp4")}else{w.Header().Set("Content-Type","video/mp2t")}
     w.Header().Set("Content-Range",fmt.Sprintf("bytes %d-%d/%d",span.start,span.end,span.total))
     w.Header().Set("Content-Length",fmt.Sprint(span.length()));w.WriteHeader(206);_,_=w.Write(rangedSource[span.start:span.end+1]);return
    }
    if tc.sourceFragmented&&r.URL.Path=="/live/alice/correct-password/init"{w.Header().Set("Content-Type","video/mp4");_,_=w.Write(sourceInit);return}
    if tc.sourceFragmented&&r.URL.Path=="/live/alice/correct-password/chunk"{streamRequests.Add(1);w.Header().Set("Content-Type","video/mp4");_,_=w.Write(sourceFragment);return}
    if !tc.sourceHLS&&r.URL.Path=="/live/alice/correct-password/1.ts"||tc.sourceHLS&&r.URL.Path=="/live/alice/correct-password/source.ts"{
     n:=streamRequests.Add(1)
     // Recovery fixture: analysis, first live run ends at EOF, a
     // temporary 503, then a new feed which remains open until Stop.
     if tc.recovery&&n==3{w.WriteHeader(http.StatusServiceUnavailable);return}
     w.Header().Set("Content-Type","video/mp2t")
     // The established fixtures serve a finite analysis body on the first
     // request; continuous handoff is exercised separately below.
     if !tc.sourceHLS&&n==1{w.Header().Set("Content-Length",fmt.Sprint(len(original)))}
     _,_=w.Write(original)
     if tc.held&&(!tc.recovery&&n>1||tc.recovery&&n>=4){
      w.(http.Flusher).Flush()
      select{case <-r.Context().Done():if originClosedOnce.CompareAndSwap(false,true){close(originClosed)};case <-releaseFixture:}
     }
     return
    }
    q:=r.URL.Query()
    if r.URL.Path!="/player_api.php"||q.Get("password")!="correct-password"{w.WriteHeader(403);return}
    switch q.Get("action"){
    case "":
     format:="ts";if tc.sourceHLS{format="m3u8"}
     fmt.Fprintf(w,"{\"user_info\":{\"auth\":1,\"status\":\"Active\",\"exp_date\":null,\"max_connections\":1,\"allowed_output_formats\":[%q]}}",format)
    case "get_live_categories":fmt.Fprint(w,"[]")
    case "get_live_streams":fmt.Fprint(w,"[{\"stream_id\":1,\"name\":\"Authorized synthetic channel\",\"num\":1}]")
    case "get_vod_categories","get_series_categories","get_vod_streams","get_series":fmt.Fprint(w,"[]")
    default:w.WriteHeader(400)
    }
   }))
   defer f.server.Close()
   defer close(releaseFixture)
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
   if tc.sourceDirect{profile.DirectPlayProfiles[0].Container="hls"}
   if tc.minSegments>0{profile.TranscodingProfiles[0].MinSegments=wireText(fmt.Sprint(tc.minSegments))}
   if tc.maxChannels>0{profile.TranscodingProfiles[0].MaxAudioChannels=wireText(fmt.Sprint(tc.maxChannels))}
   wantAudio:="aac"
   if tc.copyAudio{
    // AAC is listed first, but the compatible original audio must win.
    profile.TranscodingProfiles[0].AudioCodec="aac,"+tc.codec
    wantAudio=tc.codec
   }
   if !tc.fallback&&tc.video=="hevc"{profile.DirectPlayProfiles[0].VideoCodec="hevc"}
   if tc.fallback&&tc.codec=="aac"&&!tc.forceVideo&&!tc.nativeAndroid{profile.DirectPlayProfiles[0].Container="mp4"}
   header:=""
   if tc.nativeAndroid{
    profile.Name=nativeAndroidApp
    header=strings.Replace(strings.Replace(deviceHeader,"Client=\"Jellyfin\"","Client=\"Jellyfin for Android\"",1),"Version=\"1\"","Version=\"2.7.3\"",1)
    if !tc.sourceDirect{profile.DirectPlayProfiles[0].Container="mpegts"}
   }
   if tc.video=="interlaced"{profile.TranscodingProfiles[0].Conditions=[]condition{{Property:"IsInterlaced",Condition:"Equals",Value:"false",IsRequired:true}}}
   wantW,wantH:=320,180
   if tc.frameCap{
    wantW,wantH=256,144
    profile.TranscodingProfiles[0].Conditions=[]condition{
     {Property:"Width",Condition:"LessThanEqual",Value:"256",IsRequired:true},
     {Property:"Height",Condition:"LessThanEqual",Value:"144",IsRequired:true},
    }
   }
   if tc.h264Profile!=""{
    profile.TranscodingProfiles[0].Conditions=append(profile.TranscodingProfiles[0].Conditions,
     condition{Property:"VideoProfile",Condition:"Equals",Value:wireText(tc.h264Profile),IsRequired:true},
     condition{Property:"VideoLevel",Condition:"Equals",Value:wireText(fmt.Sprint(tc.h264Level)),IsRequired:true})
   }
   if tc.fpsCap!=""{
    profile.TranscodingProfiles[0].Conditions=append(profile.TranscodingProfiles[0].Conditions,condition{Property:"VideoFramerate",Condition:"LessThanEqual",Value:wireText(tc.fpsCap),IsRequired:true})
   }
   wantVideo,format:="h264","mpegts"
   if tc.fmp4{
    wantVideo,format=tc.hlsVideo,"mp4"
    profile.TranscodingProfiles[0].Container="mp4"
    profile.TranscodingProfiles[0].VideoCodec=wantVideo
    tag:="avc1";if wantVideo=="hevc"{tag="hvc1"}
    profile.CodecProfiles=[]codecProfile{{Type:"Video",Codec:wantVideo,Container:"hls",SubContainer:"mp4",Conditions:[]condition{
     {Property:"VideoCodecTag",Condition:"Equals",Value:wireText(tag),IsRequired:true},
    }}}
   }
   req:=playbackRequest{DeviceProfile:&profile,IsPlayback:true}
   if tc.forceVideo{allowed:=false;req.AllowVideoStreamCopy=&allowed}
   body,_:=json.Marshal(req)
   started:=time.Now()
   endpoint:="/Items/"+id+"/PlaybackInfo"
   if tc.fallback&&!tc.nativeAndroid{endpoint+="?EnableDirectStream=false"}
   if tc.forceAudio{endpoint+="&AllowAudioStreamCopy=false"}
   w=call(f.b,"POST",endpoint,string(body),header,a.AccessToken)
   var reply struct{PlaySessionId string;MediaSources []struct{Path,Protocol,TranscodingUrl,TranscodingContainer,TranscodingSubProtocol string;SupportsDirectPlay,SupportsTranscoding bool}}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.MediaSources)!=1{t.Fatalf("real analysis rejected %d: %s",w.Code,w.Body.String())}
   src:=reply.MediaSources[0];if strings.Contains(w.Body.String(),"correct-password")||strings.Contains(w.Body.String(),f.server.URL){t.Fatal("source credential leak")}
   if tc.nativeAndroid{
    if src.Protocol!="Http"{t.Fatal("live source described as a finite file")}
    if tc.fallback&&src.TranscodingSubProtocol!="hls"{t.Fatal("Android integrated player cannot read raw HTTP TS")}
    if tc.sourceDirect&&!strings.Contains(src.Path,".m3u8?"){t.Fatal("Android direct HTTP did not point to HLS")}
   }
   if !tc.fallback{
    if !src.SupportsDirectPlay||src.SupportsTranscoding{t.Fatal("direct source was converted")}
    w=call(f.b,"GET",strings.TrimPrefix(src.Path,"https://bridge.invalid"),"","","")
    if tc.sourceDirect{
     if w.Code!=200{t.Fatal("direct HLS manifest",w.Code)}
     var initURL,partURL string
     for _,line:=range strings.Split(w.Body.String(),"\n"){
      if strings.HasPrefix(line,"#EXT-X-MAP:URI=\""){initURL=strings.TrimSuffix(strings.TrimPrefix(line,"#EXT-X-MAP:URI=\""),"\"")}
      if strings.HasPrefix(line,"/Videos/"){partURL=line}
     }
     part:=call(f.b,"GET",partURL,"","","");want:=original;if tc.sourceFragmented{want=sourceFragment}
     if part.Code!=200||!bytes.Equal(part.Body.Bytes(),want){t.Fatal("direct HLS segment bytes changed",part.Code)}
     data:=part.Body.Bytes();typ:="mpegts"
     if tc.sourceFragmented{init:=call(f.b,"GET",initURL,"","","");if init.Code!=200||!bytes.Equal(init.Body.Bytes(),sourceInit){t.Fatal("direct HLS init bytes changed")};data=append(append([]byte(nil),sourceInit...),data...);typ="mp4"}
     ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
     cmd:=exec.CommandContext(ctx,ff,"-hide_banner","-loglevel","error","-xerror","-f",typ,"-i","pipe:0","-map","0:v:0","-map","0:a:0","-f","null","-");cmd.Stdin=bytes.NewReader(data);e:=cmd.Run();cancel();if e!=nil{t.Fatal("direct HLS decode",e)}
     v,c,width,height:=inspectRemuxMedia(t,fp,data,typ);if v!=tc.video||c!="aac"||width!=320||height!=180{t.Fatal("direct HLS tracks")}
    }else{
    if w.Code!=200||!bytes.Equal(w.Body.Bytes(),original){t.Fatal("direct media bytes changed")}
    v,c,width,height:=inspectTS(t,fp,w.Body.Bytes())
    if v!=tc.video||c!="aac"||width!=320||height!=180{t.Fatal("direct codec/dimensions")}
    }
   }else{
    if src.SupportsDirectPlay||!src.SupportsTranscoding||src.TranscodingUrl==""{t.Fatal("fallback negotiation")}
    f.b.media.mu.Lock();g:=f.b.media.grants[reply.PlaySessionId];f.b.media.mu.Unlock()
    if g==nil||g.live==nil||g.remux.convertAudio!=(!tc.copyAudio&&(tc.forceAudio||tc.codec!="aac"))||(g.remux.encode!=nil)!=tc.convertVideo{t.Fatal("negotiated copy/conversion behavior was ignored")}
    if tc.sourceMaster&&(!g.meta.sourceHLS||!strings.HasSuffix(g.source.Path,"/high")){t.Fatal("analyzed master variant not pinned")}
    if tc.sourceFragmented&&!g.meta.sourceFMP4{t.Fatal("fMP4 input not verified and pinned")}
    if tc.fmp4&&(!g.live.fmp4||src.TranscodingContainer!="mp4"){t.Fatal("fMP4 profile not negotiated")}
    if tc.video=="interlaced"&&!g.remux.encode.deinterlace{t.Fatal("interlace filter not negotiated")}
    if tc.frameCap&&(g.remux.encode.width!=wantW||g.remux.encode.height!=wantH){t.Fatal("frame cap not negotiated")}
    if tc.sourceChannels==6{
     wantRate:=int64(640_000);if tc.maxChannels==2{wantRate=384_000};if tc.copyAudio{wantRate=0}
     if g.remux.channels!=tc.maxChannels||g.remux.audioBitrate!=wantRate{t.Fatalf("incorrect surround negotiation: channels=%d rate=%d",g.remux.channels,g.remux.audioBitrate)}
    }
    w=call(f.b,"GET",src.TranscodingUrl,"","","")
    if w.Code!=200{
     f.b.media.mu.Lock();grant:=f.b.media.grants[reply.PlaySessionId];f.b.media.mu.Unlock()
     if grant!=nil&&grant.live!=nil{
      l:=grant.live;l.mu.Lock();t.Logf("HLS state: finished=%t closed=%t completed_segments=%d pending=%t published=%t",l.finished,l.closed,len(l.segments),l.pending!=nil,l.published!=nil);l.mu.Unlock()
     }
     t.Fatalf("real HLS manifest status=%d",w.Code)
    }
    if tc.minSegments>0{
     count:=0;for _,line:=range strings.Split(w.Body.String(),"\n"){if strings.HasPrefix(line,"/Videos/"){count++}}
     if count<tc.minSegments{t.Fatal("initial window offered too soon",count)}
    }
    // For the held-open channel require several published segments
    // while the same origin connection is still open, not just EOF.
    var segments []string
    var maps map[string]string
    g.live.mu.Lock();initialLast:=g.live.published.last;g.live.mu.Unlock()
    deadline:=time.Now().Add(10*time.Second)
    for{
     segments=nil;maps=map[string]string{};init:=""
     for _,line:=range strings.Split(w.Body.String(),"\n"){
      if strings.HasPrefix(line,"#EXT-X-MAP:URI=\"")&&strings.HasSuffix(line,"\""){init=strings.TrimSuffix(strings.TrimPrefix(line,"#EXT-X-MAP:URI=\""),"\"")}
      if strings.HasPrefix(line,"/Videos/"){segments=append(segments,line);maps[line]=init}
     }
     if strings.Contains(w.Body.String(),"127.0.0.1")||strings.Contains(w.Body.String(),"correct-password"){t.Fatal("invalid private HLS playlist")}
     if strings.Contains(w.Body.String(),"#EXT-X-ENDLIST"){t.Fatal("interrupted live stream advertised as finite")}
     recovered:=!tc.recovery||streamRequests.Load()>=4&&strings.Contains(w.Body.String(),"#EXT-X-DISCONTINUITY")
     if recovered&&(!tc.held&&len(segments)>0||tc.held&&len(segments)>=3){break}
     if time.Now().After(deadline)||w.Code!=200{
      l:=g.live;l.mu.Lock()
      first,last,pendingFirst,pendingLast:=int64(-1),int64(-1),int64(-1),int64(-1)
      if l.published!=nil{first,last=l.published.first,l.published.last}
      if l.pending!=nil{pendingFirst,pendingLast=l.pending.first,l.pending.last}
      t.Logf("HLS stalled window: requests=%d generation=%d published=%d..%d pending=%d..%d stored=%v discontinuities=%d bytes=%d",streamRequests.Load(),l.generation,first,last,pendingFirst,pendingLast,l.order,l.discontinuities,l.bytes)
      l.mu.Unlock()
      t.Fatal("no complete live segment window")
     }
     time.Sleep(20*time.Millisecond)
     w=call(f.b,"GET",src.TranscodingUrl,"","","")
    }
    if tc.recovery{
     g.live.mu.Lock();last,discontinuities:=g.live.published.last,g.live.discontinuities;g.live.mu.Unlock()
     if last<=initialLast||discontinuities!=1||streamRequests.Load()!=4{t.Fatal("recovery reset sequence, lost discontinuity or retried unnecessarily")}
     t.Logf("LIVE_RECOVERY_CHECK video=%s initial_last=%d recovered_last=%d requests=%d discontinuities=%d",tc.video,initialLast,last,streamRequests.Load(),discontinuities)
    }
    if tc.held{
     g.live.mu.Lock();running:=g.live.running&&!g.live.finished&&!g.live.closed;g.live.mu.Unlock()
     f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock()
     if !running||active!=1{t.Fatal("live conversion did not retain exactly one authorized origin connection")}
     select{case <-originClosed:t.Fatal("origin closed before Stop");default:}
    }else{segments=segments[len(segments)-1:]}
    for _,segment:=range segments{
     w=call(f.b,"GET",segment,"","","")
     if w.Code!=200{t.Fatalf("actual HLS segment missing: %d",w.Code)}
     data:=w.Body.Bytes()
     if tc.fmp4{
      if maps[segment]==""||!strings.HasPrefix(maps[segment],"/Videos/")||w.Header().Get("Content-Type")!="video/mp4"{t.Fatal("missing or unsafe fMP4 map")}
      init:=call(f.b,"GET",maps[segment],"","","")
      if init.Code!=200||init.Header().Get("Content-Type")!="video/mp4"||!validLiveInit(init.Body.Bytes()){t.Fatal("fMP4 initialization unavailable")}
      data=append(append([]byte(nil),init.Body.Bytes()...),data...)
      ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
      probe:=exec.CommandContext(ctx,fp,"-v","error","-f","mp4","-select_streams","v:0","-show_entries","stream=codec_tag_string","-of","json","-i","pipe:0")
      probe.Stdin=bytes.NewReader(data);raw,err:=probe.Output();cancel()
      var info analysis
      tag:="avc1";if wantVideo=="hevc"{tag="hvc1"}
      if err!=nil||json.Unmarshal(raw,&info)!=nil||len(info.Streams)!=1||info.Streams[0].CodecTag!=tag{t.Fatalf("incorrect MP4 codec tag: %s",raw)}
     }
     v,c,width,height:=inspectRemuxMedia(t,fp,data,format)
     if v!=wantVideo||c!=wantAudio||width!=wantW||height!=wantH{t.Fatalf("fallback changed video resolution or wrong audio: %s/%s %dx%d",v,c,width,height)}
     if tc.sourceChannels==6{
      ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
      probe:=exec.CommandContext(ctx,fp,"-v","error","-f","mpegts","-select_streams","a:0","-show_entries","stream=codec_name,channels","-of","json","-i","pipe:0")
      probe.Stdin=bytes.NewReader(data);raw,err:=probe.Output();cancel()
      var a analysis
      if err!=nil||json.Unmarshal(raw,&a)!=nil||len(a.Streams)!=1||a.Streams[0].Channels!=tc.maxChannels{t.Fatalf("wrong audio channels: %s",raw)}
      if !tc.copyAudio{t.Logf("LIVE_AUDIO_CHANNELS_CHECK source=ac3 source_channels=6 output=aac output_channels=%d negotiated_bitrate=%d",tc.maxChannels,g.remux.audioBitrate)}
     }
     // Decode actual independently requested media, not MIME/codec only.
     ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
     cmd:=exec.CommandContext(ctx,ff,"-hide_banner","-loglevel","error","-xerror","-f",format,"-i","pipe:0","-map","0:v:0","-map","0:a:0","-f","null","-")
     cmd.Stdin=bytes.NewReader(data);cmd.Stdout=bytes.NewBuffer(nil);e=cmd.Run();cancel()
     if e!=nil{t.Fatal("HLS video/audio decode failed")}
     if tc.copyAudio{t.Logf("LIVE_AUDIO_COPY_CHECK codec=%s source_channels=%d converted=false decoded_video_audio=true",c,max(tc.sourceChannels,1))}
     if tc.fmp4{t.Logf("LIVE_FMP4_CHECK video=%s audio=%s conversion=%t recovery=%t map=true decoded_video_audio=true",v,c,tc.convertVideo,tc.recovery)}
     if tc.convertVideo{
      ctx,cancel=context.WithTimeout(context.Background(),10*time.Second)
      probe:=exec.CommandContext(ctx,fp,"-v","error","-f",format,"-select_streams","v:0","-show_entries","stream=field_order,profile,level,avg_frame_rate,r_frame_rate","-of","json","-i","pipe:0")
      probe.Stdin=bytes.NewReader(data);raw,err:=probe.Output();cancel()
      var a analysis
      if err!=nil||json.Unmarshal(raw,&a)!=nil||len(a.Streams)!=1||a.Streams[0].FieldOrder!="progressive"{t.Fatal("live output not progressive")}
      if tc.h264Profile!=""{
       if a.Streams[0].Profile!=tc.h264Profile||a.Streams[0].Level!=tc.h264Level{t.Fatalf("unexpected H.264 profile/level: %s/%d",a.Streams[0].Profile,a.Streams[0].Level)}
       t.Logf("LIVE_H264_PROFILE_CHECK profile=%s level=%d decoded_video_audio=true",a.Streams[0].Profile,a.Streams[0].Level)
      }
      if tc.fpsCap!=""{
       want:=frameRate(tc.fpsCap+"/1")
       if g.remux.encode.fps!=want||!g.remux.encode.rateReduced||a.Streams[0].sourceFrameRate()!=want{t.Fatalf("incorrect live cadence: plan=%v actual=%v",g.remux.encode.fps,a.Streams[0].sourceFrameRate())}
       t.Logf("LIVE_FPS_CAP_CHECK source=25 output=%g decoded_video_audio=true",want)
      }
     }
    }
   }
   elapsed:=time.Since(started).Milliseconds()
   stop,_:=json.Marshal(map[string]string{"PlaySessionId":reply.PlaySessionId,"ItemId":id})
   if call(f.b,"POST","/Sessions/Playing/Stopped",string(stop),"",a.AccessToken).Code!=204{t.Fatal("stop")}
   if tc.fallback&&call(f.b,"GET",src.TranscodingUrl,"","","").Code!=401{t.Fatal("revoked manifest access")}
   deadline:=time.Now().Add(5*time.Second)
   for{f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock();if active==0{break};if time.Now().After(deadline){t.Fatal("media connection leaked")};time.Sleep(10*time.Millisecond)}
   if tc.held{select{case <-originClosed:case <-time.After(5*time.Second):t.Fatal("Stop did not close the live origin")}}
   output:=wantVideo;if !tc.fallback{output=tc.video}
   t.Logf("REAL_MEDIA_TEST case=%s input_video=%s input_audio=%s output=%s+%s size=%dx%d generated_bytes=%d requests=%d elapsed_ms=%d video_conversion=%t held_open=%t",tc.name,tc.video,tc.codec,output,wantAudio,wantW,wantH,len(original),streamRequests.Load(),elapsed,tc.convertVideo,tc.held)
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
 a.Streams[0].Codec="hevc";if _,ok=copyVideoPlan(p,&a,playbackRequest{},0);ok{t.Fatal("incompatible HEVC copied into H.264-only profile")}
 l:=newLiveRemux()
 for i:=0;i<20;i++{
  name:=fmt.Sprintf("seg%09d.ts",i)
  if !l.store(context.Background(),0,name,[]byte("synthetic segment")){t.Fatal("ring refused valid segment")}
  if !l.store(context.Background(),0,"index.m3u8",[]byte("#EXTM3U\n#EXTINF:2,\n"+name+"\n")){t.Fatal("ring refused valid playlist")}
 }
 if len(l.segments)!=remuxRing||l.bytes>remuxBudget{t.Fatal("ring unbounded")}
 if l.store(context.Background(),0,"../outside",[]byte("x"))||l.store(context.Background(),0,"index.m3u8",[]byte("#EXTM3U\n#EXT-X-KEY:URI=\"private\"\n")){t.Fatal("unsafe output")}
}

func TestLiveRemuxPublishesOnlyCompleteWindows(t *testing.T){
 l:=newLiveRemux()
 manifest:=func(names ...string)[]byte{
  return []byte("#EXTM3U\n#EXTINF:2,\n"+strings.Join(names,"\n#EXTINF:2,\n")+"\n")
 }
 s0,s1,s2:="seg000000000.ts","seg000000001.ts","seg000000002.ts"
 if !l.store(context.Background(),0,"index.m3u8",manifest(s0,s1)){t.Fatal("valid pending playlist refused")}
 if l.published!=nil||l.pending==nil{t.Fatal("incomplete playlist published")}
 if !l.store(context.Background(),0,s1,[]byte("second"))||l.published!=nil{t.Fatal("partial window published")}
 if !l.store(context.Background(),0,s0,[]byte("first"))||l.published==nil||l.pending!=nil||l.published.last!=1{t.Fatal("complete out-of-order window not published")}
 if !l.store(context.Background(),0,"index.m3u8",manifest(s1,s2))||l.published.last!=1||l.pending==nil{t.Fatal("previous complete window lost")}
 if !l.store(context.Background(),0,"index.m3u8",manifest(s0))||l.pending.last!=2{t.Fatal("delayed old playlist replaced newer window")}
 if !l.store(context.Background(),0,s2,[]byte("third"))||l.published.last!=2||l.pending!=nil{t.Fatal("next complete window not published")}
 if !l.store(context.Background(),0,"index.m3u8",append(manifest(s1,s2),[]byte("#EXT-X-ENDLIST\n")...))||!l.published.end{t.Fatal("final playlist lost")}
 if !l.store(context.Background(),0,"index.m3u8",manifest(s1,s2))||!l.published.end{t.Fatal("stale update removed ENDLIST")}
 if l.store(context.Background(),0,"index.m3u8",manifest(s0,s2))||l.store(context.Background(),0,"index.m3u8",[]byte("#EXTM3U\n#EXT-X-KEY:URI=\"private\"\n"+s2+"\n")){t.Fatal("unsafe or discontinuous manifest accepted")}
 l.finish()
 if l.pending!=nil||!l.finished||l.published.last!=2{t.Fatal("finish discarded completed media")}
}


func TestLiveRecoveryBackoffAndRefusal(t *testing.T){
 var s liveRetryState
 now:=time.Unix(1000,0)
 for i,want:=range []time.Duration{time.Second,2*time.Second,4*time.Second,4*time.Second,4*time.Second}{
  delay,ok:=s.next(now,now.Add(time.Second))
  if !ok||delay!=want{t.Fatalf("restart %d: %v %t",i,delay,ok)}
  now=now.Add(6*time.Second)
 }
 if _,ok:=s.next(now,now.Add(time.Second));ok{t.Fatal("unbounded retry")}
 now=now.Add(3*time.Minute)
 if delay,ok:=s.next(now,now.Add(11*time.Second));!ok||delay!=0{t.Fatal("old restart budget did not expire")}
 for _,status:=range []int{401,403,404,429}{
  if retryLiveStatus(status){t.Fatalf("retried refused status %d",status)}
 }
 if !retryLiveStatus(503)||!retryLiveStatus(408){t.Fatal("transient response not retryable")}
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if waitLiveRestart(ctx,time.Hour){t.Fatal("Stop did not cancel retry")}
}

func TestLiveRecoveryPublication(t *testing.T){
 l:=newLiveRemux()
 manifest:=func(first,last int)[]byte{
  var out strings.Builder;out.WriteString("#EXTM3U\n#EXT-X-TARGETDURATION:3\n")
  for i:=first;i<=last;i++{fmt.Fprintf(&out,"#EXTINF:3,\nseg%09d.ts\n",i)}
  return []byte(out.String())
 }
 name:=func(n int)string{return fmt.Sprintf("seg%09d.ts",n)}
 gen,start,ok:=l.beginRun()
 if !ok||start!=0{t.Fatal("initial run")}
 for i:=0;i<4;i++{if !l.store(context.Background(),gen,name(i),[]byte("complete")){t.Fatal("segment")}}
 if !l.store(context.Background(),gen,"index.m3u8",manifest(0,3)){t.Fatal("publication")}
 if !l.store(context.Background(),gen,name(4),[]byte("unpublished")){t.Fatal("unpublished fixture")}
 l.endRun(gen)
 if l.segments[name(4)]!=nil||l.segments[name(3)]==nil||l.published.last!=3{t.Fatal("cleanup removed published media or retained orphan")}
 next,start,ok:=l.beginRun()
 if !ok||start!=4||l.store(context.Background(),gen,name(4),[]byte("stale upload")){t.Fatal("restart reused stale child or sequence")}
 if !l.store(context.Background(),next,"index.m3u8",manifest(4,4))||l.published.last!=3{t.Fatal("incomplete restart published")}
 if !l.store(context.Background(),next,name(4),[]byte("new"))||l.published.last!=4||l.published.first!=1||!strings.Contains(string(l.published.data),"#EXT-X-DISCONTINUITY\n#EXTINF:3.000000,\n"+name(4)){t.Fatal("restart boundary or old window lost")}
 for i:=5;i<=8;i++{
  if !l.store(context.Background(),next,name(i),[]byte("new"))||!l.store(context.Background(),next,"index.m3u8",manifest(max(4,i-3),i)){t.Fatal("recovered slide")}
 }
 data:=string(l.published.data)
 if l.published.first!=5||l.published.last!=8||!strings.Contains(data,"#EXT-X-DISCONTINUITY-SEQUENCE:1\n")||strings.Contains(data,"#EXT-X-DISCONTINUITY\n")||strings.Contains(data,"#EXT-X-ENDLIST"){t.Fatal("discontinuity count lost after boundary slides")}
 if l.bytes>remuxBudget||len(l.segments)>remuxRing{t.Fatal("recovery exceeded retained budget")}
 l.clear()
 if l.store(context.Background(),next,name(9),[]byte("after Stop"))||len(l.segments)!=0||l.bytes!=0{t.Fatal("Stop retained media")}
}


func TestRealMediaDirectLiveRecovery(t *testing.T){
 ff,fp:=realTools(t)
 for _,codec:=range []string{"h264","hevc"}{
  t.Run(codec,func(t *testing.T){
   original:=generatedLiveTS(t,ff,"aac",codec,10)
   var requests atomic.Int32
   f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){
    n:=requests.Add(1)
    if n==1{w.WriteHeader(http.StatusBadGateway);return}
    w.Header().Set("Content-Type","video/mp2t")
    if n==2{
     // A source that closes prematurely after valid media. Do not
     // append another transport clock to the same Direct Play response.
     w.Header().Set("Content-Length",fmt.Sprint(len(original)+tsPacket))
    }
    _,_=w.Write(original)
   })
   a:=signIn(t,f,"alice","d1");s:=fixtureSession(t,f.b,a);item:=strings.Repeat("6",32)
   g:=issueFixture(t,f,s,item,"TvChannel","1","ts");g.meta.kind="TvChannel"
   path:="/Videos/"+item+"/stream.ts?PlaySessionId="+g.id
   w:=call(f.b,"GET",path,"","","")
   if w.Code!=200||requests.Load()!=2||!bytes.Equal(w.Body.Bytes(),original)||w.Header().Get("Content-Length")!=""{t.Fatalf("startup retry or unmodified first feed failed: %d requests=%d bytes=%d",w.Code,requests.Load(),w.Body.Len())}
   f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock()
   if active!=0{t.Fatal("interrupted feed retained source slot")}
   // A client reconnects to the same authorized URL; this is a fresh
   // feed with its own timestamps, not spliced bytes or transcoding.
   r:=httptest.NewRequest("GET",path,nil);r.Header.Set("Range","bytes=0-")
   w=httptest.NewRecorder();f.b.ServeHTTP(w,r)
   if w.Code!=200||requests.Load()!=3||!bytes.Equal(w.Body.Bytes(),original)||w.Header().Get("Content-Range")!=""{t.Fatal("fresh direct connection did not recover original bytes")}
   v,audio,width,height:=inspectTS(t,fp,w.Body.Bytes())
   if v!=codec||audio!="aac"||width!=320||height!=180{t.Fatal("direct recovery changed format")}
   ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
   cmd:=exec.CommandContext(ctx,ff,"-hide_banner","-loglevel","error","-xerror","-f","mpegts","-i","pipe:0","-map","0:v:0","-map","0:a:0","-f","null","-")
   cmd.Stdin=bytes.NewReader(w.Body.Bytes());e:=cmd.Run();cancel()
   if e!=nil{t.Fatalf("recovered original media failed to decode: %v",e)}
   stop,_:=json.Marshal(map[string]string{"PlaySessionId":g.id,"ItemId":item})
   if call(f.b,"POST","/Sessions/Playing/Stopped",string(stop),"",a.AccessToken).Code!=204||call(f.b,"GET",path,"","","").Code!=401||requests.Load()!=3{t.Fatal("revoked direct connection reopened")}
   f.b.media.mu.Lock();active=f.b.media.total;f.b.media.mu.Unlock()
   if active!=0{t.Fatal("recovered feed retained source slot")}
   t.Logf("DIRECT_LIVE_RECOVERY_CHECK video=%s requests=%d original_bytes=true decoded_video_audio=true new_request=true stop=true",codec,requests.Load())
  })
 }
}


// Deterministic regression of the race seen with fast H.264 live recovery:
// a viewer obtains a window, FFmpeg publishes four more segments before
// the viewer fetches the first. The ninth PUT must wait, not evict it.
func TestLiveRetainsOfferedWindow(t *testing.T){
 l:=newLiveRemux()
 name:=func(n int)string{return fmt.Sprintf("seg%09d.ts",n)}
 manifest:=func(first,last int)[]byte{
  var out strings.Builder;out.WriteString("#EXTM3U\n#EXT-X-TARGETDURATION:2\n")
  for i:=first;i<=last;i++{fmt.Fprintf(&out,"#EXTINF:2,\n%s\n",name(i))}
  return []byte(out.String())
 }
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
 gen,_,ok:=l.beginRun();if !ok{t.Fatal("begin")}
 for i:=0;i<4;i++{if !l.store(ctx,gen,name(i),[]byte(name(i))){t.Fatal("initial segment")}}
 if !l.store(ctx,gen,"index.m3u8",manifest(0,3)){t.Fatal("initial playlist")}
 l.mu.Lock();l.offerLocked(l.published,time.Now());l.mu.Unlock()
 for i:=4;i<8;i++{
  if !l.store(ctx,gen,name(i),[]byte(name(i)))||!l.store(ctx,gen,"index.m3u8",manifest(i-3,i)){t.Fatal("advance")}
 }
 result:=make(chan bool,1)
 go func(){result<-l.store(ctx,gen,name(8),[]byte(name(8)))}()
 select{
 case <-result:t.Fatal("overwrote unread advertised segment")
 case <-time.After(30*time.Millisecond):
 }
 l.mu.Lock()
 for i:=0;i<4;i++{if string(l.segments[name(i)])!=name(i){l.mu.Unlock();t.Fatal("offered segment missing")}}
 if len(l.segments)!=remuxRing||l.bytes>remuxBudget{l.mu.Unlock();t.Fatal("ring cap exceeded")}
 l.mu.Unlock()
 // After a complete GET, release only this segment's protection.
 l.readComplete(name(0))
 select{
 case ok:=<-result:if !ok{t.Fatal("did not resume after successful GET")}
 case <-ctx.Done():t.Fatal("PUT did not wake")
 }
 l.mu.Lock()
 if l.segments[name(0)]!=nil||l.segments[name(8)]==nil||len(l.segments)!=remuxRing{l.mu.Unlock();t.Fatal("wrong eviction")}
 for i:=1;i<4;i++{if l.segments[name(i)]==nil{l.mu.Unlock();t.Fatal("another unread segment evicted")}}
 l.mu.Unlock()
 // A newer playlist supersedes the old lease without extra allocation.
 if !l.store(ctx,gen,"index.m3u8",manifest(5,8)){t.Fatal("new playlist")}
 l.mu.Lock();l.offerLocked(l.published,time.Now());l.mu.Unlock()
 if !l.store(ctx,gen,name(9),[]byte(name(9))){t.Fatal("superseded lease held producer")}
 l.clear()
 if l.offered!=nil||l.unread!=nil||l.bytes!=0{t.Fatal("Stop retained lease/media")}
}
func TestLiveOfferedLeaseExpiresAndCancels(t *testing.T){
 for _,mode:=range []string{"expiry","stop"}{
  t.Run(mode,func(t *testing.T){
   l:=newLiveRemux()
   ctx,cancel:=context.WithTimeout(context.Background(),2*time.Second);defer cancel()
   name:=func(n int)string{return fmt.Sprintf("seg%09d.ts",n)}
   for i:=0;i<8;i++{
    if !l.store(ctx,0,name(i),[]byte("x"))||!l.store(ctx,0,"index.m3u8",[]byte("#EXTM3U\n#EXTINF:2,\n"+name(i)+"\n")){t.Fatal("fill")}
    if i==3{
     at:=time.Now()
     if mode=="expiry"{at=at.Add(-time.Hour)}
     l.mu.Lock();l.offerLocked(l.published,at);l.mu.Unlock()
    }
   }
   if mode=="expiry"{
    if !l.store(ctx,0,name(8),[]byte("x")){t.Fatal("expired lease blocked upload")}
   }else{
    // Use all noncurrent slots as unread leases, simulating a viewer
    // that did not fetch its previous window. Stop must wake a PUT.
    l.mu.Lock()
    for i:=0;i<4;i++{l.unread[name(i)]=time.Now().Add(time.Minute)}
    l.mu.Unlock()
    done:=make(chan bool,1)
    go func(){done<-l.store(ctx,0,name(8),[]byte("x"))}()
    select{case <-done:t.Fatal("evicted leased window");case <-time.After(30*time.Millisecond):}
    l.clear()
    select{case ok:=<-done:if ok{t.Fatal("accepted after Stop")};case <-ctx.Done():t.Fatal("Stop did not wake PUT")}
   }
  })
 }
}


// The FFmpeg HTTP protocol can close after its final PUT byte, without
// waiting for a response. Exercise the actual sink via TCP, both with
// complete bodies and a deliberately truncated one.
func TestLiveSinkPublishesCompletedPutAfterPeerClose(t *testing.T){
 l:=newLiveRemux()
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 gen,_,ok:=l.beginRun();if !ok{t.Fatal("begin")}
 base,closeSink,e:=l.sink(ctx,gen);if e!=nil{t.Fatal("sink")};defer closeSink()
 host,path,ok:=strings.Cut(strings.TrimPrefix(base,"http://"),"/")
 if !ok{t.Fatal("sink address")}
 put:=func(name,body string,length int)error{
  c,e:=net.DialTimeout("tcp",host,time.Second);if e!=nil{return e}
  defer c.Close()
  _=c.SetWriteDeadline(time.Now().Add(time.Second))
  _,e=fmt.Fprintf(c,"PUT /%s%s HTTP/1.1\r\nHost: %s\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s",path,name,host,length,body)
  if e!=nil{return e}
  return c.(*net.TCPConn).CloseWrite()
 }
 // Hold publication until the sending socket is gone, exactly the
 // lifetime race seen with fast independent PUT handlers.
 l.mu.Lock()
 e=put("seg000000000.ts","complete",8)
 if e==nil{
  manifest:="#EXTM3U\n#EXTINF:2,\nseg000000000.ts\n"
  e=put("index.m3u8",manifest,len(manifest))
 }
 time.Sleep(30*time.Millisecond)
 l.mu.Unlock()
 if e!=nil{t.Fatal(e)}
 deadline:=time.Now().Add(2*time.Second)
 for{
  l.mu.Lock();ready:=l.published!=nil&&l.published.last==0&&string(l.segments["seg000000000.ts"])=="complete";l.mu.Unlock()
  if ready{break}
  if time.Now().After(deadline){t.Fatal("complete PUT lost when its sender disconnected")}
  time.Sleep(5*time.Millisecond)
 }
 if e=put("seg000000001.ts","cut",100);e!=nil{t.Fatal(e)}
 // A normally completed following request is a barrier for the
 // serialized segment uploads, not a sleep-based assertion of success.
 req,e:=http.NewRequestWithContext(ctx,"PUT",base+"seg000000002.ts",strings.NewReader("valid"))
 if e!=nil{t.Fatal(e)}
 res,e:=http.DefaultClient.Do(req);if e!=nil{t.Fatal(e)}
 _,_=io.Copy(io.Discard,res.Body);res.Body.Close()
 if res.StatusCode!=200{t.Fatalf("following upload %d",res.StatusCode)}
 l.mu.Lock();cut:=l.segments["seg000000001.ts"];l.mu.Unlock()
 if cut!=nil{t.Fatal("truncated PUT accepted")}
}


func TestRealMediaLiveSinkCompleteUploads(t *testing.T){testLiveSinkCompleteUploads(t,false)}
func TestRealMediaLiveSinkFMP4CompleteUploads(t *testing.T){testLiveSinkCompleteUploads(t,true)}
func testLiveSinkCompleteUploads(t *testing.T,fragmented bool){
 t.Helper()
 ff,_:=realTools(t)
 original:=generatedTS(t,ff,"aac")
 l:=newLiveRemux();l.fmp4=fragmented
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
 gen,start,ok:=l.beginRun();if !ok||start!=0{t.Fatal("begin")}
 base,closeSink,e:=l.sink(ctx,gen);if e!=nil{t.Fatal("sink")};defer closeSink()
 args:=[]string{"-hide_banner","-loglevel","error","-nostdin","-protocol_whitelist","pipe","-f","mpegts","-i","pipe:0","-map","0:v:0","-map","0:a:0","-c","copy"}
 if fragmented{args=append(args,"-tag:v","avc1","-bsf:a","aac_adtstoasc")}
 args=append(args,"-f","hls","-hls_time","2","-hls_list_size","4","-hls_flags","omit_endlist")
 ext:=".ts"
 if fragmented{
  ext=".m4s";args=append(args,"-hls_segment_type","fmp4","-hls_fmp4_init_filename",liveInitName(start))
 }else{args=append(args,"-hls_segment_type","mpegts")}
 args=append(args,"-method","PUT","-http_persistent","0","-hls_segment_filename",base+"seg%09d"+ext,base+"index.m3u8")
 cmd:=exec.CommandContext(ctx,ff,args...)
 cmd.Stdin=bytes.NewReader(original)
 if out,e:=cmd.CombinedOutput();e!=nil{t.Fatalf("fixture mux failed: %v %s",e,out)}
 // The process has exited. Drain completed PUTs before inspecting.
 closeSink()
 l.mu.Lock()
 count:=len(l.segments);last:=int64(-1)
 if l.published!=nil{last=l.published.last}
 ready:=l.pending==nil&&l.published!=nil
 if ready{
  for _,s:=range l.published.items{
   if len(l.segments[s.name])==0||fragmented&&(s.init!=liveInitName(start)||!validLiveInit(l.inits[s.init])){ready=false;break}
  }
 }
 if fragmented&&len(l.inits)!=1{ready=false}
 l.mu.Unlock()
 if count!=5||last!=4||!ready{t.Fatalf("complete FFmpeg PUTs lost: stored=%d last=%d ready=%t fmp4=%t",count,last,ready,fragmented)}
 t.Logf("LIVE_SINK_COMPLETE_PUT_CHECK segments=%d last=%d ready=%t fmp4=%t",count,last,ready,fragmented)
}

// A successful child exit can leave the last media upload already stored
// while its corresponding manifest has not arrived. The original accept
// barrier alone allows Shutdown to close the listener at this point.
func TestLiveSinkDrainsLateFinalManifest(t *testing.T){
 for _,fragmented:=range []bool{false,true}{
  t.Run(fmt.Sprint(fragmented),func(t *testing.T){
   ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
   l:=newLiveRemux();l.fmp4=fragmented
   gen,start,ok:=l.beginRun();if !ok{t.Fatal("begin")}
   base,closeSink,e:=l.sink(ctx,gen);if e!=nil{t.Fatal(e)}
   defer func(){cancel();closeSink()}()
   transport:=&http.Transport{DisableKeepAlives:true};defer transport.CloseIdleConnections()
   client:=&http.Client{Transport:transport,Timeout:time.Second}
   put:=func(name string,body []byte){
    t.Helper()
    req,e:=http.NewRequestWithContext(ctx,"PUT",base+name,bytes.NewReader(body));if e!=nil{t.Fatal(e)}
    res,e:=client.Do(req);if e!=nil{t.Fatal("late upload lost",name,e)}
    _=res.Body.Close();if res.StatusCode!=200{t.Fatalf("PUT %s: %d",name,res.StatusCode)}
   }
   suffix,header:=".ts","#EXTM3U\n#EXT-X-TARGETDURATION:2\n"
   if fragmented{
    suffix=".m4s";init:=liveInitName(start)
    // Minimal structural initialization matching validLiveInit.
    // The pinned FFmpeg integration independently validates real fMP4.
    put(init,[]byte{0,0,0,8,'f','t','y','p',0,0,0,8,'m','o','o','v'})
    header+="#EXT-X-MAP:URI=\""+init+"\"\n"
   }
   first,last:="seg000000000"+suffix,"seg000000001"+suffix
   put(first,[]byte("first-complete"))
   manifest:=header+"#EXTINF:2,\n"+first+"\n"
   put("index.m3u8",[]byte(manifest))
   put(last,[]byte("last-complete"))
   l.mu.Lock()
   orphan:=l.published!=nil&&l.published.last==0&&l.pending==nil&&len(l.segments)==2
   l.mu.Unlock()
   if !orphan{t.Fatal("fixture did not leave complete unpublished media")}
   done:=make(chan struct{})
   go func(){closeSink();close(done)}()
   select{
   case <-done:t.Fatal("sink closed before the last manifest arrived")
   case <-time.After(100*time.Millisecond):
   }
   put("index.m3u8",[]byte(manifest+"#EXTINF:1.75,\n"+last+"\n"))
   select{case <-done:case <-ctx.Done():t.Fatal("drain did not complete after final manifest")}
   l.mu.Lock();defer l.mu.Unlock()
   if l.published==nil||l.published.last!=1||l.pending!=nil||len(l.segments)!=2||!strings.Contains(string(l.published.data),"#EXTINF:1.750000,"){t.Fatal("final verified manifest lost")}
  })
 }
}
// No wait for missing metadata once the grant has been cancelled.
func TestLiveSinkOrphanDrainCancellation(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 l:=newLiveRemux();gen,_,_:=l.beginRun()
 base,closeSink,e:=l.sink(ctx,gen);if e!=nil{t.Fatal(e)}
 defer func(){cancel();closeSink()}()
 req,e:=http.NewRequestWithContext(ctx,"PUT",base+"seg000000000.ts",strings.NewReader("complete"));if e!=nil{t.Fatal(e)}
 res,e:=http.DefaultClient.Do(req);if e!=nil{t.Fatal(e)}
 _=res.Body.Close();if res.StatusCode!=200{t.Fatal("fixture upload")}
 done:=make(chan struct{})
 go func(){closeSink();close(done)}()
 select{case <-done:t.Fatal("orphan drain did not wait");case <-time.After(30*time.Millisecond):}
 cancel()
 select{case <-done:case <-time.After(time.Second):t.Fatal("cancelled orphan drain blocked")}
}

// Hold the real listener's accept loop while completed HTTP requests
// accumulate in the kernel queue. This is different from the earlier
// test of PUT handlers that had already been accepted before peer close.
type queuedSinkListener struct{
 net.Listener
 entered,gate,closed chan struct{}
 first,closing sync.Once
}
func(l *queuedSinkListener) Accept()(net.Conn,error){
 l.first.Do(func(){close(l.entered)})
 select{case <-l.gate:case <-l.closed:return nil,net.ErrClosed}
 return l.Listener.Accept()
}
func(l *queuedSinkListener) Close()error{
 l.closing.Do(func(){close(l.closed)})
 return l.Listener.Close()
}
func TestLiveSinkDrainsQueuedConnections(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 raw,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{t.Fatal(e)}
 listener:=&queuedSinkListener{Listener:raw,entered:make(chan struct{}),gate:make(chan struct{}),closed:make(chan struct{})}
 defer listener.Close()
 l:=newLiveRemux()
 gen,_,ok:=l.beginRun();if !ok{t.Fatal("begin")}
 const token="test-private-sink"
 _,closeSink:=l.startSink(ctx,gen,listener,token)
 defer func(){cancel();closeSink()}()
 var opened sync.Once
 open:=func(){opened.Do(func(){close(listener.gate)})}
 defer open()
 select{case <-listener.entered:case <-ctx.Done():t.Fatal("accept loop did not start")}
 put:=func(name,body string){
  t.Helper()
  c,e:=net.DialTimeout("tcp",raw.Addr().String(),time.Second);if e!=nil{t.Fatal(e)}
  defer c.Close()
  _=c.SetWriteDeadline(time.Now().Add(time.Second))
  _,e=fmt.Fprintf(c,"PUT /%s/%s HTTP/1.1\r\nHost: %s\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s",token,name,raw.Addr(),len(body),body)
  if e!=nil{t.Fatal(e)}
  if e=c.(*net.TCPConn).CloseWrite();e!=nil{t.Fatal(e)}
 }
 put("seg000000000.ts","queued-complete")
 put("index.m3u8","#EXTM3U\n#EXTINF:2,\nseg000000000.ts\n")
 done:=make(chan struct{})
 go func(){closeSink();close(done)}()
 // No legitimate drain can finish or close the listener before the
 // gate opens: both uploads and the barrier still need acceptance.
 select{
 case <-listener.closed:t.Fatal("listener closed with completed uploads still queued")
 case <-done:t.Fatal("drain returned before queued connections were accepted")
 case <-time.After(30*time.Millisecond):
 }
 open()
 select{case <-done:case <-ctx.Done():t.Fatal("drain did not complete")}
 l.mu.Lock();defer l.mu.Unlock()
 if string(l.segments["seg000000000.ts"])!="queued-complete"||l.published==nil||l.published.last!=0||l.pending!=nil{t.Fatal("queued PUTs were lost during drain")}
}
func TestLiveSinkCancelledDrainDoesNotWaitForBarrier(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 raw,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{t.Fatal(e)}
 listener:=&queuedSinkListener{Listener:raw,entered:make(chan struct{}),gate:make(chan struct{}),closed:make(chan struct{})}
 defer listener.Close()
 l:=newLiveRemux()
 gen,_,ok:=l.beginRun();if !ok{t.Fatal("begin")}
 _,closeSink:=l.startSink(ctx,gen,listener,"cancel-test")
 defer closeSink()
 select{case <-listener.entered:case <-time.After(time.Second):t.Fatal("accept loop did not start")}
 cancel()
 done:=make(chan struct{})
 go func(){closeSink();close(done)}()
 select{case <-done:case <-time.After(time.Second):t.Fatal("cancelled drain waited for barrier")}
}



// Reproduce the full-ring deadlock independently of FFmpeg scheduling:
// a restarted muxer's manifests overtake its segment PUTs. All media
// remains complete, but waiting for the entire newest window cannot
// make progress with four previous + four incoming segments.
func TestLiveRecoveryPublishesCompletePrefixes(t *testing.T){
 l:=newLiveRemux()
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
 name:=func(n int)string{return fmt.Sprintf("seg%09d.ts",n)}
 manifest:=func(first,last int)[]byte{
  var out strings.Builder;out.WriteString("#EXTM3U\n#EXT-X-TARGETDURATION:2\n")
  for i:=first;i<=last;i++{fmt.Fprintf(&out,"#EXTINF:2,\n%s\n",name(i))}
  return []byte(out.String())
 }
 gen,_,ok:=l.beginRun();if !ok{t.Fatal("begin")}
 for i:=0;i<4;i++{if !l.store(ctx,gen,name(i),[]byte(name(i))){t.Fatal("first segment")}}
 if !l.store(ctx,gen,"index.m3u8",manifest(0,3)){t.Fatal("first playlist")}
 l.endRun(gen)
 gen,start,ok:=l.beginRun();if !ok||start!=4{t.Fatal("restart")}
 // Deliver all the overlapping metadata before the actual uploads.
 for i:=4;i<=10;i++{if !l.store(ctx,gen,"index.m3u8",manifest(max(4,i-3),i)){t.Fatal("ahead playlist")}}
 if l.published.last!=3||l.pending==nil||l.pending.first!=4{t.Fatal("lost early metadata or advertised absent media")}
 for i:=4;i<=10;i++{
  if !l.store(ctx,gen,name(i),[]byte(name(i))){t.Fatalf("complete upload %d rejected",i)}
  if l.published.last!=int64(i){t.Fatalf("complete prefix %d not published",i)}
  if len(l.segments)>remuxRing||l.bytes>remuxBudget{t.Fatal("ring exceeded")}
  for _,s:=range l.published.items{if l.segments[s.name]==nil{t.Fatal("advertised absent segment")}}
  if l.discontinuities!=1{t.Fatal("unexpected discontinuity")}
 }
 if l.pending!=nil||!strings.Contains(string(l.published.data),"#EXT-X-DISCONTINUITY-SEQUENCE:1\n"){t.Fatal("final window lost recovery marker")}
 l.clear()
}
func TestLiveRecoveryObsoletePendingDoesNotPinRing(t *testing.T){
 l:=newLiveRemux()
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
 name:=func(n int)string{return fmt.Sprintf("seg%09d.ts",n)}
 manifest:=func(first,last int)[]byte{
  var out strings.Builder;out.WriteString("#EXTM3U\n#EXT-X-TARGETDURATION:2\n")
  for i:=first;i<=last;i++{fmt.Fprintf(&out,"#EXTINF:2,\n%s\n",name(i))}
  return []byte(out.String())
 }
 gen,_,_:=l.beginRun()
 for i:=0;i<4;i++{if !l.store(ctx,gen,name(i),[]byte("old")){t.Fatal("first segment")}}
 if !l.store(ctx,gen,"index.m3u8",manifest(0,3)){t.Fatal("first playlist")}
 l.endRun(gen)
 gen,start,ok:=l.beginRun();if !ok||start!=4{t.Fatal("restart")}
 if !l.store(ctx,gen,"index.m3u8",manifest(4,7))||!l.store(ctx,gen,"index.m3u8",manifest(5,8)){t.Fatal("ahead playlist")}
 // Upload 4 never arrives; the newest muxer window has dropped it.
 for i:=5;i<=8;i++{if !l.store(ctx,gen,name(i),[]byte("new")){t.Fatal("future segment")}}
 if l.published.last!=3||len(l.segments)!=remuxRing{t.Fatal("fixture did not fill ring behind missing upload")}
 if !l.store(ctx,gen,name(9),[]byte("new")){t.Fatal("obsolete pending metadata pinned ring")}
 if !l.store(ctx,gen,"index.m3u8",manifest(6,9)){t.Fatal("next playlist")}
 if l.published.last!=9||l.published.first!=6||l.discontinuities!=1||l.pending!=nil{t.Fatal("did not recover from obsolete missing upload")}
 for _,s:=range l.published.items{if l.segments[s.name]==nil{t.Fatal("advertised absent media")}}
 if len(l.segments)>remuxRing||l.bytes>remuxBudget{t.Fatal("ring exceeded")}
 l.clear()
}


func TestAudioConversionPolyfinChannelsAndBitrate(t *testing.T){
 for _,tc:=range []struct{channels int;limit,want int64}{
  {1,0,128_000},{2,0,384_000},{5,0,384_000},{6,0,640_000},
  {6,640_000,128_000},{6,2_000_000,384_000},{6,3_000_000,448_000},{6,4_000_000,640_000},
 }{if got:=audioBitrateFor(tc.channels,tc.limit);got!=tc.want{t.Fatalf("audio bitrate %d/%d: got %d want %d",tc.channels,tc.limit,got,tc.want)}}
 var a analysis
 a.Format.Name="mpegts";a.Format.BitRate="5000000"
 a.Streams=[]probeStream{{Index:0,Type:"video",Codec:"h264",Width:1920,Height:1080,Pixel:"yuv420p"},{Index:1,Type:"audio",Codec:"ac3",Channels:8,BitRate:"640000"}}
 p:=&deviceProfile{TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Container:"ts",VideoCodec:"h264",AudioCodec:"aac",MaxAudioChannels:"6"}}}
 plan,ok:=copyVideoPlan(p,&a,playbackRequest{},6_000_000)
 if !ok||!plan.convertAudio||plan.channels!=6||plan.audioBitrate!=640_000{t.Fatal("AAC 5.1 not negotiated")}
 args:=strings.Join(remuxOutputArgs(plan)," ")
 if !strings.Contains(args,"-c:v copy -c:a aac -b:a 640000 -ac 6"){t.Fatal("negotiated audio settings ignored")}
 if _,ok=copyVideoPlan(p,&a,playbackRequest{},5_500_000);ok{t.Fatal("conservative replacement audio bitrate not budgeted")}
 p.TranscodingProfiles[0].MaxAudioChannels="2"
 plan,ok=copyVideoPlan(p,&a,playbackRequest{},6_000_000)
 if !ok||plan.channels!=2||plan.audioBitrate!=384_000{t.Fatal("device stereo restriction ignored")}
 a.Streams[1].Codec="aac";a.Streams[1].Channels=6
 p.TranscodingProfiles[0].MaxAudioChannels="6"
 plan,ok=copyVideoPlan(p,&a,playbackRequest{},6_000_000)
 if !ok||plan.convertAudio||plan.channels!=6||!strings.Contains(strings.Join(remuxOutputArgs(plan)," "),"-c:a copy"){t.Fatal("compatible AAC surround unnecessarily converted")}
}


func TestHLSAudioCopyRespectsCarriageAndProfile(t *testing.T){
 for _,codec:=range []string{"aac","ac3","eac3","mp3","opus","flac","dts","truehd"}{
  t.Run(codec,func(t *testing.T){
   var a analysis
   a.Format.Name="mpegts";a.Format.BitRate="5000000"
   a.Streams=[]probeStream{{Index:0,Type:"video",Codec:"h264",Width:1920,Height:1080,Pixel:"yuv420p"},{Index:1,Type:"audio",Codec:codec,Channels:2,BitRate:"192000",SampleRate:"48000"}}
   p:=&deviceProfile{TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Container:"ts",VideoCodec:"h264",AudioCodec:"aac,"+codec,MaxAudioChannels:"2"}}}
   allowed:=codec=="aac"||codec=="ac3"||codec=="eac3"||codec=="mp3"
   plan,ok:=copyVideoPlan(p,&a,playbackRequest{},6_000_000)
   if !ok||plan.convertAudio==allowed{t.Fatal("incorrect HLS carriage decision")}
   if allowed&&(plan.audioCodec!=codec||!strings.Contains(strings.Join(remuxOutputArgs(plan)," "),"-c:a copy")){t.Fatal("original audio not copied")}
   // An app can explicitly prohibit copying, even when both accept
   // the original codec. The existing AAC path must still work.
   deny:=false
   plan,ok=copyVideoPlan(p,&a,playbackRequest{AllowAudioStreamCopy:&deny},6_000_000)
   if !ok||!plan.convertAudio||plan.audioCodec!="aac"{t.Fatal("explicit conversion ignored")}
   if codec!="aac"&&allowed{
    p.CodecProfiles=[]codecProfile{{Type:"VideoAudio",Codec:codec,Conditions:[]condition{{Property:"AudioChannels",Condition:"LessThanEqual",Value:"1",IsRequired:true}}}}
    plan,ok=copyVideoPlan(p,&a,playbackRequest{},6_000_000)
    if !ok||!plan.convertAudio||plan.audioCodec!="aac"{t.Fatal("copy violated required codec restriction or AAC fallback lost")}
    p.TranscodingProfiles[0].AudioCodec=codec
    if _,ok=copyVideoPlan(p,&a,playbackRequest{},6_000_000);ok{t.Fatal("unsupported audio accepted despite required condition")}
   }
  })
 }
}


func TestLiveFMP4InitLifetimeAndRecovery(t *testing.T){
 l:=newLiveRemux();l.fmp4=true
 ctx:=context.Background()
 // Minimal complete top-level boxes, not decodable media.
 init:=[]byte{0,0,0,8,'f','t','y','p',0,0,0,8,'m','o','o','v'}
 segment:=func(n int)string{return fmt.Sprintf("seg%09d.m4s",n)}
 manifest:=func(name string,first,last int)[]byte{
  var out strings.Builder
  fmt.Fprintf(&out,"#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-MAP:URI=\"%s\"\n",name)
  for n:=first;n<=last;n++{fmt.Fprintf(&out,"#EXTINF:2,\n%s\n",segment(n))}
  return []byte(out.String())
 }
 gen,start,ok:=l.beginRun();if !ok||start!=0{t.Fatal("first run")}
 oldInit:=liveInitName(start)
 if l.store(ctx,gen,oldInit,init[:9])||l.store(ctx,gen,"init000000001.mp4",init){t.Fatal("bad initialization accepted")}
 if !l.store(ctx,gen,segment(0),[]byte("fragment"))||!l.store(ctx,gen,"index.m3u8",manifest(oldInit,0,0)){t.Fatal("pending fragment refused")}
 if l.published!=nil{t.Fatal("published without init")}
 if !l.store(ctx,gen,oldInit,init)||l.published==nil||l.published.last!=0{t.Fatal("completed initialization did not publish")}
 for i:=1;i<4;i++{if !l.store(ctx,gen,segment(i),[]byte("fragment"))||!l.store(ctx,gen,"index.m3u8",manifest(oldInit,0,i)){t.Fatal("initial window")}}
 l.endRun(gen)
 next,start,ok:=l.beginRun();if !ok||start!=4{t.Fatal("restart")}
 newInit:=liveInitName(start)
 if l.store(ctx,gen,newInit,init)||l.store(ctx,next,"index.m3u8",manifest(oldInit,4,4)){t.Fatal("stale init accepted")}
 if !l.store(ctx,next,"index.m3u8",manifest(newInit,4,4))||!l.store(ctx,next,segment(4),[]byte("fragment")){t.Fatal("pending restart")}
 if l.published.last!=3{t.Fatal("new fragment published with old init")}
 if !l.store(ctx,next,newInit,init)||l.published.last!=4{t.Fatal("new init refused")}
 if l.inits[oldInit]==nil||l.inits[newInit]==nil||!strings.Contains(string(l.published.data),"#EXT-X-DISCONTINUITY\n#EXT-X-MAP:URI=\""+newInit+"\""){t.Fatal("restart map or prior init lost")}
 for i:=5;i<12;i++{if !l.store(ctx,next,segment(i),[]byte("fragment"))||!l.store(ctx,next,"index.m3u8",manifest(newInit,max(4,i-3),i)){t.Fatal("ring advancement")}}
 if l.inits[oldInit]!=nil||len(l.inits)!=1||len(l.order)!=remuxRing||l.bytes!=int64(len(init)+remuxRing*len("fragment")){t.Fatal("init retention or byte accounting incorrect")}
 if l.store(ctx,next,"index.m3u8",manifest("https://elsewhere/init.mp4",12,12)){t.Fatal("external init accepted")}
 l.clear()
 if l.bytes!=0||len(l.inits)!=0||len(l.segmentInits)!=0{t.Fatal("init leaked after Stop")}
}
func TestLiveFMP4Negotiation(t *testing.T){
 var a analysis
 a.Format.Name="mpegts";a.Format.BitRate="5000000"
 a.Streams=[]probeStream{{Index:0,Type:"video",Codec:"hevc",Width:1920,Height:1080,Pixel:"yuv420p",FPS:"25/1"},{Index:1,Type:"audio",Codec:"aac",Channels:2}}
 p:=&deviceProfile{TranscodingProfiles:[]transcodeProfile{{Type:"Video",Container:"mp4",Protocol:"hls",VideoCodec:"hevc",AudioCodec:"aac"}},CodecProfiles:[]codecProfile{{Type:"Video",Codec:"hevc",Container:"hls",SubContainer:"mp4",Conditions:[]condition{{Property:"VideoCodecTag",Condition:"Equals",Value:"hvc1",IsRequired:true}}}}}
 if _,ok:=copyVideoPlan(p,&a,playbackRequest{},0);ok{t.Fatal("MP4 profile used for TS")}
 if _,ok:=hlsTrackPlan(p,&a,playbackRequest{},0,false,videoConversionCaps{},"mp4");ok{t.Fatal("unavailable muxer advertised")}
 plan,ok:=hlsTrackPlan(p,&a,playbackRequest{},0,false,videoConversionCaps{fmp4:true},"mp4")
 if !ok||plan.outputContainer()!="mp4"||plan.videoCodec!="hevc"||plan.encode!=nil||plan.convertAudio{t.Fatal("HEVC fMP4 copy not negotiated")}
 args:=strings.Join(remuxOutputArgs(plan)," ")
 if !strings.Contains(args,"-c:v copy -c:a copy -tag:v hvc1 -bsf:a aac_adtstoasc"){t.Fatal("wrong original codec/tag/framing")}
 p.CodecProfiles[0].Conditions[0].Value="hev1"
 if _,ok=hlsTrackPlan(p,&a,playbackRequest{},0,false,videoConversionCaps{fmp4:true},"mp4");ok{t.Fatal("wrong tag accepted")}
}

func TestInitialLiveWindowNegotiation(t *testing.T){
 var a analysis;a.Format.Name="mpegts";a.Format.BitRate="5000000";a.Streams=[]probeStream{{Index:0,Type:"video",Codec:"h264",Width:320,Height:180},{Index:1,Type:"audio",Codec:"aac",Channels:2}}
 p:=&deviceProfile{TranscodingProfiles:[]transcodeProfile{{Type:"Video",Container:"ts",Protocol:"hls",VideoCodec:"h264",AudioCodec:"aac",MinSegments:"1000000"}}}
 plan,ok:=copyVideoPlan(p,&a,playbackRequest{},0);if !ok||plan.minSegments!=livePlaylistWindow{t.Fatal("initial window unbounded")}
 l:=newLiveRemux();l.published=&remuxPlaylist{items:make([]livePlaylistSegment,2)}
 if l.readyForViewer(3)||!l.readyForViewer(0){t.Fatal("wrong initial window")}
 l.published.items=append(l.published.items,livePlaylistSegment{});if !l.readyForViewer(3){t.Fatal("complete initial window refused")}
 l.offered=l.published;l.published=&remuxPlaylist{items:make([]livePlaylistSegment,1)}
 if !l.readyForViewer(3){t.Fatal("refresh incorrectly blocked")}
}
