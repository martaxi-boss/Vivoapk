package bridge

import(
 "bytes"
 "context"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "strings"
 "sync/atomic"
 "testing"
)
func TestPrivateLiveHLSSource(t *testing.T){
 var mode atomic.Int32
 var segmentCalls atomic.Int32
 data:=make([]byte,188*3)
 for i:=0;i<len(data);i+=188{data[i]=0x47}
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path{
  case "/live/alice/correct-password/1.m3u8":
   w.Header().Set("Content-Type","application/vnd.apple.mpegurl")
   switch mode.Load(){
   case 1:fmt.Fprint(w,"#EXTM3U\n#EXT-X-KEY:METHOD=AES-128,URI=\"secret\"\n#EXTINF:4,\nsource.ts\n")
   case 2:fmt.Fprint(w,"#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=2000000\nsource.m3u8\n")
   case 3:fmt.Fprint(w,"#EXTM3U\n#EXTINF:4,\nhttp://foreign.invalid/stream.ts\n")
   default:fmt.Fprint(w,"#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:4\n#EXTINF:4,\nsource.ts\n#EXT-X-ENDLIST\n")
   }
  case "/live/alice/correct-password/source.ts":
   segmentCalls.Add(1);w.Header().Set("Content-Type","video/mp2t");_,_=w.Write(data)
  default:w.WriteHeader(404)
  }
 })
 a:=signIn(t,f,"alice","d1");s:=fixtureSession(t,f.b,a)
 u,e:=f.b.provider.mediaURL(s.account,"TvChannel","1","m3u8");if e!=nil{t.Fatal(e)}
 args,closeInput,e:=f.b.openPrivateLiveHLS(context.Background(),u)
 if e!=nil{t.Fatal(e)};defer closeInput()
 address:=args[len(args)-1]
 if strings.Contains(strings.Join(args," "),f.server.URL)||strings.Contains(strings.Join(args," "),"correct-password"){t.Fatal("origin in argv")}
 get:=func(raw string)(int,[]byte){
  t.Helper();r,e:=http.Get(raw);if e!=nil{t.Fatal(e)};defer r.Body.Close()
  body,e:=io.ReadAll(r.Body);if e!=nil{t.Fatal(e)}
  return r.StatusCode,body
 }
 code,payload:=get(address)
 if code!=200||strings.Contains(string(payload),"correct-password")||strings.Contains(string(payload),f.server.URL)||strings.Contains(string(payload),"source.ts"){t.Fatal("unsafe playlist",code,string(payload))}
 var target string
 for _,l:=range strings.Split(string(payload),"\n"){if strings.HasPrefix(l,"/"){target=l}}
 base,_:=url.Parse(address)
 segment,_:=base.Parse(target)
 if code,body:=get(segment.String());code!=200||!bytes.Equal(body,data)||segmentCalls.Load()!=1{t.Fatal("private TS input",code)}
 if code,_:=get(base.Scheme+"://"+base.Host+"/unknown");code!=403{t.Fatal("unknown private path")}
 for _,m:=range []int32{1,2,3}{
  mode.Store(m)
  if code,_:=get(address);code==200{t.Fatal("unsupported or foreign HLS source",m)}
 }
 if segmentCalls.Load()!=1{t.Fatal("unsafe source opened")}
 closeInput()
}
