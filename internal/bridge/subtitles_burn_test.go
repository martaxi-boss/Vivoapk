package bridge

import(
 "bytes"
 "context"
 "encoding/json"
 "math"
 "os/exec"
 "strconv"
 "strings"
 "testing"
 "time"
)

func TestPGSBurnGraph(t *testing.T){
 enc:=&videoEncoding{width:160,height:90,level:30,profile:"high",fps:24,bitrate:1000000,peak:1500000,buffer:1500000}
 graph:=enc.burnGraph(0,"")
 if !strings.Contains(graph,"[1:0]scale=160:-2[subtitle]")||!strings.Contains(graph,"overlay=x=0:y=main_h-overlay_h:eof_action=pass[video]"){t.Fatal("picture graph")}
 index:=2
 plan:=remuxPlan{video:0,audio:1,encode:enc,burn:&index}
 args:=remuxTrackArgs(plan,true)
 if len(args)<4||args[1]!="[video]"||args[3]!="0:1"{t.Fatal("burned video not mapped")}
 p:=&vodPlan{starts:[]time.Duration{0,2*time.Second},duration:6*time.Second}
 normal:=strings.Join(enc.args(p,0,0,-1)," ")
 burned:=strings.Join(enc.args(p,0,0,0)," ")
 if !strings.Contains(normal,"-vf ")||strings.Contains(normal,"-filter_complex")||!strings.Contains(burned,"-filter_complex ")||strings.Contains(burned,"-vf "){t.Fatal("duplicate/incorrect encoding filters")}
 subs:=&subtitleSet{offers:[]subtitleOffer{{index:2,codec:"pgssub",method:"External",containerCodec:"S_HDMV/PGS"}}}
 if _,ok:=subs.burnOffer(&index);ok{t.Fatal("external track burned")}
 subs.offers[0].method="Encode"
 if _,ok:=subs.burnOffer(&index);!ok{t.Fatal("selected picture burn lost")}
 if _,ok:=subs.burnOffer(nil);ok{t.Fatal("unselected track burned")}
}

