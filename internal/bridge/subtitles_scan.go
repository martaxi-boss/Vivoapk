package bridge

import(
 "cmp"
 "context"
 "net/url"
 "slices"
 "strings"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/container"
)

// First access with an explicit text subtitle selection. Try only after
// indexed negotiation and same-grant complete HLS promotion. The
// original Polyfin defers expensive fills; VivoAPK has no source cache.
// This synchronous, bounded selective header scan must finish before
// advertising External/Encode; never return a truncated track.
func(b *Bridge) scanSelectedText(parent context.Context,owner *session,u *url.URL,ext string,a *analysis,p *deviceProfile,s *subtitleSet,transcode bool,limit int,selected,burnIndex *int)*subtitleSet{
 index:=selectedSubtitleIndex(selected)
 if index<0||a==nil||a.fileSize<=0||(ext!="mkv"&&ext!="webm")||parent.Err()!=nil||owner.ctx.Err()!=nil{return s}
 if s!=nil{if _,ok:=s.offer(index);ok{return s}}
 var st probeStream
 for _,candidate:=range a.Streams{if candidate.Index==index&&candidate.Type=="subtitle"{st=candidate;break}}
 if st.Type!="subtitle"||extractTextBit(st.Codec)==0{return s}
 method,format:=indexedSubtitleDelivery(p,st,transcode)
 // ffprobe calls both native dialects "ass". An SSA-only profile
 // requires inspection of the script, rather than a codec guess.
 styledExternal:=false
 if styledSubtitle(st.Codec){
  for _,pr:=range p.SubtitleProfiles{
   if strings.EqualFold(pr.Method,"External")&&styledSubtitle(pr.Format)&&subtitleLanguageMatches(pr,st){styledExternal=true;break}
  }
 }
 canBurn:=transcode&&selectedSubtitleIndex(burnIndex)==index&&indexedBurnFormat(st,b.media.videoCaps)!=""
 if method!="External"&&!styledExternal&&!canBurn{return s}
 if method=="Hls"{return s} // existing on-demand rendition path
 ctx,cancel:=context.WithTimeout(parent,12*time.Second);defer cancel()
 stop:=context.AfterFunc(owner.ctx,cancel);defer stop()
 select{case b.media.probeGate<-struct{}{}:defer func(){<-b.media.probeGate}();case <-ctx.Done():return s}
 release,e:=b.media.acquire(ctx,owner,nil,limit);if e!=nil{return s};defer release()
 if !b.budget.reserve(2*remuxBudget){return s}
 defer b.budget.release(2*remuxBudget)
 reader:=&subtitleReader{index:indexReader{b.sourceFor(owner),u,a.fileSize},left:subtitleRequests}
 m,e:=container.OpenMatroska(ctx,reader,a.fileSize);if e!=nil{return s}
 track,ok:=subtitleTrackPairs(a,m.Tracks())[index]
 if !ok||!indexedTrackMatches(track,st){return s}
 blocks,e:=m.ScanSubtitleBlocks(ctx,reader,track.Number,subtitleMaxCues)
 if e!=nil{return s}
 var data subtitleData
 if styledSubtitle(st.Codec){
  data.script,e=assSubtitleScript(track.CodecPrivate,blocks)
  if e!=nil||data.script==nil{return s}
  method,format=completedStyledDelivery(p,st,data.script)
 }else{
  data.cues,e=blockSubtitleCues(blocks,track.CodecID)
  if e!=nil||len(data.cues)==0{return s}
 }
 if method!="External"{
  if !canBurn{return s}
  format=indexedBurnFormat(st,b.media.videoCaps)
  if format!="ass"&&format!="srt"{return s}
  method="Encode"
 }
 cost:=subtitleDataCost(data)
 if ctx.Err()!=nil||owner.ctx.Err()!=nil||cost>subtitleMaxBytes||s!=nil&&cost>subtitleMaxBytes-s.cachedBytes{return s}
 if s==nil{s=&subtitleSet{cache:map[int]subtitleData{},gate:make(chan struct{},1)}}
 o:=offerOf(st,method,format);o.complete=true
 s.offers=append(s.offers,o)
 slices.SortFunc(s.offers,func(a,b subtitleOffer)int{return cmp.Compare(a.index,b.index)})
 s.cache[index]=data;s.cachedBytes+=cost
 return s
}
