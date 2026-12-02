package bridge

import(
 "bytes"
 "context"
 "encoding/json"
 "math"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "testing"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/subtitles"
)

func TestPGSBurnGraph(t *testing.T){
 enc:=&videoEncoding{width:160,height:90,level:30,profile:"high",fps:24,bitrate:1000000,peak:1500000,buffer:1500000}
 graph:=enc.burnGraph(&videoBurn{video:0},"")
 if !strings.Contains(graph,"[1:0]scale=160:-2[subtitle]")||!strings.Contains(graph,"overlay=x=0:y=main_h-overlay_h:eof_action=pass[video]"){t.Fatal("picture graph")}
 index:=2
 plan:=remuxPlan{video:0,audio:1,encode:enc,burn:&index}
 args:=remuxTrackArgs(plan,true)
 if len(args)<4||args[1]!="[video]"||args[3]!="0:1"{t.Fatal("burned video not mapped")}
 p:=&vodPlan{starts:[]time.Duration{0,2*time.Second},duration:6*time.Second}
 normal:=strings.Join(enc.args(p,0,0,nil,false)," ")
 burned:=strings.Join(enc.args(p,0,0,&videoBurn{video:0},false)," ")
 if !strings.Contains(normal,"-vf ")||strings.Contains(normal,"-filter_complex")||!strings.Contains(burned,"-filter_complex ")||strings.Contains(burned,"-vf "){t.Fatal("duplicate/incorrect encoding filters")}
 subs:=&subtitleSet{offers:[]subtitleOffer{{index:2,codec:"pgssub",method:"External",format:"sup",containerCodec:"S_HDMV/PGS"}}}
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
 testRealMediaBurn(t,ff,fp,media,"mkv","pgssub","sup",nil,false,nil)
}

