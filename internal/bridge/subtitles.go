// Embedded and indexed text subtitle delivery, based on Polyfin v0.100.1
// internal/playback/{decide,indexed,streams}.go and
// internal/jellyfin/{playback,subtitletext}.go. MIT, third_party/polyfin/LICENSE.
// No full-file fill, external search, OCR or burn-in.
package bridge

import (
 "bytes"
 "cmp"
 "context"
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
 switch st.Codec{case "subrip","text":return "srt";case "webvtt":return "vtt"}
 return ""
}
// Styled ASS stays embedded, not converted to plain text.
func indexedSubtitleDelivery(p *deviceProfile,st probeStream,transcode bool)(string,string){
 original:=indexedTextFormat(st);if original==""||st.Type!="subtitle"{return "",""}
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
// Only advertise a located indexed text track, or an exact embedded
// match. A failed index cannot invalidate a usable embedded alternative.
func(b *Bridge) prepareSubtitles(parent context.Context,s *session,u *url.URL,ext string,a *analysis,p *deviceProfile,transcode,finite bool,limit int)*subtitleSet{
 var offers,candidates []subtitleOffer
 for _,st:=range a.Streams{
  if st.Type!="subtitle"||st.Index<0{continue}
  if !transcode&&embeddedSubtitle(p,st,ext){offers=append(offers,offerOf(st,"Embed",""));continue}
  if finite&&a.fileSize>0&&(ext=="mkv"||ext=="webm"){
   if method,format:=indexedSubtitleDelivery(p,st,transcode);method!=""{candidates=append(candidates,offerOf(st,method,format))}
  }
 }
 if len(candidates)>0{offers=append(offers,b.locateSubtitles(parent,s,u,a,candidates,limit)...)}
 if len(offers)==0{return nil}
 slices.SortFunc(offers,func(a,b subtitleOffer)int{return cmp.Compare(a.index,b.index)})
 return &subtitleSet{offers:offers,cache:map[int][]subtitleCue{},gate:make(chan struct{},1)}
}
func(b *Bridge) locateSubtitles(parent context.Context,s *session,u *url.URL,a *analysis,candidates []subtitleOffer,limit int)[]subtitleOffer{
 ctx,cancel:=context.WithTimeout(parent,12*time.Second);defer cancel()
 stop:=context.AfterFunc(s.ctx,cancel);defer stop()
 select{case b.media.probeGate<-struct{}{}:defer func(){<-b.media.probeGate}();case <-ctx.Done():return nil}
 release,e:=b.media.acquire(ctx,s,nil,limit);if e!=nil{return nil};defer release()
 reader:=&subtitleReader{index:indexReader{b.provider,u,a.fileSize},left:subtitleRequests}
 m,e:=container.OpenMatroska(ctx,reader,a.fileSize);if e!=nil{return nil}
 pairs:=subtitleTrackPairs(a,m.Tracks());if len(pairs)==0{return nil}
 locations,e:=m.SubtitleLocations(ctx);if e!=nil{return nil}
 var result []subtitleOffer
 for _,offer:=range candidates{
  track,ok:=pairs[offer.index];if !ok{continue}
  var stream probeStream
  for _,st:=range a.Streams{if st.Index==offer.index{stream=st;break}}
  if !indexedTrackMatches(track,stream)||locations[track.Number]<=0||locations[track.Number]>subtitleMaxCues{continue}
  needed,e:=m.SingleRangeRequests(ctx,track.Number,func(_, _ int64)bool{return false})
  if e!=nil||needed<=0||needed>reader.left{continue}
  offer.number=track.Number;offer.containerCodec=track.CodecID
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

// Immutable per-grant text. Serialize cache misses without a lock over
// source I/O; Stop closes the cache and releases its retained bytes.
type subtitleSet struct{
 offers []subtitleOffer
 // Set before the grant is issued; immutable thereafter.
 shown int
 variant hlsVariant
 mu sync.Mutex
 cache map[int][]subtitleCue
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
func(s *subtitleSet) cached(index int)([]subtitleCue,bool,error){
 s.mu.Lock();defer s.mu.Unlock()
 if s.closed{return nil,false,ErrDenied}
 cues,ok:=s.cache[index];return cues,ok,nil
}
func(s *subtitleSet) load(ctx context.Context,b *Bridge,g *playGrant,o subtitleOffer,limit int)([]subtitleCue,error){
 if cues,ok,e:=s.cached(o.index);ok||e!=nil{return cues,e}
 select{case s.gate<-struct{}{}:defer func(){<-s.gate}();case <-ctx.Done():return nil,ctx.Err()}
 if cues,ok,e:=s.cached(o.index);ok||e!=nil{return cues,e}
 if !b.budget.reserve(remuxBudget){return nil,ErrLimit}
 defer b.budget.release(remuxBudget)
 cues,e:=b.readIndexedSubtitles(ctx,g,o,limit);if e!=nil{return nil,e}
 cost:=int64(64+cap(cues)*48)
 for _,cue:=range cues{cost+=int64(len(cue.text))}
 if cost>subtitleMaxBytes{return nil,ErrLimit}
 s.mu.Lock();defer s.mu.Unlock()
 if s.closed||ctx.Err()!=nil||g.ctx.Err()!=nil{return nil,ErrDenied}
 if !b.budget.reserve(cost){return nil,ErrLimit}
 s.cache[o.index]=cues;s.cachedBytes+=cost
 return cues,nil
}
type subtitleCue struct{start,end time.Duration;text string}
func(b *Bridge) readIndexedSubtitles(ctx context.Context,g *playGrant,o subtitleOffer,limit int)([]subtitleCue,error){
 if (o.method!="External"&&o.method!="Hls")||o.number==0||g.meta.size<=0{return nil,errMediaFormat}
 select{case b.media.probeGate<-struct{}{}:defer func(){<-b.media.probeGate}();case <-ctx.Done():return nil,ctx.Err()}
 release,e:=b.media.acquire(ctx,g.owner,g,limit);if e!=nil{return nil,e};defer release()
 reader:=&subtitleReader{index:indexReader{b.provider,g.source,g.meta.size},left:subtitleRequests}
 m,e:=container.OpenMatroska(ctx,reader,g.meta.size);if e!=nil{return nil,e}
 found:=false
 for _,track:=range m.Tracks(){if track.Number==o.number&&track.Type==0x11&&track.Decodable&&track.CodecID==o.containerCodec{found=true;break}}
 if !found{return nil,errMediaFormat}
 blocks,e:=m.SubtitleBlocks(ctx,reader,o.number);if e!=nil{return nil,e}
 return blockSubtitleCues(blocks,o.containerCodec)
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
 switch format{case "vtt":return "text/vtt; charset=utf-8";case "srt":return "application/x-subrip";case "js":return "application/json"}
 return ""
}
func renderSubtitleCues(cues []subtitleCue,format string,start time.Duration,headers ...string)([]byte,error){
 if subtitleContentType(format)==""||start<0||start>vodMaxDuration{return nil,errMediaFormat}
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
 if !ok||name!="stream"||format==""{w.WriteHeader(404);return}
 if r.Header.Get("Range")!=""{w.WriteHeader(416);return}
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
 s.mu.Lock();limit:=s.auth.connections;s.mu.Unlock()
 if limit<=0{w.WriteHeader(429);return}
 if r.Method=="HEAD"{sandbox(w);w.Header().Set("Content-Type",subtitleContentType(format));w.WriteHeader(200);return}
 ctx,cancel:=mediaContext(r.Context(),g);defer cancel()
 ctx,timeout:=context.WithTimeout(ctx,subtitleReadTime);defer timeout()
 _=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(subtitleReadTime+time.Second))
 cues,e:=g.meta.subtitles.load(ctx,b,g,o,limit)
 if e!=nil{subtitleReadFailure(w,g,e);return}
 if !b.budget.reserve(remuxBudget){w.WriteHeader(503);return}
 defer b.budget.release(remuxBudget)
 data,e:=renderSubtitleCues(cues,format,start);if e!=nil{w.WriteHeader(502);return}
 if ctx.Err()!=nil{if g.ctx.Err()!=nil{w.WriteHeader(401)};return}
 sandbox(w);w.Header().Set("Content-Type",subtitleContentType(format));w.Header().Set("Content-Length",strconv.Itoa(len(data)))
 w.WriteHeader(200);_,_=w.Write(data)
}

func subtitleReadFailure(w http.ResponseWriter,g *playGrant,e error){
 switch{case g.ctx.Err()!=nil||errors.Is(e,ErrDenied)||errors.Is(e,errMediaGrant):w.WriteHeader(401)
 case errors.Is(e,errMediaLimit):w.WriteHeader(429)
 case errors.Is(e,ErrLimit):w.WriteHeader(503)
 default:w.WriteHeader(502)}
}