func TestRealMediaIndexedPGSBurn(t *testing.T){
 ff,fp:=realTools(t)
 media,_:=realPGSMedia(t,ff,"color=black:size=160x90:rate=24")
 // Verify the actual muxed source clock, not the pre-mux SUP clock.
 // The demuxer's first-packet normalization must not silently change
 // what the pixel assertions below mean.
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
 cmd:=exec.CommandContext(ctx,fp,"-v","error","-select_streams","s:0","-show_entries","packet=pts_time","-of","csv=p=0","-f","matroska","-i","pipe:0")
 cmd.Stdin=bytes.NewReader(media);raw,e:=cmd.Output();cancel()
 if e!=nil{t.Fatal("probe burn fixture clock",e)}
 stamps:=strings.Fields(string(raw))
 want:=[]float64{0.5,1.5,3,4}
 if len(stamps)!=len(want){t.Fatalf("expected four PGS display sets, got %q",raw)}
 for i,stamp:=range stamps{
  seconds,e:=strconv.ParseFloat(stamp,64)
  if e!=nil||math.IsNaN(seconds)||math.Abs(seconds-want[i])>0.05{t.Fatalf("fixture display set %d: %s, expected %.3f",i,stamp,want[i])}
 }
 f,a,movie,episode:=vodFixtureFormats(t,fp,media,media,"mkv","mkv",nil)
 if e:=f.b.ConfigureRemux(ff);e!=nil{t.Fatal(e)}
 if !f.b.media.videoCaps.pgsBurn{t.Fatal("required FFmpeg PGS capability unavailable")}
 for _,tc:=range []struct{kind,id,output string}{
  {"Movie",movie,"ts"},{"Episode",episode,"ts"},{"Movie",movie,"mp4"},{"Episode",episode,"mp4"},
 }{
  t.Run(tc.kind+"_"+tc.output,func(t *testing.T){
   p:=deviceProfile{
    DirectPlayProfiles:[]directProfile{{Type:"Video",Container:"mkv",VideoCodec:"h264",AudioCodec:"aac"}},
    TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Context:"Streaming",Container:tc.output,VideoCodec:"h264",AudioCodec:"aac"}},
    SubtitleProfiles:[]subtitleProfile{{Format:"pgssub",Method:"Encode"}},
   }
   index:=2
   body,_:=json.Marshal(playbackRequest{DeviceProfile:&p,IsPlayback:true,SubtitleStreamIndex:&index})
   w:=call(f.b,"POST","/Items/"+tc.id+"/PlaybackInfo",string(body),"",a.AccessToken)
   var reply struct{PlaySessionId string;MediaSources []struct{
    TranscodingUrl,TranscodingContainer string
    SupportsDirectPlay,SupportsTranscoding bool
    DefaultSubtitleStreamIndex int
    MediaStreams []struct{Index int;Type,DeliveryMethod,DeliveryUrl string;SupportsExternalStream bool}
   }}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.MediaSources)!=1{t.Fatalf("burn decision %d %s",w.Code,w.Body.String())}
   src:=reply.MediaSources[0]
   if src.SupportsDirectPlay||!src.SupportsTranscoding||src.DefaultSubtitleStreamIndex!=2||src.TranscodingContainer!=tc.output{t.Fatal("burn did not select encoding")}
   found:=false
   for _,st:=range src.MediaStreams{if st.Index==2&&st.Type=="Subtitle"{
    found=true
    if st.DeliveryMethod!="Encode"||st.DeliveryUrl!=""||st.SupportsExternalStream{t.Fatal("burn DTO")}
   }}
   if !found{t.Fatal("burn subtitle absent")}
   f.b.media.mu.Lock();g:=f.b.media.grants[reply.PlaySessionId];f.b.media.mu.Unlock()
   if g==nil||g.remux.burn==nil||g.remux.encode==nil{t.Fatal("missing burn plan")}
   w=call(f.b,"GET",src.TranscodingUrl,"","","")
   if w.Code!=200{t.Fatal("burn playlist",w.Code)}
   init,_:=vodTestInit(t,f,w.Body.String(),tc.output)
   urls:=[]string{}
   for _,line:=range strings.Split(w.Body.String(),"\n"){if strings.HasPrefix(line,"/Videos/"){urls=append(urls,line)}}
   if len(urls)<2||len(urls)!=len(g.meta.vod.starts){t.Fatal("burn segments")}
   order:=[]int{len(urls)-1,0}
   for n:=1;n<len(urls)-1;n++{order=append(order,n)}
   checks:=[]struct{at time.Duration;visible bool;seen bool}{
    {250*time.Millisecond,false,false},{750*time.Millisecond,true,false},
    {1750*time.Millisecond,false,false},{3250*time.Millisecond,true,false},
    {4500*time.Millisecond,false,false},
   }
   for _,n:=range order{
    segment:=vodTestMedia(t,f,urls[n],tc.output,init)
    format:="mpegts";if tc.output=="mp4"{format="mp4"}
    video,audio,_,_:=inspectRemuxMedia(t,fp,segment,format)
    if video!="h264"||audio!="aac"{t.Fatal("incorrect burn output")}
    ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second)
    cmd:=exec.CommandContext(ctx,ff,"-v","error","-xerror","-f",format,"-i","pipe:0","-map","0:v:0","-pix_fmt","gray","-f","rawvideo","pipe:1")
    cmd.Stdin=bytes.NewReader(segment);frames,e:=cmd.Output();cancel()
    if e!=nil||len(frames)==0||len(frames)%(160*90)!=0{t.Fatal("burn video decode",e)}
    start,end:=g.meta.vod.starts[n],g.meta.vod.end(n)
    for i:=range checks{
     check:=&checks[i]
     if check.at<start||check.at>=end{continue}
     frame:=int((check.at-start)*24/time.Second)
     if frame>=len(frames)/(160*90){t.Fatal("missing timed frame")}
     pixels:=frames[frame*160*90:(frame+1)*160*90]
     visible:=false;for _,y:=range pixels{if y>100{visible=true;break}}
     if visible!=check.visible{t.Fatalf("PGS pixels at %v visible=%v wanted=%v",check.at,visible,check.visible)}
     check.seen=true
    }
    ctx,cancel=context.WithTimeout(context.Background(),10*time.Second)
    cmd=exec.CommandContext(ctx,ff,"-v","error","-xerror","-f",format,"-i","pipe:0","-map","0:a:0","-f","null","-")
    cmd.Stdin=bytes.NewReader(segment);e=cmd.Run();cancel();if e!=nil{t.Fatal("burn audio decode",e)}
   }
   for _,check:=range checks{if !check.seen{t.Fatal("missing subtitle timing check",check.at)}}
   cached,ok,e:=g.meta.subtitles.cached(index)
   if e!=nil||!ok||len(cached.sup)==0{t.Fatal("burn did not reuse authorized subtitle cache")}
   forbidden:="/Videos/"+tc.id+"/"+tc.id+"/Subtitles/2/0/Stream.sup?PlaySessionId="+reply.PlaySessionId
   if call(f.b,"GET",forbidden,"","","").Code!=404{t.Fatal("burn track exposed externally")}
   stopped,_:=json.Marshal(map[string]string{"PlaySessionId":reply.PlaySessionId,"ItemId":tc.id})
   if call(f.b,"POST","/Sessions/Playing/Stopped",string(stopped),"",a.AccessToken).Code!=204{t.Fatal("burn stop")}
   if call(f.b,"GET",urls[0],"","","").Code!=401{t.Fatal("burn grant survived stop")}
   g.meta.subtitles.mu.Lock();closed:=g.meta.subtitles.closed&&g.meta.subtitles.cachedBytes==0;g.meta.subtitles.mu.Unlock()
   f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock()
   if !closed||active!=0{t.Fatal("burn cache or origin slot leaked")}
   t.Logf("PGS_BURN_CHECK kind=%s output=%s pixels=true seek=true audio=true stop=true",tc.kind,tc.output)
  })
 }
}
