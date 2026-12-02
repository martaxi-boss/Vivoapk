// Whole-track promotion follows Polyfin v0.100.1 playback/extracted.go:
// an external text file requires coverage of the entire version. Unlike
// its persistent DB and source fill, keep only the current grant's text
// and allow re-negotiation within that verified playback generation.
package bridge

import(
 "bytes"
 "cmp"
 "net/url"
 "slices"
 "strings"
 "time"
 "unicode/utf8"

 "github.com/martaxi-boss/Vivoapk/internal/subtitles"
)

// WebVTT conversion does not preserve ASS/SSA styles. A styled track
// must come from its separate native copy output, never the VTT cues.
func plainExtractable(codec string)bool{
 return extractTextBit(codec)!=0&&!styledSubtitle(codec)
}
func(s *subtitleSet) extractedPlainIndices()[]int{
 if s==nil{return nil}
 var result []int
 for _,o:=range s.offers{if o.extracted()&&plainExtractable(o.codec){result=append(result,o.index)}}
 return result
}

func(s *subtitleSet) extractedStyledIndices(caps videoConversionCaps)[]int{
 if s==nil||!caps.extractStyled{return nil}
 var result []int
 for _,o:=range s.offers{if o.extracted()&&styledSubtitle(o.codec){result=append(result,o.index)}}
 return result
}

// The segment index defines non-overlapping source intervals. Keep cues
// that START in the interval (not all overlapping cues), so independent
// remuxes and out-of-order requests cannot duplicate a long subtitle.
// A missing interval is never treated as an empty one.
type wholeTextCoverage struct{
 indices,styled []int
 covered []bool
 count int
 tracks map[int][]subtitleCue
 scripts map[int]*subtitles.Script
 invalidStyled map[int]bool
 bytes int64
 baseCost int64 // immutable through close; charged by vodPlan.cost()
 disabled bool
}
func newWholeTextCoverage(indices,styled []int,segments int)wholeTextCoverage{
 return wholeTextCoverage{
  indices:slices.Clone(indices),styled:slices.Clone(styled),covered:make([]bool,segments),
  tracks:make(map[int][]subtitleCue,len(indices)),
  scripts:make(map[int]*subtitles.Script,len(styled)),
  invalidStyled:make(map[int]bool,len(styled)),
  baseCost:int64(segments+len(indices)*136+len(styled)*200),
 }
}
func(w *wholeTextCoverage) nativeFor(n int)[]int{
 if w.disabled||n<0||n>=len(w.covered)||w.covered[n]{return nil}
 var result []int
 for _,index:=range w.styled{if !w.invalidStyled[index]{result=append(result,index)}}
 return result
}
func(w *wholeTextCoverage) drop(budget *resourceBudget){
 if w.bytes>0{budget.release(w.bytes)}
 w.bytes=0;w.count=0;w.covered=nil;w.tracks=nil;w.scripts=nil;w.invalidStyled=nil;w.disabled=true
}
func(w *wholeTextCoverage) add(n int,from,to time.Duration,tracks map[int][]subtitleCue,scripts map[int]*subtitles.Script,available int64,budget *resourceBudget){
 if w.disabled||len(w.indices)+len(w.styled)==0||n<0||n>=len(w.covered)||w.covered[n]{return}
 if from<0||to<=from{w.drop(budget);return}
 for _,index:=range w.indices{
  cues,ok:=tracks[index]
  if !ok{w.drop(budget);return}
  old:=w.tracks[index]
  extra:=0
  var textBytes int64
  for _,cue:=range cues{
   if cue.start<from||cue.start>=to{continue}
   extra++;textBytes+=int64(len(cue.text))
  }
  if extra>subtitleMaxCues-len(old){w.drop(budget);return}
  need:=len(old)+extra
  capacity:=cap(old)
  if need>capacity{capacity=max(need,min(subtitleMaxCues,max(64,2*capacity)))}
  cost:=int64(capacity-cap(old))*48+textBytes
  if cost>available-w.bytes||cost>subtitleMaxBytes-w.bytes||!budget.reserve(cost){w.drop(budget);return}
  w.bytes+=cost
  if capacity>cap(old){
   next:=make([]subtitleCue,len(old),capacity);copy(next,old);old=next
  }
  for _,cue:=range cues{
   if cue.start>=from&&cue.start<to{old=append(old,cue)}
  }
  w.tracks[index]=old
 }
 for _,index:=range w.styled{
  if w.invalidStyled[index]{continue}
  if !w.addScript(index,from,to,scripts[index],available,budget){
   // A bad or oversized native output cannot invalidate a complete
   // plain-text track or the existing HLS renditions.
   w.invalidStyled[index]=true
   if script:=w.scripts[index];script!=nil{
    cost:=scriptRetainedBytes(script);w.bytes-=cost;budget.release(cost)
    delete(w.scripts,index)
   }
  }
 }
 w.covered[n]=true;w.count++
 if w.count==len(w.covered){
  for _,index:=range w.indices{
   // No writer changes these slices once coverage is complete.
   slices.SortStableFunc(w.tracks[index],func(a,b subtitleCue)int{return cmp.Or(cmp.Compare(a.start,b.start),cmp.Compare(a.end,b.end),cmp.Compare(a.text,b.text))})
  }
  for _,script:=range w.scripts{
   // Stable within one timestamp/cut; no original ReadOrder field is
   // carried by the ASS muxer, so don't invent a cross-cut ReadOrder.
   slices.SortStableFunc(script.Events,func(a,b subtitles.Event)int{return cmp.Compare(a.Start,b.Start)})
  }
 }
}
func(w *wholeTextCoverage) addScript(index int,from,to time.Duration,script *subtitles.Script,available int64,budget *resourceBudget)bool{
 if script==nil{return false}
 old:=w.scripts[index]
 var cost int64
 if old==nil{
  old=&subtitles.Script{Header:script.Header,Footer:script.Footer}
  cost=scriptRetainedBytes(old)
 }else if !bytes.Equal(old.Header,script.Header)||!bytes.Equal(old.Footer,script.Footer){return false}
 extra:=0
 for _,event:=range script.Events{
  if event.Start<from||event.Start>=to{continue}
  extra++;cost+=int64(len(event.Layer)+len(event.Rest))
 }
 if extra>subtitleMaxCues-len(old.Events){return false}
 need,capacity:=len(old.Events)+extra,cap(old.Events)
 if need>capacity{capacity=max(need,min(subtitleMaxCues,max(64,2*capacity)))}
 cost+=int64(capacity-cap(old.Events))*48
 if cost>available-w.bytes||cost>subtitleMaxBytes-w.bytes||!budget.reserve(cost){return false}
 w.bytes+=cost
 if capacity>cap(old.Events){
  next:=make([]subtitles.Event,len(old.Events),capacity);copy(next,old.Events);old.Events=next
 }
 for _,event:=range script.Events{if event.Start>=from&&event.Start<to{old.Events=append(old.Events,event)}}
 w.scripts[index]=old
 return true
}
func(w *wholeTextCoverage) track(index int)(subtitleData,error){
 if w.disabled||len(w.covered)==0||w.count!=len(w.covered){return subtitleData{},errNotFound}
 if script:=w.scripts[index];script!=nil&&!w.invalidStyled[index]{return subtitleData{script:script},nil}
 cues,ok:=w.tracks[index];if !ok{return subtitleData{},errNotFound}
 return subtitleData{cues:cues},nil
}
func(x *vodExtraction) wholeTrack(index int)(subtitleData,error){
 x.mu.Lock();defer x.mu.Unlock()
 if x.closed{return subtitleData{},ErrDenied}
 return x.whole.track(index)
}

