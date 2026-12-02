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
 "strconv"
 "strings"
 "sync"
 "testing"
 "time"
)

func TestGridVODPlanAndLookback(t *testing.T){
 p,e:=newGridVODPlan(16*time.Second,"ts")
 if e!=nil||!p.grid||len(p.starts)!=5||p.starts[1]!=2*time.Second||p.starts[2]!=6*time.Second||p.starts[3]!=10*time.Second||p.starts[4]!=14*time.Second||p.target()!=4{t.Fatal("incorrect Polyfin grid")}
 if p.seekTime(0)!=0||p.seekTime(1)!=0||p.seekTime(3)!=6*time.Second+vodSeekPast{t.Fatal("incorrect initial lookback")}
 from:=p.seekTime(3)
 if !p.learnLookback(3,from,12*time.Second)||p.seekTime(3)>=from||p.lookback.Load()<=0{t.Fatal("missed seek did not move backwards")}
 if p.learnLookback(3,0,12*time.Second){t.Fatal("cannot move before file start")}
 if _,e=newGridVODPlan(16*time.Second,"mp4");e==nil{t.Fatal("corrupt indexed format must not silently become grid")}
 if _,e=newGridVODPlan(vodMaxDuration+time.Second,"ts");e==nil{t.Fatal("unbounded duration")}
}