// Test both text and ASS using the exact same playback/segment/cleanup
// assertions as the previously green PGS burn path.
func TestRealMediaIndexedTextBurn(t *testing.T){testTextBurn(t,"mkv","srt","subrip",false,false)}
func TestRealMediaIndexedASSBurn(t *testing.T){testTextBurn(t,"mkv","ass","ass",false,false)}
func TestRealMediaIndexedMP4Burn(t *testing.T){testTextBurn(t,"mp4","srt","mov_text",false,false)}
func TestRealMediaCompletedTextBurn(t *testing.T){testTextBurn(t,"mkv","srt","subrip",true,false)}
func TestRealMediaCompletedASSBurn(t *testing.T){testTextBurn(t,"mkv","ass","ass",true,false)}
func TestRealMediaCompletedSSABurn(t *testing.T){testTextBurn(t,"mkv","ssa","ass",true,false)}
func TestRealMediaAttachedFontASSBurn(t *testing.T){testTextBurn(t,"mkv","ass","ass",false,true)}
func TestRealMediaAttachedFontSSABurn(t *testing.T){testTextBurn(t,"mkv","ssa","ass",false,true)}
func TestRealMediaCompletedAttachedFontASSBurn(t *testing.T){testTextBurn(t,"mkv","ass","ass",true,true)}
func TestRealMediaFirstAccessTextBurn(t *testing.T){testTextBurn(t,"mkv","srt","subrip",true,false,true)}
func TestRealMediaFirstAccessASSBurn(t *testing.T){testTextBurn(t,"mkv","ass","ass",true,false,true)}
func TestRealMediaFirstAccessSSABurn(t *testing.T){testTextBurn(t,"mkv","ssa","ass",true,false,true)}
func TestRealMediaFirstAccessAttachedFontBurn(t *testing.T){testTextBurn(t,"mkv","ass","ass",true,true,true)}
func testTextBurn(t *testing.T,ext,format,codec string,completed,withFont bool,firstAccess ...bool){
 ff,fp:=realTools(t)
 fixture:="1\n00:00:00,500 --> 00:00:01,500\nHello\n\n2\n00:00:03,000 --> 00:00:04,000\nWorld\n"
 if styledSubtitle(format){
  native:=styledASSFixture;if format=="ssa"{native=styledSSAFixture}
  fixture=strings.NewReplacer("0:00:02.00","0:00:01.50","0:00:05.00","0:00:04.00","Ola, mundo.\\Nlinha dois","Hello","Segunda legenda.","World").Replace(native)
 }
 dir:=t.TempDir();trackPath:=filepath.Join(dir,"fixture."+format);path:=filepath.Join(dir,"movie."+ext)
 encoder:="copy";if ext=="mp4"{encoder="mov_text"}
 var fontRef *attachedBurnReference
 if withFont{
  fixture=strings.NewReplacer("Arial",fixtureFontFamily,"Hello","iiiiMMMM","World","MMMMiiii").Replace(fixture)
  fontRef=&attachedBurnReference{font:renamedFixtureFont(t)}
  if e:=os.WriteFile(filepath.Join(dir,"fixture.ttf"),fontRef.font,0600);e!=nil{t.Fatal(e)}
 }
 if e:=os.WriteFile(trackPath,[]byte(fixture),0600);e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
 args:=[]string{"-v","error","-f","lavfi","-i","color=black:size=160x90:rate=24","-f","lavfi","-i","sine=frequency=440:sample_rate=48000","-i",trackPath,"-map","0:v:0","-map","1:a:0","-map","2:s:0","-c:v","libx264","-preset","ultrafast","-threads","1","-g","48","-c:a","aac","-c:s",encoder,"-metadata:s:s:0","language=por","-t","6"}
 if withFont{args=append(args,"-attach",filepath.Join(dir,"fixture.ttf"),"-metadata:s:t:0","mimetype=application/x-truetype-font","-metadata:s:t:0","filename=fixture.ttf")}
 cmd:=exec.CommandContext(ctx,ff,append(args,path)...)
 raw,e:=cmd.CombinedOutput();cancel();if e!=nil{t.Fatalf("text burn fixture: %v %s",e,raw)}
 media,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
 // Unlike SUP, these demuxers retain their original initial delay.
 ctx,cancel=context.WithTimeout(context.Background(),10*time.Second)
 cmd=exec.CommandContext(ctx,fp,"-v","error","-select_streams","s:0","-show_entries","packet=pts_time,duration_time","-of","csv=p=0",path)
 raw,e=cmd.Output();cancel();if e!=nil{t.Fatal("probe text clock",e)}
 stamps:=strings.Fields(string(raw))
 // MP4 includes empty samples as timed clears between events.
 if ext=="mp4"{
  if len(stamps)!=4{t.Fatalf("expected text and clear samples: %q",raw)}
  stamps=[]string{stamps[1],stamps[3]}
 }
 if len(stamps)!=2{t.Fatalf("expected two text events: %q",raw)}
 for i,stamp:=range stamps{
  parts:=strings.Split(stamp,",");if len(parts)!=2{t.Fatal("text timestamp",stamp)}
  start,e1:=strconv.ParseFloat(parts[0],64);duration,e2:=strconv.ParseFloat(parts[1],64)
  want:=[]float64{0.5,3}[i]
  if e1!=nil||e2!=nil||math.IsNaN(start)||math.IsNaN(duration)||math.Abs(start-want)>0.05||math.Abs(duration-1)>0.05{t.Fatal("unexpected muxed text timing",stamp)}
 }
 if fontRef!=nil{fontRef.prepare(t,ff,path,trackPath)}
 if completed{media=removeSubtitleFixtureCues(t,media,3)}
 burnFormat:=format;if styledSubtitle(format){burnFormat="ass"}
 testRealMediaBurn(t,ff,fp,media,ext,codec,burnFormat,nil,completed,fontRef,firstAccess...)
}
type burnCheck struct{at time.Duration;visible,seen bool}
func testRealMediaBurn(t *testing.T,ff,fp string,media []byte,ext,codec,burnFormat string,checks []burnCheck,completed bool,fontRef *attachedBurnReference,firstAccess ...bool){
 t.Helper()
 freshScan:=len(firstAccess)>0&&firstAccess[0]
 f,a,movie,episode:=vodFixtureFormats(t,fp,media,media,ext,ext,nil)
 if e:=f.b.ConfigureRemux(ff);e!=nil{t.Fatal(e)}
 caps:=f.b.media.videoCaps
 switch burnFormat{
 case "sup":if !caps.pgsBurn{t.Fatal("required SUP capability unavailable")}
 case "inband":if !inBandPictureBurn(probeStream{Type:"subtitle",Codec:codec,Index:2},caps){t.Fatal("required picture decoder unavailable",codec)}
 default:if !caps.textBurn{t.Fatal("required libass capability unavailable")}
 }
 if checks==nil{checks=[]burnCheck{{250*time.Millisecond,false,false},{750*time.Millisecond,true,false},{1750*time.Millisecond,false,false},{3250*time.Millisecond,true,false},{4500*time.Millisecond,false,false}}}
 for _,tc:=range []struct{kind,id,output string}{
  {"Movie",movie,"ts"},{"Episode",episode,"ts"},{"Movie",movie,"mp4"},{"Episode",episode,"mp4"},
 }{
  t.Run(tc.kind+"_"+tc.output,func(t *testing.T){
   method:="Encode"
   // PGS external preference must also fall back if its index is absent.
   if burnFormat=="inband"&&codec=="pgssub"{method="External"}
   p:=deviceProfile{
    DirectPlayProfiles:[]directProfile{{Type:"Video",Container:ext,VideoCodec:"h264",AudioCodec:"aac"}},
    TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Context:"Streaming",Container:tc.output,VideoCodec:"h264",AudioCodec:"aac"}},
    SubtitleProfiles:[]subtitleProfile{{Format:codec,Method:method}},
   }
   index:=2
   body,_:=json.Marshal(playbackRequest{DeviceProfile:&p,IsPlayback:true,SubtitleStreamIndex:&index})
   if completed&&!freshScan{
    prime:=p;prime.SubtitleProfiles=[]subtitleProfile{{Format:"vtt",Method:"Hls"}}
    request,_:=json.Marshal(playbackRequest{DeviceProfile:&prime,IsPlayback:true,SubtitleStreamIndex:&index})
    w:=call(f.b,"POST","/Items/"+tc.id+"/PlaybackInfo",string(request),"",a.AccessToken)
    var prior struct{PlaySessionId string;MediaSources []struct{TranscodingUrl string}}
    if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&prior)!=nil||len(prior.MediaSources)!=1{t.Fatal("HLS primer decision",w.Code,w.Body.String())}
    f.b.media.mu.Lock();old:=f.b.media.grants[prior.PlaySessionId];f.b.media.mu.Unlock()
    if old==nil||old.meta.vod==nil||old.meta.vod.extraction==nil{t.Fatal("missing HLS primer")}
    for n:=range old.meta.vod.starts{
     w=call(f.b,"GET",renditionURL(old,index,strconv.Itoa(n)+".vtt"),"","","")
     if w.Code!=200{t.Fatal("HLS primer cut",n,w.Code)}
    }
    data,e:=old.meta.vod.extraction.wholeTrack(index)
    if e!=nil||burnFormat=="srt"&&len(data.cues)!=2||burnFormat=="ass"&&(data.script==nil||len(data.script.Events)!=2){t.Fatal("HLS primer incomplete",e)}
   }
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
   offer,ok:=g.meta.subtitles.burnOffer(&index)
   if !ok||offer.burnFormat()!=burnFormat||offer.complete!=completed{t.Fatal("wrong burn format")}
   if completed{
    data,ok,e:=g.meta.subtitles.cached(index)
    if e!=nil||!ok||burnFormat=="srt"&&len(data.cues)!=2||burnFormat=="ass"&&(data.script==nil||len(data.script.Events)!=2){t.Fatal("completed burn not seeded before media",e)}
   }
   w=call(f.b,"GET",src.TranscodingUrl,"","","")
   if w.Code!=200{t.Fatal("burn playlist",w.Code)}
   init,_:=vodTestInit(t,f,w.Body.String(),tc.output)
   urls:=[]string{}
   for _,line:=range strings.Split(w.Body.String(),"\n"){if strings.HasPrefix(line,"/Videos/"){urls=append(urls,line)}}
   if len(urls)<2||len(urls)!=len(g.meta.vod.starts){t.Fatal("burn segments")}
   order:=[]int{len(urls)-1,0}
   for n:=1;n<len(urls)-1;n++{order=append(order,n)}
   points:=append([]burnCheck(nil),checks...)
   if burnFormat=="inband"&&g.meta.vod.duration>16*time.Second&&g.meta.vod.seekForBurn(len(urls)-1,burnFormat)<=0{t.Fatal("long fixture did not exercise a nonzero preroll seek")}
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
    for i:=range points{
     check:=&points[i]
     if check.at<start||check.at>=end{continue}
     frame:=int((check.at-start)*24/time.Second)
     if frame>=len(frames)/(160*90){t.Fatal("missing timed frame")}
     pixels:=frames[frame*160*90:(frame+1)*160*90]
     visible:=false;for _,y:=range pixels{if y>100{visible=true;break}}
     if visible!=check.visible{t.Fatalf("%s pixels at %v visible=%v wanted=%v",codec,check.at,visible,check.visible)}
     if burnFormat=="ass"&&check.at==750*time.Millisecond{
      upper:=false;for _,y:=range pixels[:160*45]{if y>100{upper=true;break}}
      if !upper{t.Fatal("ASS positioned style lost")}
     }
     if fontRef!=nil{fontRef.assertFrame(t,check.at,pixels)}
     check.seen=true
    }
    ctx,cancel=context.WithTimeout(context.Background(),10*time.Second)
    cmd=exec.CommandContext(ctx,ff,"-v","error","-xerror","-f",format,"-i","pipe:0","-map","0:a:0","-f","null","-")
    cmd.Stdin=bytes.NewReader(segment);e=cmd.Run();cancel();if e!=nil{t.Fatal("burn audio decode",e)}
   }
   for _,check:=range points{if !check.seen{t.Fatal("missing subtitle timing check",check.at)}}
   cached,ok,e:=g.meta.subtitles.cached(index)
   if e!=nil||ok!=(burnFormat!="inband"){t.Fatal("incorrect picture/text cache use",e)}
   switch burnFormat{
   case "inband":if len(cached.sup)!=0||len(cached.cues)!=0||cached.script!=nil{t.Fatal("in-band burn created a subtitle cache")}
   case "sup":if len(cached.sup)==0||len(cached.cues)!=0||cached.script!=nil{t.Fatal("picture cache representation")}
   case "ass":if cached.script==nil||len(cached.cues)!=0||len(cached.sup)!=0{t.Fatal("styled cache representation")}
   case "srt":if len(cached.cues)!=2||cached.script!=nil||len(cached.sup)!=0{t.Fatal("text cache representation")}
   }
   if fontRef!=nil{
    if g.meta.fonts==nil{t.Fatal("font grant missing")}
    raw,e:=g.meta.fonts.cached(3)
    if e!=nil||!bytes.Equal(raw,fontRef.font){t.Fatal("burn did not reuse authorized font cache",e)}
    if cached.script==nil||bytes.Contains(cached.script.Bytes(),[]byte("fontname: attachment_3.ttf")){t.Fatal("burn changed the original cached script")}
   }
   forbiddenFormat:=burnFormat;if burnFormat=="inband"{forbiddenFormat="sup"}
   forbidden:="/Videos/"+tc.id+"/"+tc.id+"/Subtitles/2/0/Stream."+forbiddenFormat+"?PlaySessionId="+reply.PlaySessionId
   if call(f.b,"GET",forbidden,"","","").Code!=404{t.Fatal("burn track exposed externally")}
   stopped,_:=json.Marshal(map[string]string{"PlaySessionId":reply.PlaySessionId,"ItemId":tc.id})
   if call(f.b,"POST","/Sessions/Playing/Stopped",string(stopped),"",a.AccessToken).Code!=204{t.Fatal("burn stop")}
   if call(f.b,"GET",urls[0],"","","").Code!=401{t.Fatal("burn grant survived stop")}
   g.meta.subtitles.mu.Lock();closed:=g.meta.subtitles.closed&&g.meta.subtitles.cachedBytes==0;g.meta.subtitles.mu.Unlock()
   f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock()
   if !closed||active!=0{t.Fatal("burn cache or origin slot leaked")}
   if fontRef!=nil{
    g.meta.fonts.mu.Lock();closed:=g.meta.fonts.closed&&g.meta.fonts.cachedBytes==0&&len(g.meta.fonts.cache)==0;g.meta.fonts.mu.Unlock()
    if !closed{t.Fatal("burn font cache leaked")}
    t.Logf("ATTACHED_FONT_BURN_CHECK dialect=%s kind=%s output=%s completed=%t native_pixels=true seek=true stop=true",sourceStyleFormat(cached.script),tc.kind,tc.output,completed)
   }
   if freshScan{t.Logf("FIRST_ACCESS_BURN_CHECK codec=%s kind=%s output=%s complete=true pixels=true seek=true stop=true",codec,tc.kind,tc.output)}
   if completed&&!freshScan{
    if cached.script!=nil{t.Logf("WHOLE_STYLED_BURN_CHECK dialect=%s kind=%s output=%s coverage=true pixels=true seek=true stop=true",sourceStyleFormat(cached.script),tc.kind,tc.output)}else{t.Logf("WHOLE_TEXT_BURN_CHECK kind=%s output=%s coverage=true pixels=true seek=true stop=true",tc.kind,tc.output)}
   }
   if burnFormat=="inband"{t.Logf("INBAND_BURN_CHECK codec=%s kind=%s output=%s pixels=true seek=true audio=true stop=true cache=false",codec,tc.kind,tc.output)}else if burnFormat=="sup"{t.Logf("PGS_BURN_CHECK kind=%s output=%s pixels=true seek=true audio=true stop=true",tc.kind,tc.output)}else{t.Logf("TEXT_BURN_CHECK codec=%s kind=%s output=%s pixels=true seek=true audio=true stop=true",codec,tc.kind,tc.output)}
  })
 }
}

