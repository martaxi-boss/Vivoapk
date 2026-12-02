// Embedded and indexed Matroska/MP4 text/ASS/PGS subtitles, based on Polyfin v0.100.1
// internal/playback/{decide,indexed,streams}.go and
// internal/jellyfin/{playback,subtitletext}.go. MIT, third_party/polyfin/LICENSE.
// No full-file fill, external search or OCR. Selected tracks can be burned in.
package bridge

import (
 "bytes"
 "cmp"
 "context"
 "encoding/binary"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "slices"
 "strconv"
 "strings"
 "sync"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/container"
 "github.com/martaxi-boss/Vivoapk/internal/subtitles"
)
const(
 subtitleRequests=64
 subtitleMaxCues=50000
 subtitleMaxBytes=32<<20
 subtitleReadTime=2*time.Minute
)
type subtitleProfile struct{Format,Method,Language,Container string}
type subtitleOffer struct{
 index int
 codec,method,format,language,title,containerCodec string
 number uint64
 isDefault,forced,hearingImpaired,text bool
 complete bool // recovered whole plain track, already in the grant cache
}
func subtitleCodec(codec string)string{
 switch strings.ToLower(codec){
 case "srt":return "subrip"
 case "vtt":return "webvtt"
 case "hdmv_pgs_subtitle","pgs","sup","pgssub":return "pgssub"
 case "dvd_subtitle","dvdsub","vobsub","idx":return "dvdsub"
 case "dvb_subtitle","dvbsub":return "dvbsub"
 case "dvb_teletext","dvbtxt":return "dvbtxt"
 }
 return strings.ToLower(codec)
}
func textSubtitle(codec string)bool{
 switch subtitleCodec(codec){
 case "subrip","webvtt","ass","ssa","mov_text","text","ttml","cc_dec":return true
 }
 return false
}
func styledSubtitle(codec string)bool{
 return strings.EqualFold(codec,"ass")||strings.EqualFold(codec,"ssa")
}
func textFileFormat(raw string)string{
 switch strings.ToLower(raw){
 case "vtt","webvtt":return "vtt"
 case "srt","subrip":return "srt"
 case "js","json":return "js"
 }
 return ""
}
func subtitleLanguage(st probeStream)string{
 language:=strings.ToLower(strings.TrimSpace(st.Tags.Language))
 if len(language)>64||strings.ContainsAny(language,"\x00\r\n"){return ""}
 return language
}
func subtitleLanguageMatches(p subtitleProfile,st probeStream)bool{
 language:=subtitleLanguage(st);if language==""{language="und"}
 return csvAllows(p.Language,language)
}
// Exact native codec only. Direct Play cannot convert subtitle codecs.
func embeddedSubtitle(p *deviceProfile,st probeStream,ext string)bool{
 if st.Type!="subtitle"||st.Codec==""{return false}
 for _,pr:=range p.SubtitleProfiles{
  if strings.EqualFold(pr.Method,"Embed")&&pr.Format!=""&&subtitleCodec(pr.Format)==subtitleCodec(st.Codec)&&subtitleLanguageMatches(pr,st)&&containerAllows(pr.Container,ext){return true}
 }
 return false
}
func indexedTextFormat(st probeStream)string{
 switch st.Codec{case "subrip","text","mov_text":return "srt";case "webvtt":return "vtt"}
 return ""
}
// Picture and styled tracks are offered externally only in their native
// format. Do not silently flatten ASS or convert plain cues to ASS.
func indexedSubtitleDelivery(p *deviceProfile,st probeStream,transcode bool)(string,string){
 if st.Type!="subtitle"{return "",""}
 native:=subtitleCodec(st.Codec)
 if native=="pgssub"||styledSubtitle(native){
  for _,pr:=range p.SubtitleProfiles{
   if strings.EqualFold(pr.Method,"External")&&subtitleLanguageMatches(pr,st)&&subtitleCodec(pr.Format)==native{
    format:=native;if native=="pgssub"{format="sup"}
    return "External",format
   }
  }
  return "",""
 }
 original:=indexedTextFormat(st);if original==""{return "",""}
 for _,convert:=range []bool{false,true}{
  for _,pr:=range p.SubtitleProfiles{
   if !subtitleLanguageMatches(pr,st){continue}
   format:=textFileFormat(pr.Format)
   method:=""
   switch{
   case strings.EqualFold(pr.Method,"External"):method="External"
   case transcode&&strings.EqualFold(pr.Method,"Hls")&&format=="vtt":method="Hls"
   }
   if method!=""&&format!=""&&(convert||format==original){return method,format}
  }
 }
 return "",""
}
// Encode is the last choice, after Embed/External/Hls. Unlike Polyfin's
// picture-only burn, libass can also render our existing indexed text
// representations. Never advertise codecs we cannot reconstruct.
func indexedBurnFormat(st probeStream,caps videoConversionCaps)string{
 if st.Type!="subtitle"||!caps.h264{return ""}
 if subtitleCodec(st.Codec)=="pgssub"&&caps.pgsBurn{return "sup"}
 if caps.textBurn{
  if styledSubtitle(st.Codec){return "ass"}
  if indexedTextFormat(st)!=""{return "srt"}
 }
 return ""
}
// Polyfin v0.100.1 playback/extracted.go BurnableSubtitle: a selected
// image stream can be decoded in the same FFmpeg input as the video.
// Gate each decoder and the original fps/scale/overlay graph separately
// from the SUP demuxer used for indexed picture files.
func inBandPictureBurn(st probeStream,caps videoConversionCaps)bool{
 if st.Type!="subtitle"||st.Index<0||!caps.h264{return false}
 switch subtitleCodec(st.Codec){
 case "pgssub":return caps.pgsTrackBurn
 case "dvdsub":return caps.dvdTrackBurn
 case "dvbsub":return caps.dvbTrackBurn
 }
 return false
}
func offerOf(st probeStream,method,format string)subtitleOffer{
 title:=strings.ToValidUTF8(strings.TrimSpace(st.Tags.Title),"")
 if len(title)>1024{title=strings.ToValidUTF8(title[:1024],"")}
 return subtitleOffer{index:st.Index,codec:subtitleCodec(st.Codec),method:method,format:format,language:subtitleLanguage(st),title:title,isDefault:st.Disposition.Default==1,forced:st.Disposition.Forced==1,hearingImpaired:st.Disposition.HearingImpaired==1,text:textSubtitle(st.Codec)}
}
// Original streamTracks: refuse the entire mapping on a disagreement
// between TrackEntry order and the actual FFmpeg streams.
func subtitleTrackPairs(a *analysis,tracks []container.Track)map[int]container.Track{
 var kept []container.Track
 for _,track:=range tracks{
  switch track.Type{case 1,2,0x11,0x21:if track.CodecID!=""{kept=append(kept,track)}}
 }
 streams:=slices.Clone(a.Streams)
 slices.SortFunc(streams,func(a,b probeStream)int{return cmp.Compare(a.Index,b.Index)})
 if len(streams)<len(kept){return nil}
 pairs:=make(map[int]container.Track,len(kept))
 for i,track:=range kept{
  st:=streams[i];if st.Index!=i{return nil}
  same:=false
  switch track.Type{
  case 1:same=st.Type=="video"
  case 2:same=st.Type=="audio"
  case 0x11:
   same=st.Type=="subtitle"
   switch track.CodecID{
   case "S_TEXT/UTF8":same=same&&st.Codec=="subrip"
   case "S_TEXT/ASCII":same=same&&st.Codec=="text"
   case "D_WEBVTT/SUBTITLES","D_WEBVTT/CAPTIONS":same=same&&st.Codec=="webvtt"
   case "S_TEXT/ASS","S_TEXT/SSA","S_ASS","S_SSA":same=same&&(st.Codec=="ass"||st.Codec=="ssa")
   case "S_HDMV/PGS":same=same&&st.Codec=="hdmv_pgs_subtitle"
   }
  case 0x21:same=st.Type=="data"
  }
  if !same{return nil}
  pairs[i]=track
 }
 return pairs
}
func indexedTrackMatches(track container.Track,st probeStream)bool{
 if track.Type!=0x11||track.Number==0||!track.Decodable{return false}
 switch track.CodecID{
 case "S_TEXT/UTF8":return st.Codec=="subrip"
 case "S_TEXT/ASCII":return st.Codec=="text"
 case "D_WEBVTT/SUBTITLES","D_WEBVTT/CAPTIONS":return st.Codec=="webvtt"
 case "S_HDMV/PGS":return st.Codec=="hdmv_pgs_subtitle"
 case "S_TEXT/ASS","S_TEXT/SSA","S_ASS","S_SSA":return styledSubtitle(st.Codec)
 }
 return false
}
// The original trackRequests bound counts actual upstream requests,
// including the chunks of the existing verified single-range reader.
type subtitleReader struct{index indexReader;left int}
func(r *subtitleReader) take(n int64)bool{
 if n<0{return false}
 count:=(n+probeRequest-1)/probeRequest
 if count>int64(r.left){return false}
 r.left-=int(count);return true
}
func(r *subtitleReader) ReadAt(ctx context.Context,buf []byte,off int64)(int,error){
 if ctx.Err()!=nil{return 0,ctx.Err()}
 if off<0||off>r.index.size{return 0,ErrOrigin}
 n:=min(int64(len(buf)),r.index.size-off)
 if !r.take(n){return 0,ErrLimit}
 return r.index.ReadAt(ctx,buf,off)
}
func(r *subtitleReader) Fetch(ctx context.Context,off int64,n int)([]byte,error){
 if ctx.Err()!=nil{return nil,ctx.Err()}
 if off<0||off>r.index.size||n<0||int64(n)>r.index.size-off{return nil,ErrOrigin}
 if int64(n)>int64(r.left)*probeRequest{return nil,ErrLimit}
 buf:=make([]byte,n)
 got,e:=r.ReadAt(ctx,buf,off)
 if e!=nil{return nil,e}
 if got!=n{return nil,io.ErrUnexpectedEOF}
 return buf,nil
}
// Only advertise a located indexed subtitle track, or an exact embedded
// match. A failed index cannot invalidate a usable embedded alternative.
func(b *Bridge) prepareSubtitles(parent context.Context,s *session,u *url.URL,ext string,a *analysis,p *deviceProfile,transcode,finite bool,limit int,burnIndex *int)*subtitleSet{
 var offers,candidates []subtitleOffer
 for _,st:=range a.Streams{
  if st.Type!="subtitle"||st.Index<0{continue}
  if !transcode&&embeddedSubtitle(p,st,ext){offers=append(offers,offerOf(st,"Embed",""));continue}
  if finite&&a.fileSize>0&&(ext=="mkv"||ext=="webm"||((ext=="mp4"||ext=="mov")&&mp4SubtitleID(st)!=0)){
   method,format:=indexedSubtitleDelivery(p,st,transcode)
   if method==""&&styledSubtitle(st.Codec){
    // ffprobe labels native SSA as ass. Try an SSA-only external
    // profile, but require the actual dialect in CodecPrivate below.
    for _,pr:=range p.SubtitleProfiles{
     if strings.EqualFold(pr.Method,"External")&&strings.EqualFold(pr.Format,"ssa")&&subtitleLanguageMatches(pr,st){method,format="External","ssa";break}
    }
   }
   if method!=""{
    candidates=append(candidates,offerOf(st,method,format))
   }else if transcode&&selectedSubtitleIndex(burnIndex)==st.Index{
    if format:=indexedBurnFormat(st,b.media.videoCaps);format!=""{candidates=append(candidates,offerOf(st,"Encode",format))}
   }
  }
 }
 if len(candidates)>0{offers=append(offers,b.locateSubtitles(parent,s,u,ext,a,candidates,limit)...)}
 // Prefer all verified indexed offers. If the selected bitmap stream
 // has none, burn it directly from the authorized input, without a
 // subtitle fetch or cache. This is not a full-track External offer.
 selected:=selectedSubtitleIndex(burnIndex)
 if transcode&&finite&&a.fileSize>0&&vodFileExtension(ext)&&selected>=0&&!slices.ContainsFunc(offers,func(o subtitleOffer)bool{return o.index==selected}){
  for _,st:=range a.Streams{
   if st.Index==selected&&inBandPictureBurn(st,b.media.videoCaps){offers=append(offers,offerOf(st,"Encode","inband"));break}
  }
 }
 // The original Polyfin can extract unlocated text as HLS WebVTT
 // while remuxing. Keep indexed delivery ahead of that fallback.
 // This path uses only MKV with a verified video seek index.
 // Whole-track promotion is separate and requires complete coverage.
 if transcode&&finite&&ext=="mkv"&&a.fileSize>0&&parent.Err()==nil&&s.ctx.Err()==nil{
  for _,st:=range a.Streams{
   if st.Type!="subtitle"||st.Index<0||b.media.videoCaps.extractText&extractTextBit(st.Codec)==0||slices.ContainsFunc(offers,func(o subtitleOffer)bool{return o.index==st.Index}){continue}
   for _,pr:=range p.SubtitleProfiles{
    if strings.EqualFold(pr.Method,"Hls")&&textFileFormat(pr.Format)=="vtt"&&subtitleLanguageMatches(pr,st){
     offers=append(offers,offerOf(st,"Hls","extracted"));break
    }
   }
  }
 }
 if len(offers)==0{return nil}
 slices.SortFunc(offers,func(a,b subtitleOffer)int{return cmp.Compare(a.index,b.index)})
 return &subtitleSet{offers:offers,cache:map[int]subtitleData{},gate:make(chan struct{},1)}
}
func(b *Bridge) locateSubtitles(parent context.Context,s *session,u *url.URL,ext string,a *analysis,candidates []subtitleOffer,limit int)[]subtitleOffer{
 ctx,cancel:=context.WithTimeout(parent,12*time.Second);defer cancel()
 stop:=context.AfterFunc(s.ctx,cancel);defer stop()
 select{case b.media.probeGate<-struct{}{}:defer func(){<-b.media.probeGate}();case <-ctx.Done():return nil}
 release,e:=b.media.acquire(ctx,s,nil,limit);if e!=nil{return nil};defer release()
 reader:=&subtitleReader{index:indexReader{b.sourceFor(s),u,a.fileSize},left:subtitleRequests}
 if ext=="mp4"||ext=="mov"{return locateMP4Subtitles(ctx,reader,a,candidates)}
 m,e:=container.OpenMatroska(ctx,reader,a.fileSize);if e!=nil{return nil}
 pairs:=subtitleTrackPairs(a,m.Tracks());if len(pairs)==0{return nil}
 locations,e:=m.SubtitleLocations(ctx);if e!=nil{return nil}
 var result []subtitleOffer
 for _,offer:=range candidates{
  track,ok:=pairs[offer.index];if !ok{continue}
  var stream probeStream
  for _,st:=range a.Streams{if st.Index==offer.index{stream=st;break}}
  if !indexedTrackMatches(track,stream)||locations[track.Number]<=0||locations[track.Number]>subtitleMaxCues{continue}
  if styledSubtitle(offer.codec){
   if len(track.CodecPrivate)==0{continue}
   if offer.method=="External"&&offer.format=="ssa"{
    script,e:=subtitles.ParseScript(track.CodecPrivate)
    if e!=nil||sourceStyleFormat(script)!="ssa"{continue}
   }
  }
  needed,e:=m.SingleRangeRequests(ctx,track.Number,func(_, _ int64)bool{return false})
  if e!=nil||needed<=0||needed>reader.left{continue}
  offer.number=track.Number;offer.containerCodec=track.CodecID
  result=append(result,offer)
 }
 return result
}
// The ffprobe ID is a hex/decimal tkhd identifier, not the stream index.
func mp4SubtitleID(st probeStream)uint32{
 if st.Type!="subtitle"||st.Codec!="mov_text"||(st.CodecTag!="tx3g"&&st.CodecTag!="text"){return 0}
 id,e:=strconv.ParseUint(st.TrackID,0,32);if e!=nil{return 0}
 return uint32(id)
}
func locateMP4Subtitles(ctx context.Context,reader *subtitleReader,a *analysis,candidates []subtitleOffer)[]subtitleOffer{
 var result []subtitleOffer
 for _,offer:=range candidates{
  if ctx.Err()!=nil||reader.left<=0{break}
  var id uint32
  for _,st:=range a.Streams{if st.Index==offer.index{id=mp4SubtitleID(st);break}}
  if id==0{continue}
  index,e:=container.OpenMP4TextTrack(ctx,reader,a.fileSize,id,subtitleMaxCues,vodMaxDuration)
  if e!=nil||index.Requests()<=0||index.Requests()>reader.left{continue}
  offer.number=uint64(id);offer.containerCodec="tx3g"
  result=append(result,offer)
 }
 return result
}
func selectedSubtitleIndex(index *int)int{if index!=nil&&*index>=0{return *index};return -1}
func subtitleSelected(s *subtitleSet,index *int)bool{
 if selectedSubtitleIndex(index)<0{return true}
 if s==nil{return false}
 _,ok:=s.offer(*index);return ok
}
// Match the located container codec as well as the intended representation.
func(o subtitleOffer) burnFormat()string{
 if o.method!="Encode"{return ""}
 if o.complete&&o.number==0&&o.text{
  if o.format=="srt"&&plainExtractable(o.codec){return "srt"}
  if o.format=="ass"&&styledSubtitle(o.codec){return "ass"}
 }
 if o.format=="inband"&&o.number==0&&o.containerCodec==""&&o.index>=0&&!o.text{
  switch o.codec{case "pgssub","dvdsub","dvbsub":return "inband"}
  return ""
 }
 switch o.containerCodec{
 case "S_HDMV/PGS":
  if o.codec=="pgssub"&&o.format=="sup"{return "sup"}
 case "S_TEXT/ASS","S_TEXT/SSA","S_ASS","S_SSA":
  if styledSubtitle(o.codec)&&o.format=="ass"{return "ass"}
 case "tx3g":
  if o.codec=="mov_text"&&o.format=="srt"{return "srt"}
 case "S_TEXT/UTF8":
  if o.codec=="subrip"&&o.format=="srt"{return "srt"}
 case "S_TEXT/ASCII":
  if o.codec=="text"&&o.format=="srt"{return "srt"}
 case "D_WEBVTT/SUBTITLES","D_WEBVTT/CAPTIONS":
  if o.codec=="webvtt"&&o.format=="srt"{return "srt"}
 }
 return ""
}
func(s *subtitleSet) burnOffer(index *int)(subtitleOffer,bool){
 if s==nil||selectedSubtitleIndex(index)<0{return subtitleOffer{},false}
 o,ok:=s.offer(*index)
 return o,ok&&o.burnFormat()!=""
}

