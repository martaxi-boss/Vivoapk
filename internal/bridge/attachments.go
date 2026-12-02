// Attached font delivery follows Polyfin v0.100.1 internal/jellyfin/attachments.go
// and internal/playback/attachments.go. MIT, third_party/polyfin/LICENSE.
// Keep the original stream-index/name/occurrence mapping and normalized
// font types, but use the authorized grant and bounded selective Range
// reads instead of a persistent or cross-user attachment cache.
package bridge

import(
 "bytes"
 "cmp"
 "context"
 "encoding/binary"
 "net/http"
 "path"
 "slices"
 "strconv"
 "strings"
 "sync"
 "time"
 "unicode"
 "unicode/utf8"

 "github.com/martaxi-boss/Vivoapk/internal/container"
)

const attachedTime=time.Minute
type mediaAttachment struct{
 Codec,CodecTag,Comment string
 Index int
 FileName,MimeType,DeliveryUrl string
}
type fontOffer struct{
 dto mediaAttachment
 before int
}
type fontRange struct{offset,size int64}
type fontSet struct{
 offers []fontOffer
 mu sync.Mutex
 gate chan struct{}
 ranges map[int]fontRange // immutable once located
 cache map[int][]byte
 cachedBytes int64
 closed bool
}
func fontMIME(name,given,codec string)string{
 given=strings.ToLower(strings.TrimSpace(given))
 ext:=strings.ToLower(path.Ext(name))
 format:=""
 switch ext{
 case ".ttf",".ttc":format="font/ttf"
 case ".otf",".otc":format="font/otf"
 case ".woff":format="font/woff"
 case ".woff2":format="font/woff2"
 }
 known:=""
 switch given{
 case "application/vnd.ms-opentype","font/otf":known="font/otf"
 case "application/x-truetype-font","font/ttf":known="font/ttf"
 case "font/woff":known="font/woff"
 case "font/woff2":known="font/woff2"
 }
 font:=codec=="ttf"||codec=="otf"||known!=""||
  format!=""&&(given==""||given=="application/octet-stream")||
  strings.Contains(given,"font")||strings.Contains(given,"truetype")||strings.Contains(given,"opentype")
 if !font{return ""}
 if format!=""{return format}
 if known!=""{return known}
 switch codec{case "ttf":return "font/ttf";case "otf":return "font/otf"}
 return ""
}
func validAttachmentName(name string)bool{
 return safePathPart(name)&&utf8.ValidString(name)&&strings.TrimSpace(name)==name&&strings.IndexFunc(name,unicode.IsControl)<0
}
func offeredFonts(a *analysis,ext string,finite bool)*fontSet{
 if a==nil||!finite||a.fileSize<=0||(ext!="mkv"&&ext!="webm"){return nil}
 streams:=slices.Clone(a.Streams)
 slices.SortFunc(streams,func(a,b probeStream)int{return cmp.Compare(a.Index,b.Index)})
 before:=map[string]int{}
 s:=&fontSet{gate:make(chan struct{},1),cache:map[int][]byte{}}
 for i,st:=range streams{
  if st.Index<0||i>0&&streams[i-1].Index==st.Index{return nil}
  if st.Type!="attachment"{continue}
  name:=st.Tags.Filename
  ordinal:=before[name];before[name]++
  mime:=fontMIME(name,st.Tags.Mimetype,st.Codec)
  if mime==""||!validAttachmentName(name){continue}
  tag:=strings.TrimSpace(st.CodecTag)
  if len(tag)>64{tag=""}
  comment:=strings.ToValidUTF8(st.Tags.Comment,"")
  if len(comment)>1024{comment=""}
  codec:=st.Codec;if len(codec)>64{codec=""}
  s.offers=append(s.offers,fontOffer{dto:mediaAttachment{Codec:codec,CodecTag:tag,Comment:comment,Index:st.Index,FileName:name,MimeType:mime},before:ordinal})
 }
 if len(s.offers)==0{return nil}
 return s
}
func fontDTOs(g *playGrant)[]mediaAttachment{
 result:=[]mediaAttachment{}
 if g.meta.fonts==nil{return result}
 for _,offer:=range g.meta.fonts.offers{
  dto:=offer.dto
  dto.DeliveryUrl="/Videos/"+g.item+"/"+g.item+"/Attachments/"+strconv.Itoa(dto.Index)+"?PlaySessionId="+g.id
  result=append(result,dto)
 }
 return result
}
func(s *fontSet) cost()int64{
 size:=int64(256+cap(s.offers)*384)
 for _,offer:=range s.offers{a:=offer.dto;size+=int64(len(a.Codec)+len(a.CodecTag)+len(a.Comment)+len(a.FileName)+len(a.MimeType))}
 return size
}
func(s *fontSet) offer(index int)(fontOffer,bool){
 for _,o:=range s.offers{if o.dto.Index==index{return o,true}}
 return fontOffer{},false
}
func(s *fontSet) close(budget *resourceBudget){
 s.mu.Lock();defer s.mu.Unlock()
 if s.closed{return}
 s.closed=true
 budget.release(s.cost()+s.cachedBytes)
 s.cache=nil;s.ranges=nil;s.cachedBytes=0
}
func(s *fontSet) cached(index int)([]byte,error){
 s.mu.Lock();defer s.mu.Unlock()
 if s.closed{return nil,ErrDenied}
 return s.cache[index],nil
}
func(s *fontSet) locate(ctx context.Context,r *subtitleReader,budget *resourceBudget)(map[int]fontRange,error){
 s.mu.Lock()
 ranges,closed:=s.ranges,s.closed
 s.mu.Unlock()
 if closed{return nil,ErrDenied}
 if ranges!=nil{return ranges,nil}
 // Existing index reader can use up to 64 one-MiB reads. Reserve its
 // transient working set separately, then retain only byte positions.
 if !budget.reserve(2*remuxBudget){return nil,ErrLimit}
 defer budget.release(2*remuxBudget)
 m,e:=container.OpenMatroska(ctx,r,r.index.size)
 if e!=nil{return nil,e}
 files,e:=m.AttachmentLocations(ctx)
 if e!=nil{return nil,e}
 ranges=make(map[int]fontRange,len(s.offers))
 for _,offer:=range s.offers{
  before:=offer.before
  for _,file:=range files{
   if file.FileName!=offer.dto.FileName{continue}
   if before>0{before--;continue}
   if file.Size>0&&fontMIME(file.FileName,file.MimeType,offer.dto.Codec)==offer.dto.MimeType{
    ranges[offer.dto.Index]=fontRange{file.Offset,file.Size}
   }
   break
  }
 }
 s.mu.Lock();defer s.mu.Unlock()
 if s.closed||ctx.Err()!=nil{return nil,ErrDenied}
 s.ranges=ranges
 return ranges,nil
}
func(s *fontSet) load(ctx context.Context,b *Bridge,g *playGrant,offer fontOffer,limit int)([]byte,error){
 index:=offer.dto.Index
 if data,e:=s.cached(index);data!=nil||e!=nil{return data,e}
 select{case s.gate<-struct{}{}:defer func(){<-s.gate}();case <-ctx.Done():return nil,ctx.Err();case <-g.ctx.Done():return nil,ErrDenied}
 if data,e:=s.cached(index);data!=nil||e!=nil{return data,e}
 select{case b.media.probeGate<-struct{}{}:defer func(){<-b.media.probeGate}();case <-ctx.Done():return nil,ctx.Err()}
 release,e:=b.media.acquire(ctx,g.owner,g,limit);if e!=nil{return nil,e};defer release()
 r:=&subtitleReader{index:indexReader{b.sourceFor(g.owner),g.source,g.meta.size},left:subtitleRequests}
 ranges,e:=s.locate(ctx,r,b.budget);if e!=nil{return nil,e}
 loc,ok:=ranges[index]
 if !ok{return nil,errNotFound}
 s.mu.Lock();fits:=!s.closed&&loc.size<=int64(container.MaxAttachmentBytes)-s.cachedBytes;s.mu.Unlock()
 if !fits||loc.size>int64(r.left)*probeRequest||!b.budget.reserve(loc.size){return nil,ErrLimit}
 retained:=false
 defer func(){if !retained{b.budget.release(loc.size)}}()
 data,e:=r.Fetch(ctx,loc.offset,int(loc.size))
 if e!=nil{return nil,e}
 if !fontBytesMatch(offer.dto.MimeType,data){return nil,errNotFound}
 s.mu.Lock();defer s.mu.Unlock()
 if s.closed||g.ctx.Err()!=nil||ctx.Err()!=nil{return nil,ErrDenied}
 s.cache[index]=data;s.cachedBytes+=loc.size;retained=true
 return data,nil
}

