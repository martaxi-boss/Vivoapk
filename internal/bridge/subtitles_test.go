package bridge

import(
 "bytes"
 "context"
 "encoding/json"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync"
 "testing"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/container"
)
func TestSubtitleProfilesAndCueFormats(t *testing.T){
 st:=probeStream{Index:2,Type:"subtitle",Codec:"subrip"}
 st.Tags.Language="por"
 p:=&deviceProfile{SubtitleProfiles:[]subtitleProfile{{Format:"srt",Method:"Embed",Container:"mkv",Language:"por"},{Format:"vtt",Method:"External"}}}
 method,format:=indexedSubtitleDelivery(p,st,false)
 if !embeddedSubtitle(p,st,"mkv")||embeddedSubtitle(p,st,"mp4")||method!="External"||format!="vtt"{t.Fatal("incorrect subtitle profile scope")}
 st.Tags.Language="eng"
 if embeddedSubtitle(p,st,"mkv"){t.Fatal("language condition ignored")}
 st.Codec="ass"
 if method,_:=indexedSubtitleDelivery(p,st,true);method!=""{t.Fatal("styled ASS silently converted")}
 p.SubtitleProfiles=[]subtitleProfile{{Format:"vtt",Method:"Hls"}}
 st.Codec="subrip"
 if method,_:=indexedSubtitleDelivery(p,st,false);method!=""||embeddedSubtitle(p,st,"mkv"){t.Fatal("HLS delivery advertised for Direct Play")}
 if method,format:=indexedSubtitleDelivery(p,st,true);method!="Hls"||format!="vtt"{t.Fatal("HLS WebVTT not negotiated")}
 p.SubtitleProfiles=[]subtitleProfile{{Format:"srt",Method:"Hls"}}
 if method,_:=indexedSubtitleDelivery(p,st,true);method!=""{t.Fatal("unsupported HLS SRT advertised")}
 if subtitleSelected(nil,&st.Index){t.Fatal("unavailable selected subtitle accepted")}
 blocks:=[]container.Block{{Start:time.Second,Duration:2*time.Second,Data:[]byte("Português")},{Start:4*time.Second,Duration:time.Second,Data:[]byte("Segunda linha")}}
 cues,e:=blockSubtitleCues(blocks,"S_TEXT/UTF8");if e!=nil||len(cues)!=2{t.Fatal("block cues",e)}
 vtt,e:=renderSubtitleCues(cues,"vtt",2*time.Second)
 if e!=nil||!strings.Contains(string(vtt),"00:00:00.000 --> 00:00:01.000\nPortuguês")||!strings.Contains(string(vtt),"00:00:02.000 --> 00:00:03.000"){t.Fatal("VTT seek timing",string(vtt))}
 srt,e:=renderSubtitleCues(cues,"srt",0)
 if e!=nil||!strings.Contains(string(srt),"1\n00:00:01,000 --> 00:00:03,000"){t.Fatal("SRT timing",string(srt))}
 js,e:=renderSubtitleCues(cues,"js",2*time.Second)
 var events struct{TrackEvents []struct{Text string;StartPositionTicks,EndPositionTicks int64}}
 if e!=nil||json.Unmarshal(js,&events)!=nil||len(events.TrackEvents)!=2||events.TrackEvents[0].StartPositionTicks!=0||events.TrackEvents[0].EndPositionTicks!=10000000{t.Fatal("Jellyfin JSON timing",string(js))}
 v,e:=blockSubtitleCues([]container.Block{{Start:time.Second,Duration:time.Second,Data:[]byte("id\nalign:start\nText")}},"D_WEBVTT/SUBTITLES")
 if e!=nil||len(v)!=1||v[0].text!="Text"{t.Fatal("WebVTT block header handling")}
 if _,e=blockSubtitleCues([]container.Block{{Start:time.Second,Data:[]byte("unknown end")}},"S_TEXT/UTF8");e==nil{t.Fatal("invented cue duration")}
}
func TestSubtitleTrackMappingRejectsDisagreement(t *testing.T){
 a:=&analysis{Streams:[]probeStream{{Index:0,Type:"video",Codec:"h264"},{Index:1,Type:"audio",Codec:"aac"},{Index:2,Type:"subtitle",Codec:"subrip"}}}
 tracks:=[]container.Track{{Type:1,Number:1,CodecID:"V_MPEG4/ISO/AVC"},{Type:2,Number:2,CodecID:"A_AAC"},{Type:0x11,Number:9,CodecID:"S_TEXT/UTF8",Decodable:true}}
 pairs:=subtitleTrackPairs(a,tracks)
 if len(pairs)!=3||pairs[2].Number!=9||!indexedTrackMatches(pairs[2],a.Streams[2]){t.Fatal("wrong native track number")}
 a.Streams[2].Codec="ass"
 if subtitleTrackPairs(a,tracks)!=nil{t.Fatal("mismatched subtitle track accepted")}
}
func TestSubtitleGrantAccounting(t *testing.T){
 budget:=newResourceBudget()
 s:=&subtitleSet{offers:[]subtitleOffer{{index:2,method:"External",format:"vtt"}},cache:map[int][]subtitleCue{2:{{start:time.Second,end:2*time.Second,text:"x"}}},cachedBytes:80}
 if !budget.reserve(s.cost()+80){t.Fatal("reserve")}
 s.close(budget);s.close(budget)
 if budget.used!=0||s.cachedBytes!=0||!s.closed{t.Fatal("subtitle data leaked")}
 if _,_,e:=s.cached(2);e==nil{t.Fatal("closed cache accessible")}
}