// Look only at the active grant of THIS authenticated device and the
// exact analyzed source (not a catalogue ID alone). No global track
// cache or retention across a Stop, logout or expired probe generation.
// Manager -> grant cache is the same lock order as remove().
func(m *mediaManager) completedText(s *session,item string,u *url.URL,a *analysis,index int,now time.Time)(subtitleData,bool){
 if a.generation==nil||a.fileSize<=0{return subtitleData{},false}
 m.mu.Lock();defer m.mu.Unlock()
 m.pruneLocked(now)
 for _,g:=range m.grants{
  if !g.active||g.owner!=s||g.item!=item||g.meta.generation!=a.generation||g.meta.size!=a.fileSize||g.source.String()!=u.String()||g.ctx.Err()!=nil||g.meta.subtitles==nil{continue}
  o,ok:=g.meta.subtitles.offer(index);if !ok||extractTextBit(o.codec)==0{continue}
  if o.complete{
   data,ok,e:=g.meta.subtitles.cached(index)
   if ok&&e==nil{return data,true}
  }
  if o.extracted()&&g.meta.vod!=nil&&g.meta.vod.extraction!=nil{
   data,e:=g.meta.vod.extraction.wholeTrack(index)
   if e==nil{return data,true}
  }
 }
 return subtitleData{},false
}

