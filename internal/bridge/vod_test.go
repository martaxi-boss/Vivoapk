package bridge

import (
 "bytes"
 "context"
 "encoding/json"
 "io"
 "math"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync"
 "testing"
 "time"
)

func TestIndexedVODPlan(t *testing.T){
 keys:=[]time.Duration{0,time.Second,2*time.Second,4*time.Second,6*time.Second,8*time.Second,10*time.Second}
 p,e:=newIndexedVODPlan(keys,11*time.Second,"mp4")
 if e!=nil||len(p.starts)!=4||p.starts[1]!=2*time.Second||p.starts[2]!=6*time.Second||p.starts[3]!=10*time.Second||p.target()!=4||p.end(3)!=11*time.Second{t.Fatal("indexed plan does not follow original timing")}
 if _,e=newIndexedVODPlan(nil,11*time.Second,"mp4");e==nil{t.Fatal("invented unindexed plan")}
 if _,e=newIndexedVODPlan(keys,vodMaxDuration+time.Second,"mp4");e==nil{t.Fatal("unbounded duration")}
 if got:=vodPTS(time.Second,ptsPeriod+time.Second);got!=ptsPeriod+time.Second{t.Fatal("PTS wrap")}
}

func videoHashes(t *testing.T,ff,path string,data []byte)[]string{
 t.Helper();return videoHashesFormat(t,ff,path,data,"mpegts")
}
func videoHashesFormat(t *testing.T,ff,path string,data []byte,format string)[]string{
 t.Helper()
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 args:=[]string{"-hide_banner","-loglevel","error","-xerror"}
 if data!=nil{args=append(args,"-f",format,"-i","pipe:0")}else{args=append(args,"-i",path)}
 args=append(args,"-map","0:v:0","-an","-sn","-dn","-fps_mode","passthrough","-f","framemd5","-")
 cmd:=exec.CommandContext(ctx,ff,args...);if data!=nil{cmd.Stdin=bytes.NewReader(data)}
 raw,e:=cmd.Output();if e!=nil{t.Fatalf("frame decode: %v",e)}
 var hashes []string
 for _,line:=range strings.Split(string(raw),"\n"){
  if line==""||strings.HasPrefix(line,"#"){continue}
  cols:=strings.Split(line,",");if len(cols)<6{t.Fatal("bad frame hash")}
  hashes=append(hashes,strings.TrimSpace(cols[len(cols)-1]))
 }
 if len(hashes)==0{t.Fatal("no decoded video frames")}
 return hashes
}
// Read the actual init through the normal authorized playback route.
func vodTestInit(t *testing.T,f *fixture,playlist,output string)([]byte,string){
 t.Helper()
 url:=""
 for _,line:=range strings.Split(playlist,"\n"){
  if strings.HasPrefix(line,"#EXT-X-MAP:URI=\"")&&strings.HasSuffix(line,"\""){
   if url!=""{t.Fatal("unexpected second VOD init")}
   url=strings.TrimSuffix(strings.TrimPrefix(line,"#EXT-X-MAP:URI=\""),"\"")
  }
 }
 if output!="mp4"{if url!=""{t.Fatal("TS has an init map")};return nil,""}
 if !strings.HasPrefix(url,"/Videos/")||!strings.HasSuffix(url,"&segment=init")||!strings.Contains(playlist,"#EXT-X-VERSION:7\n"){t.Fatal("missing or unsafe finite fMP4 map")}
 if w:=call(f.b,"HEAD",url,"","","");w.Code!=200||w.Header().Get("Content-Type")!="video/mp4"||w.Body.Len()!=0{t.Fatal("init HEAD")}
 w:=call(f.b,"GET",url,"","","")
 if w.Code!=200||w.Header().Get("Content-Type")!="video/mp4"||!validLiveInit(w.Body.Bytes()){t.Fatalf("VOD init HTTP %d",w.Code)}
 return append([]byte(nil),w.Body.Bytes()...),url
}
func vodTestMedia(t *testing.T,f *fixture,url,output string,init []byte)[]byte{
 t.Helper()
 w:=call(f.b,"GET",url,"","","")
 typ:="video/mp2t";if output=="mp4"{typ="video/mp4"}
 if w.Code!=200||w.Header().Get("Content-Type")!=typ{t.Fatalf("VOD segment HTTP %d type %s",w.Code,w.Header().Get("Content-Type"))}
 return append(append([]byte(nil),init...),w.Body.Bytes()...)
}
func TestRealMediaIndexedVODRemux(t *testing.T){testIndexedVODRemux(t,"ts")}
func TestRealMediaIndexedVODFMP4Remux(t *testing.T){testIndexedVODRemux(t,"mp4")}
func testIndexedVODRemux(t *testing.T,output string){
 ff,fp:=realTools(t)
 format:="mpegts";if output=="mp4"{format="mp4"}
 movie,_:=movieWithTailIndex(t,ff)
 dir:=t.TempDir();mp4:=filepath.Join(dir,"movie.mp4");mkv:=filepath.Join(dir,"episode.mkv")
 if e:=os.WriteFile(mp4,movie,0600);e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second)
 cmd:=exec.CommandContext(ctx,ff,"-hide_banner","-loglevel","error","-i",mp4,"-map","0:v:0","-map","0:a:0","-c:v","copy","-c:a","ac3","-b:a","192k",mkv)
 e:=cmd.Run();cancel();if e!=nil{t.Fatal("MKV fixture:",e)}
 episode,e:=os.ReadFile(mkv);if e!=nil{t.Fatal(e)}
 var mu sync.Mutex;var ranges []string
 f,a,movieID,episodeID:=vodFixture(t,fp,movie,episode,"mkv",func(r *http.Request){mu.Lock();ranges=append(ranges,r.Header.Get("Range"));mu.Unlock()})
 if e=f.b.ConfigureRemux(ff);e!=nil{t.Fatal(e)}
 attachSourceCache(t,f.b)
 for _,tc:=range []struct{kind,id,path,audio string;convertAudio bool}{
  {"Movie",movieID,mp4,"aac",false},{"Episode",episodeID,mkv,"aac",true},
  {"EpisodeCopyAC3",episodeID,mkv,"ac3",false},
 }{
  t.Run(tc.kind,func(t *testing.T){
   reference:=videoHashes(t,ff,tc.path,nil)
   mu.Lock();ranges=nil;mu.Unlock()
   profile:=deviceProfile{DirectPlayProfiles:[]directProfile{{Type:"Video",Container:"webm",VideoCodec:"vp9",AudioCodec:"opus"}},TranscodingProfiles:[]transcodeProfile{{Type:"Video",Container:output,Protocol:"hls",Context:"Streaming",VideoCodec:"h264",AudioCodec:"aac",MaxAudioChannels:"2"}}}
   if tc.audio=="ac3"{profile.TranscodingProfiles[0].AudioCodec="aac,ac3"}
   body,_:=json.Marshal(playbackRequest{DeviceProfile:&profile,IsPlayback:true})
   w:=call(f.b,"POST","/Items/"+tc.id+"/PlaybackInfo?EnableDirectStream=false",string(body),"",a.AccessToken)
   var reply struct{PlaySessionId string;MediaSources []struct{TranscodingUrl string;SupportsTranscoding,SupportsDirectPlay,IsInfiniteStream bool;RunTimeTicks int64}}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.MediaSources)!=1{t.Fatalf("VOD HLS decision %d %s",w.Code,w.Body.String())}
   src:=reply.MediaSources[0];if !src.SupportsTranscoding||src.SupportsDirectPlay||src.IsInfiniteStream||src.RunTimeTicks<190000000{t.Fatal("not finite HLS")}
   f.b.media.mu.Lock();g:=f.b.media.grants[reply.PlaySessionId];f.b.media.mu.Unlock()
   if g==nil||g.meta.vod==nil||g.live!=nil||g.remux.convertAudio!=tc.convertAudio||g.remux.encode!=nil||g.remux.outputContainer()!=output{t.Fatal("wrong VOD plan")}
   p:=g.meta.vod
   w=call(f.b,"GET",src.TranscodingUrl,"","","")
   if w.Code!=200||!strings.Contains(w.Body.String(),"#EXT-X-PLAYLIST-TYPE:VOD")||!strings.HasSuffix(w.Body.String(),"#EXT-X-ENDLIST\n"){t.Fatalf("finite playlist: %d %s",w.Code,w.Body.String())}
   init,initURL:=vodTestInit(t,f,w.Body.String(),output)
   var urls []string
   for _,line:=range strings.Split(w.Body.String(),"\n"){if strings.HasPrefix(line,"/Videos/"){urls=append(urls,line)}}
   if len(urls)!=len(p.starts)||len(urls)<4{t.Fatal("missing segments")}
   for _,n:=range []int{0,3,1,len(urls)-1}{
    w=call(f.b,"GET",urls[n],"","","")
    if w.Code!=200{mu.Lock();asked:=append([]string(nil),ranges...);mu.Unlock();t.Fatalf("indexed segment %d HTTP %d ranges=%v",n,w.Code,asked)}
    segment:=w.Body.Bytes()
    if output=="mp4"{
     if w.Header().Get("Content-Type")!="video/mp4"{t.Fatal("wrong fragment MIME")}
     segment=append(append([]byte(nil),init...),segment...)
    }
    v,c,width,height:=inspectRemuxMedia(t,fp,segment,format)
    if v!="h264"||c!=tc.audio||width!=320||height!=240{t.Fatal("wrong segment codec or resolution")}
    got:=videoHashesFormat(t,ff,"",segment,format)
    first:=0;if n>0{first=int(math.Round((p.starts[n]-p.firstKey).Seconds()*24))}
    end:=len(reference);if n+1<len(p.starts){end=int(math.Round((p.end(n)-p.firstKey).Seconds()*24))}
    if first<0||end>len(reference)||end<=first||len(got)!=end-first{t.Fatalf("segment %d frame count got=%d expected=%d first=%d",n,len(got),end-first,first)}
    for i,hash:=range got{if hash!=reference[first+i]{t.Fatalf("segment %d frame %d was not the original video",n,i)}}
    ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
    decode:=exec.CommandContext(ctx,ff,"-hide_banner","-loglevel","error","-xerror","-f",format,"-i","pipe:0","-map","0:v:0","-map","0:a:0","-f","null","-")
    decode.Stdin=bytes.NewReader(segment);decode.Stdout=io.Discard;e:=decode.Run();cancel()
    if e!=nil{t.Fatalf("segment %d audio/video decode: %v",n,e)}
   }
   mu.Lock();asked:=append([]string(nil),ranges...);mu.Unlock()
   for _,rg:=range asked{if rg==""||strings.HasSuffix(rg,"-"){t.Fatal("unbounded upstream range")}}
   if initURL!=""{
    again:=call(f.b,"GET",initURL,"","","")
    if again.Code!=200||!bytes.Equal(again.Body.Bytes(),init){t.Fatal("init changed after seek")}
   }
   stop:="/Videos/ActiveEncodings?PlaySessionId="+reply.PlaySessionId
   if call(f.b,"DELETE",stop,"","",a.AccessToken).Code!=204||call(f.b,"GET",urls[0],"","","").Code!=401{t.Fatal("VOD encoding not revoked")}
   f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock()
   if active!=0{t.Fatal("source slot leaked")}
   if u:=f.b.media.sourceCache.Usage();u.Used!=0||u.Open!=0||u.Kept!=0{t.Fatal("source blocks remained after Stop",u)}
   if initURL!=""{
    if call(f.b,"GET",initURL,"","","").Code!=401||g.meta.vod.getInit()!=nil{t.Fatal("init not revoked/released")}
    t.Logf("VOD_FMP4_COPY_CHECK kind=%s video=h264 audio=%s audio_conversion=%t seek=true video_frame_hashes=identical",tc.kind,tc.audio,tc.convertAudio)
   }
   t.Logf("INDEXED_VOD_CHECK kind=%s segments=%d requested=%d video_frame_hashes=identical seek_forward_backward=true audio_conversion=%t audio_codec=%s",tc.kind,len(urls),len(asked),tc.convertAudio,tc.audio)
  })
 }
}
