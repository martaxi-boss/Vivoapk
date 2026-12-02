package bridge

import (
 "bytes"
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "sync"
 "testing"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/container"
 "github.com/martaxi-boss/Vivoapk/internal/subtitles"
)
const styledASSFixture = `[Script Info]
ScriptType: v4.00+
PlayResX: 160
PlayResY: 90
WrapStyle: 0

[V4+ Styles]
Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding
Style: Default,Arial,16,&H00FFFFFF,&H0000FFFF,&H00000000,&H00000000,0,0,0,0,100,100,0,0,1,1,1,2,10,10,10,1
Style: Sign,Arial,12,&H0000FFFF,&H000000FF,&H00000000,&H00000000,1,0,0,0,100,100,0,0,1,1,0,8,10,10,10,1

[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
Dialogue: 1,0:00:00.50,0:00:02.00,Sign,Bob,10,20,30,,{\pos(80,20)\i1}Ola, mundo.\Nlinha dois
Dialogue: 0,0:00:03.00,0:00:05.00,Default,,0,0,0,,Segunda legenda.
`
func TestIndexedASSProfileAndScript(t *testing.T){
 for _,codec:=range []string{"ass","ssa"}{
  st:=probeStream{Index:2,Type:"subtitle",Codec:codec};st.Tags.Language="por"
  p:=&deviceProfile{SubtitleProfiles:[]subtitleProfile{{Format:codec,Method:"External",Language:"por"}}}
  for _,transcode:=range []bool{false,true}{
   if method,format:=indexedSubtitleDelivery(p,st,transcode);method!="External"||format!=codec{t.Fatal("native styled profile",codec)}
  }
  p.SubtitleProfiles[0].Language="eng"
  if method,_:=indexedSubtitleDelivery(p,st,true);method!=""{t.Fatal("language condition ignored")}
  for _,profile:=range []subtitleProfile{{Format:"vtt",Method:"External"},{Format:"vtt",Method:"Hls"},{Format:codec,Method:"Encode"}}{
   p.SubtitleProfiles=[]subtitleProfile{profile}
   if method,_:=indexedSubtitleDelivery(p,st,true);method!=""{t.Fatal("unsupported styled delivery",profile)}
  }
  if !indexedTrackMatches(container.Track{Type:0x11,Number:3,Decodable:true,CodecID:"S_TEXT/ASS"},st){t.Fatal("styled track mapping")}
 }
 header:=[]byte(strings.SplitN(styledASSFixture,"Dialogue:",2)[0])
 blocks:=[]container.Block{
  {Start:3*time.Second,Duration:2*time.Second,Data:[]byte("1,0,Default,,0,0,0,,Segunda legenda.")},
  {Start:500*time.Millisecond,Duration:1500*time.Millisecond,Data:[]byte("0,1,Sign,Bob,10,20,30,,{\\pos(80,20)\\i1}Ola, mundo.\\Nlinha dois")},
 }
 script,e:=assSubtitleScript(header,blocks)
 if e!=nil||len(script.Events)!=2||script.Events[0].Layer!="1"||!strings.Contains(string(script.Bytes()),"Style: Sign,Arial,12")||!bytes.Equal(script.Bytes(),[]byte(styledASSFixture)){t.Fatalf("styled script reconstruction: %v",e)}
 shifted:=script.From(time.Second)
 if shifted.Events[0].Start!=0||shifted.Events[0].End!=time.Second||shifted.Events[1].Start!=2*time.Second||script.Events[0].Start!=500*time.Millisecond{t.Fatal("styled seek mutated timing")}
 if _,e=assSubtitleScript(header,[]container.Block{{Start:time.Second,Duration:time.Second,Data:[]byte("bad")}});e==nil{t.Fatal("partial invalid ASS accepted")}
 if _,e=assSubtitleScript(header,[]container.Block{{Start:time.Second,Data:blocks[0].Data}});e==nil{t.Fatal("missing duration accepted")}
 if _,e=assSubtitleScript(header,[]container.Block{{Start:vodMaxDuration,Duration:time.Second,Data:blocks[0].Data}});e==nil{t.Fatal("overflowing duration accepted")}
 if _,e=renderSubtitleCues([]subtitleCue{{0,time.Second,"text"}},"ass",0);e==nil{t.Fatal("plain track silently serialized as styled")}
}