func TestIndexedTextBurnInput(t *testing.T){
 caps:=videoConversionCaps{h264:true,textBurn:true}
 for _,tc:=range []struct{codec,format string}{{"subrip","srt"},{"text","srt"},{"webvtt","srt"},{"ass","ass"},{"ssa","ass"},{"pgssub",""},{"mov_text","srt"}}{
  stream:=probeStream{Type:"subtitle",Codec:tc.codec}
  if got:=indexedBurnFormat(stream,caps);got!=tc.format{t.Fatal("burn capability",tc.codec,got)}
  if got:=indexedBurnFormat(stream,videoConversionCaps{h264:true});got!=""{t.Fatal("text burn without libass",got)}
 }
 o:=subtitleOffer{method:"Encode",codec:"subrip",format:"srt",containerCodec:"S_TEXT/UTF8"}
 input,e:=subtitleBurnInput(o,subtitleData{cues:[]subtitleCue{{500*time.Millisecond,1500*time.Millisecond,"Hello"}}})
 if e!=nil||input.format!="srt"||!strings.Contains(string(input.data),"00:00:00,500 --> 00:00:01,500"){t.Fatal("text burn source clock",e)}
 script,e:=subtitles.ParseScript([]byte(styledASSFixture));if e!=nil{t.Fatal(e)}
 o.codec="ass";o.format="ass";o.containerCodec="S_TEXT/ASS"
 input,e=subtitleBurnInput(o,subtitleData{script:script})
 if e!=nil||input.format!="ass"||!bytes.Equal(input.data,script.Bytes()){t.Fatal("styled burn altered original script",e)}
 o.method="External"
 if _,e=subtitleBurnInput(o,subtitleData{script:script});e==nil{t.Fatal("external track burned")}
 enc:=&videoEncoding{width:160,height:90,fps:24,level:30}
 graph:=enc.burnGraph(&videoBurn{video:0,textURL:"http://127.0.0.1:12345/token/media.mkv/subtitle.ass"},"")
 if !strings.Contains(graph,"subtitles=filename='http\\://127.0.0.1\\:12345/token/media.mkv/subtitle.ass'[video]")||strings.Contains(graph,"overlay=")||strings.Contains(graph,"[1:0]"){t.Fatal("text burn graph",graph)}
}

