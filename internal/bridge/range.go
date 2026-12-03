// Private seekable file analysis. The request size, ffprobe options and
// proxy isolation follow Polyfin v0.100.1 internal/media/probe.go and opens.go
// (MIT; see third_party/polyfin/LICENSE). Playback can use the transient source cache.
package bridge

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "log"
 "net"
 "net/http"
 "net/url"
 "os/exec"
 "strconv"
 "strings"
 "sync"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/polyfinsource"
)

const probeRequest int64=1<<20
type byteSpan struct{start,end,total int64}
func(s byteSpan) length()int64{return s.end-s.start+1}

// The response must correspond to the actual requested single range,
// including suffixes and EOF clamping. Unknown totals cannot prove seeks.
func requestedSpan(header string,total int64)(byteSpan,bool){
 if total<=0||len(header)>256||!byteRange.MatchString(header){return byteSpan{},false}
 a,b,_:=strings.Cut(strings.TrimPrefix(header,"bytes="),"-")
 s:=byteSpan{total:total,end:total-1}
 if a==""{
  n,e:=strconv.ParseInt(b,10,64);if e!=nil||n<=0{return byteSpan{},false}
  s.start=max(0,total-n);return s,true
 }
 n,e:=strconv.ParseInt(a,10,64);if e!=nil||n<0||n>=total{return byteSpan{},false};s.start=n
 if b!=""{
  n,e=strconv.ParseInt(b,10,64);if e!=nil||n<s.start{return byteSpan{},false};s.end=min(n,total-1)
 }
 return s,true
}
func verifiedPartial(res *http.Response,header string,expected int64)(byteSpan,error){
 v:=res.Header.Get("Content-Range")
 if res.StatusCode!=http.StatusPartialContent||!contentRange.MatchString(v){return byteSpan{},ErrOrigin}
 interval,size,ok:=strings.Cut(strings.TrimPrefix(v,"bytes "),"/");if !ok{return byteSpan{},ErrOrigin}
 a,b,ok:=strings.Cut(interval,"-");if !ok{return byteSpan{},ErrOrigin}
 start,e1:=strconv.ParseInt(a,10,64);end,e2:=strconv.ParseInt(b,10,64);total,e3:=strconv.ParseInt(size,10,64)
 if e1!=nil||e2!=nil||e3!=nil||start<0||end<start||total<=end||expected>0&&total!=expected{return byteSpan{},ErrOrigin}
 s:=byteSpan{start,end,total};want,ok:=requestedSpan(header,total)
 if !ok||s!=want||res.ContentLength>=0&&res.ContentLength!=s.length(){return byteSpan{},ErrOrigin}
 return s,nil
}

// Like Polyfin's documented handling of a host which previously served
// ranges but now returns 200: retry at 0.5, 1, 2 seconds. Do not download
// through the whole file to fake a seek on a non-seekable origin.
func(p *Provider) openSeekable(ctx context.Context,method string,u *url.URL,rg string,known int64)(*http.Response,error){
 for attempt:=0;;attempt++{
  res,e:=p.openMedia(ctx,method,u,rg);if e!=nil{return nil,e}
  if rg==""||res.StatusCode!=200{return res,nil}
  _=res.Body.Close()
  if known<=0||attempt>=3{return nil,errMediaFormat}
  timer:=time.NewTimer((500*time.Millisecond)<<attempt)
  select{case <-timer.C:case <-ctx.Done():timer.Stop();return nil,ErrOrigin}
 }
}

// Read and validate a complete bounded block before writing anything to a
// reader. Polyfin source/readers.go and source/ranges.go separate fetching
// from serving: the reader's socket must never retain the origin connection.
func(p *Provider) readRangeBlock(ctx context.Context,u *url.URL,rg string,known int64,buf []byte)(byteSpan,string,error){
 res,e:=p.openSeekable(ctx,"GET",u,rg,known)
 if e!=nil{return byteSpan{},"",e};defer res.Body.Close()
 if res.StatusCode==401||res.StatusCode==403{return byteSpan{},"",ErrDenied}
 if res.StatusCode==429{return byteSpan{},"",errMediaLimit}
 if enc:=res.Header.Get("Content-Encoding");enc!=""&&enc!="identity"{return byteSpan{},"",errMediaFormat}
 typ:=validMediaType(res.Header.Get("Content-Type"))
 if manifestType(typ)||typ==""&&res.Header.Get("Content-Type")!=""{return byteSpan{},"",errMediaFormat}
 if typ==""{typ="application/octet-stream"}
 s,e:=verifiedPartial(res,rg,known)
 if e!=nil||s.length()>int64(len(buf)){return byteSpan{},"",ErrOrigin}
 if _,e=io.ReadFull(res.Body,buf[:s.length()]);e!=nil{return byteSpan{},"",ErrOrigin}
 return s,typ,nil
}