func TestRealMediaGridVOD(t *testing.T){testGridVOD(t,"ts")}
func TestRealMediaGridVODFMP4(t *testing.T){testGridVOD(t,"mp4")}
func testGridVOD(t *testing.T,output string){
 ff,fp:=realTools(t)
 format:="mpegts";if output=="mp4"{format="mp4"}
 for _,tc:=range []struct{ext,rate string;encoder []string;audio string;fps float64}{
  {"ts","24",[]string{"-c:v","libx264","-preset","ultrafast","-g","144","-sc_threshold","0"},"aac",24},
  {"mpg","25",[]string{"-c:v","mpeg2video","-g","150","-bf","0"},"mp2",25},
  {"avi","24",[]string{"-c:v","libx264","-preset","ultrafast","-g","144","-sc_threshold","0"},"mp3",24},
 }{
  t.Run(tc.ext,func(t *testing.T){
   path:=filepath.Join(t.TempDir(),"source."+tc.ext)
   args:=[]string{"-v","error","-f","lavfi","-i","testsrc2=size=320x240:rate="+tc.rate,"-f","lavfi","-i","sine=frequency=440:sample_rate=48000","-t","16"}
   args=append(args,tc.encoder...);args=append(args,"-threads","1","-c:a",tc.audio,path)
   ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
   cmd:=exec.CommandContext(ctx,ff,args...);raw,e:=cmd.CombinedOutput();cancel();if e!=nil{t.Fatalf("fixture %v %s",e,raw)}
   data,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
   var mu sync.Mutex;var ranges []string
   f,a,movieID,episodeID:=vodFixtureFormats(t,fp,data,data,tc.ext,tc.ext,func(r *http.Request){mu.Lock();ranges=append(ranges,r.Header.Get("Range"));mu.Unlock()})
   if e=f.b.ConfigureRemux(ff);e!=nil{t.Fatal(e)}
   for _,item:=range []struct{kind,id string}{{"Movie",movieID},{"Episode",episodeID}}{
    t.Run(item.kind,func(t *testing.T){
     // An H.264-compatible HLS profile still needs video conversion for
     // a grid. Direct Play on the original file has priority when offered.
     profile:=deviceProfile{DirectPlayProfiles:[]directProfile{{Type:"Video",Container:"mp4",VideoCodec:"h264",AudioCodec:"aac"}},TranscodingProfiles:[]transcodeProfile{{Type:"Video",Container:output,Protocol:"hls",Context:"Streaming",VideoCodec:"h264",AudioCodec:"aac",MaxAudioChannels:"2"}}}
     // MPEG-TS is not MP4; no original container is accepted here.
     body,_:=json.Marshal(playbackRequest{DeviceProfile:&profile,IsPlayback:true})
     w:=call(f.b,"POST","/Items/"+item.id+"/PlaybackInfo",string(body),"",a.AccessToken)
     var reply struct{PlaySessionId string;MediaSources []struct{TranscodingUrl string;SupportsTranscoding,SupportsDirectPlay,IsInfiniteStream bool;RunTimeTicks int64}}
     if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.MediaSources)!=1{t.Fatalf("grid negotiation %d %s",w.Code,w.Body.String())}
     src:=reply.MediaSources[0];if !src.SupportsTranscoding||src.SupportsDirectPlay||src.IsInfiniteStream||src.RunTimeTicks<150000000{t.Fatal("not finite HLS")}
     f.b.media.mu.Lock();g:=f.b.media.grants[reply.PlaySessionId];f.b.media.mu.Unlock()
     if g==nil||g.meta.vod==nil||!g.meta.vod.grid||g.remux.encode==nil||g.live!=nil||g.remux.outputContainer()!=output{t.Fatal("grid must convert video")}
     p:=g.meta.vod
     w=call(f.b,"GET",src.TranscodingUrl,"","","")
     if w.Code!=200||!strings.HasSuffix(w.Body.String(),"#EXT-X-ENDLIST\n"){t.Fatal("finite playlist missing")}
     init,initURL:=vodTestInit(t,f,w.Body.String(),output)
     var urls []string;for _,line:=range strings.Split(w.Body.String(),"\n"){if strings.HasPrefix(line,"/Videos/"){urls=append(urls,line)}}
     if len(urls)!=5||len(urls)!=len(p.starts){t.Fatalf("unexpected grid count %d",len(urls))}
     for _,n:=range []int{0,3,1,4,2}{
      w=call(f.b,"GET",urls[n],"","","");if w.Code!=200{t.Fatalf("grid segment %d HTTP %d lookback=%v",n,w.Code,time.Duration(p.lookback.Load()))}
      segment:=w.Body.Bytes()
      if output=="mp4"{
       if w.Header().Get("Content-Type")!="video/mp4"{t.Fatal("wrong grid fragment MIME")}
       segment=append(append([]byte(nil),init...),segment...)
      }
      v,c,width,height:=inspectRemuxMedia(t,fp,segment,format)
      if v!="h264"||c!="aac"||width!=320||height!=240{t.Fatal("wrong converted format")}
      hashes:=videoHashesFormat(t,ff,"",segment,format)
      expected:=int(math.Round((p.end(n)-p.starts[n]).Seconds()*tc.fps))
      if math.Abs(float64(len(hashes)-expected))>2{t.Fatalf("grid segment %d frames=%d expected about %d",n,len(hashes),expected)}
      ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
      probe:=exec.CommandContext(ctx,fp,"-v","error","-f",format,"-select_streams","v:0","-show_packets","-show_entries","packet=pts_time,flags","-of","json","-i","pipe:0")
      probe.Stdin=bytes.NewReader(segment);raw,e:=probe.Output();cancel()
      var packets struct{Packets []struct{PTS string `json:"pts_time"`;Flags string}}
      if e!=nil||json.Unmarshal(raw,&packets)!=nil||len(packets.Packets)==0||!strings.Contains(packets.Packets[0].Flags,"K"){t.Fatal("segment must start on independently decodable keyframe")}
      pts,e:=strconv.ParseFloat(packets.Packets[0].PTS,64)
      if e!=nil||math.Abs(pts-timestampOffset.Seconds()-p.starts[n].Seconds())>1/tc.fps+0.02{t.Fatalf("incorrect grid timestamp %f at %v",pts,p.starts[n])}
      ctx,cancel=context.WithTimeout(context.Background(),10*time.Second)
      decode:=exec.CommandContext(ctx,ff,"-v","error","-xerror","-f",format,"-i","pipe:0","-map","0:v:0","-map","0:a:0","-f","null","-")
      decode.Stdin=bytes.NewReader(segment);decode.Stdout=io.Discard;e=decode.Run();cancel()
      if e!=nil{t.Fatalf("audio/video decode: %v",e)}
     }
     if call(f.b,"DELETE","/Videos/ActiveEncodings?PlaySessionId="+reply.PlaySessionId,"","",a.AccessToken).Code!=204||call(f.b,"GET",urls[0],"","","").Code!=401{t.Fatal("grid stop not revoked")}
     f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock();if active!=0{t.Fatal("origin slot leaked")}
     mu.Lock();asked:=append([]string(nil),ranges...);mu.Unlock();for _,r:=range asked{if r==""||strings.HasSuffix(r,"-"){t.Fatal("unbounded origin Range")}}
     if initURL!=""{
      if call(f.b,"GET",initURL,"","","").Code!=401||p.getInit()!=nil{t.Fatal("grid init not released")}
      t.Logf("GRID_VOD_FMP4_CHECK ext=%s kind=%s decoded_seek=true bounded_range=true",tc.ext,item.kind)
     }
     t.Logf("GRID_VOD_CHECK ext=%s kind=%s segments=%d decoded_seek=true lookback=%s bounded_range=true",tc.ext,item.kind,len(urls),time.Duration(p.lookback.Load()))
    })
   }
  })
 }
}
