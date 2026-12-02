package bridge

import(
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "math"
 "os/exec"
 "strings"
 "testing"
 "time"
)
func TestVODHLSSubtitleBoundaries(t *testing.T){
 p:=&vodPlan{starts:[]time.Duration{0,2*time.Second,6*time.Second},duration:10*time.Second}
 cues:=[]subtitleCue{
  {0,time.Second,"first"},
  {time.Second,3*time.Second,"overlap"},
  {2*time.Second,6*time.Second,"exact"},
  {9*time.Second,10*time.Second,"tail"},
 }
 for n,expected:=range [][]string{{"first","overlap"},{"overlap","exact"},{"tail"}}{
  data,e:=vodSubtitleSegment(cues,p,n)
  if e!=nil||!strings.HasPrefix(string(data),"WEBVTT\nX-TIMESTAMP-MAP=MPEGTS:900000,LOCAL:00:00:00.000\n\n"){t.Fatal("timestamp map",e,string(data))}
  for _,cue:=range cues{
   want:=false;for _,text:=range expected{if text==cue.text{want=true}}
   if strings.Contains(string(data),"\n"+cue.text+"\n")!=want{t.Fatalf("segment %d unexpected overlap %s",n,cue.text)}
  }
  if n==1&&!strings.Contains(string(data),"00:00:01.000 --> 00:00:03.000"){t.Fatal("cross-boundary cue clipped")}
 }
 empty,e:=vodSubtitleSegment(nil,p,0)
 if e!=nil||string(empty)!="WEBVTT\nX-TIMESTAMP-MAP=MPEGTS:900000,LOCAL:00:00:00.000\n\n"{t.Fatal("empty subtitle segment is not valid WebVTT")}
 if _,e=vodSubtitleSegment(cues,p,3);e==nil{t.Fatal("invalid index")}
 if hlsLanguage("por")!="pt"||hlsLanguage("eng")!="en"||hlsLanguage("pt-BR")!="pt-br"||hlsLanguage("bad\nURI")!=""{t.Fatal("language tags")}
}
func TestVODHLSMasterNamesAndSelection(t *testing.T){
 g:=&playGrant{id:strings.Repeat("x",64),item:strings.Repeat("a",32),meta:playMeta{vod:&vodPlan{starts:[]time.Duration{0},duration:time.Second},subtitles:&subtitleSet{shown:3,variant:hlsVariant{bandwidth:1000000,average:900000,width:320,height:240,fps:25},offers:[]subtitleOffer{
  {index:2,method:"Hls",title:"Name",language:"por"},
  {index:3,method:"Hls",title:"Name",language:"por",forced:true},
  {index:4,method:"Hls",title:"Name por 2",language:"por"},
  {index:5,method:"Hls",title:"Name\"\nURI",language:"eng"},
  {index:6,method:"External",title:"not a rendition"},
 }}}}
 var out bytes.Buffer
 if e:=writeVODMaster(&out,g);e!=nil{t.Fatal(e)}
 names:=map[string]bool{}
 for _,line:=range strings.Split(out.String(),"\n"){
  if !strings.HasPrefix(line,"#EXT-X-MEDIA:"){continue}
  _,rest,ok:=strings.Cut(line,"NAME=\"");name,_,ok2:=strings.Cut(rest,"\"")
  if !ok||!ok2||name==""||names[name]{t.Fatal("invalid duplicate rendition name",line)}
  names[name]=true
 }
 if len(names)!=4||strings.Count(out.String(),"DEFAULT=YES")!=1||strings.Count(out.String(),"FORCED=YES")!=1||strings.Count(out.String(),"#EXT-X-STREAM-INF:")!=1||!strings.Contains(out.String(),"SUBTITLES=\"subs\"")||strings.Contains(out.String(),"not a rendition"){t.Fatal("master selection",out.String())}
}