func TestRealMediaEmbeddedAndIndexedSubtitles(t *testing.T){
 ff,fp:=realTools(t)
 dir:=t.TempDir();pt:=filepath.Join(dir,"pt.srt");en:=filepath.Join(dir,"en.srt");path:=filepath.Join(dir,"movie.mkv")
 if e:=os.WriteFile(pt,[]byte("1\n00:00:00,500 --> 00:00:02,000\nOlá, mundo.\n\n2\n00:00:03,000 --> 00:00:05,000\nSegunda legenda.\n"),0600);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(en,[]byte("1\n00:00:01,000 --> 00:00:03,000\nEnglish track.\n"),0600);e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
 cmd:=exec.CommandContext(ctx,ff,"-v","error","-f","lavfi","-i","testsrc2=size=160x90:rate=24","-f","lavfi","-i","sine=frequency=440:sample_rate=48000","-i",pt,"-i",en,"-map","0:v:0","-map","1:a:0","-map","2:s:0","-map","3:s:0","-c:v","libx264","-preset","ultrafast","-threads","1","-g","48","-c:a","aac","-c:s","srt","-metadata:s:s:0","language=por","-metadata:s:s:0","title=Portuguese","-metadata:s:s:1","language=eng","-disposition:s:0","default+forced","-disposition:s:1","0","-t","6",path)
 raw,e:=cmd.CombinedOutput();cancel();if e!=nil{t.Fatalf("fixture %v %s",e,raw)}
 data,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
 var mu sync.Mutex;var ranges []string
 f,a,movie,episode:=vodFixtureFormats(t,fp,data,data,"mkv","mkv",func(r *http.Request){mu.Lock();ranges=append(ranges,r.Header.Get("Range"));mu.Unlock()})
 if e=f.b.ConfigureRemux(ff);e!=nil{t.Fatal(e)}
 other:=signIn(t,f,"alice","d2")
 type subDTO struct{
  Index int
  Type,Codec,Language,DeliveryMethod,DeliveryUrl string
  IsTextSubtitleStream,SupportsExternalStream,IsForced,IsDefault bool
 }
 type sourceDTO struct{
  Path,TranscodingUrl,TranscodingContainer string
  SupportsDirectPlay,SupportsTranscoding bool
  DefaultSubtitleStreamIndex int
  MediaStreams []subDTO
 }
 for _,tc:=range []struct{kind,id,output,method string}{
  {"Movie",movie,"direct","Embed"},{"Episode",episode,"direct","Embed"},
  {"Movie",movie,"direct","External"},{"Episode",episode,"direct","External"},
  {"Movie",movie,"ts","External"},{"Episode",episode,"ts","External"},
  {"Movie",movie,"mp4","External"},{"Episode",episode,"mp4","External"},
  {"Movie",movie,"ts","Hls"},{"Episode",episode,"ts","Hls"},
  {"Movie",movie,"mp4","Hls"},{"Episode",episode,"mp4","Hls"},
 }{
  t.Run(tc.kind+"_"+tc.output+"_"+tc.method,func(t *testing.T){
   profile:=deviceProfile{TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Context:"Streaming",Container:tc.output,VideoCodec:"h264",AudioCodec:"aac"}}}
   if tc.output=="direct"{profile.DirectPlayProfiles=[]directProfile{{Type:"Video",Container:"mkv",VideoCodec:"h264",AudioCodec:"aac"}}}
   format:="vtt";if tc.method=="Embed"{format="srt"}
   profile.SubtitleProfiles=[]subtitleProfile{{Format:format,Method:tc.method}}
   index:=2
   body,_:=json.Marshal(playbackRequest{DeviceProfile:&profile,IsPlayback:true,SubtitleStreamIndex:&index})
   w:=call(f.b,"POST","/Items/"+tc.id+"/PlaybackInfo",string(body),"",a.AccessToken)
   var reply struct{PlaySessionId string;MediaSources []sourceDTO}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.MediaSources)!=1{t.Fatalf("subtitle decision %d %s",w.Code,w.Body.String())}
   src:=reply.MediaSources[0]
   if src.DefaultSubtitleStreamIndex!=2||src.SupportsDirectPlay!=(tc.output=="direct")||src.SupportsTranscoding!=(tc.output!="direct"){t.Fatal("selected subtitle not negotiated")}
   if tc.output!="direct"&&src.TranscodingContainer!=tc.output{t.Fatal("wrong HLS container")}
   var selected,second subDTO
   for _,st:=range src.MediaStreams{if st.Type=="Subtitle"&&st.Index==2{selected=st};if st.Type=="Subtitle"&&st.Index==3{second=st}}
   if selected.Codec!="subrip"||selected.Language!="por"||!selected.IsDefault||!selected.IsForced||!selected.IsTextSubtitleStream||selected.DeliveryMethod!=tc.method||second.Language!="eng"||second.DeliveryMethod!=tc.method||second.IsForced{t.Fatal("real subtitle metadata lost")}
   f.b.media.mu.Lock();g:=f.b.media.grants[reply.PlaySessionId];f.b.media.mu.Unlock()
   if g==nil||g.meta.subtitles==nil{t.Fatal("missing subtitle grant")}
   revoked:=""
   if tc.method=="Hls"{
    if selected.DeliveryUrl!=""||!selected.SupportsExternalStream||second.DeliveryUrl!=""{t.Fatal("incorrect HLS subtitle DTO")}
    revoked=testHLSSubtitleRenditions(t,f,a,other,g,src.TranscodingUrl,tc.output,ff,fp)
   }else if tc.method=="Embed"{
    if selected.DeliveryUrl!=""||selected.SupportsExternalStream{t.Fatal("invented external delivery")}
    mediaPath:=strings.TrimPrefix(src.Path,"https://bridge.invalid")
    w=call(f.b,"GET",mediaPath,"","","")
    if w.Code!=200||!bytes.Equal(w.Body.Bytes(),data){t.Fatal("embedded Direct Play changed the source")}
   }else{
    if !selected.SupportsExternalStream||!strings.HasPrefix(selected.DeliveryUrl,"/Videos/")||strings.Contains(selected.DeliveryUrl,"correct-password"){t.Fatal("unsafe or missing external path")}
    mu.Lock();ranges=nil;mu.Unlock()
    w=call(f.b,"GET",selected.DeliveryUrl,"","",other.AccessToken)
    if w.Code!=401{t.Fatal("another device accessed the subtitle grant")}
    w=call(f.b,"HEAD",selected.DeliveryUrl,"","","")
    if w.Code!=200||w.Body.Len()!=0||!strings.HasPrefix(w.Header().Get("Content-Type"),"text/vtt"){t.Fatal("subtitle HEAD")}
    w=call(f.b,"GET",selected.DeliveryUrl,"","","")
    if w.Code!=200||!strings.HasPrefix(w.Body.String(),"WEBVTT\n")||!strings.Contains(w.Body.String(),"Olá, mundo.")||!strings.Contains(w.Body.String(),"Segunda legenda.")||strings.Contains(w.Body.String(),"English track."){t.Fatalf("subtitle VTT %d %s",w.Code,w.Body.String())}
    mu.Lock();asked:=append([]string(nil),ranges...);mu.Unlock()
    if len(asked)==0||len(asked)>subtitleRequests{t.Fatalf("subtitle requests %d",len(asked))}
    for _,rg:=range asked{if rg==""||strings.HasSuffix(rg,"-"){t.Fatal("unbounded subtitle read")}}
    original:=strings.Replace(selected.DeliveryUrl,"/Stream.vtt","/Stream.js",1)
    w=call(f.b,"GET",original,"","","")
    var events struct{TrackEvents []struct{Text string;StartPositionTicks,EndPositionTicks int64}}
    if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&events)!=nil||len(events.TrackEvents)!=2{t.Fatalf("subtitle JSON %d %s",w.Code,w.Body.String())}
    first:=events.TrackEvents[0];secondCue:=events.TrackEvents[1]
    if first.Text!="Olá, mundo."||first.EndPositionTicks-first.StartPositionTicks!=15000000||secondCue.StartPositionTicks-first.StartPositionTicks!=25000000{t.Fatal("incorrect source cue times")}
    shifted:=strings.Replace(original,"/2/0/","/2/10000000/",1)
    w=call(f.b,"GET",shifted,"","","")
    if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&events)!=nil||len(events.TrackEvents)!=2||events.TrackEvents[0].StartPositionTicks!=0||events.TrackEvents[0].EndPositionTicks!=first.EndPositionTicks-10000000{t.Fatal("subtitle seek not clipped and shifted")}
    mu.Lock();cached:=len(ranges)==len(asked);mu.Unlock()
    if !cached{t.Fatal("alternate subtitle format or seek re-read the origin")}
    w=call(f.b,"GET",second.DeliveryUrl,"","","")
    if w.Code!=200||!strings.Contains(w.Body.String(),"English track.")||strings.Contains(w.Body.String(),"Olá"){t.Fatal("wrong language track read")}
    if tc.output!="direct"{
     w=call(f.b,"GET",src.TranscodingUrl,"","","")
     if w.Code!=200{t.Fatal("selected external subtitle blocked HLS video")}
     init,_:=vodTestInit(t,f,w.Body.String(),tc.output)
     var firstSegment string
     for _,line:=range strings.Split(w.Body.String(),"\n"){if strings.HasPrefix(line,"/Videos/"){firstSegment=line;break}}
     if firstSegment==""{t.Fatal("video manifest missing")}
     segment:=vodTestMedia(t,f,firstSegment,tc.output,init)
     mediaFormat:="mpegts";if tc.output=="mp4"{mediaFormat="mp4"}
     v,c,_,_:=inspectRemuxMedia(t,fp,segment,mediaFormat)
     if v!="h264"||c!="aac"{t.Fatal("external text unexpectedly converted A/V")}
     ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
     decode:=exec.CommandContext(ctx,ff,"-v","error","-xerror","-f",mediaFormat,"-i","pipe:0","-map","0:v:0","-map","0:a:0","-f","null","-")
     decode.Stdin=bytes.NewReader(segment);e:=decode.Run();cancel();if e!=nil{t.Fatal("selected external subtitle video decode",e)}
    }
   }
   stopped,_:=json.Marshal(map[string]string{"PlaySessionId":reply.PlaySessionId,"ItemId":tc.id})
   if call(f.b,"POST","/Sessions/Playing/Stopped",string(stopped),"",a.AccessToken).Code!=204{t.Fatal("Stop")}
   if selected.DeliveryUrl!=""&&call(f.b,"GET",selected.DeliveryUrl,"","","").Code!=401{t.Fatal("subtitle grant not revoked")}
   if revoked!=""&&(call(f.b,"GET",revoked,"","","").Code!=401||call(f.b,"GET",src.TranscodingUrl,"","","").Code!=401){t.Fatal("HLS rendition or master not revoked")}
   g.meta.subtitles.mu.Lock();closed:=g.meta.subtitles.closed&&g.meta.subtitles.cachedBytes==0;g.meta.subtitles.mu.Unlock()
   f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock()
   if !closed||active!=0{t.Fatal("subtitle cache or origin slot leaked")}
   t.Logf("SUBTITLE_DELIVERY_CHECK kind=%s output=%s method=%s selected=true metadata=true stop=true",tc.kind,tc.output,tc.method)
  })
 }
 index:=2
 p:=deviceProfile{TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Container:"mp4",VideoCodec:"h264",AudioCodec:"aac"}},SubtitleProfiles:[]subtitleProfile{{Format:"pgssub",Method:"Encode"}}}
 body,_:=json.Marshal(playbackRequest{DeviceProfile:&p,SubtitleStreamIndex:&index,IsPlayback:true})
 w:=call(f.b,"POST","/Items/"+movie+"/PlaybackInfo",string(body),"",a.AccessToken)
 if w.Code!=200||!strings.Contains(w.Body.String(),"NoCompatibleStream"){t.Fatal("unsupported burn-in subtitle silently discarded")}
}