// Verify basic container signatures and lengths before serving a claimed
// font. This is not a full font sanitizer; the original renderer parses
// the authorized bytes. Other attachments never reach this route.
func fontBytesMatch(mime string,data []byte)bool{
 if len(data)<12{return false}
 sfnt:=func(at uint64,collection bool)bool{
  if at>uint64(len(data))-12{return false}
  head:=data[int(at):]
  signature:=string(head[:4])
  if collection{
   if signature!="\x00\x01\x00\x00"&&signature!="true"&&signature!="OTTO"{return false}
  }else if mime=="font/ttf"{
   if signature!="\x00\x01\x00\x00"&&signature!="true"{return false}
  }else if signature!="OTTO"{return false}
  n:=int(binary.BigEndian.Uint16(head[4:]))
  if n==0||n>(len(head)-12)/16{return false}
  for i:=0;i<n;i++{
   entry:=head[12+16*i:]
   off,size:=uint64(binary.BigEndian.Uint32(entry[8:])),uint64(binary.BigEndian.Uint32(entry[12:]))
   if off>uint64(len(data))||size>uint64(len(data))-off{return false}
  }
  return true
 }
 switch mime{
 case "font/ttf","font/otf":
  if string(data[:4])=="ttcf"{
   count:=uint64(binary.BigEndian.Uint32(data[8:]))
   if count==0||count>uint64((len(data)-12)/4){return false}
   for i:=uint64(0);i<count;i++{if !sfnt(uint64(binary.BigEndian.Uint32(data[12+4*i:])),true){return false}}
   return true
  }
  return sfnt(0,false)
 case "font/woff":
  return len(data)>=44&&string(data[:4])=="wOFF"&&uint64(binary.BigEndian.Uint32(data[8:]))==uint64(len(data))&&binary.BigEndian.Uint16(data[12:])>0&&int(binary.BigEndian.Uint16(data[12:]))<=(len(data)-44)/20
 case "font/woff2":
  return len(data)>=48&&string(data[:4])=="wOF2"&&uint64(binary.BigEndian.Uint32(data[8:]))==uint64(len(data))&&binary.BigEndian.Uint16(data[12:])>0
 }
 return false
}

