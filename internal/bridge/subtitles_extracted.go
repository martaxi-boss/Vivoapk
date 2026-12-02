// Text renditions read during the same finite remux, adapted from
// Polyfin v0.100.1 internal/playback/extracted.go, internal/hls/manager.go
// (Remux.args, awaitCovered, encoding.close) and internal/subtitles/subtitles.go.
// MIT, third_party/polyfin/LICENSE. No persistent extraction or source fill.
package bridge

import(
 "cmp"
 "context"
 "io"
 "os"
 "slices"
 "strconv"
 "strings"
 "sync"
 "time"
 "unicode/utf8"

 "github.com/martaxi-boss/Vivoapk/internal/subtitles"
)

// Same upper bound as the original indexed block reader (maxFetched).
// One additional media cut is observed, not retained, before publication.
const extractedReadLimit int64=256<<20

func extractTextBit(codec string)uint8{
 switch subtitleCodec(codec){
 case "subrip":return 1
 case "ass":return 2
 case "ssa":return 4
 case "webvtt":return 8
 case "mov_text":return 16
 case "text":return 32
 }
 return 0
}
func(o subtitleOffer) extracted()bool{return o.method=="Hls"&&o.format=="extracted"&&o.number==0&&o.text&&extractTextBit(o.codec)!=0}
func(s *subtitleSet) extractedIndices()[]int{
 if s==nil{return nil}
 var result []int
 for _,o:=range s.offers{if o.extracted(){result=append(result,o.index)}}
 return result
}

// Immutable output of one successful segment job. Render the current cut
// and retain its original cue times for optional whole-track coverage.
type vodExtractedResult struct{
 indices,styled []int
 renditions map[int][]byte
 cues map[int][]subtitleCue
 scripts map[int]*subtitles.Script
 covered bool
}
type vodExtractedBundle struct{
 video []byte
 renditions map[int][]byte
}
func(x *vodExtractedBundle) cost()int64{
 cost:=int64(128+cap(x.video)+len(x.renditions)*64)
 for _,data:=range x.renditions{cost+=int64(cap(data))}
 return cost
}

// Share the same job for video-first or subtitle-first requests.
// Existing Live ring limits also bound this VOD working set; no disk,
// whole-film cache or persistent DB. All retained bytes use resourceBudget.
type vodExtraction struct{
 indices []int
 gate chan struct{}
 mu sync.Mutex
 closed bool
 entries map[int]*vodExtractedBundle
 order []int
 bytes int64
 whole wholeTextCoverage
}
func newVODExtraction(indices,plain,styled []int,segments int)*vodExtraction{
 x:=&vodExtraction{indices:slices.Clone(indices),gate:make(chan struct{},1),entries:map[int]*vodExtractedBundle{},order:make([]int,0,remuxRing)}
 if len(plain)>0||len(styled)>0{x.whole=newWholeTextCoverage(plain,styled,segments)}
 return x
}
func(x *vodExtraction) get(n int)(*vodExtractedBundle,error){
 x.mu.Lock();defer x.mu.Unlock()
 if x.closed{return nil,ErrDenied}
 return x.entries[n],nil
}
func(x *vodExtraction) close(budget *resourceBudget){
 x.mu.Lock();defer x.mu.Unlock()
 if x.closed{return}
 x.closed=true
 budget.release(x.bytes);x.entries=nil;x.order=nil;x.bytes=0
 x.whole.drop(budget)
}
func(x *vodExtraction) keep(ctx context.Context,n int,data *vodExtractedBundle,budget *resourceBudget)error{
 cost:=data.cost()
 if cost>remuxBudget{return ErrLimit}
 x.mu.Lock();defer x.mu.Unlock()
 if x.closed||ctx.Err()!=nil{return ErrDenied}
 if x.entries[n]!=nil{return errMediaFormat}
 for{
  if len(x.order)<remuxRing&&x.bytes+x.whole.bytes+cost<=remuxBudget&&budget.reserve(cost){break}
  if len(x.order)==0{
   // Whole-track promotion is optional; do not make HLS fail if
   // its existing ring needs these bytes.
   if x.whole.bytes>0{x.whole.drop(budget);continue}
   return ErrLimit
  }
  old:=x.order[0];x.order=x.order[1:]
  freed:=x.entries[old].cost();delete(x.entries,old)
  x.bytes-=freed;budget.release(freed)
 }
 x.entries[n]=data;x.order=append(x.order,n);x.bytes+=cost
 return nil
}

