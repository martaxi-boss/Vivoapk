// Single-device handoff of the analysed TS connection, based on the
// Polyfin feed reuse principle (internal/playback/feed.go, v0.100.1).
// Unlike its multi-reader 6 MiB ring, this holds at most 512 KiB
// and is consumed once, by the exact authorized playback grant.
package bridge

import(
 "bytes"
 "context"
 "io"
 "net/url"
 "sync"
 "time"
)
const livePreparedBytes=512<<10
const livePreparedFirst=64<<10
const livePreparedGrace=5*time.Second
type preparedLive struct{
 mu sync.Mutex
 address string
 owner *session
 body io.ReadCloser
 prefix []byte
 cancel context.CancelFunc
 release,onClose func()
 timer *time.Timer
 taken,closed bool
}
func(p *preparedLive) close(){
 p.mu.Lock()
 if p.closed{p.mu.Unlock();return}
 p.closed=true
 if p.timer!=nil{p.timer.Stop()}
 onClose:=p.onClose;p.prefix=nil
 p.mu.Unlock()
 p.cancel();_=p.body.Close();p.release()
 if onClose!=nil{onClose()}
}
func(p *preparedLive) expire(){
 p.mu.Lock()
 if p.taken||p.closed{p.mu.Unlock();return}
 // Set closed under the same lock as take; a late timer never ends
 // an already claimed live stream.
 p.closed=true;p.prefix=nil
 p.mu.Unlock()
 p.cancel();_=p.body.Close();p.release()
}
type preparedReader struct{io.Reader;close func()}
func(r *preparedReader) Close()error{r.close();return nil}
func(p *preparedLive) claim(ctx context.Context,onClose func())io.ReadCloser{
 p.mu.Lock()
 if p.closed||p.taken||ctx.Err()!=nil{p.mu.Unlock();return nil}
 p.taken=true;p.timer.Stop();p.onClose=onClose
 reader:=io.MultiReader(bytes.NewReader(p.prefix),p.body)
 p.mu.Unlock()
 stop:=context.AfterFunc(ctx,p.close)
 return &preparedReader{Reader:reader,close:func(){stop();p.close()}}
}
func(m *mediaManager) attachPrepared(g *playGrant,p *preparedLive){
 m.mu.Lock()
 ok:=m.grants[g.id]==g&&g.ctx.Err()==nil&&p.owner==g.owner&&p.address==g.source.String()
 if ok{g.prepared=p}
 m.mu.Unlock()
 if !ok{p.close();return}
 context.AfterFunc(g.ctx,p.close)
}
func(m *mediaManager) takePrepared(ctx context.Context,g *playGrant)io.ReadCloser{
 m.mu.Lock();defer m.mu.Unlock()
 if m.grants[g.id]!=g||g.ctx.Err()!=nil||g.prepared==nil{return nil}
 p:=g.prepared;g.prepared=nil
 reader:=p.claim(ctx,func(){
  m.mu.Lock();defer m.mu.Unlock()
  g.inFlight--;g.touched=time.Now();m.signal()
 })
 if reader!=nil{g.inFlight++;g.touched=time.Now()}
 return reader
}
// A short bounded sample avoids a second source login if the origin is
// continuous and the sample is sufficient. If the sample is inconclusive,
// continue analysing the very same response with the established pipe
// path and close it normally. No retry loop or background reader.
func(b *Bridge) probePreparedLive(ctx context.Context,s *session,u *url.URL,lease func())(*analysis,*preparedLive,error){
 if !b.budget.reserve(livePreparedBytes){
  a,e:=b.probeLive(ctx,u,"ts",s);return a,nil,e
 }
 keep:=false
 defer func(){if !keep{b.budget.release(livePreparedBytes)}}()
 origin,cancel:=context.WithCancel(s.ctx)
 stop:=context.AfterFunc(ctx,cancel)
 defer func(){if !keep{stop();cancel()}}()
 res,e:=b.openAfterLiveClose(origin,s,u);if e!=nil{return nil,nil,e}
 defer func(){if !keep{res.Body.Close()}}()
 if res.StatusCode!=200||res.Header.Get("Content-Encoding")!=""&&res.Header.Get("Content-Encoding")!="identity"{return nil,nil,ErrOrigin}
 if typ:=res.Header.Get("Content-Type");typ!=""&&(validMediaType(typ)==""||manifestType(validMediaType(typ))){return nil,nil,errMediaFormat}
 if res.ContentLength>=0{
  a,e:=b.probeLiveReader(ctx,res.Body,nil);return a,nil,e
 }
 // Check progressively at 64/128/256/512 KiB. Preserve every byte
 // read and never invent a profile from a partial/unrecognized stream.
 sample:=make([]byte,livePreparedBytes)
 n:=0
 var a *analysis
 for target:=livePreparedFirst;target<=livePreparedBytes;target*=2{
  got,readErr:=io.ReadFull(res.Body,sample[n:target]);n+=got
  if n==0||ctx.Err()!=nil{return nil,nil,ErrOrigin}
  if readErr!=nil{
   if readErr!=io.EOF&&readErr!=io.ErrUnexpectedEOF{return nil,nil,ErrOrigin}
   a,e:=b.probeLiveReader(ctx,io.NopCloser(bytes.NewReader(sample[:n])),nil);return a,nil,e
  }
  a,e=b.probeLiveReader(ctx,io.NopCloser(bytes.NewReader(sample[:n])),nil)
  if e==nil&&preparedAnalysisValid(a,sample[:n]){break}
  a=nil
 }
 sample=sample[:n]
 if a==nil{
  combined:=&liveSourceReader{Reader:io.MultiReader(bytes.NewReader(sample),res.Body),Closer:res.Body}
  a,e=b.probeLiveReader(ctx,combined,nil);return a,nil,e
 }
 if ctx.Err()!=nil||!stop()||origin.Err()!=nil{return nil,nil,ErrOrigin}
 p:=&preparedLive{address:u.String(),owner:s,body:res.Body,prefix:sample,cancel:cancel,release:func(){b.budget.release(livePreparedBytes);lease()}}
 p.mu.Lock();p.timer=time.AfterFunc(livePreparedGrace,p.expire);p.mu.Unlock()
 keep=true
 return a,p,nil
}

func preparedAnalysisValid(a *analysis,sample []byte)bool{
 if a==nil||!formatMatches(a,"ts")||len(a.Streams)==0||len(a.Streams)>64{return false}
 var video,audio bool
 for _,st:=range a.Streams{
  switch st.Type{
  case "video":
   if st.Disposition.Attached!=0{continue}
   if st.Codec==""||st.Width<=0||st.Height<=0{return false};video=true
  case "audio":
   if st.Codec==""||st.Channels<=0{return false};audio=true
  }
 }
 _,aligned:=liveTSStart(sample)
 return video&&audio&&aligned
}