// Immutable per-grant subtitle data. Serialize cache misses without a lock over
// source I/O; Stop closes the cache and releases its retained bytes.
type subtitleSet struct{
 offers []subtitleOffer
 // Set before the grant is issued; immutable thereafter.
 shown int
 variant hlsVariant
 mu sync.Mutex
 cache map[int]subtitleData
 cachedBytes int64
 closed bool
 gate chan struct{}
}
func(s *subtitleSet) cost()int64{
 size:=int64(224+cap(s.offers)*256)
 for _,o:=range s.offers{size+=int64(len(o.codec)+len(o.method)+len(o.format)+len(o.language)+len(o.title)+len(o.containerCodec))}
 return size
}
func(s *subtitleSet) offer(index int)(subtitleOffer,bool){
 for _,o:=range s.offers{if o.index==index{return o,true}}
 return subtitleOffer{},false
}
func(s *subtitleSet) close(budget *resourceBudget){
 s.mu.Lock();defer s.mu.Unlock()
 if s.closed{return}
 s.closed=true
 budget.release(s.cost()+s.cachedBytes)
 s.cache=nil;s.cachedBytes=0
}
func(s *subtitleSet) cached(index int)(subtitleData,bool,error){
 s.mu.Lock();defer s.mu.Unlock()
 if s.closed{return subtitleData{},false,ErrDenied}
 data,ok:=s.cache[index];return data,ok,nil
}
func(s *subtitleSet) load(ctx context.Context,b *Bridge,g *playGrant,o subtitleOffer,limit int)(subtitleData,error){
 if o.extracted(){
  if g.meta.vod==nil||g.meta.vod.extraction==nil{return subtitleData{},errNotFound}
  return g.meta.vod.extraction.wholeTrack(o.index)
 }
 if data,ok,e:=s.cached(o.index);ok||e!=nil{return data,e}
 if o.complete{return subtitleData{},errNotFound}
 select{case s.gate<-struct{}{}:defer func(){<-s.gate}();case <-ctx.Done():return subtitleData{},ctx.Err()}
 if data,ok,e:=s.cached(o.index);ok||e!=nil{return data,e}
 if !b.budget.reserve(remuxBudget){return subtitleData{},ErrLimit}
 defer b.budget.release(remuxBudget)
 data,e:=b.readIndexedSubtitles(ctx,g,o,limit);if e!=nil{return subtitleData{},e}
 cost:=subtitleDataCost(data)
 if cost>subtitleMaxBytes{return subtitleData{},ErrLimit}
 s.mu.Lock();defer s.mu.Unlock()
 if s.closed||ctx.Err()!=nil||g.ctx.Err()!=nil{return subtitleData{},ErrDenied}
 if !b.budget.reserve(cost){return subtitleData{},ErrLimit}
 s.cache[o.index]=data;s.cachedBytes+=cost
 return data,nil
}
// Exactly one representation is retained: plain cues, styled script, or SUP.
type subtitleData struct{cues []subtitleCue;sup []byte;script *subtitles.Script}
type subtitleCue struct{start,end time.Duration;text string}
func subtitleDataCost(data subtitleData)int64{
 cost:=int64(96+cap(data.cues)*48+cap(data.sup))
 for _,cue:=range data.cues{cost+=int64(len(cue.text))}
 if data.script!=nil{cost+=scriptRetainedBytes(data.script)}
 return cost
}
func(b *Bridge) readIndexedSubtitles(ctx context.Context,g *playGrant,o subtitleOffer,limit int)(subtitleData,error){
 if (o.method!="External"&&o.method!="Hls"&&o.burnFormat()=="")||o.number==0||g.meta.size<=0{return subtitleData{},errMediaFormat}
 select{case b.media.probeGate<-struct{}{}:defer func(){<-b.media.probeGate}();case <-ctx.Done():return subtitleData{},ctx.Err()}
 release,e:=b.media.acquire(ctx,g.owner,g,limit);if e!=nil{return subtitleData{},e};defer release()
 reader:=&subtitleReader{index:indexReader{b.sourceFor(g.owner),g.source,g.meta.size},left:subtitleRequests}
 if o.containerCodec=="tx3g"{
  if o.codec!="mov_text"||o.number>uint64(^uint32(0)){return subtitleData{},errMediaFormat}
  index,e:=container.OpenMP4TextTrack(ctx,reader,g.meta.size,uint32(o.number),subtitleMaxCues,vodMaxDuration);if e!=nil{return subtitleData{},e}
  if index.Requests()>reader.left{return subtitleData{},ErrLimit}
  blocks,e:=index.Blocks(ctx,reader);if e!=nil{return subtitleData{},e}
  cues,e:=blockSubtitleCues(blocks,"tx3g");return subtitleData{cues:cues},e
 }
 m,e:=container.OpenMatroska(ctx,reader,g.meta.size);if e!=nil{return subtitleData{},e}
 var sourceTrack container.Track
 for _,track:=range m.Tracks(){if track.Number==o.number&&track.Type==0x11&&track.Decodable&&track.CodecID==o.containerCodec{sourceTrack=track;break}}
 if sourceTrack.Number==0{return subtitleData{},errMediaFormat}
 blocks,e:=m.SubtitleBlocks(ctx,reader,o.number);if e!=nil{return subtitleData{},e}
 if o.containerCodec=="S_HDMV/PGS"{
  data,e:=supSubtitleFile(blocks);return subtitleData{sup:data},e
 }
 if styledSubtitle(o.codec){
  script,e:=assSubtitleScript(sourceTrack.CodecPrivate,blocks);return subtitleData{script:script},e
 }
 cues,e:=blockSubtitleCues(blocks,o.containerCodec);return subtitleData{cues:cues},e
}
// The original MatroskaScript keeps styles, header/footer, layer and ReadOrder.
// Apply the bridge's existing cue, timing and retention bounds to that parser.
func assSubtitleScript(private []byte,blocks []container.Block)(*subtitles.Script,error){
 if len(private)==0||len(blocks)==0{return nil,errMediaFormat}
 if len(blocks)>subtitleMaxCues||len(private)>subtitleMaxBytes{return nil,ErrLimit}
 size:=int64(len(private))
 events:=make([]subtitles.MatroskaEvent,0,len(blocks))
 for _,block:=range blocks{
  if block.Start<0||block.Start>vodMaxDuration||block.Duration<=0||block.Duration>vodMaxDuration-block.Start{return nil,errMediaFormat}
  size+=int64(len(block.Data))+48
  if size>subtitleMaxBytes{return nil,ErrLimit}
  events=append(events,subtitles.MatroskaEvent{Start:block.Start,Duration:block.Duration,Data:block.Data})
 }
 script,e:=subtitles.MatroskaScript(private,events);if e!=nil{return nil,e}
 // Do not offer a partially reconstructed subtitle track.
 if len(script.Events)!=len(blocks)||bytes.IndexByte(script.Header,0)>=0||bytes.IndexByte(script.Footer,0)>=0{return nil,errMediaFormat}
 for i:=range script.Events{
  event:=&script.Events[i]
  if strings.ContainsRune(event.Layer,0)||strings.ContainsRune(event.Rest,0){return nil,errMediaFormat}
  // Do not retain the backing string containing unneeded ReadOrder data.
  event.Layer=strings.Clone(event.Layer);event.Rest=strings.Clone(event.Rest)
 }
 if scriptRetainedBytes(script)>subtitleMaxBytes-96{return nil,ErrLimit}
 return script,nil
}
func scriptRetainedBytes(script *subtitles.Script)int64{
 size:=int64(128+cap(script.Header)+cap(script.Footer)+cap(script.Events)*48)
 for _,event:=range script.Events{size+=int64(len(event.Layer)+len(event.Rest))}
 return size
}
// Polyfin v0.100.1 internal/playback/indexed.go supFile (MIT).
// Preserve display-set bytes and the original 90 kHz presentation clock.
// Unlike the reference's partial-block handling, reject malformed or
// oversized input before allocating or serving a truncated SUP file.
func supSubtitleFile(blocks []container.Block)([]byte,error){
 if len(blocks)==0{return nil,errMediaFormat}
 if len(blocks)>subtitleMaxCues{return nil,ErrLimit}
 segments:=func(data []byte,each func([]byte)error)error{
  if len(data)==0{return errMediaFormat}
  for len(data)>0{
   if len(data)<3{return errMediaFormat}
   n:=3+int(binary.BigEndian.Uint16(data[1:3]))
   if n>len(data){return errMediaFormat}
   if e:=each(data[:n]);e!=nil{return e}
   data=data[n:]
  }
  return nil
 }
 size:=0
 for _,block:=range blocks{
  if block.Start<0||block.Start>vodMaxDuration{return nil,errMediaFormat}
  if e:=segments(block.Data,func(segment []byte)error{
   if len(segment)+10>subtitleMaxBytes-96-size{return ErrLimit}
   size+=10+len(segment);return nil
  });e!=nil{return nil,e}
 }
 file:=make([]byte,0,size)
 for _,block:=range blocks{
  ticks:=uint32(block.Start.Microseconds()*9/100)
  if e:=segments(block.Data,func(segment []byte)error{
   file=append(file,'P','G')
   file=binary.BigEndian.AppendUint32(file,ticks)
   file=binary.BigEndian.AppendUint32(file,ticks)
   file=append(file,segment...)
   return nil
  });e!=nil{return nil,e}
 }
 return file,nil
}
// Original blockCues and cueText, preserving source presentation times.
func blockSubtitleCues(blocks []container.Block,codec string)([]subtitleCue,error){
 if len(blocks)>subtitleMaxCues{return nil,ErrLimit}
 cues:=make([]subtitleCue,0,len(blocks));var size int64
 for i,block:=range blocks{
  if block.Start<0||block.Start>vodMaxDuration||block.Duration>vodMaxDuration-block.Start{return nil,errMediaFormat}
  data:=block.Data
  if codec=="D_WEBVTT/SUBTITLES"||codec=="D_WEBVTT/CAPTIONS"{
   for range 2{_,rest,ok:=bytes.Cut(data,[]byte("\n"));if !ok{return nil,errMediaFormat};data=rest}
  }
  text:=strings.TrimRight(strings.ReplaceAll(strings.ToValidUTF8(string(data),"\uFFFD"),"\r\n","\n"),"\n")
  if strings.ContainsRune(text,0){return nil,errMediaFormat}
  if strings.TrimSpace(text)==""{continue}
  end:=block.Start+block.Duration
  if block.Duration<=0&&i+1<len(blocks){end=blocks[i+1].Start}
  if end<=block.Start||end>vodMaxDuration{return nil,errMediaFormat}
  size+=int64(len(text))+48
  if size>subtitleMaxBytes{return nil,ErrLimit}
  cues=append(cues,subtitleCue{block.Start,end,text})
 }
 return cues,nil
}
// Polyfin subtitles.From, WebVTT, SubRip, TrackEvents contracts.
func subtitleTimestamp(d time.Duration,separator byte)string{
 ms:=d.Milliseconds()
 return fmt.Sprintf("%02d:%02d:%02d%c%03d",ms/3600000,ms/60000%60,ms/1000%60,separator,ms%1000)
}
func subtitleContentType(format string)string{
 switch format{case "vtt":return "text/vtt; charset=utf-8";case "srt":return "application/x-subrip";case "js":return "application/json";case "ass","ssa":return "text/x-ssa"}
 return ""
}
func renderSubtitleCues(cues []subtitleCue,format string,start time.Duration,headers ...string)([]byte,error){
 if textFileFormat(format)==""||start<0||start>vodMaxDuration{return nil,errMediaFormat}
 var out bytes.Buffer
 if format=="vtt"{
  out.WriteString("WEBVTT\n")
  for _,header:=range headers{out.WriteString(header);out.WriteByte('\n')}
  out.WriteByte('\n')
 }
 type event struct{Id,Text string;StartPositionTicks,EndPositionTicks int64}
 events:=make([]event,0)
 n:=0
 for _,c:=range cues{
  if c.end<=start{continue}
  from,to:=max(c.start-start,0),c.end-start
  n++
  if format=="js"{
   events=append(events,event{strconv.Itoa(n),c.text,int64(from/100),int64(to/100)})
   continue
  }
  separator:=byte('.')
  if format=="srt"{separator=',';fmt.Fprintf(&out,"%d\n",n)}
  fmt.Fprintf(&out,"%s --> %s\n%s\n\n",subtitleTimestamp(from,separator),subtitleTimestamp(to,separator),c.text)
  if out.Len()>subtitleMaxBytes{return nil,ErrLimit}
 }
 if format=="js"{
  data,e:=json.Marshal(struct{TrackEvents []event}{events})
  if e!=nil{return nil,e};if len(data)>subtitleMaxBytes{return nil,ErrLimit};return data,nil
 }
 return out.Bytes(),nil
}
// Per-segment serialization of the one retained subtitle representation.
// Preserve source times (the encoder uses -copyts); do not retime on seek.
type burnInput struct{format string;data []byte}
func subtitleBurnInput(o subtitleOffer,track subtitleData)(burnInput,error){
 input:=burnInput{format:o.burnFormat()}
 switch input.format{
 case "sup":input.data=track.sup
 case "ass":
  if track.script==nil{return burnInput{},errMediaFormat}
  input.data=track.script.Bytes()
 case "srt":
  var e error
  input.data,e=renderSubtitleCues(track.cues,"srt",0);if e!=nil{return burnInput{},e}
 default:return burnInput{},errMediaFormat
 }
 if len(input.data)==0{return burnInput{},errMediaFormat}
 if len(input.data)>subtitleMaxBytes{return burnInput{},ErrLimit}
 return input,nil
}
func subtitleDisplayTitle(o subtitleOffer)string{
 title:=o.title
 for _,part:=range []string{o.language,strings.ToUpper(o.codec)}{
  if part!=""&&!strings.Contains(strings.ToLower(title),strings.ToLower(part)){if title!=""{title+=" - "};title+=part}
 }
 return title
}
func appendSubtitleDTOs(streams []map[string]any,g *playGrant)[]map[string]any{
 if g.meta.subtitles==nil{return streams}
 for _,o:=range g.meta.subtitles.offers{
  title:=subtitleDisplayTitle(o)
  dto:=map[string]any{"Index":o.index,"Type":"Subtitle","Codec":o.codec,"Language":o.language,"Title":o.title,"DisplayTitle":title,"IsDefault":o.isDefault,"IsForced":o.forced,"IsHearingImpaired":o.hearingImpaired,"IsTextSubtitleStream":o.text,"IsExternal":false,"DeliveryMethod":o.method,"SupportsExternalStream":o.method=="External"||o.method=="Hls"}
  if o.method=="External"{
   dto["DeliveryUrl"]=fmt.Sprintf("/Videos/%s/%s/Subtitles/%d/0/Stream.%s?PlaySessionId=%s",g.item,g.item,o.index,o.format,g.id)
   dto["IsExternalUrl"]=false
  }
  streams=append(streams,dto)
 }
 return streams
}