// Only one origin request is active at a time, under the existing
// subscription slot held by analyze. ffprobe never receives origin URLs.
type rangeProbe struct{
 mu sync.Mutex
 provider *Provider
 cached *source.Source
 ctx context.Context
 source *url.URL
 host,path string
 total int64
 bad bool
 maxRead,readBytes int64 // optional cumulative bound for extraction jobs
 readLimited bool
 // At most one authorized serialized text track for this FFmpeg job.
 // Set once before the child starts, read under mu, no second relay.
 burnPath string
 burn burnInput
}
func(p *rangeProbe) setBurnText(input burnInput)(string,error){
 if (input.format!="srt"&&input.format!="ass")||len(input.data)==0{return "",errMediaFormat}
 if len(input.data)>subtitleMaxBytes{return "",ErrLimit}
 p.mu.Lock();defer p.mu.Unlock()
 if p.burnPath!=""||p.ctx==nil||p.ctx.Err()!=nil||p.bad{return "",errMediaFormat}
 p.burnPath=p.path+"/subtitle."+input.format
 p.burn=input
 return "http://"+p.host+p.burnPath,nil
}
func(p *rangeProbe) ServeHTTP(w http.ResponseWriter,r *http.Request){
 // FFmpeg uses this interface as its HTTP proxy. Other hosts, protocols,
 // paths, query strings, and methods are refused without opening the origin.
 if r.Method!="GET"||r.Host!=p.host||r.URL.RawQuery!=""||r.URL.ForceQuery||r.URL.User!=nil||r.URL.Fragment!=""||(r.URL.Host!=""&&r.URL.Host!=p.host)||(r.URL.Scheme!=""&&r.URL.Scheme!="http"){
  w.WriteHeader(403);return
 }
 if r.URL.EscapedPath()!=p.path{
  // The only non-media path is the immutable RAM subtitle of this job.
  // It can be opened repeatedly by FFmpeg without contacting the source.
  p.mu.Lock()
  ok:=p.burnPath!=""&&r.URL.EscapedPath()==p.burnPath&&p.ctx!=nil&&p.ctx.Err()==nil&&!p.bad
  input:=p.burn
  p.mu.Unlock()
  if !ok{w.WriteHeader(403);return}
  sandbox(w);w.Header().Set("Content-Type",subtitleContentType(input.format))
  http.ServeContent(w,r,"",time.Time{},bytes.NewReader(input.data));return
 }
 rg:=r.Header.Get("Range")
 // The exact Polyfin request_size and initial_request_size options are
 // supplied below. Enforce that bound even if the child is malformed.
 a,b,ok:=strings.Cut(strings.TrimPrefix(rg,"bytes="),"-")
 start,e1:=strconv.ParseInt(a,10,64);end,e2:=strconv.ParseInt(b,10,64)
 if !ok||!byteRange.MatchString(rg)||e1!=nil||e2!=nil||start<0||end<start||end-start>=probeRequest{w.WriteHeader(416);return}
 p.mu.Lock()
 if r.Context().Err()!=nil||p.bad{p.mu.Unlock();w.WriteHeader(502);return}
 if p.total>0&&start>=p.total{total:=p.total;p.mu.Unlock();w.Header().Set("Content-Range",fmt.Sprintf("bytes */%d",total));w.WriteHeader(416);return}
 // The child can abandon a request when seeking without the source being
 // broken. Complete its at-most-1-MiB fetch under the probe lifetime, not
 // under the downstream socket's lifetime. Only real source errors poison
 // a probe; a failed write to ffprobe must not.
 ctx:=p.ctx;if ctx==nil{ctx=r.Context()}
 length:=end-start+1
 if p.total>0{length=min(length,p.total-start)}
 if p.maxRead>0&&length>p.maxRead-p.readBytes{
  p.bad,p.readLimited=true,true
  p.mu.Unlock();w.WriteHeader(503);return
 }
 buf:=make([]byte,end-start+1)
 var s byteSpan
 var e error
 if p.cached!=nil{
  s=byteSpan{start:start,end:start+length-1,total:p.total}
  if p.total<=0{e=ErrOrigin}else{e=readCachedBlock(ctx,p.cached,buf[:length],start)}
 }else{s,_,e=p.provider.readRangeBlock(ctx,p.source,rg,p.total,buf)}
 if e!=nil{
  if ctx.Err()==nil&&r.Context().Err()==nil{p.bad=true}
  p.mu.Unlock();w.WriteHeader(502);return
 }
 p.total=s.total
 if p.maxRead>0{p.readBytes+=s.length()}
 p.mu.Unlock()
 if r.Context().Err()!=nil{return}
 w.Header().Set("Content-Type","application/octet-stream")
 w.Header().Set("Accept-Ranges","bytes")
 w.Header().Set("Content-Range",fmt.Sprintf("bytes %d-%d/%d",s.start,s.end,s.total))
 w.Header().Set("Content-Length",strconv.FormatInt(s.length(),10))
 w.WriteHeader(206)
 _,_=w.Write(buf[:s.length()])
}