func testHLSSubtitleRenditions(t *testing.T,f *fixture,a,other loginReply,g *playGrant,master,output,ff,fp string,forced ...bool)string{
 t.Helper()
 expectedForced:="YES";if len(forced)>0&&!forced[0]{expectedForced="NO"}
 if master!=vodHLSURL(g,"master.m3u8"){t.Fatal("not a native master URL")}
 if w:=call(f.b,"GET",master,"","",other.AccessToken);w.Code!=401{t.Fatal("other device accessed master")}
 if w:=call(f.b,"HEAD",master,"","","");w.Code!=200||w.Body.Len()!=0||w.Header().Get("Content-Type")!="application/vnd.apple.mpegurl"{t.Fatal("master HEAD")}
 w:=call(f.b,"GET",master,"","","")
 if w.Code!=200{t.Fatalf("master HTTP %d",w.Code)}
 manifest:=w.Body.String()
 if strings.Count(manifest,"#EXT-X-MEDIA:")!=2||strings.Count(manifest,"DEFAULT=YES")!=1||!strings.Contains(manifest,"LANGUAGE=\"pt\",DEFAULT=YES,AUTOSELECT=YES,FORCED="+expectedForced)||!strings.Contains(manifest,"LANGUAGE=\"en\",DEFAULT=NO")||!strings.Contains(manifest,"SUBTITLES=\"subs\"")||strings.Contains(manifest,"correct-password")||strings.Contains(manifest,f.server.URL){t.Fatal("invalid master",manifest)}
 mediaURL:=vodHLSURL(g,"stream.m3u8")
 if !strings.Contains(manifest,"\n"+mediaURL+"\n"){t.Fatal("video variant absent")}
 w=call(f.b,"GET",mediaURL,"","","");if w.Code!=200{t.Fatal("video playlist")}
 videoPlaylist:=w.Body.String()
 init,_:=vodTestInit(t,f,videoPlaylist,output)
 mediaFormat:="mpegts";if output=="mp4"{mediaFormat="mp4"}
 var videoURLs,videoDurations []string
 for _,line:=range strings.Split(videoPlaylist,"\n"){
  if strings.HasPrefix(line,"#EXTINF:"){d,_,_:=strings.Cut(strings.TrimPrefix(line,"#EXTINF:"),",");videoDurations=append(videoDurations,d)}
  if strings.HasPrefix(line,"/Videos/"){videoURLs=append(videoURLs,line)}
 }
 if len(videoURLs)<2||len(videoURLs)!=len(g.meta.vod.starts){t.Fatal("missing video cuts")}
 // Confirm actual A/V timestamps and decoding without burning the text.
 for _,n:=range []int{len(videoURLs)-1,0}{
  segment:=vodTestMedia(t,f,videoURLs[n],output,init)
  v,c,_,_:=inspectRemuxMedia(t,fp,segment,mediaFormat)
  if v!="h264"||c!="aac"||g.remux.encode!=nil{t.Fatal("HLS subtitles changed compatible A/V")}
  ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
  probe:=exec.CommandContext(ctx,fp,"-v","error","-f",mediaFormat,"-select_streams","v:0","-show_packets","-show_entries","packet=pts_time,flags","-of","json","-i","pipe:0")
  probe.Stdin=bytes.NewReader(segment);raw,e:=probe.Output();cancel()
  var packets struct{Packets []struct{PTS string `json:"pts_time"`;Flags string}}
  if e!=nil||json.Unmarshal(raw,&packets)!=nil||len(packets.Packets)==0||!strings.Contains(packets.Packets[0].Flags,"K"){t.Fatal("invalid video keyframe")}
  var at float64
  if _,e=fmt.Sscan(packets.Packets[0].PTS,&at);e!=nil||math.Abs(at-(timestampOffset+g.meta.vod.starts[n]).Seconds())>0.050{t.Fatalf("video timestamp %v at segment %d",at,n)}
  ctx,cancel=context.WithTimeout(context.Background(),10*time.Second)
  dec:=exec.CommandContext(ctx,ff,"-v","error","-xerror","-f",mediaFormat,"-i","pipe:0","-map","0:v:0","-map","0:a:0","-f","null","-")
  dec.Stdin=bytes.NewReader(segment);e=dec.Run();cancel();if e!=nil{t.Fatal("A/V decode",e)}
 }
 lastURL:=""
 for _,index:=range []int{2,3}{
  playlist:=renditionURL(g,index,"main.m3u8")
  if !strings.Contains(manifest,"URI=\""+playlist+"\""){t.Fatal("missing subtitle rendition")}
  if call(f.b,"GET",playlist,"","",other.AccessToken).Code!=401{t.Fatal("rendition accessible across devices")}
  w=call(f.b,"GET",playlist,"","","")
  if w.Code!=200||!strings.Contains(w.Body.String(),"#EXT-X-ENDLIST"){t.Fatal("subtitle playlist",w.Code)}
  var urls,durations []string
  for _,line:=range strings.Split(w.Body.String(),"\n"){
   if strings.HasPrefix(line,"#EXTINF:"){durations=append(durations,strings.TrimSuffix(strings.TrimPrefix(line,"#EXTINF:"),","))}
   if strings.HasPrefix(line,"/Videos/"){urls=append(urls,line)}
  }
  if strings.Join(durations,",")!=strings.Join(videoDurations,",")||len(urls)!=len(videoURLs){t.Fatal("subtitle/video cuts disagree")}
  // Seek to the last segment, then back to the start, then every other cut.
  order:=[]int{len(urls)-1,0};for n:=1;n<len(urls)-1;n++{order=append(order,n)}
  seenText:=false;englishOverlap:=0
  for _,n:=range order{
   url:=urls[n];lastURL=url
   w=call(f.b,"GET",url,"","","")
   if w.Code!=200||!strings.HasPrefix(w.Header().Get("Content-Type"),"text/vtt")||!strings.HasPrefix(w.Body.String(),"WEBVTT\nX-TIMESTAMP-MAP=MPEGTS:900000,LOCAL:00:00:00.000\n\n"){t.Fatalf("subtitle segment %d HTTP %d %s",n,w.Code,w.Body.String())}
   text:=w.Body.String()
   if index==2{
    if strings.Contains(text,"English track."){t.Fatal("wrong language")}
    if strings.Contains(text,"Olá, mundo.")||strings.Contains(text,"Segunda legenda."){seenText=true}
   }else{
    if strings.Contains(text,"Olá")||strings.Contains(text,"Segunda legenda."){t.Fatal("wrong language")}
    if strings.Contains(text,"English track."){seenText=true;englishOverlap++}
   }
   track,cached,e:=g.meta.subtitles.cached(index)
   if e!=nil||!cached||len(track.cues)==0||len(track.sup)!=0{t.Fatal("indexed text track not cached")}
   for _,cue:=range track.cues{
    want:=cue.end>g.meta.vod.starts[n]&&cue.start<g.meta.vod.end(n)
    stamp:=subtitleTimestamp(cue.start,'.')+" --> "+subtitleTimestamp(cue.end,'.')+"\n"+cue.text
    if strings.Contains(text,stamp)!=want{t.Fatal("wrong segment overlap or timestamp",stamp)}
   }
  }
  if !seenText||index==3&&englishOverlap<2{t.Fatal("missing text or overlapping cue")}
  if call(f.b,"GET",renditionURL(g,index,"999999.vtt"),"","","").Code!=404{t.Fatal("invalid segment index")}
 }
 if call(f.b,"GET",renditionURL(g,99,"main.m3u8"),"","","").Code!=404{t.Fatal("unknown track")}
 if call(f.b,"HEAD",lastURL,"","","").Code!=200{t.Fatal("subtitle HEAD")}
 return lastURL
}
