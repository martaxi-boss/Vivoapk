package bridge

import(
 "bytes"
 "context"
 "encoding/json"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "sync"
 "testing"
 "time"
)

func TestExtractedVTTParser(t *testing.T){
 raw:=[]byte("WEBVTT\n\n00:00.500 --> 00:03.000\nOlá.\n\nid\n00:13.500 --> 00:16.500 align:start\nLater\n\n00:13.500 --> 00:16.500\nLater\n\n")
 cues,e:=parseExtractedVTT(raw,14*time.Second,18*time.Second)
 if e!=nil||len(cues)!=1||cues[0].start!=13500*time.Millisecond||cues[0].end!=16500*time.Millisecond||cues[0].text!="Later"{t.Fatal("parse or overlap",cues,e)}
 if c,e:=parseExtractedVTT([]byte("WEBVTT\n\n"),0,time.Second);e!=nil||len(c)!=0{t.Fatal("valid empty",e)}
 for _,raw:=range []string{"","WEBVTT\n\nbroken\n","WEBVTT\n\n00:00.500 --> 00:01.000\npartial","WEBVTT\n\n999:00:00.000 --> 999:00:01.000\nno\n","WEBVTT\n\n00:02.000 --> 00:01.000\nno\n"}{
  if _,e:=parseExtractedVTT([]byte(raw),0,time.Second);e==nil{t.Fatal("invalid VTT accepted",raw)}
 }
}
func TestRealMediaUnindexedTextHLS(t *testing.T){testUnindexedTextHLS(t,"subrip")}
func TestRealMediaUnindexedASSHLS(t *testing.T){testUnindexedTextHLS(t,"ass")}
func testUnindexedTextHLS(t *testing.T,codec string){
 ff,fp:=realTools(t)
 dir:=t.TempDir();pt:=filepath.Join(dir,"pt.srt");en:=filepath.Join(dir,"en.srt");path:=filepath.Join(dir,"movie.mkv")
 if e:=os.WriteFile(pt,[]byte("1\n00:00:00,500 --> 00:00:03,000\nCross first\n\n2\n00:00:13,500 --> 00:00:16,500\nCross later\n\n"),0600);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(en,[]byte("1\n00:00:01,000 --> 00:00:03,000\nEnglish first\n\n2\n00:00:15,000 --> 00:00:17,000\nEnglish later\n\n"),0600);e!=nil{t.Fatal(e)}
 encoder:="srt";if codec=="ass"{encoder="ass"}
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
 cmd:=exec.CommandContext(ctx,ff,"-v","error","-f","lavfi","-i","testsrc2=size=160x90:rate=24","-f","lavfi","-i","sine=frequency=440:sample_rate=48000","-i",pt,"-i",en,"-map","0:v:0","-map","1:a:0","-map","2:s:0","-map","3:s:0","-c:v","libx264","-preset","ultrafast","-threads","1","-g","48","-c:a","aac","-c:s",encoder,"-metadata:s:s:0","language=por","-metadata:s:s:1","language=eng","-disposition:s:0","default+forced","-disposition:s:1","0","-t","18",path)
 raw,e:=cmd.CombinedOutput();cancel();if e!=nil{t.Fatalf("text fixture: %v %s",e,raw)}
 media,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
 media=removeSubtitleFixtureCues(t,media,3,4)
 var mu sync.Mutex;reads:=0
 f,a,movie,episode:=vodFixtureFormats(t,fp,media,media,"mkv","mkv",func(r *http.Request){mu.Lock();reads++;mu.Unlock()})
 if e=f.b.ConfigureRemux(ff);e!=nil{t.Fatal(e)}
 if f.b.media.videoCaps.extractText&extractTextBit(codec)==0{t.Fatal("WebVTT encoder unavailable",codec)}
 other:=signIn(t,f,"alice","d2")
 readCount:=func()int{mu.Lock();defer mu.Unlock();return reads}
 for _,tc:=range []struct{kind,id,output string}{
  {"Movie",movie,"ts"},{"Episode",episode,"ts"},{"Movie",movie,"mp4"},{"Episode",episode,"mp4"},
 }{
  t.Run(tc.kind+"_"+tc.output,func(t *testing.T){
   profile:=deviceProfile{
    DirectPlayProfiles:[]directProfile{{Type:"Video",Container:"mkv",VideoCodec:"h264",AudioCodec:"aac"}},
    TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Context:"Streaming",Container:tc.output,VideoCodec:"h264",AudioCodec:"aac"}},
    SubtitleProfiles:[]subtitleProfile{{Format:"vtt",Method:"Hls"}},
   }
   index:=2
   body,_:=json.Marshal(playbackRequest{DeviceProfile:&profile,IsPlayback:true,SubtitleStreamIndex:&index})
   w:=call(f.b,"POST","/Items/"+tc.id+"/PlaybackInfo",string(body),"",a.AccessToken)
   var reply struct{PlaySessionId string;MediaSources []struct{
    TranscodingUrl,TranscodingContainer string
    SupportsDirectPlay,SupportsTranscoding bool
    DefaultSubtitleStreamIndex int
    MediaStreams []struct{Index int;Type,DeliveryMethod,DeliveryUrl string;SupportsExternalStream bool}
   }}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.MediaSources)!=1{t.Fatalf("unindexed decision %d %s",w.Code,w.Body.String())}
   src:=reply.MediaSources[0]
   if src.SupportsDirectPlay||!src.SupportsTranscoding||src.DefaultSubtitleStreamIndex!=2||src.TranscodingContainer!=tc.output{t.Fatal("HLS fallback decision")}
   f.b.media.mu.Lock();g:=f.b.media.grants[reply.PlaySessionId];f.b.media.mu.Unlock()
   if g==nil||g.meta.vod==nil||g.meta.vod.extraction==nil||g.remux.encode!=nil{t.Fatal("missing extraction plan or unnecessary video encode")}
   for _,index:=range []int{2,3}{
    o,ok:=g.meta.subtitles.offer(index);if !ok||!o.extracted(){t.Fatal("subtitle not extracted",index)}
   }
   w=call(f.b,"GET",src.TranscodingUrl,"","","")
   if w.Code!=200||strings.Count(w.Body.String(),"#EXT-X-MEDIA:")!=2{t.Fatal("subtitle master",w.Code)}
   videoURL:=vodHLSURL(g,"stream.m3u8")
   w=call(f.b,"GET",videoURL,"","","");if w.Code!=200{t.Fatal("video manifest")}
   init,_:=vodTestInit(t,f,w.Body.String(),tc.output)
   urls:=[]string{}
   for _,line:=range strings.Split(w.Body.String(),"\n"){if strings.HasPrefix(line,"/Videos/"){urls=append(urls,line)}}
   if len(urls)<4||g.meta.vod.starts[len(urls)-1]<=10*time.Second{t.Fatal("fixture lacks long seek")}
   last:=len(urls)-1
   fullURL:="/Videos/"+tc.id+"/"+tc.id+"/Subtitles/2/0/Stream.vtt?PlaySessionId="+g.id
   for _,method:=range []string{"GET","HEAD"}{
    if w:=call(f.b,method,fullURL,"","","");w.Code!=404{t.Fatal("incomplete external file advertised",method,w.Code)}
   }
   // Fetch subtitle first at a nonzero seek, video next, then the
   // other language. One shared remux must satisfy all three requests.
   order:=[]int{last,0,1};for n:=2;n<last;n++{order=append(order,n)}
   for _,n:=range order{
    path:=renditionURL(g,2,strconv.Itoa(n)+".vtt")
    if call(f.b,"GET",path,"","",other.AccessToken).Code!=401{t.Fatal("cross-device extraction")}
    before:=readCount()
    w=call(f.b,"GET",path,"","","")
    if w.Code!=200{t.Fatalf("subtitle-first %d %d %s",n,w.Code,w.Body.String())}
    text:=w.Body.String()
    if !strings.HasPrefix(text,"WEBVTT\nX-TIMESTAMP-MAP=MPEGTS:900000,LOCAL:00:00:00.000\n\n"){t.Fatal("source time map",text)}
    start,end:=g.meta.vod.starts[n],g.meta.vod.end(n)
    for _,c:=range []subtitleCue{{500*time.Millisecond,3*time.Second,"Cross first"},{13500*time.Millisecond,16500*time.Millisecond,"Cross later"}}{
     want:=c.end>start&&c.start<end
     if strings.Contains(text,c.text)!=want{t.Fatalf("subtitle cut %d %v-%v %s",n,start,end,text)}
     if want&&!strings.Contains(text,subtitleTimestamp(c.start,'.')+" --> "+subtitleTimestamp(c.end,'.')){t.Fatal("subtitle source timestamps",text)}
    }
    if strings.Contains(text,"English"){t.Fatal("wrong language")}
    after:=readCount();if after<=before{t.Fatal("no source read on miss")}
    if n==last&&call(f.b,"GET",fullURL,"","","").Code!=404{t.Fatal("seek alone completed whole track")}
    media:=vodTestMedia(t,f,urls[n],tc.output,init)
    if readCount()!=after{t.Fatal("video repeated source read")}
    w=call(f.b,"GET",renditionURL(g,3,strconv.Itoa(n)+".vtt"),"","","")
    if w.Code!=200||strings.Contains(w.Body.String(),"Cross")||readCount()!=after{t.Fatal("second track failed to share job",w.Code)}
    for _,c:=range []subtitleCue{{time.Second,3*time.Second,"English first"},{15*time.Second,17*time.Second,"English later"}}{
     if strings.Contains(w.Body.String(),c.text)!=(c.end>start&&c.start<end){t.Fatal("second-language overlap",n,w.Body.String())}
    }
    // Video remains copy-compatible and independently decodable.
    format:="mpegts";if tc.output=="mp4"{format="mp4"}
    video,audio,_,_:=inspectRemuxMedia(t,fp,media,format)
    if video!="h264"||audio!="aac"{t.Fatal("wrong media")}
    ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
    dec:=exec.CommandContext(ctx,ff,"-v","error","-xerror","-f",format,"-i","pipe:0","-map","0:v:0","-map","0:a:0","-f","null","-")
    dec.Stdin=bytes.NewReader(media);e:=dec.Run();cancel();if e!=nil{t.Fatal("media decode",e)}
   }
   x:=g.meta.vod.extraction
   x.mu.Lock();retained,count:=x.bytes+x.whole.bytes,len(x.entries);x.mu.Unlock()
   if retained<=0||retained>remuxBudget||count>remuxRing{t.Fatal("extraction retention bound")}
   activeID:=reply.PlaySessionId
   if codec=="subrip"{
    before:=readCount()
    w=call(f.b,"GET",fullURL,"","","")
    if w.Code!=200||strings.Count(w.Body.String(),"Cross first")!=1||strings.Count(w.Body.String(),"Cross later")!=1||strings.Contains(w.Body.String(),"English")||readCount()!=before{t.Fatalf("complete external VTT %d %s",w.Code,w.Body.String())}
    shifted:=strings.Replace(fullURL,"/2/0/Stream.vtt","/2/20000000/Stream.srt",1)
    w=call(f.b,"GET",shifted,"","","")
    if w.Code!=200||!strings.Contains(w.Body.String(),"00:00:00,000 --> 00:00:01,000")||!strings.Contains(w.Body.String(),"00:00:11,500 --> 00:00:14,500")||readCount()!=before{t.Fatal("complete external seek",w.Code,w.Body.String())}
    w=call(f.b,"GET",fullURL,"","",other.AccessToken)
    if w.Code!=401{t.Fatal("complete track crossed device")}
    // Renegotiate in the same live device/source generation, with an
    // external-only profile. The original source can now Direct Play.
    profile.SubtitleProfiles=[]subtitleProfile{{Format:"srt",Method:"External"}}
    body,_=json.Marshal(playbackRequest{DeviceProfile:&profile,IsPlayback:true,SubtitleStreamIndex:&index})
    blocked:=call(f.b,"POST","/Items/"+tc.id+"/PlaybackInfo",string(body),"",other.AccessToken)
    if blocked.Code!=200||!strings.Contains(blocked.Body.String(),"NoCompatibleStream"){t.Fatal("another device inherited full track",blocked.Code,blocked.Body.String())}
    w=call(f.b,"POST","/Items/"+tc.id+"/PlaybackInfo",string(body),"",a.AccessToken)
    var next struct{PlaySessionId string;MediaSources []struct{
     Path string
     SupportsDirectPlay bool
     MediaStreams []struct{Index int;DeliveryMethod,DeliveryUrl string}
    }}
    if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&next)!=nil||len(next.MediaSources)!=1||!next.MediaSources[0].SupportsDirectPlay{t.Fatalf("complete track renegotiation %d %s",w.Code,w.Body.String())}
    url:=""
    for _,st:=range next.MediaSources[0].MediaStreams{if st.Index==2&&st.DeliveryMethod=="External"{url=st.DeliveryUrl}}
    if url==""{t.Fatal("missing external DTO")}
    w=call(f.b,"GET",strings.TrimPrefix(next.MediaSources[0].Path,"https://bridge.invalid"),"","","")
    if w.Code!=200||!bytes.Equal(w.Body.Bytes(),media){t.Fatal("promoted Direct Play changed media",w.Code)}
    before=readCount()
    w=call(f.b,"GET",url,"","","")
    if w.Code!=200||strings.Count(w.Body.String(),"Cross first")!=1||strings.Count(w.Body.String(),"Cross later")!=1||readCount()!=before{t.Fatal("promoted cache did not survive grant replacement",w.Code,w.Body.String())}
    w=call(f.b,"GET",strings.Replace(url,"/Stream.srt","/Stream.js",1),"","","")
    var events struct{TrackEvents []struct{Text string;StartPositionTicks,EndPositionTicks int64}}
    if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&events)!=nil||len(events.TrackEvents)!=2||events.TrackEvents[1].StartPositionTicks!=135000000||readCount()!=before{t.Fatal("complete JSON cache",w.Code,w.Body.String())}
    activeID=next.PlaySessionId
    t.Logf("WHOLE_TEXT_EXTERNAL_CHECK kind=%s output=%s complete=true same_device=true no_origin_read=true",tc.kind,tc.output)
   }else if call(f.b,"GET",fullURL,"","","").Code!=404{t.Fatal("flattened ASS advertised as full native track")}
   stopped,_:=json.Marshal(map[string]string{"PlaySessionId":activeID,"ItemId":tc.id})
   if call(f.b,"POST","/Sessions/Playing/Stopped",string(stopped),"",a.AccessToken).Code!=204{t.Fatal("Stop")}
   if call(f.b,"GET",renditionURL(g,2,"0.vtt"),"","","").Code!=401||call(f.b,"GET",urls[0],"","","").Code!=401{t.Fatal("grant survived stop")}
   x.mu.Lock();closed:=x.closed&&x.bytes==0&&x.whole.bytes==0&&len(x.entries)==0;x.mu.Unlock()
   f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock()
   if !closed||active!=0{t.Fatal("extraction resources leaked")}
   if codec=="subrip"{
    if call(f.b,"GET","/Videos/"+tc.id+"/"+tc.id+"/Subtitles/2/0/Stream.srt?PlaySessionId="+activeID,"","","").Code!=401{t.Fatal("complete track survived Stop")}
    w=call(f.b,"POST","/Items/"+tc.id+"/PlaybackInfo",string(body),"",a.AccessToken)
    if w.Code!=200||!strings.Contains(w.Body.String(),"NoCompatibleStream"){t.Fatal("complete track retained after Stop",w.Code,w.Body.String())}
   }
   t.Logf("UNINDEXED_TEXT_HLS_CHECK codec=%s kind=%s output=%s shared=true overlap=true seek=true stop=true",codec,tc.kind,tc.output)
  })
 }
}