func(b *Bridge) extractedVODSegment(ctx context.Context,g *playGrant,n,limit int)(*vodExtractedBundle,error){
 p:=g.meta.vod
 if p==nil||p.extraction==nil||n<0||n>=len(p.starts){return nil,errNotFound}
 x:=p.extraction
 if data,e:=x.get(n);e!=nil||data!=nil{return data,e}
 select{case x.gate<-struct{}{}:defer func(){<-x.gate}();case <-ctx.Done():return nil,ctx.Err();case <-g.ctx.Done():return nil,ErrDenied}
 if data,e:=x.get(n);e!=nil||data!=nil{return data,e}
 // Callers reserve the existing temporary video budget. This separate
 // reservation accounts for pipe data, parsed cues and rendition output.
 if !b.budget.reserve(remuxBudget){return nil,ErrLimit}
 defer b.budget.release(remuxBudget)
 // Native ASS/SSA is optional and has a separate transient reservation.
 // Keep the original WebVTT pipe limits even for many styled tracks.
 result:=vodExtractedResult{indices:x.indices}
 x.mu.Lock()
 styled:=x.whole.nativeFor(n)
 x.mu.Unlock()
 if len(styled)>0&&b.budget.reserve(remuxBudget){
  defer b.budget.release(remuxBudget)
  result.styled=styled
 }
 video,e:=b.runVODSegment(ctx,g,n,limit,&result)
 if e!=nil{return nil,e}
 if len(video)==0||len(result.renditions)!=len(x.indices){return nil,errMediaFormat}
 bundle:=&vodExtractedBundle{video:video,renditions:result.renditions}
 if e=x.keep(ctx,n,bundle,b.budget);e!=nil{return nil,e}
 if result.covered{
  x.mu.Lock()
  if !x.closed&&ctx.Err()==nil&&g.ctx.Err()==nil{x.whole.add(n,p.starts[n],p.end(n),result.cues,result.scripts,remuxBudget-x.bytes,b.budget)}
  x.mu.Unlock()
 }
 return bundle,nil
}

type vodTextPipe struct{index int;native bool;r,w *os.File;raw []byte;err error}
type vodTextOutputs struct{pipes []*vodTextPipe;done sync.WaitGroup}
func newVODTextOutputs(indices,styled []int)(*vodTextOutputs,error){
 if len(indices)==0||len(indices)>64||len(styled)>len(indices){return nil,ErrLimit}
 x:=&vodTextOutputs{}
 for _,index:=range indices{
  if index<0{x.close();return nil,errMediaFormat}
  r,w,e:=os.Pipe();if e!=nil{x.close();return nil,ErrOrigin}
  x.pipes=append(x.pipes,&vodTextPipe{index:index,r:r,w:w})
 }
 for _,index:=range styled{
  if !slices.Contains(indices,index){x.close();return nil,errMediaFormat}
  r,w,e:=os.Pipe()
  if e!=nil{continue} // optional native extraction must not prevent VTT
  x.pipes=append(x.pipes,&vodTextPipe{index:index,native:true,r:r,w:w})
 }
 return x,nil
}
func(x *vodTextOutputs) files()[]*os.File{
 result:=make([]*os.File,0,len(x.pipes))
 for _,pipe:=range x.pipes{result=append(result,pipe.w)}
 return result
}
// Original Remux.args writes a separate WebVTT pipe for each stream.
// Output options are scoped to that pipe, not the A/V output.
func(x *vodTextOutputs) args()[]string{
 var result []string
 for i,pipe:=range x.pipes{
  result=append(result,"-map","0:"+strconv.Itoa(pipe.index))
  if pipe.native{
   // Native subtitle packets and CodecPrivate, not a decode/re-encode.
   // At a seek ReadOrder need not begin at zero: emit events immediately.
   result=append(result,"-c:s","copy","-map_metadata","-1","-map_chapters","-1","-ignore_readorder","1","-flush_packets","1","-f","ass")
  }else{
   result=append(result,"-c:s","webvtt","-map_metadata","-1","-map_chapters","-1","-flush_packets","1","-f","webvtt")
  }
  result=append(result,"pipe:"+strconv.Itoa(3+i))
 }
 return result
}
func(x *vodTextOutputs) start(cancel context.CancelFunc){
 // Share one eighth of the existing transient budget among the raw
 // pipes. The rest covers scanner strings, cues, sorting and rendering.
 native:=0
 for _,pipe:=range x.pipes{if pipe.native{native++}}
 for _,pipe:=range x.pipes{
  limit:=int64(subtitleMaxBytes)/(8*int64(len(x.pipes)-native))
  if pipe.native{limit=int64(subtitleMaxBytes)/(8*int64(native))}
  _=pipe.w.Close();x.done.Add(1)
  go func(pipe *vodTextPipe,limit int64){
   defer x.done.Done();defer pipe.r.Close()
   pipe.raw,pipe.err=io.ReadAll(io.LimitReader(pipe.r,limit+1))
   if int64(len(pipe.raw))>limit{pipe.err=ErrLimit}
   if pipe.err!=nil{
    if pipe.native{
     // Refuse the full native script but keep draining the optional
     // output so the primary media and VTT cannot deadlock.
     pipe.raw=nil;_,_=io.Copy(io.Discard,pipe.r)
    }else{cancel()}
   }
  }(pipe,limit)
 }
}
func(x *vodTextOutputs) wait(){x.done.Wait()}
func(x *vodTextOutputs) err()error{
 for _,pipe:=range x.pipes{if !pipe.native&&pipe.err!=nil{return pipe.err}}
 return nil
}
func(x *vodTextOutputs) close(){
 for _,pipe:=range x.pipes{_=pipe.r.Close();_=pipe.w.Close()}
}
func(x *vodTextOutputs) renditions(p *vodPlan,n int)(map[int][]byte,map[int][]subtitleCue,map[int]*subtitles.Script,error){
 result:=make(map[int][]byte,len(x.pipes))
 whole:=make(map[int][]subtitleCue,len(x.pipes))
 scripts:=make(map[int]*subtitles.Script)
 for _,pipe:=range x.pipes{
  if pipe.native{
   if pipe.err==nil{
    if script,e:=parseExtractedASS(pipe.raw);e==nil{scripts[pipe.index]=script}
   }
   continue
  }
  cues,e:=parseExtractedVTT(pipe.raw,p.starts[n],p.end(n));if e!=nil{return nil,nil,nil,e}
  data,e:=vodSubtitleSegment(cues,p,n);if e!=nil{return nil,nil,nil,e}
  result[pipe.index]=data
  whole[pipe.index]=cues
 }
 return result,whole,scripts,nil
}

