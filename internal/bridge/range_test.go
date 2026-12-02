package bridge

import (
 "bytes"
 "context"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync"
 "testing"
 "time"
)

func TestVerifiedMediaRanges(t *testing.T){
 for _,tc:=range []struct{rg,cr string;length,known int64;ok bool}{
  {"bytes=0-9","bytes 0-9/100",10,0,true},
  {"bytes=90-","bytes 90-99/100",10,100,true},
  {"bytes=-5","bytes 95-99/100",5,100,true},
  {"bytes=95-120","bytes 95-99/100",5,100,true},
  {"bytes=0-9","bytes 1-10/100",10,0,false},
  {"bytes=0-9","bytes 0-9/100",9,0,false},
  {"bytes=0-9","bytes 0-9/101",10,100,false},
  {"bytes=0-9","bytes 0-9/*",10,0,false},
  {"bytes=0-9","bytes 0-8/100",9,0,false},
  {"bytes=100-","bytes 100-100/100",1,100,false},
  {"bytes=-0","bytes 99-99/100",1,100,false},
  {"","bytes 0-9/100",10,0,false},
 }{
  r:=&http.Response{StatusCode:206,Header:http.Header{"Content-Range":[]string{tc.cr}},ContentLength:tc.length}
  if _,e:=verifiedPartial(r,tc.rg,tc.known);(e==nil)!=tc.ok{t.Fatalf("range %s response %s err=%v",tc.rg,tc.cr,e)}
 }
}
func TestPrivateProbeRejectsForeignHostAndIgnoredRange(t *testing.T){
 var calls int
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){calls++;w.WriteHeader(200)}));defer srv.Close()
 p,e:=NewProvider(srv.URL,true);if e!=nil{t.Fatal(e)}
 probe:=&rangeProbe{provider:p,source:p.base,host:"127.0.0.1:12345",path:"/private/media.mp4"}
 for _,raw:=range []string{"http://other.invalid/private/media.mp4","http://127.0.0.1:12345/other","http://127.0.0.1:12345/private/media.mp4?x=1"}{
  r:=httptest.NewRequest("GET",raw,nil);r.Header.Set("Range","bytes=0-9")
  w:=httptest.NewRecorder();probe.ServeHTTP(w,r);if w.Code!=403{t.Fatalf("foreign request %d",w.Code)}
 }
 r:=httptest.NewRequest("GET","http://127.0.0.1:12345/private/media.mp4",nil)
 r.Header.Set("Range","bytes=0-1048576")
 w:=httptest.NewRecorder();probe.ServeHTTP(w,r);if w.Code!=416||calls!=0{t.Fatal("unbounded request reached origin")}
 r.Header.Set("Range","bytes=0-9")
 w=httptest.NewRecorder();probe.ServeHTTP(w,r);if w.Code!=502||calls!=1{t.Fatal("ignored range accepted")}
}
func TestRelayRejectsInvalidPartialAndAllowsBinarySeek(t *testing.T){
 data:=[]byte("0123{binary}abcdef")
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","video/mp4")
  if r.Header.Get("Range")=="bytes=1-2"{w.Header().Set("Content-Range",fmt.Sprintf("bytes 2-3/%d",len(data)));w.WriteHeader(206);_,_=w.Write(data[2:4]);return}
  http.ServeContent(w,r,"movie.mp4",time.Time{},bytes.NewReader(data))
 })
 a:=signIn(t,f,"alice","d1");s:=fixtureSession(t,f.b,a);item:=strings.Repeat("3",32)
 u,e:=f.b.provider.mediaURL(s.account,"Movie","1","mp4");if e!=nil{t.Fatal(e)}
 g,e:=f.b.media.issue(s,item,"mp4",u,f.b.now(),playMeta{kind:"Movie",size:int64(len(data))});if e!=nil{t.Fatal(e)}
 path:="/Videos/"+item+"/stream.mp4?PlaySessionId="+g.id
 for _,tc:=range []struct{rg string;status int;body string}{{"bytes=1-2",502,""},{"bytes=4-7",206,"{bin"},{"bytes=-6",206,"abcdef"}}{
  r:=httptest.NewRequest("GET",path,nil);r.Header.Set("Range",tc.rg);w:=httptest.NewRecorder();f.b.ServeHTTP(w,r)
  if w.Code!=tc.status||w.Body.String()!=tc.body{t.Fatalf("range %s status=%d body=%q",tc.rg,w.Code,w.Body.String())}
 }
}