// One private seekable input for both analysis and on-demand file remux.
// All reads are checked by the existing rangeProbe; no new origin relay.
func(b *Bridge) openPrivateFile(parent context.Context,u *url.URL,ext string,known int64,cached ...*source.Source)(*rangeProbe,[]string,func(),error){
 format:=""
 switch ext{
 case "mp4","mov":format="mov"
 case "mkv","webm":format="matroska"
 case "avi":format="avi"
 case "mpeg","mpg":format="mpeg"
 case "ts","m2ts":format="mpegts"
 default:return nil,nil,nil,errMediaFormat
 }
 listener,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{return nil,nil,nil,ErrOrigin}
 token,e:=randomToken();if e!=nil{listener.Close();return nil,nil,nil,ErrOrigin}
 ctx,cancel:=context.WithCancel(parent)
 p:=&rangeProbe{provider:b.sourceIn(parent),ctx:ctx,source:u,host:listener.Addr().String(),path:"/"+token+"/media."+ext,total:known}
 // Publish the immutable source reference before starting the HTTP server.
 // All subsequent range reads therefore see fully initialized state.
 if len(cached)>0{p.cached=cached[0]}
 proxy:="http://"+p.host
 srv:=&http.Server{Handler:p,ReadHeaderTimeout:3*time.Second,MaxHeaderBytes:8192,ErrorLog:log.New(io.Discard,"",0),BaseContext:func(net.Listener)context.Context{return ctx}}
 done:=make(chan struct{})
 go func(){defer close(done);_=srv.Serve(listener)}()
 var once sync.Once
 closeInput:=func(){once.Do(func(){cancel();_=srv.Close();<-done;p.mu.Lock();p.mu.Unlock()})}
 size:=strconv.FormatInt(probeRequest,10)
 // The same restricted demuxers, bounded HTTP reads and proxy as before.
 args:=[]string{"-initial_request_size",size,"-request_size",size,"-protocol_whitelist","http,tcp","-format_whitelist","mov,mp4,m4a,3gp,3g2,mj2,matroska,webm,avi,mpeg,mpegts,mpegtsraw,mpegvideo","-http_proxy",proxy,"-f",format}
 if format=="mov"{args=append(args,"-enable_drefs","0","-use_absolute_path","0")}
 return p,args,closeInput,nil
}
func(p *rangeProbe) address()string{return "http://"+p.host+p.path}

func(b *Bridge) probeFile(ctx context.Context,u *url.URL,ext string)(*analysis,error){
 p,input,closeInput,e:=b.openPrivateFile(ctx,u,ext,0)
 if e!=nil{return nil,e};defer closeInput()
 args:=[]string{"-v","error","-probesize","20M","-analyzeduration","10M"}
 args=append(args,input...)
 args=append(args,"-show_entries",probeEntries,"-of","json","-i",p.address())
 cmd:=exec.CommandContext(ctx,b.media.probePath,args...)
 // No inherited no_proxy exceptions or origin credentials.
 cmd.Env=[]string{"LANG=C","LC_ALL=C"}
 out:=&limitedOutput{left:256<<10};cmd.Stdout=out;cmd.Stderr=io.Discard;cmd.WaitDelay=time.Second
 if e=cmd.Run();e!=nil{return nil,errMediaFormat}
 // All HTTP requests have finished or are cancelled before releasing the slot.
 closeInput()
 p.mu.Lock();total,bad:=p.total,p.bad;p.mu.Unlock()
 var a analysis
 if bad||total<=0||json.Unmarshal(out.buf.Bytes(),&a)!=nil{return nil,errMediaFormat}
 if n:=positive(a.Format.Size);n>0&&n!=total{return nil,errMediaFormat}
 a.fileSize=total
 return &a,nil
}


