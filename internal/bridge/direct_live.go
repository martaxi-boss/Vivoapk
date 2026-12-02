// Direct Play MPEG-TS recovery, based on Polyfin v0.100.1
// internal/playback/feed.go sniff/tsStart/ServeFeed (MIT).
// A feed ends on EOF or stall. A fresh client request opens a fresh feed;
// unlike HLS, raw TS cannot signal a new playlist discontinuity safely.
// No FFmpeg, shared cross-account feed, persistent media or replay buffer.
package bridge

import (
 "bufio"
 "context"
 "errors"
 "net/http"
 "time"
)

const (
 directLiveAnswer=20*time.Second // original defaultLiveTimes.answer
 directLiveStall=10*time.Second // original defaultLiveTimes.stall
 liveSniffSize=4<<10
 liveSniffLeast=1<<10
 liveReadBuffer=64<<10
)

// Original Polyfin tsStart: three sync bytes a packet apart within the
// first packet. Do not send a provider's error page to a media player.
func liveTSStart(head []byte)(int,bool){
 for offset:=0;offset<tsPacket&&offset+2*tsPacket<len(head);offset++{
  if head[offset]==0x47&&head[offset+tsPacket]==0x47&&head[offset+2*tsPacket]==0x47{return offset,true}
 }
 return 0,false
}

type directLiveInput struct{
 ctx context.Context
 cancel context.CancelFunc
 reader *bufio.Reader
 close func()
}

// Before committing a response, check the subscription again and acquire
// one slot. All failed attempts close their origin and release that slot
// before the next request. The answer timer bounds only startup, not the
// lifetime of a successfully opened live channel.
func(b *Bridge) openDirectLive(ctx context.Context,g *playGrant,wait time.Duration)(*directLiveInput,int,bool){
 if ctx.Err()!=nil||wait<=0{return nil,502,false}
 attempt,cancel:=context.WithCancel(ctx)
 timer:=time.AfterFunc(wait,cancel)
 keep:=false
 defer func(){timer.Stop();if !keep{cancel()}}()
 if _,e:=b.validateSession(attempt,g.owner);e!=nil{
  if errors.Is(e,ErrDenied){return nil,401,false}
  return nil,503,false
 }
 g.owner.mu.Lock();limit:=g.owner.auth.connections;g.owner.mu.Unlock()
 if limit<=0||b.media.overLimit(g.owner.uid,limit){return nil,429,false}
 release,e:=b.media.acquire(attempt,g.owner,g,limit)
 if e!=nil{
  if errors.Is(e,errMediaGrant){return nil,401,false}
  return nil,429,false
 }
 defer func(){if !keep{release()}}()
 res,e:=b.provider.openMedia(attempt,"GET",g.source,"")
 if e!=nil{return nil,502,true}
 defer func(){if !keep{res.Body.Close()}}()
 switch res.StatusCode{
 case 200:
 case 401,403:return nil,403,false
 case 429:return nil,429,false
 case 503:
  // Polyfin feed.go treats a plain 503 as a refused/busy live feed.
  // Do not repeatedly open a provider's explicitly refused connection.
  return nil,503,false
 default:return nil,502,retryLiveStatus(res.StatusCode)
 }
 if enc:=res.Header.Get("Content-Encoding");enc!=""&&enc!="identity"{return nil,502,false}
 if typ:=res.Header.Get("Content-Type");typ!=""&&(validMediaType(typ)==""||manifestType(validMediaType(typ))){return nil,415,false}
 reader:=bufio.NewReaderSize(res.Body,liveReadBuffer)
 head,_:=reader.Peek(liveSniffSize)
 if !timer.Stop()||attempt.Err()!=nil{return nil,502,true}
 if len(head)<liveSniffLeast{return nil,502,true}
 offset,ok:=liveTSStart(head)
 if !ok{return nil,415,false}
 if offset>0{_,_=reader.Discard(offset)}
 keep=true
 return &directLiveInput{ctx:attempt,cancel:cancel,reader:reader,close:func(){
  cancel()
  _=res.Body.Close()
  release()
 }},200,false
}

func(b *Bridge) streamDirectLive(ctx context.Context,w http.ResponseWriter,g *playGrant){
 // Reader and copy buffer are bounded and charged once per downstream
 // request, including its initial retries. No retained live media.
 const retained=int64(2*liveReadBuffer)
 if !b.budget.reserve(retained){w.WriteHeader(503);return}
 defer b.budget.release(retained)
 deadline:=time.Now().Add(directLiveAnswer)
 var retry liveRetryState
 for ctx.Err()==nil{
  started:=time.Now()
  input,status,again:=b.openDirectLive(ctx,g,time.Until(deadline))
  if input!=nil{
   defer input.close()
   b.copyDirectLive(w,g,input)
   return
  }
  if ctx.Err()!=nil{return}
  if !again{w.WriteHeader(status);return}
  delay,ok:=retry.next(started,time.Now())
  if !ok||time.Until(deadline)<=delay{w.WriteHeader(status);return}
  if !waitLiveRestart(ctx,delay){return}
 }
}

func(b *Bridge) copyDirectLive(w http.ResponseWriter,g *playGrant,input *directLiveInput){
 if input.ctx.Err()!=nil{return}
 defer b.watchMediaSession(input.ctx,input.cancel,g.owner)()
 // As in the original ServeFeed, do not claim a finite Content-Length or
 // expose an origin address. Once a response is committed, EOF/stall
 // ends this request. A new GET on the grant starts at the source's
 // current position, rather than concatenating unrelated TS timestamps.
 rc:=http.NewResponseController(w)
 _=rc.SetWriteDeadline(time.Now().Add(30*time.Second))
 sandbox(w)
 w.Header().Set("Content-Type","video/mp2t")
 w.WriteHeader(200)
 stall:=time.AfterFunc(directLiveStall,input.cancel);defer stall.Stop()
 buf:=make([]byte,liveReadBuffer)
 for input.ctx.Err()==nil{
  n,e:=input.reader.Read(buf)
  if n>0{
   stall.Reset(directLiveStall)
   _=rc.SetWriteDeadline(time.Now().Add(30*time.Second))
   written,err:=w.Write(buf[:n])
   if err!=nil||written!=n{return}
   if err=rc.Flush();err!=nil&&!errors.Is(err,http.ErrNotSupported){return}
  }
  if e!=nil{return}
 }
}
