// Indexed finite HLS, based on Polyfin v0.100.1 internal/container,
// internal/hls/plan.go, playlist.go, split.go and manager.go. MIT; see
// third_party/polyfin/LICENSE. No whole-file scan or segment files on disk.
package bridge

import (
 "context"
 "errors"
 "fmt"
 "io"
 "math"
 "net/http"
 "net/url"
 "os/exec"
 "strconv"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/container"
)

const (
 vodFirst=2*time.Second
 vodTarget=4*time.Second
 vodSeekMargin=250*time.Millisecond
 vodShortestTail=time.Second
 vodSeekPast=132*time.Millisecond
 vodTolerance=2*time.Millisecond
 vodMaxDuration=240*time.Hour
 vodStall=20*time.Second
)
type indexedVODPlan struct{
 starts []time.Duration
 firstKey,duration time.Duration
 ext string
}
func(p *indexedVODPlan) cost()int64{return int64(cap(p.starts))*8+128}
func(p *indexedVODPlan) end(n int)time.Duration{if n+1<len(p.starts){return p.starts[n+1]};return p.duration}
func(p *indexedVODPlan) target()int{
 var longest time.Duration
 for i,start:=range p.starts{longest=max(longest,p.end(i)-start)}
 return int(math.Ceil(longest.Seconds()))
}
func indexedFileExtension(ext string)bool{return ext=="mp4"||ext=="mov"||ext=="mkv"}
// The indexed, non-grid branch of the original Polyfin NewPlan. Never
// silently cut copied video on a time grid; that would require conversion.
func newIndexedVODPlan(keys []time.Duration,duration time.Duration,ext string)(*indexedVODPlan,error){
 if len(keys)==0||duration<=0||duration>vodMaxDuration||keys[0] < -vodTolerance||keys[0]>vodFirst||keys[0]>=duration{return nil,errMediaFormat}
 p:=&indexedVODPlan{starts:[]time.Duration{0},firstKey:keys[0],duration:duration,ext:ext}
 for i,key:=range keys{
  if i>0&&key<=keys[i-1]{return nil,errMediaFormat}
  if key<=0||key>duration-vodShortestTail{continue}
  if i+1<len(keys)&&keys[i+1]-key<vodSeekMargin{continue}
  length:=vodTarget;if len(p.starts)==1{length=vodFirst}
  if key-p.starts[len(p.starts)-1]>=length{p.starts=append(p.starts,key)}
 }
 return p,nil
}
type indexReader struct{p *Provider;u *url.URL;size int64}
func(r indexReader) ReadAt(ctx context.Context,buf []byte,off int64)(int,error){
 if off<0||off>r.size{return 0,ErrOrigin}
 done:=0
 for done<len(buf)&&off<r.size{
  n:=min(int64(len(buf)-done),probeRequest,r.size-off)
  rg:=fmt.Sprintf("bytes=%d-%d",off,off+n-1)
  if _,_,e:=r.p.readRangeBlock(ctx,r.u,rg,r.size,buf[done:done+int(n)]);e!=nil{return done,e}
  done+=int(n);off+=n
 }
 if done<len(buf){return done,io.EOF}
 return done,nil
}
func(b *Bridge) indexedVOD(parent context.Context,s *session,u *url.URL,ext string,a *analysis,limit int)(*indexedVODPlan,error){
 n,e:=strconv.ParseFloat(a.Format.Duration,64)
 if e!=nil||!(n>0&&n<=vodMaxDuration.Seconds())||a.fileSize<=0||!indexedFileExtension(ext){return nil,errMediaFormat}
 // The upstream index describes the first video track; do not assume
 // that it describes a different selected video or attached picture.
 videos:=0;for _,st:=range a.Streams{if st.Type=="video"{videos++}}
 if videos!=1{return nil,errMediaFormat}
 select{case b.media.probeGate<-struct{}{}:defer func(){<-b.media.probeGate}();case <-parent.Done():return nil,ErrOrigin;case <-s.ctx.Done():return nil,ErrDenied}
 ctx,cancel:=context.WithTimeout(parent,12*time.Second);defer cancel()
 stop:=context.AfterFunc(s.ctx,cancel);defer stop()
 release,e:=b.media.acquire(ctx,s,nil,limit);if e!=nil{return nil,e};defer release()
 keys,e:=container.Keyframes(ctx,indexReader{b.provider,u,a.fileSize},a.fileSize)
 if e!=nil{
  if errors.Is(e,ErrDenied)||errors.Is(e,errMediaLimit){return nil,e}
  return nil,errMediaFormat
 }
 if s.ctx.Err()!=nil{return nil,ErrDenied}
 return newIndexedVODPlan(keys,time.Duration(n*float64(time.Second)),ext)
}
var errSegmentDone=errors.New("complete indexed segment")
// MPEG-TS PTS is 33-bit. Pick the wrap nearest the requested source time.
const ptsPeriod=time.Duration((1<<33)*1000000000/90000)
func vodPTS(at,reference time.Duration)time.Duration{
 for at-reference>ptsPeriod/2{at-=ptsPeriod}
 for reference-at>ptsPeriod/2{at+=ptsPeriod}
 return at
}