func TestRealMediaIndexedASS(t *testing.T){testIndexedASSDelivery(t,false)}
func TestRealMediaAttachedFonts(t *testing.T){testIndexedASSDelivery(t,true)}
func testIndexedASSDelivery(t *testing.T,withFonts bool){
 ff,fp:=realTools(t)
 dir:=t.TempDir();trackPath:=filepath.Join(dir,"fixture.ass");path:=filepath.Join(dir,"movie.mkv")
 if e:=os.WriteFile(trackPath,[]byte(styledASSFixture),0600);e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
 args:=[]string{"-v","error","-f","lavfi","-i","testsrc2=size=160x90:rate=24","-f","lavfi","-i","sine=frequency=440:sample_rate=48000","-i",trackPath,"-map","0:v:0","-map","1:a:0","-map","2:s:0","-c:v","libx264","-preset","ultrafast","-threads","1","-g","48","-c:a","aac","-c:s","copy","-metadata:s:s:0","language=por","-t","6"}
 var fontBytes [][]byte
 if withFonts{
  // Ubuntu runner's installed DejaVu fonts, used only in the local
  // synthetic fixture, not distributed, installed, or committed.
  for _,name:=range []string{"DejaVuSans.ttf","DejaVuSansMono.ttf"}{
   file:=filepath.Join("/usr/share/fonts/truetype/dejavu",name)
   data,e:=os.ReadFile(file);if e!=nil{t.Fatal("runner font fixture",e)}
   fontBytes=append(fontBytes,data)
   at:=strconv.Itoa(len(fontBytes)-1)
   mime:="application/x-font-ttf";if at=="1"{mime="application/octet-stream"}
   args=append(args,"-attach",file,"-metadata:s:t:"+at,"mimetype="+mime,"-metadata:s:t:"+at,"filename=shared.ttf")
  }
  note:=filepath.Join(dir,"note.txt")
  if e:=os.WriteFile(note,[]byte("not a font"),0600);e!=nil{t.Fatal(e)}
  args=append(args,"-attach",note,"-metadata:s:t:2","mimetype=text/plain","-metadata:s:t:2","filename=note.txt")
  args=append(args,"-attach",note,"-metadata:s:t:3","mimetype=font/ttf","-metadata:s:t:3","filename=invalid.ttf")
 }
 cmd:=exec.CommandContext(ctx,ff,append(args,path)...)
 out,e:=cmd.CombinedOutput();cancel();if e!=nil{t.Fatalf("ASS fixture %v %s",e,out)}
 ctx,cancel=context.WithTimeout(context.Background(),10*time.Second)
 expected,e:=exec.CommandContext(ctx,ff,"-v","error","-i",path,"-map","0:s:0","-c","copy","-f","ass","pipe:1").Output()
 cancel();if e!=nil{t.Fatal("FFmpeg ASS extraction",e)}
 ref,e:=subtitles.ParseScript(expected);if e!=nil||len(ref.Events)!=2{t.Fatal("reference script",e)}
 media,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
 var mu sync.Mutex;reads:=0
 f,a,movie,episode:=vodFixtureFormats(t,fp,media,media,"mkv","mkv",func(r *http.Request){mu.Lock();reads++;mu.Unlock()})
 if e=f.b.ConfigureRemux(ff);e!=nil{t.Fatal(e)}
 other:=signIn(t,f,"alice","d2")
 for _,tc:=range []struct{kind,id,output string}{
  {"Movie",movie,"direct"},{"Episode",episode,"direct"},
  {"Movie",movie,"ts"},{"Episode",episode,"ts"},
  {"Movie",movie,"mp4"},{"Episode",episode,"mp4"},
 }{
  t.Run(tc.kind+"_"+tc.output,func(t *testing.T){
   p:=deviceProfile{TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Context:"Streaming",Container:tc.output,VideoCodec:"h264",AudioCodec:"aac"}},SubtitleProfiles:[]subtitleProfile{{Format:"ass",Method:"External"}}}
   if tc.output=="direct"{p.DirectPlayProfiles=[]directProfile{{Type:"Video",Container:"mkv",VideoCodec:"h264",AudioCodec:"aac"}}}
   index:=2
   body,_:=json.Marshal(playbackRequest{DeviceProfile:&p,IsPlayback:true,SubtitleStreamIndex:&index})
   w:=call(f.b,"POST","/Items/"+tc.id+"/PlaybackInfo",string(body),"",a.AccessToken)
   var reply struct{PlaySessionId string;MediaSources []struct{
    Path,TranscodingUrl,TranscodingContainer string
    SupportsDirectPlay,SupportsTranscoding bool
    DefaultSubtitleStreamIndex int
    MediaStreams []struct{Index int;Type,Codec,Language,DeliveryMethod,DeliveryUrl string;IsTextSubtitleStream,SupportsExternalStream bool}
    MediaAttachments []mediaAttachment
   }}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.MediaSources)!=1{t.Fatalf("ASS decision %d %s",w.Code,w.Body.String())}
   src:=reply.MediaSources[0]
   var fontURLs []string
   if withFonts{
    if len(src.MediaAttachments)!=3{t.Fatalf("expected two fonts and one claimed font, got %+v",src.MediaAttachments)}
    for j,attachment:=range src.MediaAttachments{
     wantIndex:=3+j;if j==2{wantIndex=6}
     if attachment.Index!=wantIndex||attachment.MimeType!="font/ttf"{t.Fatal("wrong font DTO",attachment)}
     wantName:="shared.ttf";if j==2{wantName="invalid.ttf"}
     if attachment.FileName!=wantName||!strings.Contains(attachment.DeliveryUrl,"?PlaySessionId="+reply.PlaySessionId)||strings.Contains(attachment.DeliveryUrl,"correct-password"){t.Fatal("wrong attachment route",attachment)}
     fontURLs=append(fontURLs,attachment.DeliveryUrl)
    }
    // Never serve attachments by an unsigned URL or a different device.
    first:=fontURLs[0];unsigned:=strings.SplitN(first,"?",2)[0]
    if call(f.b,"GET",unsigned,"","","").Code!=401||call(f.b,"GET",first,"","",other.AccessToken).Code!=401{t.Fatal("font access without its grant")}
    if call(f.b,"GET",strings.Replace(first,"/Attachments/3?","/Attachments/5?",1),"","","").Code!=404{t.Fatal("non-font attachment served")}
    if call(f.b,"GET",fontURLs[2],"","","").Code!=404{t.Fatal("invalid font signature served")}
    for j,want:=range fontBytes{
     w=call(f.b,"GET",fontURLs[j],"","","")
     if w.Code!=200||w.Header().Get("Content-Type")!="font/ttf"||!bytes.Equal(w.Body.Bytes(),want){t.Fatalf("font bytes %d HTTP %d length %d",j,w.Code,w.Body.Len())}
     mu.Lock();count:=reads;mu.Unlock()
     w=call(f.b,"HEAD",fontURLs[j],"","","")
     if w.Code!=200||w.Body.Len()!=0||w.Header().Get("Content-Length")!=strconv.Itoa(len(want)){t.Fatal("font HEAD")}
     request:=httptest.NewRequest("GET",fontURLs[j],nil);request.Header.Set("Range","bytes=10-19")
     partial:=httptest.NewRecorder();f.b.ServeHTTP(partial,request)
     if partial.Code!=206||partial.Header().Get("Content-Range")!="bytes 10-19/"+strconv.Itoa(len(want))||!bytes.Equal(partial.Body.Bytes(),want[10:20]){t.Fatal("font Range")}
     w=call(f.b,"GET",strings.SplitN(fontURLs[j],"?",2)[0],"","",a.AccessToken)
     if w.Code!=200||!bytes.Equal(w.Body.Bytes(),want){t.Fatal("authenticated native attachment route")}
     mu.Lock();same:=count==reads;mu.Unlock()
     if !same{t.Fatal("cached font re-read origin")}
    }
   }else if len(src.MediaAttachments)!=0{t.Fatal("invented attachment")}
   if src.DefaultSubtitleStreamIndex!=2||src.SupportsDirectPlay!=(tc.output=="direct")||src.SupportsTranscoding!=(tc.output!="direct"){t.Fatal("ASS not negotiated")}
   if tc.output!="direct"&&src.TranscodingContainer!=tc.output{t.Fatal("ASS HLS container")}
   url:=""
   for _,st:=range src.MediaStreams{if st.Index==2&&st.Type=="Subtitle"{
    if st.Codec!="ass"||st.Language!="por"||st.DeliveryMethod!="External"||!st.IsTextSubtitleStream||!st.SupportsExternalStream{t.Fatal("ASS metadata")}
    url=st.DeliveryUrl
   }}
   if !strings.Contains(url,"/Stream.ass?"){t.Fatal("ASS URL",url)}
   if w=call(f.b,"GET",url,"","",other.AccessToken);w.Code!=401{t.Fatal("ASS access by other device")}
   if w=call(f.b,"GET",strings.Replace(url,".ass?",".vtt?",1),"","","");w.Code!=404{t.Fatal("ASS silently flattened")}
   w=call(f.b,"HEAD",url,"","","")
   if w.Code!=200||w.Body.Len()!=0||w.Header().Get("Content-Type")!="text/x-ssa"{t.Fatal("ASS HEAD")}
   w=call(f.b,"GET",url,"","","")
   if w.Code!=200||w.Header().Get("Content-Type")!="text/x-ssa"{t.Fatalf("ASS response %d %s",w.Code,w.Body.String())}
   got,e:=subtitles.ParseScript(w.Body.Bytes())
   if e!=nil||len(got.Events)!=2||!bytes.Equal(got.Header,ref.Header){t.Fatalf("ASS header/style %v\n%s\n%s",e,w.Body.String(),expected)}
   for i,event:=range got.Events{
    want:=ref.Events[i]
    if event.Layer!=want.Layer||event.Rest!=want.Rest||event.Start-want.Start>40*time.Millisecond||want.Start-event.Start>40*time.Millisecond||event.End-want.End>40*time.Millisecond||want.End-event.End>40*time.Millisecond{t.Fatalf("ASS event %d mismatch %+v %+v",i,event,want)}
   }
   mu.Lock();count:=reads;mu.Unlock()
   shifted:=strings.Replace(url,"/2/0/","/2/10000000/",1)
   w=call(f.b,"GET",shifted,"","","")
   if w.Code!=200||!bytes.Equal(w.Body.Bytes(),got.From(time.Second).Bytes()){t.Fatalf("ASS seek %d %s",w.Code,w.Body.String())}
   w=call(f.b,"GET",strings.Replace(url,".ass?",".ssa?",1),"","","")
   if w.Code!=200||!bytes.Equal(w.Body.Bytes(),got.Bytes()){t.Fatal("ASS alias changed native styles")}
   mu.Lock();same:=reads==count;mu.Unlock()
   if !same{t.Fatal("cached ASS requests re-read origin")}
   if tc.output=="direct"{
    w=call(f.b,"GET",strings.TrimPrefix(src.Path,"https://bridge.invalid"),"","","")
    if w.Code!=200||!bytes.Equal(w.Body.Bytes(),media){t.Fatal("ASS changed Direct Play")}
   }else{
    w=call(f.b,"GET",src.TranscodingUrl,"","","")
    if w.Code!=200{t.Fatal("ASS blocked HLS video")}
    init,_:=vodTestInit(t,f,w.Body.String(),tc.output)
    var first string
    for _,line:=range strings.Split(w.Body.String(),"\n"){if strings.HasPrefix(line,"/Videos/"){first=line;break}}
    if first==""{t.Fatal("ASS video manifest")}
    segment:=vodTestMedia(t,f,first,tc.output,init)
    format:="mpegts";if tc.output=="mp4"{format="mp4"}
    v,c,_,_:=inspectRemuxMedia(t,fp,segment,format)
    if v!="h264"||c!="aac"{t.Fatal("ASS converted A/V")}
   }
   f.b.media.mu.Lock();g:=f.b.media.grants[reply.PlaySessionId];f.b.media.mu.Unlock()
   if g==nil||g.meta.subtitles==nil{t.Fatal("missing ASS grant")}
   if withFonts{
    if g.meta.fonts==nil{t.Fatal("missing font grant")}
    g.meta.fonts.mu.Lock()
    charged:=g.meta.fonts.cachedBytes;entries:=len(g.meta.fonts.cache)
    g.meta.fonts.mu.Unlock()
    if entries!=2||charged!=int64(len(fontBytes[0])+len(fontBytes[1])){t.Fatal("wrong font retention",charged,entries)}
   }
   cached,ok,e:=g.meta.subtitles.cached(2)
   if e!=nil||!ok||cached.script==nil||len(cached.cues)!=0||len(cached.sup)!=0{t.Fatal("ASS cache not unified")}
   stopped,_:=json.Marshal(map[string]string{"PlaySessionId":reply.PlaySessionId,"ItemId":tc.id})
   if call(f.b,"POST","/Sessions/Playing/Stopped",string(stopped),"",a.AccessToken).Code!=204{t.Fatal("ASS stop")}
   if call(f.b,"GET",url,"","","").Code!=401{t.Fatal("ASS grant survived stop")}
   g.meta.subtitles.mu.Lock();closed:=g.meta.subtitles.closed&&g.meta.subtitles.cachedBytes==0;g.meta.subtitles.mu.Unlock()
   f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock()
   if !closed||active!=0{t.Fatal("ASS cache or origin slot leaked")}
   if withFonts{
    for _,url:=range fontURLs{if call(f.b,"GET",url,"","","").Code!=401{t.Fatal("font grant survived Stop")}}
    g.meta.fonts.mu.Lock();closed:=g.meta.fonts.closed&&g.meta.fonts.cachedBytes==0&&len(g.meta.fonts.cache)==0&&g.meta.fonts.ranges==nil;g.meta.fonts.mu.Unlock()
    if !closed{t.Fatal("font cache survived Stop")}
    t.Logf("ATTACHED_FONT_CHECK kind=%s output=%s exact_bytes=true mime=true range=true duplicate_names=true isolation=true stop=true",tc.kind,tc.output)
   }
   t.Logf("ASS_DELIVERY_CHECK kind=%s output=%s original_styles=true seek=true stop=true",tc.kind,tc.output)
  })
 }
}