func(b *Bridge) subtitleStream(w http.ResponseWriter,r *http.Request,parts []string){
 item:=strings.ToLower(parts[1])
 if len(item)!=32||!strings.EqualFold(parts[2],item){w.WriteHeader(404);return}
 index,e:=strconv.Atoi(parts[4]);if e!=nil||index<0||strconv.Itoa(index)!=parts[4]{w.WriteHeader(404);return}
 var start time.Duration
 if len(parts)==7{
  ticks,e:=strconv.ParseInt(parts[5],10,64)
  if e!=nil||ticks<0||ticks>int64(vodMaxDuration/100){w.WriteHeader(404);return}
  start=time.Duration(ticks)*100
 }
 name,raw,ok:=strings.Cut(strings.ToLower(parts[len(parts)-1]),".")
 format:=textFileFormat(raw)
 if subtitleCodec(raw)=="pgssub"{format="sup"}
 if styledSubtitle(raw){format=raw}
 if !ok||name!="stream"||format==""{w.WriteHeader(404);return}
 if format!="sup"&&r.Header.Get("Range")!=""{w.WriteHeader(416);return}
 id,present,e:=singleParam(r,"PlaySessionId")
 if e!=nil||present&&len(id)!=64{w.WriteHeader(401);return}
 var owner *session
 if readCredentials(r).Token!=""{owner,e=b.lookup(r);if e!=nil{failure(w,e);return}}
 g:=b.media.get(id,item,owner,b.now())
 if g==nil{w.WriteHeader(401);return}
 s,e:=b.validateSession(r.Context(),g.owner);if e!=nil{failure(w,e);return}
 if uid:=query(r,"UserId");uid!=""&&!strings.EqualFold(uid,s.uid){w.WriteHeader(403);return}
 if g.meta.subtitles==nil{w.WriteHeader(404);return}
 o,ok:=g.meta.subtitles.offer(index);if !ok||(o.method!="External"&&o.method!="Hls"){w.WriteHeader(404);return}
 // Native formats stay native: no lossy text/picture/style reinterpretation.
 if (format=="sup")!=(o.codec=="pgssub")||styledSubtitle(format)!=styledSubtitle(o.codec)||(format=="sup"||styledSubtitle(format))&&o.method!="External"&&!o.extracted(){w.WriteHeader(404);return}
 // Do not advertise a whole external file (including via HEAD) until
 // every source interval has actually been covered.
 if o.extracted(){
  if g.meta.vod==nil||g.meta.vod.extraction==nil{w.WriteHeader(404);return}
  if _,e:=g.meta.vod.extraction.wholeTrack(o.index);e!=nil{subtitleReadFailure(w,g,e);return}
 }
 s.mu.Lock();limit:=s.auth.connections;s.mu.Unlock()
 if limit<=0{w.WriteHeader(429);return}
 if r.Method=="HEAD"&&format!="sup"{sandbox(w);w.Header().Set("Content-Type",subtitleContentType(format));w.WriteHeader(200);return}
 ctx,cancel:=mediaContext(r.Context(),g);defer cancel()
 ctx,timeout:=context.WithTimeout(ctx,subtitleReadTime);defer timeout()
 _=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(subtitleReadTime+time.Second))
 track,e:=g.meta.subtitles.load(ctx,b,g,o,limit)
 if e!=nil{subtitleReadFailure(w,g,e);return}
 if format=="sup"{
  if ctx.Err()!=nil{if g.ctx.Err()!=nil{w.WriteHeader(401)};return}
  // Jellyfin/Polyfin serve unshifted picture files with byte ranges.
  // ServeContent uses only the authorized, bounded, in-memory track.
  sandbox(w);w.Header().Set("Content-Type","application/octet-stream")
  http.ServeContent(w,r,"",time.Time{},bytes.NewReader(track.sup));return
 }
 if !b.budget.reserve(remuxBudget){w.WriteHeader(503);return}
 defer b.budget.release(remuxBudget)
 var data []byte
 if styledSubtitle(format){
  if track.script==nil{w.WriteHeader(502);return}
  data=track.script.From(start).Bytes()
  if len(data)>subtitleMaxBytes{w.WriteHeader(502);return}
 }else{
  data,e=renderSubtitleCues(track.cues,format,start);if e!=nil{w.WriteHeader(502);return}
 }
 if ctx.Err()!=nil{if g.ctx.Err()!=nil{w.WriteHeader(401)};return}
 sandbox(w);w.Header().Set("Content-Type",subtitleContentType(format));w.Header().Set("Content-Length",strconv.Itoa(len(data)))
 w.WriteHeader(200);_,_=w.Write(data)
}

func subtitleReadFailure(w http.ResponseWriter,g *playGrant,e error){
 switch{case g.ctx.Err()!=nil||errors.Is(e,ErrDenied)||errors.Is(e,errMediaGrant):w.WriteHeader(401)
 case errors.Is(e,errMediaLimit):w.WriteHeader(429)
 case errors.Is(e,ErrLimit):w.WriteHeader(503)
 case errors.Is(e,errNotFound):w.WriteHeader(404)
 default:w.WriteHeader(502)}
}
