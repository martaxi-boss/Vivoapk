// Finite HLS (indexed and searched grid), based on Polyfin v0.100.1 internal/container,
// internal/hls/plan.go, playlist.go, split.go and manager.go. MIT; see
// third_party/polyfin/LICENSE. No whole-file scan or segment files on disk.
package bridge

import (
 "bytes"
 "context"
 "errors"
 "fmt"
 "io"
 "math"
 "net/http"
 "net/url"
 "os"
 "os/exec"
 "strconv"
 "sync"
 "sync/atomic"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/container"
 "github.com/martaxi-boss/Vivoapk/internal/polyfinsource"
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
 inBandBurnLead=10*time.Second // Polyfin burnLead, applied to the source seek
)
type vodPlan struct{
 starts []time.Duration
 firstKey,duration time.Duration
 ext string
 grid bool
 lookback atomic.Int64 // per grant, learned seek distance; no persistent catalog
 initMu sync.Mutex
 initData []byte // one immutable fMP4 init, charged by actual bytes
 initDigest [32]byte
 initClosed bool
 extraction *vodExtraction // only when a text rendition needs remux output
}
func(p *vodPlan) cost()int64{
 cost:=int64(cap(p.starts))*8+200
 if p.extraction!=nil{
  cost+=384+int64(cap(p.extraction.indices))*8+p.extraction.whole.baseCost
 }
 return cost
}
func(p *vodPlan) getInit()[]byte{
 p.initMu.Lock();defer p.initMu.Unlock()
 return p.initData
}
func(p *vodPlan) keepInit(data []byte,budget *resourceBudget)([]byte,error){
 if len(data)==0||int64(len(data))>remuxSegmentMax||!validLiveInit(data){return nil,errMediaFormat}
 digest:=mp4InitDigest(data)
 p.initMu.Lock();defer p.initMu.Unlock()
 if p.initClosed{return nil,ErrDenied}
 if p.initData!=nil{
  if p.initDigest!=digest{return nil,errMediaFormat}
  return p.initData,nil
 }
 if !budget.reserve(int64(len(data))){return nil,ErrLimit}
 p.initData=make([]byte,len(data));copy(p.initData,data);p.initDigest=digest
 return p.initData,nil
}
func(p *vodPlan) closeInit(budget *resourceBudget){
 if p.extraction!=nil{p.extraction.close(budget)}
 p.initMu.Lock();defer p.initMu.Unlock()
 p.initClosed=true
 if p.initData!=nil{budget.release(int64(len(p.initData)));p.initData=nil}
}
func(p *vodPlan) end(n int)time.Duration{if n+1<len(p.starts){return p.starts[n+1]};return p.duration}
func(p *vodPlan) target()int{
 var longest time.Duration
 for i,start:=range p.starts{longest=max(longest,p.end(i)-start)}
 return int(math.Ceil(longest.Seconds()))
}
func indexedFileExtension(ext string)bool{return ext=="mp4"||ext=="mov"||ext=="mkv"}
func gridFileExtension(ext string)bool{
 switch ext{case "ts","m2ts","mpeg","mpg","avi":return true}
 return false
}
func vodFileExtension(ext string)bool{return indexedFileExtension(ext)||gridFileExtension(ext)}