func TestPrivateBurnText(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 p:=&rangeProbe{ctx:ctx,host:"127.0.0.1:12345",path:"/token/media.mkv"}
 data:=[]byte("1\n00:00:00,500 --> 00:00:01,500\nHello\n\n")
 if _,e:=p.setBurnText(burnInput{format:"m3u8",data:data});e==nil{t.Fatal("unsafe burn input format")}
 address,e:=p.setBurnText(burnInput{format:"srt",data:data})
 if e!=nil||address!="http://127.0.0.1:12345/token/media.mkv/subtitle.srt"{t.Fatal("private subtitle path",address,e)}
 if _,e=p.setBurnText(burnInput{format:"srt",data:data});e==nil{t.Fatal("mutable burn input")}
 for range 2{
  w:=httptest.NewRecorder();p.ServeHTTP(w,httptest.NewRequest("GET",address,nil))
  if w.Code!=200||!bytes.Equal(w.Body.Bytes(),data)||w.Header().Get("Content-Type")!="application/x-subrip"{t.Fatal("subtitle reread",w.Code)}
 }
 req:=httptest.NewRequest("GET",address,nil);req.Header.Set("Range","bytes=0-4")
 w:=httptest.NewRecorder();p.ServeHTTP(w,req)
 if w.Code!=206||!bytes.Equal(w.Body.Bytes(),data[:5]){t.Fatal("private subtitle range")}
 for _,bad:=range []string{address+"?q=1",strings.Replace(address,"/token/","/other/",1),strings.Replace(address,"127.0.0.1","example.invalid",1),strings.Replace(address,".srt",".ass",1)}{
  w=httptest.NewRecorder();p.ServeHTTP(w,httptest.NewRequest("GET",bad,nil))
  if w.Code!=403{t.Fatal("private subtitle route accepted",bad,w.Code)}
 }
 cancel();w=httptest.NewRecorder();p.ServeHTTP(w,httptest.NewRequest("GET",address,nil))
 if w.Code!=403{t.Fatal("private subtitle survived cancellation")}
}
