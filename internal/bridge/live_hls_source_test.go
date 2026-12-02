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

func TestLiveHLSMasterVariantSelection(t *testing.T){
 base,_:=url.Parse("https://allowed.invalid/live/1.m3u8")
 allowed:=func(u *url.URL)bool{return u.Scheme=="https"&&u.Host=="allowed.invalid"&&u.User==nil}
 master:=func(lines string)[]byte{return []byte("#EXTM3U\n"+lines)}
 for _,tc:=range []struct{name,lines,want string}{
  {"largest resolution","#EXT-X-STREAM-INF:BANDWIDTH=4000000,RESOLUTION=640x360,CODECS=\"avc1.4d401e,mp4a.40.2\"\nlow\n#EXT-X-STREAM-INF:BANDWIDTH=2000000,RESOLUTION=1920x1080\nhigh\n","/live/high"},
  {"unknown resolution","#EXT-X-STREAM-INF:BANDWIDTH=1000\nlow\n#EXT-X-STREAM-INF:BANDWIDTH=2000\nhigh\n","/live/high"},
  {"equal resolution","#EXT-X-STREAM-INF:BANDWIDTH=1000,RESOLUTION=1920x1080\nfirst\n#EXT-X-STREAM-INF:BANDWIDTH=2000,RESOLUTION=1920x1080\nsecond\n","/live/first"},
  {"foreign unselected","#EXT-X-STREAM-INF:BANDWIDTH=1000\nhttps://foreign.invalid/low\n#EXT-X-STREAM-INF:BANDWIDTH=2000\nhigh\n",""},
  {"alternate audio","#EXT-X-STREAM-INF:BANDWIDTH=1000,AUDIO=\"other\"\nhigh\n",""},
  {"mixed media","#EXT-X-STREAM-INF:BANDWIDTH=1000\nhigh\n#EXTINF:4,\nsegment.ts\n",""},
  {"missing URI","#EXT-X-STREAM-INF:BANDWIDTH=1000\n",""},
  {"invalid resolution","#EXT-X-STREAM-INF:BANDWIDTH=1000,RESOLUTION=123x0\nhigh\n",""},
  {"duplicate attribute","#EXT-X-STREAM-INF:BANDWIDTH=1000,BANDWIDTH=2000\nhigh\n",""},
  {"ambiguous CR","#EXT-X-STREAM-INF:BANDWIDTH=1000\nhigh\r#EXT-X-MEDIA:URI=\"http://foreign.invalid/x\"\n",""},
  {"ambiguous NUL","#EXT-X-STREAM-INF:BANDWIDTH=1000\nhigh\x00other\n",""},
 }{t.Run(tc.name,func(t *testing.T){
  got,e:=selectLiveHLSVariant(master(tc.lines),base,allowed)
  if tc.want==""{if e==nil{t.Fatal("unsafe or malformed master accepted")};return}
  if e!=nil||got==nil||got.Path!=tc.want{t.Fatal("wrong variant",e)}
 })}
 plain:=master("#EXTINF:4,\nsource.ts\n")
 if got,e:=selectLiveHLSVariant(plain,base,allowed);e!=nil||got!=nil{t.Fatal("plain playlist changed",e)}
}
func TestLiveHLSMasterPinsVerifiedMedia(t *testing.T){
 var rootCalls,highCalls,lowCalls,segmentCalls atomic.Int32
 data:=make([]byte,188*3)
 for i:=0;i<len(data);i+=188{data[i]=0x47}
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path{
  case "/live/alice/correct-password/1.m3u8":
   rootCalls.Add(1);fmt.Fprint(w,"#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=1000,RESOLUTION=640x360\nlow\n#EXT-X-STREAM-INF:BANDWIDTH=2000,RESOLUTION=1920x1080\nhigh\n")
  case "/live/alice/correct-password/high":
   highCalls.Add(1);fmt.Fprint(w,"#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:4\n#EXTINF:4,\nsource.ts\n#EXT-X-ENDLIST\n")
  case "/live/alice/correct-password/low":
   lowCalls.Add(1);w.WriteHeader(500)
  case "/live/alice/correct-password/source.ts":
   segmentCalls.Add(1);w.Header().Set("Content-Type","video/mp2t");_,_=w.Write(data)
  default:w.WriteHeader(404)
  }
 })
 a:=signIn(t,f,"alice","d1");s:=fixtureSession(t,f.b,a)
 u,e:=f.b.provider.mediaURL(s.account,"TvChannel","1","m3u8");if e!=nil{t.Fatal(e)}
 segment,selected,e:=f.b.provider.hlsProbeURL(context.Background(),u)
 if e!=nil||segment==nil||selected==nil||!strings.HasSuffix(segment.Path,"/source.ts")||!strings.HasSuffix(selected.Path,"/high"){t.Fatal("wrong analysis source",e)}
 args,closeInput,e:=f.b.openPrivateLiveHLS(context.Background(),selected)
 if e!=nil{t.Fatal(e)};defer closeInput()
 address:=args[len(args)-1]
 r,e:=http.Get(address);if e!=nil{t.Fatal(e)}
 payload,e:=io.ReadAll(r.Body);r.Body.Close()
 if e!=nil||r.StatusCode!=200{t.Fatal("private selected playlist",e)}
 var target string
 for _,l:=range strings.Split(string(payload),"\n"){if strings.HasPrefix(l,"/"){target=l}}
 base,_:=url.Parse(address);part,_:=base.Parse(target)
 r,e=http.Get(part.String());if e!=nil{t.Fatal(e)}
 body,e:=io.ReadAll(r.Body);r.Body.Close()
 if e!=nil||r.StatusCode!=200||!bytes.Equal(body,data){t.Fatal("selected segment delivery",e)}
 if rootCalls.Load()!=1||highCalls.Load()!=2||lowCalls.Load()!=0||segmentCalls.Load()!=1{t.Fatal("variant selection not pinned")}
}