// A job starts at the requested indexed keyframe, using the original
// seekPast and timestampOffset. Stop as soon as the next planned keyframe
// proves the segment is complete. A seek never requires making segments 0..n-1.
// Unlike the original's persistent 120s lookahead, this RAM-only adaptation
// makes a segment on demand; latency and origin load still require validation.
func(b *Bridge) makeIndexedSegment(parent context.Context,g *playGrant,n,limit int)([]byte,error){
 p:=g.meta.vod
 if p==nil||n<0||n>=len(p.starts){return nil,errNotFound}
 ctx,cancel:=context.WithTimeout(parent,vodStall);defer cancel()
 release,e:=b.media.acquire(ctx,g.owner,g,limit);if e!=nil{return nil,e};defer release()
 child,stopChild:=context.WithCancel(ctx);defer stopChild()
 input,args,closeInput,e:=b.openPrivateFile(child,g.source,p.ext,g.meta.size)
 if e!=nil{return nil,e};defer closeInput()
 ff:=[]string{"-hide_banner","-nostdin","-loglevel","error"}
 if n>0{ff=append(ff,"-noaccurate_seek","-ss",strconv.FormatFloat((p.starts[n]+vodSeekPast).Seconds(),'f',6,64),"-probesize","2M","-analyzeduration","1M")}
 ff=append(ff,args...)
 ff=append(ff,"-copyts","-i",input.address())
 ff=append(ff,remuxOutputArgs(g.remux)...)
 if g.remux.encode!=nil{ff=append(ff,g.remux.encode.args(p,n)...)}
 ff=append(ff,"-map_metadata","-1","-map_chapters","-1","-avoid_negative_ts","disabled","-output_ts_offset",strconv.FormatFloat(timestampOffset.Seconds(),'f',-1,64),"-muxdelay","0","-muxpreload","0","-f","mpegts","pipe:1")
 cmd:=exec.CommandContext(child,b.media.remuxPath,ff...)
 cmd.Env=[]string{"LANG=C","LC_ALL=C"}
 cmd.Stderr=io.Discard;cmd.WaitDelay=time.Second
 stdout,e:=cmd.StdoutPipe();if e!=nil{return nil,ErrOrigin}
 if e=cmd.Start();e!=nil{return nil,errMediaFormat}
 start,end:=p.starts[n],p.end(n)
 expected:=start;if n==0{expected=p.firstKey}
 tolerance:=vodTolerance
 if g.remux.encode!=nil{tolerance+=g.remux.encode.keyframeLead()}
 last:=n==len(p.starts)-1
 var data []byte
 started:=false
 splitErr:=splitTS(stdout,func(v piece)error{
  if ctx.Err()!=nil{return ctx.Err()}
  if !v.keyframe{return nil}
  at:=vodPTS(v.at,start)
  if !started{
   if at<expected-tolerance{return nil}
   if at>expected+tolerance{return errMediaFormat}
   started=true
  }
  if !last&&at>=end-tolerance{return errMediaFormat}
  if int64(len(data))+int64(len(v.data))>remuxSegmentMax{return ErrLimit}
  data=append(data,v.data...)
  if !last&&v.ends{
   next:=vodPTS(v.end,end)
   if next>=end-tolerance{
    if next>end+tolerance{return errMediaFormat}
    return errSegmentDone
   }
  }
  return nil
 })
 if splitErr!=nil{stopChild();_=stdout.Close()}
 waitErr:=cmd.Wait();closeInput()
 input.mu.Lock();bad:=input.bad;input.mu.Unlock()
 if ctx.Err()!=nil||bad||!started||len(data)==0{return nil,errMediaFormat}
 if errors.Is(splitErr,errSegmentDone){return data,nil}
 if last&&splitErr==nil&&waitErr==nil{return data,nil}
 return nil,errMediaFormat
}
func(b *Bridge) indexedVODStream(ctx context.Context,w http.ResponseWriter,r *http.Request,g *playGrant,limit int){
 if r.Header.Get("Range")!=""{w.WriteHeader(416);return}
 p:=g.meta.vod
 raw,present,e:=singleParam(r,"segment")
 if e!=nil{w.WriteHeader(400);return}
 if !present||raw==""{
  sandbox(w);w.Header().Set("Content-Type","application/vnd.apple.mpegurl");w.WriteHeader(200)
  if r.Method=="HEAD"{return}
  // The full finite playlist is derived from the verified index, not
  // a live ring or a guess from title metadata. Write without a large
  // retained playlist allocation.
  if _,e=fmt.Fprintf(w,"#EXTM3U\n#EXT-X-PLAYLIST-TYPE:VOD\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:%d\n#EXT-X-MEDIA-SEQUENCE:0\n",p.target());e!=nil{return}
  for n,start:=range p.starts{
   if ctx.Err()!=nil{return}
   if _,e=fmt.Fprintf(w,"#EXTINF:%.6f, nodesc\n/Videos/%s/stream.m3u8?PlaySessionId=%s&segment=%d\n",(p.end(n)-start).Seconds(),g.item,g.id,n);e!=nil{return}
  }
  _,_=io.WriteString(w,"#EXT-X-ENDLIST\n");return
 }
 n,e:=strconv.Atoi(raw);if e!=nil||n<0||n>=len(p.starts)||strconv.Itoa(n)!=raw{w.WriteHeader(404);return}
 if r.Method=="HEAD"{w.Header().Set("Content-Type","video/mp2t");w.WriteHeader(200);return}
 // Charge bounded temporary media to the existing shared pool.
 if !b.budget.reserve(remuxBudget){w.WriteHeader(503);return}
 defer b.budget.release(remuxBudget)
 data,e:=b.makeIndexedSegment(ctx,g,n,limit)
 if e!=nil{
  if errors.Is(e,errMediaLimit){w.WriteHeader(429)}else if g.ctx.Err()!=nil{w.WriteHeader(401)}else{w.WriteHeader(502)}
  return
 }
 if ctx.Err()!=nil{return}
 sandbox(w);w.Header().Set("Content-Type","video/mp2t");w.Header().Set("Content-Length",strconv.Itoa(len(data)))
 _=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(30*time.Second))
 w.WriteHeader(200);_,_=w.Write(data)
}