// The original parser scans WebVTT blocks and accepts HH:MM:SS.mmm or
// MM:SS.mmm. Here malformed output fails the segment rather than becoming
// an apparently valid empty track. Bound times, block size and cue count.
func extractedTime(raw string)(time.Duration,bool){
 if len(raw)>20{return 0,false}
 clock,ms,ok:=strings.Cut(raw,".")
 if !ok||len(ms)!=3{return 0,false}
 parts:=strings.Split(clock,":")
 if len(parts)!=2&&len(parts)!=3{return 0,false}
 total:=int64(0)
 for i,part:=range parts{
  if len(part)<2||len(part)>3{return 0,false}
  for _,c:=range part{if c<'0'||c>'9'{return 0,false}}
  n,e:=strconv.ParseInt(part,10,64)
  if e!=nil||n<0||i>0&&n>=60||i==0&&n>240||len(parts)==2&&i==0&&n>=60{return 0,false}
  total=total*60+n
 }
 for _,c:=range ms{if c<'0'||c>'9'{return 0,false}}
 m,e:=strconv.Atoi(ms)
 if e!=nil{return 0,false}
 at:=time.Duration(total)*time.Second+time.Duration(m)*time.Millisecond
 return at,at<=vodMaxDuration
}
func parseExtractedVTT(raw []byte,from,to time.Duration)([]subtitleCue,error){
 if len(raw)>subtitleMaxBytes||!utf8.Valid(raw)||strings.ContainsRune(string(raw),0)||from<0||to<=from||to>vodMaxDuration{return nil,errMediaFormat}
 text:=strings.ReplaceAll(string(raw),"\r\n","\n")
 if !strings.HasSuffix(text,"\n"){return nil,errMediaFormat}
 header,rest,ok:=strings.Cut(text,"\n")
 if !ok||header!="WEBVTT"{return nil,errMediaFormat}
 text=strings.TrimLeft(rest,"\n")
 var cues []subtitleCue
 count:=0
 for text!=""{
  block,rest,_:=strings.Cut(text,"\n\n")
  text=strings.TrimLeft(rest,"\n")
  block=strings.Trim(block,"\n")
  if block==""{continue}
  count++
  if count>subtitleMaxCues||len(block)>1<<20{return nil,ErrLimit}
  timing,body,ok:=strings.Cut(block,"\n")
  if !ok{return nil,errMediaFormat}
  if !strings.Contains(timing,"-->"){timing,body,ok=strings.Cut(body,"\n");if !ok{return nil,errMediaFormat}}
  if len(timing)>4096{return nil,errMediaFormat}
  left,right,ok:=strings.Cut(timing,"-->")
  fields:=strings.Fields(right)
  if !ok||len(fields)==0{return nil,errMediaFormat}
  start,ok1:=extractedTime(strings.TrimSpace(left));end,ok2:=extractedTime(fields[0])
  if !ok1||!ok2||end<start{return nil,errMediaFormat}
  if end==start||end<=from||start>=to||strings.TrimSpace(body)==""{continue}
  cues=append(cues,subtitleCue{start,end,strings.Clone(body)})
 }
 slices.SortStableFunc(cues,func(a,b subtitleCue)int{return cmp.Or(cmp.Compare(a.start,b.start),cmp.Compare(a.end,b.end),cmp.Compare(a.text,b.text))})
 return slices.CompactFunc(cues,func(a,b subtitleCue)bool{return a==b}),nil
}