func TestPrivateFragmentedLiveHLSSource(t *testing.T){
 init:=[]byte{0,0,0,8,'f','t','y','p',0,0,0,8,'m','o','o','v'}
 fragment:=[]byte{0,0,0,8,'s','t','y','p',0,0,0,8,'m','o','o','f',0,0,0,8,'m','d','a','t'}
 var mode atomic.Int32
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path{
  case "/live/alice/correct-password/1.m3u8":
   w.Header().Set("Content-Type","application/vnd.apple.mpegurl")
   switch mode.Load(){
   case 1:fmt.Fprint(w,"#EXTM3U\n#EXT-X-MAP:URI=\"init\",BYTERANGE=\"16\"\n#EXTINF:4,\nchunk\n")
   case 2:fmt.Fprint(w,"#EXTM3U\n#EXT-X-MAP:URI=\"https://foreign.invalid/init\"\n#EXTINF:4,\nchunk\n")
   case 3:fmt.Fprint(w,"#EXTM3U\n#EXTINF:4,\nchunk\n")
   default:fmt.Fprint(w,"#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-MAP:URI=\"init\"\n#EXTINF:4,\nchunk\n#EXT-X-ENDLIST\n")
   }
  case "/live/alice/correct-password/init":
   w.Header().Set("Content-Type","video/mp4");_,_=w.Write(init)
  case "/live/alice/correct-password/chunk":
   w.Header().Set("Content-Type","video/mp4");if mode.Load()==4{fmt.Fprint(w,"#EXTM3U\n");return};_,_=w.Write(fragment)
  default:w.WriteHeader(404)
  }
 })
 a:=signIn(t,f,"alice","d1");s:=fixtureSession(t,f.b,a)
 u,e:=f.b.provider.mediaURL(s.account,"TvChannel","1","m3u8");if e!=nil{t.Fatal(e)}
 playlist,selected,e:=f.b.provider.liveProbePlaylist(context.Background(),u)
 if e!=nil||selected==nil||!playlist.fmp4||playlist.init.kind!="mp4"||playlist.last.kind!="m4s"{t.Fatal("missing verified map and fragment",e)}
 args,closeInput,e:=f.b.openPrivateLiveHLS(context.Background(),selected,true);if e!=nil{t.Fatal(e)};defer closeInput()
 address:=args[len(args)-1];base,_:=url.Parse(address)
 get:=func(path string)(int,[]byte){
  t.Helper();target,e:=base.Parse(path);if e!=nil{t.Fatal(e)}
  r,e:=http.Get(target.String());if e!=nil{t.Fatal(e)};defer r.Body.Close()
  body,e:=io.ReadAll(r.Body);if e!=nil{t.Fatal(e)};return r.StatusCode,body
 }
 status,payload:=get(address)
 if status!=200||strings.Contains(string(payload),"correct-password"){t.Fatal("unsafe fragmented playlist",status)}
 var mapPath,fragmentPath string
 for _,line:=range strings.Split(string(payload),"\n"){
  if strings.HasPrefix(line,"#EXT-X-MAP:URI=\""){mapPath=strings.TrimSuffix(strings.TrimPrefix(line,"#EXT-X-MAP:URI=\""),"\"")}
  if strings.HasPrefix(line,"/"){fragmentPath=line}
 }
 if !strings.HasSuffix(mapPath,".mp4")||!strings.HasSuffix(fragmentPath,".m4s"){t.Fatal("incorrect private resource types")}
 if status,body:=get(mapPath);status!=200||!bytes.Equal(body,init){t.Fatal("init delivery",status)}
 if status,body:=get(fragmentPath);status!=200||!bytes.Equal(body,fragment){t.Fatal("fragment delivery",status)}
 for _,n:=range []int32{1,2,3}{mode.Store(n);if status,_:=get(address);status==200{t.Fatal("unsupported manifest accepted",n)}}
 mode.Store(4);if status,_:=get(fragmentPath);status!=415{t.Fatal("nested playlist served as fragment",status)}
}