// Polyfin NewGridPlan: only encoded video may use this fixed grid.
// No full-file keyframe scan or synthetic index.
func newGridVODPlan(duration time.Duration,ext string)(*vodPlan,error){
 if duration<=0||duration>vodMaxDuration||!gridFileExtension(ext){return nil,errMediaFormat}
 p:=&vodPlan{starts:make([]time.Duration,1,2+int(duration/vodTarget)),duration:duration,ext:ext,grid:true}
 for at:=vodFirst;at<=duration-vodShortestTail;at+=vodTarget{p.starts=append(p.starts,at)}
 return p,nil
}
// Original Plan.seekTime: searched inputs can land AFTER the time asked.
func(p *vodPlan) seekTime(n int)time.Duration{
 if n==0{return 0}
 if !p.grid{return p.starts[n]+vodSeekPast}
 if n==1{return 0}
 return max(min(p.starts[n-1]+vodSeekPast,p.starts[n]-time.Duration(p.lookback.Load())),0)
}
// The single-segment jobs cannot retain a decoder's picture state across
// cuts. Re-read bounded preroll for in-band burn only; the original
// Polyfin separate picture file uses the same ten-second burnLead.
// A picture whose display set precedes this window may still be missed.
func(p *vodPlan) seekForBurn(n int,format string)time.Duration{
 from:=p.seekTime(n)
 if format=="inband"{from=min(from,max(p.starts[n]-inBandBurnLead,0))}
 return from
}
// Original encoding.searchFurther: learn from the missed seek and move
// at least twice as far back. Scoped to this grant and shared by its jobs.
func(p *vodPlan) learnLookback(n int,from,landed time.Duration)bool{
 if !p.grid||n==0||from<=0||landed<=p.starts[n]{return false}
 needed:=int64(p.starts[n]-from+landed-from)
 for old:=p.lookback.Load();needed>old;old=p.lookback.Load(){if p.lookback.CompareAndSwap(old,needed){break}}
 return p.seekTime(n)<from
}
// The indexed, non-grid branch of the original Polyfin NewPlan. Never
// silently cut copied video on a time grid; that would require conversion.
func newIndexedVODPlan(keys []time.Duration,duration time.Duration,ext string)(*vodPlan,error){
 if len(keys)==0||duration<=0||duration>vodMaxDuration||keys[0] < -vodTolerance||keys[0]>vodFirst||keys[0]>=duration{return nil,errMediaFormat}
 p:=&vodPlan{starts:[]time.Duration{0},firstKey:keys[0],duration:duration,ext:ext}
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
func(b *Bridge) planVOD(parent context.Context,s *session,u *url.URL,ext string,a *analysis,limit int)(*vodPlan,error){
 n,e:=strconv.ParseFloat(a.Format.Duration,64)
 if e!=nil||!(n>0&&n<=vodMaxDuration.Seconds())||a.fileSize<=0||!vodFileExtension(ext){return nil,errMediaFormat}
 // The upstream index describes the first video track; do not assume
 // that it describes a different selected video or attached picture.
 videos:=0;for _,st:=range a.Streams{if st.Type=="video"{videos++}}
 if videos!=1{return nil,errMediaFormat}
 if gridFileExtension(ext){
  // These containers have no presentation-time index we can use.
  // Analysis already verified duration, format and seekable byte ranges.
  if s.ctx.Err()!=nil{return nil,ErrDenied}
  if parent.Err()!=nil{return nil,ErrOrigin}
  return newGridVODPlan(time.Duration(n*float64(time.Second)),ext)
 }
 select{case b.media.probeGate<-struct{}{}:defer func(){<-b.media.probeGate}();case <-parent.Done():return nil,ErrOrigin;case <-s.ctx.Done():return nil,ErrDenied}
 ctx,cancel:=context.WithTimeout(parent,12*time.Second);defer cancel()
 stop:=context.AfterFunc(s.ctx,cancel);defer stop()
 release,e:=b.media.acquire(ctx,s,nil,limit);if e!=nil{return nil,e};defer release()
 keys,e:=container.Keyframes(ctx,indexReader{b.sourceFor(s),u,a.fileSize},a.fileSize)
 if errors.Is(e,container.ErrNoIndex)&&(ext=="mp4"||ext=="mov"){
  // A finite fragmented file has sync flags and timestamps in its
  // moof/trun tables, not a nonfragmented stss. Read only the bounded
  // metadata with the existing single-range allowance.
  if !b.budget.reserve(2*remuxBudget){return nil,ErrLimit}
  reader:=&subtitleReader{index:indexReader{b.sourceFor(s),u,a.fileSize},left:subtitleRequests}
  keys,e=container.FragmentedKeyframes(ctx,reader,a.fileSize,vodMaxDuration)
  b.budget.release(2*remuxBudget)
 }
 if e!=nil{
  if errors.Is(e,ErrDenied)||errors.Is(e,errMediaLimit){return nil,e}
  return nil,errMediaFormat
 }
 if s.ctx.Err()!=nil{return nil,ErrDenied}
 return newIndexedVODPlan(keys,time.Duration(n*float64(time.Second)),ext)
}
var errSegmentDone=errors.New("complete VOD segment")
type vodSeekLate struct{at time.Duration}
func(e *vodSeekLate) Error()string{return "searched VOD landed past segment"}
// MPEG-TS PTS is 33-bit. Pick the wrap nearest the requested source time.
const ptsPeriod=time.Duration((1<<33)*1000000000/90000)
func vodPTS(at,reference time.Duration)time.Duration{
 for at-reference>ptsPeriod/2{at-=ptsPeriod}
 for reference-at>ptsPeriod/2{at+=ptsPeriod}
 return at
}

// One bounded job per requested segment, with the original searched-input
// lookback retry inside the same time and subscription-slot budget.
func(b *Bridge) makeVODSegment(parent context.Context,g *playGrant,n,limit int)([]byte,error){
 if p:=g.meta.vod;p!=nil&&p.extraction!=nil&&n>=0{
  bundle,e:=b.extractedVODSegment(parent,g,n,limit)
  if e!=nil{return nil,e}
  return bundle.video,nil
 }
 return b.runVODSegment(parent,g,n,limit,nil)
}
func(b *Bridge) runVODSegment(parent context.Context,g *playGrant,n,limit int,extracted *vodExtractedResult)([]byte,error){
 p:=g.meta.vod
 if p==nil||n< -1||n>=len(p.starts)||n==-1&&g.remux.outputContainer()!="mp4"{return nil,errNotFound}
 if n==-1{if data:=p.getInit();len(data)>0{return data,nil}}
 ctx,cancel:=context.WithTimeout(parent,vodStall);defer cancel()
 if p.grid&&g.remux.encode==nil{return nil,errMediaFormat}
 var burn burnInput
 if g.remux.burn!=nil{
  // Resolve the indexed subtitle track BEFORE acquiring the video
  // connection. Its own load uses the same subscription slot.
  offer,ok:=g.meta.subtitles.burnOffer(g.remux.burn)
  if !ok||g.remux.encode==nil{return nil,errMediaFormat}
  if offer.burnFormat()=="inband"{
   // The image stream is decoded from input zero; no retained subtitle
   // data, extra connection or pre-extraction is necessary.
   burn.format="inband"
  }else{
   track,e:=g.meta.subtitles.load(ctx,b,g,offer,limit);if e!=nil{return nil,e}
   // Charge temporary serialized text separately from retained cues.
   if offer.burnFormat()!="sup"{
    if !b.budget.reserve(remuxBudget){return nil,ErrLimit}
    defer b.budget.release(remuxBudget)
   }
   burn,e=subtitleBurnInput(offer,track);if e!=nil{return nil,e}
   if burn.format=="ass"&&g.meta.fonts!=nil{
    // Resolve authorized attachments before acquiring the video slot,
    // just like indexed cues. Keep the original subtitle cache intact.
    var releaseScript func()
    burn.data,releaseScript,e=g.meta.fonts.burnScript(ctx,b,g,burn.data,limit)
    if e!=nil{return nil,e}
    defer releaseScript()
   }
  }
 }
 if b.media.sourceCache==nil||g.cacheID==sourceIDZero(){
  release,e:=b.media.acquire(ctx,g.owner,g,limit);if e!=nil{return nil,e};defer release()
 }
 for{
  if ctx.Err()!=nil{return nil,errMediaFormat}
  from:=p.seekForBurn(max(n,0),burn.format)
  if extracted!=nil{
   // Bounded preroll for a cue that started before the requested cut.
   // Use the same lead already needed for independent picture jobs.
   from=min(from,max(p.starts[n]-inBandBurnLead,0))
  }
  data,e:=b.encodeVODSegment(ctx,g,n,from,burn,extracted)
  var late *vodSeekLate
  if n<0||!errors.As(e,&late)||ctx.Err()!=nil||!p.learnLookback(n,from,late.at){return data,e}
 }
}

// Reuse private input, track mapping, timestamped splitter and limits.
// No intermediate media files. Unlike original 120s lookahead, only one
// segment is retained. Real origin latency still needs validation.
func(b *Bridge) encodeVODSegment(ctx context.Context,g *playGrant,n int,from time.Duration,burn burnInput,extracted *vodExtractedResult)([]byte,error){
 p:=g.meta.vod
 fragmented:=g.remux.outputContainer()=="mp4"
 initOnly:=n==-1
 if initOnly{n=0}
 if extracted!=nil&&(initOnly||p.grid||len(extracted.indices)==0){return nil,errMediaFormat}
 child,stopChild:=context.WithCancel(ctx);defer stopChild()
 var cached *source.Source
 if b.media.sourceCache!=nil&&g.cacheID!=sourceIDZero(){
  var releaseCache func()
  var e error
  cached,releaseCache,e=b.openGrantSource(g);if e!=nil{return nil,e}
  // The HTTP input closes before the source reference is released.
  defer releaseCache()
 }
 input,args,closeInput,e:=b.openPrivateFile(b.withSource(child,g.owner),g.source,p.ext,g.meta.size,cached)
 if e!=nil{return nil,e};defer closeInput()
 if extracted!=nil{input.mu.Lock();input.maxRead=extractedReadLimit;input.mu.Unlock()}
 ff:=[]string{"-hide_banner","-nostdin","-loglevel","error"}
 if from>0{
  ff=append(ff,"-noaccurate_seek","-ss",strconv.FormatFloat(from.Seconds(),'f',6,64))
  // As in Polyfin Remux.seekArgs, an embedded image stream may need
  // normal probing to establish its subtitle canvas.
  if !p.grid&&burn.format!="inband"{ff=append(ff,"-probesize","2M","-analyzeduration","1M")}
 }
 ff=append(ff,args...)
 ff=append(ff,"-copyts")
 // MPEG-TS/PS often start at a nonzero timestamp. The grid is relative
 // to the analysed file's start, not its transport clock.
 if p.grid{ff=append(ff,"-start_at_zero")}
 ff=append(ff,"-i",input.address())
 var graph *videoBurn
 if g.remux.burn!=nil{
  if g.remux.encode==nil{return nil,errMediaFormat}
  graph=&videoBurn{video:g.remux.video}
  switch burn.format{
  case "inband":
   graph.stream=g.remux.burn
  case "sup":
   // Only the authorized SUP bytes are available on stdin.
   if len(burn.data)==0{return nil,errMediaFormat}
   ff=append(ff,"-protocol_whitelist","pipe","-format_whitelist","sup","-f","sup","-i","pipe:0")
  case "srt","ass":
   // libass's filter may read the same subtitle twice. Reuse the
   // existing private listener with a bounded immutable RAM response.
   graph.textURL,e=input.setBurnText(burn);if e!=nil{return nil,e}
  default:return nil,errMediaFormat
  }
 }
 ff=append(ff,remuxTrackArgs(g.remux,true)...)
 if g.remux.encode!=nil{ff=append(ff,g.remux.encode.args(p,n,from,graph,extracted!=nil)...)}
 ff=append(ff,"-map_metadata","-1","-map_chapters","-1","-avoid_negative_ts","disabled","-output_ts_offset",strconv.FormatFloat(timestampOffset.Seconds(),'f',-1,64))
 if fragmented{
  // Original Polyfin Remux.args: independent fMP4 fragments with
  // source timestamps. Pin one video timescale for all seek jobs.
  ff=append(ff,"-use_editlist","0","-video_track_timescale",strconv.Itoa(vodVideoTimescale),"-f","mp4","-movflags","+frag_keyframe+empty_moov+delay_moov+default_base_moof+frag_discont","pipe:1")
 }else{ff=append(ff,"-muxdelay","0","-muxpreload","0","-f","mpegts","pipe:1")}
 var outputs *vodTextOutputs
 if extracted!=nil{
  outputs,e=newVODTextOutputs(extracted.indices,extracted.styled);if e!=nil{return nil,e};defer outputs.close()
  ff=append(ff,outputs.args()...)
 }
 cmd:=exec.CommandContext(child,b.media.remuxPath,ff...)
 if outputs!=nil{cmd.ExtraFiles=outputs.files()}
 if graph!=nil&&burn.format=="sup"{cmd.Stdin=bytes.NewReader(burn.data)}
 cmd.Env=[]string{"LANG=C","LC_ALL=C"}
 cmd.Stderr=io.Discard;cmd.WaitDelay=time.Second
 stdout,e:=cmd.StdoutPipe();if e!=nil{return nil,ErrOrigin}
 if e=cmd.Start();e!=nil{return nil,errMediaFormat}
 if outputs!=nil{outputs.start(stopChild)}
 start,end:=p.starts[n],p.end(n)
 expected:=start;if n==0{expected=p.firstKey}
 tolerance:=vodTolerance
 if g.remux.encode!=nil{tolerance+=g.remux.encode.keyframeLead()}
 upper:=tolerance
 // A searched grid cut, or an indexed cut after a required cadence
 // reduction, can lie between output frames. Bound rounding to one
 // output frame, never a whole missed GOP. Unchanged indexed rates
 // retain their original tighter check.
 if g.remux.encode!=nil&&(p.grid||g.remux.encode.rateReduced){upper+=g.remux.encode.frameDuration()}
 last:=n==len(p.starts)-1
 var data,initData []byte
 started:=false
 split:=splitTS;if fragmented{split=splitMP4}
 appendPiece:=func(v piece)error{
  if int64(len(data))+int64(len(v.data))>remuxSegmentMax{return ErrLimit}
  data=append(data,v.data...);return nil
 }
 clock:=func(at,reference time.Duration)time.Duration{
  if fragmented{return at};return vodPTS(at,reference)
 }
 take:=func(v piece)error{
  if ctx.Err()!=nil{return ctx.Err()}
  if v.init{
   if !fragmented||initData!=nil{return errMediaFormat}
   initData=v.data
   if initOnly{data=initData;started=true;return errSegmentDone}
   return nil
  }
  if fragmented&&initData==nil{return errMediaFormat}
  if !v.keyframe{
   // Polyfin splitMP4 may deliver continuation fragments (including
   // the audio tail). Only retain them after the selected keyframe.
   if fragmented&&started{return appendPiece(v)}
   return nil
  }
  at:=clock(v.at,start)
  if fragmented&&started&&!last&&at>=end-tolerance{
   if at>end+upper{return errMediaFormat};return errSegmentDone
  }
  if !started{
   if at<expected-tolerance{return nil}
   if at>expected+upper{
    if p.grid&&from>0{return &vodSeekLate{at:at}}
    return errMediaFormat
   }
   started=true
  }
  if !last&&at>=end-tolerance{return errMediaFormat}
  if e:=appendPiece(v);e!=nil{return e}
  if !last&&v.ends{
   next:=clock(v.end,end)
   if next>=end-tolerance{
    if next>end+upper{return errMediaFormat}
    return errSegmentDone
   }
  }
  return nil
 }
 // Original Polyfin marks coverage one completed media segment behind
 // the writer. Retain only the requested A/V cut; read one more cut as
 // a margin for the parallel WebVTT outputs, then drain the pipes.
 cutReached:=false
 splitErr:=split(stdout,func(v piece)error{
  if ctx.Err()!=nil{return ctx.Err()}
  if cutReached{
   if n+2<len(p.starts){
    coverEnd:=p.end(n+1)
    if v.keyframe&&clock(v.at,coverEnd)>=coverEnd-tolerance||v.ends&&clock(v.end,coverEnd)>=coverEnd-tolerance{return errSegmentDone}
   }
   return nil
  }
  e:=take(v)
  if outputs!=nil&&!last&&errors.Is(e,errSegmentDone){cutReached=true;return nil}
  return e
 })
 var cutTimer *time.Timer
 if splitErr!=nil{
  if outputs!=nil&&cutReached&&errors.Is(splitErr,errSegmentDone)&&ctx.Err()==nil{
   // Give FFmpeg its normal interrupt/trailer path, with the original
   // Polyfin two-second cutWait bound. Both output types are drained.
   _=cmd.Process.Signal(os.Interrupt)
   cutTimer=time.AfterFunc(2*time.Second,stopChild)
   _,_=io.Copy(io.Discard,stdout)
  }else{stopChild();_=stdout.Close()}
 }
 waitErr:=cmd.Wait()
 gracefulCut:=false
 if cutTimer!=nil{
  stopped:=cutTimer.Stop()
  var exit *exec.ExitError
  // FFmpeg exits 255 on a handled SIGINT, zero on normal EOF.
  // Never claim full coverage for a forced termination.
  gracefulCut=stopped&&(waitErr==nil||errors.As(waitErr,&exit)&&exit.ExitCode()==255)
 }
 if outputs!=nil{outputs.wait()}
 closeInput()
 input.mu.Lock();bad,limited:=input.bad,input.readLimited;input.mu.Unlock()
 if limited{return nil,ErrLimit}
 if outputs!=nil{if e:=outputs.err();e!=nil{return nil,e}}
 if ctx.Err()!=nil||bad{return nil,errMediaFormat}
 var late *vodSeekLate
 if errors.As(splitErr,&late){return nil,late}
 if !started&&p.grid&&from>0&&splitErr==nil&&waitErr==nil{return nil,&vodSeekLate{at:p.duration}}
 if !started||len(data)==0{return nil,errMediaFormat}
 completeEOF:=splitErr==nil&&waitErr==nil&&(last||outputs!=nil&&cutReached&&n+2==len(p.starts))
 if !errors.Is(splitErr,errSegmentDone)&&!completeEOF{return nil,errMediaFormat}
 if outputs!=nil{
  if !last&&!cutReached{return nil,errMediaFormat}
  renditions,cues,scripts,e:=outputs.renditions(p,n);if e!=nil{return nil,e}
  extracted.renditions,extracted.cues,extracted.scripts=renditions,cues,scripts
  extracted.covered=completeEOF||gracefulCut
 }
 if fragmented{
  // Commit an init only after a successful job, never after a failed
  // late seek. Reject incompatible configurations on later jobs.
  init,e:=p.keepInit(initData,b.budget);if e!=nil{return nil,e}
  if initOnly{return init,nil}
 }
 return data,nil
}
func(b *Bridge) vodStream(ctx context.Context,w http.ResponseWriter,r *http.Request,g *playGrant,limit int){
 if r.Header.Get("Range")!=""{w.WriteHeader(416);return}
 p:=g.meta.vod
 fragmented:=g.remux.outputContainer()=="mp4"
 typ:="video/mp2t";version:=3
 if fragmented{typ="video/mp4";version=7}
 raw,present,e:=singleParam(r,"segment")
 if e!=nil{w.WriteHeader(400);return}
 if !present||raw==""{
  sandbox(w);w.Header().Set("Content-Type","application/vnd.apple.mpegurl");w.WriteHeader(200)
  if r.Method=="HEAD"{return}
  // Finite playlist from the verified index or analysed duration grid,
  // not a live ring or a guessed catalogue runtime.
  if _,e=fmt.Fprintf(w,"#EXTM3U\n#EXT-X-PLAYLIST-TYPE:VOD\n#EXT-X-VERSION:%d\n#EXT-X-TARGETDURATION:%d\n#EXT-X-MEDIA-SEQUENCE:0\n",version,p.target());e!=nil{return}
  if fragmented{
   if _,e=fmt.Fprintf(w,"#EXT-X-MAP:URI=\"/Videos/%s/stream.m3u8?PlaySessionId=%s&segment=init\"\n",g.item,g.id);e!=nil{return}
  }
  for n,start:=range p.starts{
   if ctx.Err()!=nil{return}
   if _,e=fmt.Fprintf(w,"#EXTINF:%.6f, nodesc\n/Videos/%s/stream.m3u8?PlaySessionId=%s&segment=%d\n",(p.end(n)-start).Seconds(),g.item,g.id,n);e!=nil{return}
  }
  _,_=io.WriteString(w,"#EXT-X-ENDLIST\n");return
 }
 n:=-1
 if raw!="init"||!fragmented{
  n,e=strconv.Atoi(raw);if e!=nil||n<0||n>=len(p.starts)||strconv.Itoa(n)!=raw{w.WriteHeader(404);return}
 }
 if r.Method=="HEAD"{w.Header().Set("Content-Type",typ);w.WriteHeader(200);return}
 var data []byte
 if n==-1{data=p.getInit()}
 if len(data)==0{
  // Charge bounded temporary media to the existing shared pool.
  if !b.budget.reserve(remuxBudget){w.WriteHeader(503);return}
  defer b.budget.release(remuxBudget)
  data,e=b.makeVODSegment(ctx,g,n,limit)
 }
 if e!=nil{
  if errors.Is(e,errMediaLimit){w.WriteHeader(429)}else if g.ctx.Err()!=nil{w.WriteHeader(401)}else if errors.Is(e,ErrLimit){w.WriteHeader(503)}else{w.WriteHeader(502)}
  return
 }
 if ctx.Err()!=nil{return}
 sandbox(w);w.Header().Set("Content-Type",typ);w.Header().Set("Content-Length",strconv.Itoa(len(data)))
 _=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(30*time.Second))
 w.WriteHeader(200);_,_=w.Write(data)
}