// Same idea as Polyfin internal/media/probesize_test.go: generate an MP4
// with its moov after mdat. Add a legal free atom before moov, without
// moving media offsets, to prove the analysis seeks past unused bytes.
func movieWithTailIndex(t *testing.T,ff string)([]byte,int64){
 t.Helper()
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 out:=filepath.Join(t.TempDir(),"movie.mp4")
 cmd:=exec.CommandContext(ctx,ff,"-v","error","-f","lavfi","-i","testsrc2=size=320x240:rate=24","-f","lavfi","-i","sine=frequency=440:sample_rate=48000","-t","20","-c:v","libx264","-preset","ultrafast","-threads","1","-b:v","1M","-g","48","-c:a","aac",out)
 if e:=cmd.Run();e!=nil{t.Fatal("generate authorized MP4:",e)}
 data,e:=os.ReadFile(out);if e!=nil{t.Fatal(e)}
 for at:=0;at+8<=len(data);{
  n:=int(binary.BigEndian.Uint32(data[at:at+4]));if n<8||n>len(data)-at{t.Fatal("invalid fixture atom")}
  if string(data[at+4:at+8])=="moov"{
   if at<int(probeRequest){t.Fatal("fixture too short")}
   const padding=16<<20
   padded:=make([]byte,len(data)+padding)
   copy(padded,data[:at]);binary.BigEndian.PutUint32(padded[at:at+4],padding);copy(padded[at+4:at+8],"free")
   copy(padded[at+padding:],data[at:])
   return padded,int64(at+padding)
  }
  at+=n
 }
 t.Fatal("no final moov");return nil,0
}
func TestRealMediaVODSeek(t *testing.T){
 ff,fp:=realTools(t);data,moov:=movieWithTailIndex(t,ff)
 var mu sync.Mutex
 var ranges []string
 f,a,movie,episode:=vodFixture(t,fp,data,data,"mp4",func(r *http.Request){mu.Lock();ranges=append(ranges,r.Header.Get("Range"));mu.Unlock()})
 bridgeServer:=httptest.NewServer(f.b);defer bridgeServer.Close()
 client:=bridgeServer.Client()
 for _,tc:=range []struct{kind,id string}{{"Movie",movie},{"Episode",episode}}{
  t.Run(tc.kind,func(t *testing.T){
   mu.Lock();ranges=nil;mu.Unlock()
   profile:=deviceProfile{DirectPlayProfiles:[]directProfile{{Type:"Video",Container:"mp4",VideoCodec:"h264",AudioCodec:"aac"}}}
   body,_:=json.Marshal(playbackRequest{DeviceProfile:&profile,IsPlayback:true})
   w:=call(f.b,"POST","/Items/"+tc.id+"/PlaybackInfo",string(body),"",a.AccessToken)
   var reply struct{PlaySessionId string;MediaSources []struct{Path string;Size,RunTimeTicks int64;SupportsDirectPlay bool}}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.MediaSources)!=1{mu.Lock();asked:=append([]string(nil),ranges...);mu.Unlock();t.Fatalf("VOD analysis status=%d %s ranges=%v",w.Code,w.Body.String(),asked)}
   src:=reply.MediaSources[0];if !src.SupportsDirectPlay||src.Size!=int64(len(data))||src.RunTimeTicks<190000000{t.Fatal("wrong VOD profile, size or duration")}
   if strings.Contains(w.Body.String(),"correct-password")||strings.Contains(w.Body.String(),f.server.URL){t.Fatal("private origin leak")}
   mu.Lock();asked:=append([]string(nil),ranges...);mu.Unlock()
   var requested int64;tail:=false
   for _,rg:=range asked{
    span,ok:=requestedSpan(rg,int64(len(data)));if !ok||strings.HasSuffix(rg,"-")||span.length()>probeRequest{t.Fatalf("unbounded analysis %q",rg)}
    requested+=span.length();if span.end>=moov{tail=true}
   }
   if len(asked)<2||asked[0]!="bytes=0-1048575"||!tail||requested>=int64(len(data)){t.Fatalf("analysis failed to seek over padding: requested=%d total=%d tail=%t ranges=%v",requested,len(data),tail,asked)}
   target:=bridgeServer.URL+strings.TrimPrefix(src.Path,"https://bridge.invalid")
   // Byte seeks in both directions and a suffix, original bytes unchanged.
   for _,rg:=range []string{"bytes=1000000-1000127","bytes=64-191","bytes=-128"}{
    req,_:=http.NewRequest("GET",target,nil);req.Header.Set("Range",rg)
    resp,e:=client.Do(req);if e!=nil{t.Fatal(e)}
    got,e:=io.ReadAll(resp.Body);resp.Body.Close()
    span,_:=requestedSpan(rg,int64(len(data)))
    if e!=nil||resp.StatusCode!=206||resp.Header.Get("Content-Range")!=fmt.Sprintf("bytes %d-%d/%d",span.start,span.end,span.total)||!bytes.Equal(got,data[span.start:span.end+1]){t.Fatalf("invalid byte seek: %s %d",rg,resp.StatusCode)}
   }
   // Actual demux, time seek forward and backward, decode both streams.
   for _,at:=range []string{"12","2"}{
    ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second)
    cmd:=exec.CommandContext(ctx,ff,"-hide_banner","-loglevel","error","-xerror","-ss",at,"-i",target,"-t","1","-map","0:v:0","-map","0:a:0","-f","null","-")
    cmd.Stdout=io.Discard;cmd.Stderr=io.Discard;e:=cmd.Run();cancel()
    if e!=nil{mu.Lock();asked:=append([]string(nil),ranges...);mu.Unlock();t.Fatalf("VOD seek/decode %s: %v ranges=%v",at,e,asked)}
   }
   stop,_:=json.Marshal(map[string]string{"PlaySessionId":reply.PlaySessionId,"ItemId":tc.id})
   if call(f.b,"POST","/Sessions/Playing/Stopped",string(stop),"",a.AccessToken).Code!=204{t.Fatal("stop")}
   resp,e:=client.Get(target);if e!=nil{t.Fatal(e)};resp.Body.Close();if resp.StatusCode!=401{t.Fatal("revoked VOD grant")}
   t.Logf("VOD_SEEK_CHECK kind=%s bytes=%d analysis_requested=%d requests=%d tail_index=true seek_forward_backward=true original_bytes=true decoded_video_audio=true",tc.kind,len(data),requested,len(asked))
  })
 }
}