func TestLiveHLSByteRangeManifestAndPrivateDelivery(t *testing.T){
 init:=[]byte{0,0,0,8,'f','t','y','p',0,0,0,8,'m','o','o','v'}
 a:=[]byte{0,0,0,8,'m','o','o','f',0,0,0,9,'m','d','a','t',1}
 b:=append([]byte(nil),a...);b[len(b)-1]=2
 resource:=append(append(append([]byte(nil),init...),a...),b...)
 manifest:="#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-TARGETDURATION:4\n#EXT-X-MAP:BYTERANGE=\"16@0\",URI=\"combined\"\n#EXTINF:4,\n#EXT-X-BYTERANGE:17@16\ncombined\n#EXTINF:4,\n#EXT-X-BYTERANGE:17\ncombined\n#EXT-X-ENDLIST\n"
 var mode atomic.Int32
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path{
  case "/live/alice/correct-password/1.m3u8":
   w.Header().Set("Content-Type","application/vnd.apple.mpegurl");fmt.Fprint(w,manifest)
  case "/live/alice/correct-password/combined":
   w.Header().Set("Content-Type","video/mp4")
   switch mode.Load(){
   case 1:_,_=w.Write(resource);return // origin ignores Range
   case 2:w.Header().Set("Content-Range","bytes 0-15/50");w.WriteHeader(206);_,_=w.Write(init);return
   case 3:w.Header().Set("Content-Range","bytes 33-48/49");w.WriteHeader(206);_,_=w.Write(b[:16]);return
   }
   span,ok:=requestedSpan(r.Header.Get("Range"),int64(len(resource)));if !ok{w.WriteHeader(416);return}
   w.Header().Set("Content-Range",fmt.Sprintf("bytes %d-%d/%d",span.start,span.end,span.total))
   w.Header().Set("Content-Length",fmt.Sprint(span.length()));w.WriteHeader(206);_,_=w.Write(resource[span.start:span.end+1])
  default:w.WriteHeader(404)
  }
 })
 auth:=signIn(t,f,"alice","d1");s:=fixtureSession(t,f.b,auth)
 u,e:=f.b.provider.mediaURL(s.account,"TvChannel","1","m3u8");if e!=nil{t.Fatal(e)}
 playlist,selected,e:=f.b.provider.liveProbePlaylist(context.Background(),u)
 if e!=nil||!playlist.fmp4||playlist.init.rangeHeader()!="bytes=0-15"||playlist.last.rangeHeader()!="bytes=33-49"{t.Fatal("range parsing",e)}
 args,closeInput,e:=f.b.openPrivateLiveHLS(context.Background(),selected,true);if e!=nil{t.Fatal(e)};defer closeInput()
 address:=args[len(args)-1];base,_:=url.Parse(address)
 get:=func(path string)(int,[]byte){
  t.Helper();target,e:=base.Parse(path);if e!=nil{t.Fatal(e)}
  r,e:=http.Get(target.String());if e!=nil{t.Fatal(e)};defer r.Body.Close()
  body,e:=io.ReadAll(r.Body);if e!=nil{t.Fatal(e)};return r.StatusCode,body
 }
 status,payload:=get(address)
 if status!=200||strings.Contains(string(payload),"BYTERANGE")||strings.Contains(string(payload),"combined"){t.Fatal("range not isolated",status,string(payload))}
 var paths []string
 for _,line:=range strings.Split(string(payload),"\n"){
  if strings.HasPrefix(line,"#EXT-X-MAP:URI=\""){paths=append(paths,strings.TrimSuffix(strings.TrimPrefix(line,"#EXT-X-MAP:URI=\""),"\""))}
  if strings.HasPrefix(line,"/"){paths=append(paths,line)}
 }
 if len(paths)!=3||paths[1]==paths[2]{t.Fatal("distinct slices share private path")}
 for i,want:=range [][]byte{init,a,b}{if status,body:=get(paths[i]);status!=200||!bytes.Equal(body,want){t.Fatal("incorrect range",i,status)}}
 for _,n:=range []int32{1,2,3}{mode.Store(n);if status,_:=get(paths[2]);status!=415{t.Fatal("inexact origin response accepted",n,status)}}
}
func TestLiveHLSByteRangeInvalidManifests(t *testing.T){
 base,_:=url.Parse("https://allowed.invalid/live/index.m3u8")
 allowed:=func(u *url.URL)bool{return u.Host=="allowed.invalid"&&u.Scheme=="https"}
 for _,body:=range []string{
  "#EXT-X-BYTERANGE:10\nsegment\n",
  "#EXT-X-BYTERANGE:0@0\nsegment\n",
  "#EXT-X-BYTERANGE:1@-1\nsegment\n",
  "#EXT-X-BYTERANGE:2@9223372036854775807\nsegment\n",
  "#EXT-X-BYTERANGE:10@0\nfirst\n#EXT-X-BYTERANGE:10\nsecond\n",
  "#EXT-X-BYTERANGE:10@0\nfirst\nfirst\n#EXT-X-BYTERANGE:10\nfirst\n",
  "#EXT-X-BYTERANGE:10@0\n#EXT-X-BYTERANGE:10@10\nsegment\n",
  "segment\n#EXT-X-BYTERANGE:10@0\n",
  "#EXT-X-MAP:URI=\"init\",BYTERANGE=\"10\"\nsegment\n",
  "#EXT-X-MAP:URI=\"init\",BYTERANGE=\"2097153@0\"\nsegment\n",
 }{
  _,e:=parseLiveSourcePlaylist([]byte("#EXTM3U\n"+body),base,allowed,func(p liveSourcePart)string{return p.u.Path+p.rangeHeader()})
  if e==nil{t.Fatalf("invalid range accepted: %q",body)}
 }
}