// Prefer Embed and verified native indexes. Only replace an unlocated
// fallback or absent offer with a completed native text track, then use
// the existing External/Hls/libass paths. The new grant owns its cache
// reservation before admission retires the old grant.
func(b *Bridge) promoteCompleteSubtitles(owner *session,item string,u *url.URL,a *analysis,p *deviceProfile,s *subtitleSet,transcode bool,burnIndex *int)*subtitleSet{
 if a.generation==nil||owner.ctx.Err()!=nil{return s}
 for _,st:=range a.Streams{
  if st.Type!="subtitle"||st.Index<0||extractTextBit(st.Codec)==0{continue}
  at:=-1
  if s!=nil{
   at=slices.IndexFunc(s.offers,func(o subtitleOffer)bool{return o.index==st.Index})
   if at>=0&&!s.offers[at].extracted(){continue}
  }
  data,ok:=b.media.completedText(owner,item,u,a,st.Index,b.now())
  if !ok{continue}
  method,format:=indexedSubtitleDelivery(p,st,transcode)
  if styledSubtitle(st.Codec){
   if data.script==nil{continue}
   method,format=completedStyledDelivery(p,st,data.script)
  }else if data.script!=nil{continue}
  if method==""&&transcode&&selectedSubtitleIndex(burnIndex)==st.Index{
   switch indexedBurnFormat(st,b.media.videoCaps){
   case "srt":if len(data.cues)>0{method,format="Encode","srt"}
   case "ass":if data.script!=nil&&len(data.script.Events)>0{method,format="Encode","ass"}
   }
  }
  if method==""{continue}
  cost:=subtitleDataCost(data)
  if cost>subtitleMaxBytes||s!=nil&&cost>subtitleMaxBytes-s.cachedBytes{continue}
  if s==nil{s=&subtitleSet{cache:map[int]subtitleData{},gate:make(chan struct{},1)}}
  o:=offerOf(st,method,format);o.complete=true
  if at>=0{s.offers[at]=o}else{s.offers=append(s.offers,o)}
  s.cache[st.Index]=data;s.cachedBytes+=cost
 }
 if s!=nil{slices.SortFunc(s.offers,func(a,b subtitleOffer)int{return cmp.Compare(a.index,b.index)})}
 return s
}

// FFmpeg demuxes both Matroska ASS and SSA as codec "ass". Retain the
// native script dialect from its header, preferring the exact profile.
// The ASS profile also accepts the SSA dialect through libass.
func sourceStyleFormat(script *subtitles.Script)string{
 for _,line:=range strings.Split(string(script.Header),"\n"){
  switch strings.ToLower(strings.TrimSpace(line)){
  case "[v4 styles]":return "ssa"
  case "[v4+ styles]":return "ass"
  }
 }
 return ""
}
func completedStyledDelivery(p *deviceProfile,st probeStream,script *subtitles.Script)(string,string){
 native:=sourceStyleFormat(script)
 if native==""{return "",""}
 for _,format:=range []string{native,"ass"}{
  for _,pr:=range p.SubtitleProfiles{
   if strings.EqualFold(pr.Method,"External")&&strings.EqualFold(pr.Format,format)&&subtitleLanguageMatches(pr,st){return "External",format}
  }
 }
 return "",""
}

// The original Polyfin script parser preserves header, events and footer.
// Its permissive parser skips malformed Dialogue lines; do not promote
// such a partial result. FFmpeg's native muxer writes the canonical
// Events Format and complete lines, even for an empty cut.
func parseExtractedASS(raw []byte)(*subtitles.Script,error){
 if len(raw)==0||len(raw)>subtitleMaxBytes||!utf8.Valid(raw)||bytes.IndexByte(raw,0)>=0||raw[len(raw)-1]!='\n'{return nil,errMediaFormat}
 text:=subtitles.DecodeText(raw)
 count:=0;events,format:=false,false
 for _,line:=range strings.Split(text,"\n"){
  line=strings.TrimSpace(line)
  if strings.HasPrefix(line,"[")&&strings.HasSuffix(line,"]"){events=strings.EqualFold(line,"[Events]");continue}
  if !events{continue}
  if strings.HasPrefix(strings.ToLower(line),"format:"){
   canonical:=strings.ReplaceAll(strings.ToLower(line)," ","")
   if format||canonical!="format:layer,start,end,style,name,marginl,marginr,marginv,effect,text"&&canonical!="format:marked,start,end,style,name,marginl,marginr,marginv,effect,text"{return nil,errMediaFormat}
   format=true
  }
  if strings.HasPrefix(line,"Dialogue:"){
   if !format{return nil,errMediaFormat};count++
   if count>subtitleMaxCues||len(line)>1<<20{return nil,ErrLimit}
  }
 }
 if !format{return nil,errMediaFormat}
 script,e:=subtitles.ParseScript(raw)
 if e!=nil||len(script.Events)!=count||sourceStyleFormat(script)==""{return nil,errMediaFormat}
 for i:=range script.Events{
  event:=&script.Events[i]
  if event.Start<0||event.End<=event.Start||event.End>vodMaxDuration{return nil,errMediaFormat}
  event.Layer=strings.Clone(event.Layer);event.Rest=strings.Clone(event.Rest)
 }
 if scriptRetainedBytes(script)>subtitleMaxBytes{return nil,ErrLimit}
 return script,nil
}