// Normal demuxer seeks close sockets before consuming a full block. That
// is not evidence that the origin failed or that future seeks are unsafe.
type disconnectedProbeWriter struct{*httptest.ResponseRecorder}
func(w disconnectedProbeWriter) Write([]byte)(int,error){return 0,io.ErrClosedPipe}
func TestProbeAbandonedReaderDoesNotPoisonSource(t *testing.T){
 data:=bytes.Repeat([]byte{0x5a},2*int(probeRequest))
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","video/mp4")
  http.ServeContent(w,r,"movie.mp4",time.Time{},bytes.NewReader(data))
 }));defer srv.Close()
 p,e:=NewProvider(srv.URL,true);if e!=nil{t.Fatal(e)}
 probe:=&rangeProbe{provider:p,ctx:context.Background(),source:p.base,host:"127.0.0.1:12345",path:"/private/media.mp4"}
 r:=httptest.NewRequest("GET","http://127.0.0.1:12345/private/media.mp4",nil)
 r.Header.Set("Range","bytes=0-1048575")
 probe.ServeHTTP(disconnectedProbeWriter{httptest.NewRecorder()},r)
 if probe.bad||probe.total!=int64(len(data)){t.Fatal("normal abandoned seek poisoned valid origin")}
 r=httptest.NewRequest("GET","http://127.0.0.1:12345/private/media.mp4",nil);r.Header.Set("Range","bytes=1048576-1048607")
 w:=httptest.NewRecorder();probe.ServeHTTP(w,r)
 if w.Code!=206||!bytes.Equal(w.Body.Bytes(),data[1048576:1048608]){t.Fatal("next seek failed")}
}