// Serve an original VOD file with its verified size. Each downstream
// request uses one bounded block buffer, charged to the adaptive pool.
// Origin slots are acquired only while fetching that block, then released
// before writing it to a possibly stalled reader. A second seek on the
// same grant can therefore complete even on a one-connection subscription.
// The native source cache is enabled in production only for authorized VOD.
func(b *Bridge) streamFile(ctx context.Context,w http.ResponseWriter,r *http.Request,g *playGrant,s *session){
 total:=g.meta.size
 span:=byteSpan{start:0,end:total-1,total:total}
 rg:=r.Header.Get("Range")
 status:=http.StatusOK
 if rg!=""{
  var ok bool
  span,ok=requestedSpan(rg,total)
  if !ok{w.Header().Set("Content-Range",fmt.Sprintf("bytes */%d",total));w.WriteHeader(416);return}
  status=http.StatusPartialContent
 }
 capacity:=min(probeRequest,span.length())
 if r.Method=="HEAD"{capacity=1}
 if !b.budget.reserve(capacity){w.WriteHeader(503);return}
 defer b.budget.release(capacity)
 buf:=make([]byte,capacity)
 var cached *source.Source
 if b.media.sourceCache!=nil&&g.cacheID!=(sourceIDZero())&&r.Method!="HEAD"{
  var releaseCache func();var e error
  cached,releaseCache,e=b.openGrantSource(g);if e!=nil{w.WriteHeader(503);return}
  defer releaseCache()
 }
 fetch:=func(off,n int64)(string,error){
  check,stop:=context.WithTimeout(ctx,25*time.Second)
  _,e:=b.validateSession(check,s);stop()
  if e!=nil{return "",e}
  s.mu.Lock();limit:=s.auth.connections;s.mu.Unlock()
  if limit<=0||b.media.overLimit(s.uid,limit){return "",errMediaLimit}
  blockCtx,cancel:=context.WithTimeout(ctx,mediaStall);defer cancel()
  if cached!=nil{
   if e=readCachedBlock(blockCtx,cached,buf[:n],off);e!=nil{return "",e}
   typ:=validMediaType(cached.ContentType());if typ==""{typ="application/octet-stream"}
   return typ,nil
  }
  release,e:=b.media.acquire(blockCtx,s,g,limit);if e!=nil{return "",e}
  defer release()
  blockRange:=fmt.Sprintf("bytes=%d-%d",off,off+n-1)
  _,typ,e:=b.sourceFor(s).readRangeBlock(blockCtx,g.source,blockRange,total,buf[:n])
  return typ,e
 }
 // Establish the original source's MIME and validate the first block
 // before committing the client's status and full Content-Length.
 n:=min(capacity,span.length())
 typ,e:=fetch(span.start,n)
 if e!=nil{
  switch{
  case errors.Is(e,ErrDenied),errors.Is(e,errMediaGrant):w.WriteHeader(403)
  case errors.Is(e,errMediaLimit):w.WriteHeader(429)
  default:w.WriteHeader(502)
  };return
 }
 if ctx.Err()!=nil{return}
 rc:=http.NewResponseController(w);_=rc.SetWriteDeadline(time.Now().Add(30*time.Second))
 sandbox(w)
 w.Header().Set("Accept-Ranges","bytes")
 w.Header().Set("Content-Type",typ)
 w.Header().Set("Content-Length",strconv.FormatInt(span.length(),10))
 if status==206{w.Header().Set("Content-Range",fmt.Sprintf("bytes %d-%d/%d",span.start,span.end,total))}
 w.WriteHeader(status)
 if r.Method=="HEAD"{return}
 for off:=span.start;;{
  if ctx.Err()!=nil{return}
  _=rc.SetWriteDeadline(time.Now().Add(30*time.Second))
  written,e:=w.Write(buf[:n]);if e!=nil||int64(written)!=n{return}
  off+=n
  if off>span.end{return}
  n=min(capacity,span.end-off+1)
  if _,e=fetch(off,n);e!=nil{return}
 }
}