func(b *Bridge) attachmentStream(w http.ResponseWriter,r *http.Request,parts []string){
 item:=strings.ToLower(parts[1])
 if len(item)!=32||!strings.EqualFold(parts[2],item){w.WriteHeader(404);return}
 index,e:=strconv.Atoi(parts[4])
 if e!=nil||index<0||strconv.Itoa(index)!=parts[4]{w.WriteHeader(404);return}
 id,present,e:=singleParam(r,"PlaySessionId")
 if e!=nil||present&&len(id)!=64{w.WriteHeader(401);return}
 var owner *session
 if readCredentials(r).Token!=""{owner,e=b.lookup(r);if e!=nil{failure(w,e);return}}
 g:=b.media.get(id,item,owner,b.now())
 if g==nil{w.WriteHeader(401);return}
 s,e:=b.validateSession(r.Context(),g.owner)
 if e!=nil{failure(w,e);return}
 if uid:=query(r,"UserId");uid!=""&&!strings.EqualFold(uid,s.uid){w.WriteHeader(403);return}
 if g.meta.fonts==nil{w.WriteHeader(404);return}
 offer,ok:=g.meta.fonts.offer(index)
 if !ok{w.WriteHeader(404);return}
 if rg:=r.Header.Get("Range");rg!=""&&(len(rg)>256||!byteRange.MatchString(rg)){w.WriteHeader(416);return}
 s.mu.Lock();limit:=s.auth.connections;s.mu.Unlock()
 if limit<=0{w.WriteHeader(429);return}
 ctx,cancel:=mediaContext(r.Context(),g);defer cancel()
 ctx,timeout:=context.WithTimeout(ctx,attachedTime);defer timeout()
 _=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(attachedTime+time.Second))
 data,e:=g.meta.fonts.load(ctx,b,g,offer,limit)
 if e!=nil{subtitleReadFailure(w,g,e);return}
 if ctx.Err()!=nil{if g.ctx.Err()!=nil{w.WriteHeader(401)}else{w.WriteHeader(503)};return}
 sandbox(w);w.Header().Set("Content-Type",offer.dto.MimeType)
 http.ServeContent(w,r,"",time.Time{},bytes.NewReader(data))
}
