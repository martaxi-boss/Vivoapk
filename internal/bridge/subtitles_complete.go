// Whole-track promotion follows Polyfin v0.100.1 playback/extracted.go:
// an external text file requires coverage of the entire version. Unlike
// its persistent DB and source fill, keep only the current grant's text
// and allow re-negotiation within that verified playback generation.
package bridge

import(
 "cmp"
 "net/url"
 "slices"
 "time"
)

// WebVTT conversion does not preserve ASS/SSA styles. Do not promote
// that flattened representation to an advertised native styled track.
func plainExtractable(codec string)bool{
 return extractTextBit(codec)!=0&&!styledSubtitle(codec)
}
func(s *subtitleSet) extractedPlainIndices()[]int{
 if s==nil{return nil}
 var result []int
 for _,o:=range s.offers{if o.extracted()&&plainExtractable(o.codec){result=append(result,o.index)}}
 return result
}

// The segment index defines non-overlapping source intervals. Keep cues
// that START in the interval (not all overlapping cues), so independent
// remuxes and out-of-order requests cannot duplicate a long subtitle.
// A missing interval is never treated as an empty one.
type wholeTextCoverage struct{
 indices []int
 covered []bool
 count int
 tracks map[int][]subtitleCue
 bytes int64
 baseCost int64 // immutable through close; charged by vodPlan.cost()
 disabled bool
}
func newWholeTextCoverage(indices []int,segments int)wholeTextCoverage{
 return wholeTextCoverage{
  indices:slices.Clone(indices),covered:make([]bool,segments),
  tracks:make(map[int][]subtitleCue,len(indices)),
  baseCost:int64(segments+len(indices)*136),
 }
}
func(w *wholeTextCoverage) drop(budget *resourceBudget){
 if w.bytes>0{budget.release(w.bytes)}
 w.bytes=0;w.count=0;w.covered=nil;w.tracks=nil;w.disabled=true
}
func(w *wholeTextCoverage) add(n int,from,to time.Duration,tracks map[int][]subtitleCue,available int64,budget *resourceBudget){
 if w.disabled||len(w.indices)==0||n<0||n>=len(w.covered)||w.covered[n]{return}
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
 w.covered[n]=true;w.count++
 if w.count==len(w.covered){
  for _,index:=range w.indices{
   // No writer changes these slices once coverage is complete.
   slices.SortStableFunc(w.tracks[index],func(a,b subtitleCue)int{return cmp.Or(cmp.Compare(a.start,b.start),cmp.Compare(a.end,b.end),cmp.Compare(a.text,b.text))})
  }
 }
}
func(w *wholeTextCoverage) track(index int)(subtitleData,error){
 if w.disabled||len(w.covered)==0||w.count!=len(w.covered){return subtitleData{},errNotFound}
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
  o,ok:=g.meta.subtitles.offer(index);if !ok||!plainExtractable(o.codec){continue}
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
// fallback or absent offer with a completed plain text track, then use
// the existing External/Hls/libass paths. The new grant owns its cache
// reservation before admission retires the old grant.
func(b *Bridge) promoteCompleteSubtitles(owner *session,item string,u *url.URL,a *analysis,p *deviceProfile,s *subtitleSet,transcode bool,burnIndex *int)*subtitleSet{
 if a.generation==nil||owner.ctx.Err()!=nil{return s}
 for _,st:=range a.Streams{
  if st.Type!="subtitle"||st.Index<0||!plainExtractable(st.Codec){continue}
  at:=-1
  if s!=nil{
   at=slices.IndexFunc(s.offers,func(o subtitleOffer)bool{return o.index==st.Index})
   if at>=0&&!s.offers[at].extracted(){continue}
  }
  method,format:=indexedSubtitleDelivery(p,st,transcode)
  if method==""&&transcode&&selectedSubtitleIndex(burnIndex)==st.Index&&indexedBurnFormat(st,b.media.videoCaps)=="srt"{method,format="Encode","srt"}
  if method==""{continue}
  data,ok:=b.media.completedText(owner,item,u,a,st.Index,b.now())
  if !ok||method=="Encode"&&len(data.cues)==0{continue}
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