type stalledFileWriter struct{
 *httptest.ResponseRecorder
 began chan struct{}
 resume chan struct{}
}
func(w stalledFileWriter) Write([]byte)(int,error){close(w.began);<-w.resume;return 0,io.ErrClosedPipe}
func TestVODSeekDoesNotHoldConnectionDuringClientWrite(t *testing.T){
 data:=bytes.Repeat([]byte{0x53},3*int(probeRequest))
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","video/mp4")
  http.ServeContent(w,r,"movie.mp4",time.Time{},bytes.NewReader(data))
 })
 a:=signIn(t,f,"alice","d1");s:=fixtureSession(t,f.b,a);item:=strings.Repeat("3",32)
 u,e:=f.b.provider.mediaURL(s.account,"Movie","1","mp4");if e!=nil{t.Fatal(e)}
 g,e:=f.b.media.issue(s,item,"mp4",u,f.b.now(),playMeta{kind:"Movie",size:int64(len(data))});if e!=nil{t.Fatal(e)}
 path:="/Videos/"+item+"/stream.mp4?PlaySessionId="+g.id
 first:=httptest.NewRequest("GET",path,nil);first.Header.Set("Range","bytes=0-")
 stalled:=stalledFileWriter{httptest.NewRecorder(),make(chan struct{}),make(chan struct{})}
 done:=make(chan struct{})
 go func(){defer close(done);f.b.ServeHTTP(stalled,first)}()
 defer func(){close(stalled.resume);<-done}()
 select{case <-stalled.began:case <-time.After(3*time.Second):t.Fatal("first block not delivered")}
 f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock()
 if active!=0{t.Fatal("stalled downstream writer retained upstream slot")}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
 next:=httptest.NewRequest("GET",path,nil).WithContext(ctx);next.Header.Set("Range","bytes=2097152-2097183")
 w:=httptest.NewRecorder();f.b.ServeHTTP(w,next)
 if w.Code!=206||!bytes.Equal(w.Body.Bytes(),data[2097152:2097184]){t.Fatalf("second seek blocked: %d",w.Code)}
}

func vodFixture(t *testing.T,fp string,movieData,episodeData []byte,episodeExt string,observe func(*http.Request))(*fixture,loginReply,string,string){
 t.Helper()
 return vodFixtureFormats(t,fp,movieData,episodeData,"mp4",episodeExt,observe)
}
func vodFixtureFormats(t *testing.T,fp string,movieData,episodeData []byte,movieExt,episodeExt string,observe func(*http.Request))(*fixture,loginReply,string,string){
 t.Helper()
 f:=&fixture{}
 f.server=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  var data []byte;ext:=movieExt
  switch r.URL.Path{
  case "/movie/alice/correct-password/1."+movieExt:data=movieData
  case "/series/alice/correct-password/80."+episodeExt:data=episodeData;ext=episodeExt
  }
  if data!=nil{
   if observe!=nil{observe(r)}
   typ:="video/mp4"
   switch ext{case "mkv":typ="video/x-matroska";case "ts","m2ts":typ="video/mp2t";case "mpeg","mpg":typ="video/mpeg";case "avi":typ="video/x-msvideo"}
   w.Header().Set("Content-Type",typ)
   http.ServeContent(w,r,"movie."+ext,time.Time{},bytes.NewReader(data));return
  }
  q:=r.URL.Query();if r.URL.Path!="/player_api.php"||q.Get("password")!="correct-password"{w.WriteHeader(403);return}
  switch q.Get("action"){
  case "":fmt.Fprint(w,"{\"user_info\":{\"auth\":1,\"status\":\"Active\",\"exp_date\":null,\"max_connections\":1}}")
  case "get_vod_categories","get_series_categories","get_live_categories","get_live_streams":fmt.Fprint(w,"[]")
  case "get_vod_streams":fmt.Fprintf(w,"[{\"stream_id\":1,\"name\":\"Authorized movie\",\"container_extension\":%q}]",movieExt)
  case "get_series":fmt.Fprint(w,"[{\"series_id\":9,\"name\":\"Authorized series\"}]")
  case "get_series_info":fmt.Fprintf(w,"{\"info\":{\"plot\":\"Fixture\"},\"episodes\":{\"1\":[{\"id\":80,\"episode_num\":1,\"title\":\"Episode\",\"container_extension\":%q}]}}",episodeExt)
  default:w.WriteHeader(400)
  }
 }));t.Cleanup(f.server.Close)
 p,e:=NewProvider(f.server.URL,true);if e!=nil{t.Fatal(e)}
 f.b,e=New(p,[]byte(strings.Repeat("x",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 if e=f.b.ConfigureProbe(fp);e!=nil{t.Fatal(e)}
 a:=signIn(t,f,"alice","d1")
 getID:=func(path string)string{
  t.Helper();w:=call(f.b,"GET",path,"","",a.AccessToken);var l struct{Items []struct{Id string}}
  if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&l)!=nil||len(l.Items)!=1{t.Fatalf("catalog status %d",w.Code)};return l.Items[0].Id
 }
 movie:=getID("/Items?IncludeItemTypes=Movie");series:=getID("/Items?IncludeItemTypes=Series");episode:=getID("/Shows/"+series+"/Episodes")
 return f,a,movie,episode
}
