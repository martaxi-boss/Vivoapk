// Authorized MPEG-TS and fragmented MP4 HLS input for the existing live conversion engine.
// A simple master is resolved during analysis and the chosen media playlist
// is pinned to the grant; the private demuxer never opens an unexamined master.
// Reuse the same manifest sanitizer, allowlist and private proxy design
// already used for Direct Play and openPrivateFile. No source credentials
// in FFmpeg argv, no additional upstream slot or disk cache.
package bridge

import(
 "bufio"
 "bytes"
 "context"
 "encoding/binary"
 "fmt"
 "io"
 "log"
 "math"
 "net"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "sync"
 "time"
)
// Read only a bounded manifest from the already authorized provider.
// Keep the URL of the actual response for relative URI resolution.
func(p *Provider) fetchLiveSourceManifest(ctx context.Context,u *url.URL)([]byte,*url.URL,error){
 res,e:=p.openMedia(ctx,"GET",u,"");if e!=nil{return nil,nil,e};defer res.Body.Close()
 if res.StatusCode!=200||res.Header.Get("Content-Encoding")!=""&&res.Header.Get("Content-Encoding")!="identity"{return nil,nil,ErrOrigin}
 raw,e:=io.ReadAll(io.LimitReader(res.Body,maxManifest+1));if e!=nil||int64(len(raw))>maxManifest{return nil,nil,ErrLimit}
 if res.Request==nil||!p.allowedMedia(res.Request.URL){return nil,nil,ErrOrigin}
 if _,e=liveManifestLines(raw);e!=nil{return nil,nil,e}
 return raw,res.Request.URL,nil
}
func liveManifestLines(raw []byte)([]string,error){
 normalized:=strings.ReplaceAll(string(raw),"\r\n","\n")
 // FFmpeg also reads CR and NUL as separators. Refuse ambiguous lines
 // rather than passing bytes to its parser that our sanitizer did not see.
 if strings.ContainsAny(normalized,"\r\x00"){return nil,errMediaFormat}
 return strings.Split(normalized,"\n"),nil
}
func plainLiveSourceManifest(raw []byte)error{
 lines,e:=liveManifestLines(raw);if e!=nil{return e}
 for _,line:=range lines{
  line=strings.TrimSpace(line)
  tag,_,_:=strings.Cut(line,":")
  switch tag{
  case "#EXT-X-STREAM-INF","#EXT-X-I-FRAME-STREAM-INF","#EXT-X-MEDIA","#EXT-X-PART","#EXT-X-PRELOAD-HINT","#EXT-X-RENDITION-REPORT","#EXT-X-SKIP":return errMediaFormat
  case "#EXT-X-KEY":if line!="#EXT-X-KEY:METHOD=NONE"{return errMediaFormat}
  }
 }
 return nil
}
func(p *Provider) readLiveSourceManifest(ctx context.Context,u *url.URL)([]byte,*url.URL,error){
 raw,base,e:=p.fetchLiveSourceManifest(ctx,u);if e!=nil{return nil,nil,e}
 if e=plainLiveSourceManifest(raw);e!=nil{return nil,nil,e}
 return raw,base,nil
}
// Only muxed variants are supported here. The original Polyfin LiveVideo
// chooses the largest video. As a bounded adaptation, use the master's
// declared resolution before probing the chosen media; if all resolutions
// are absent, use declared BANDWIDTH. Equal resolutions keep source order.
// The selected bytes are still analyzed by ffprobe before a grant is issued.
func liveVariantRank(attrs string)(area,bandwidth int64,e error){
 seen:=map[string]bool{}
 for attrs!=""{
  key,rest,ok:=strings.Cut(attrs,"=")
  if !ok||key==""||seen[key]||strings.ContainsAny(key,",\" \t"){return 0,0,errMediaFormat}
  seen[key]=true
  var value string
  if strings.HasPrefix(rest,"\""){
   end:=strings.IndexByte(rest[1:],'"');if end<0{return 0,0,errMediaFormat}
   value=rest[1:1+end];attrs=rest[2+end:]
   if strings.Contains(value,"\\"){return 0,0,errMediaFormat}
  }else{
   value,attrs,_=strings.Cut(rest,",")
   if strings.ContainsAny(value,"\" \t"){return 0,0,errMediaFormat}
   // Preserve the delimiter convention used by the quoted branch.
   if len(value)<len(rest){attrs=","+attrs}
  }
  if value==""{return 0,0,errMediaFormat}
  if attrs!=""{
   if !strings.HasPrefix(attrs,",")||len(attrs)==1{return 0,0,errMediaFormat}
   attrs=attrs[1:]
  }
  switch key{
  case "BANDWIDTH":
   bandwidth=positive(value);if bandwidth==0{return 0,0,errMediaFormat}
  case "RESOLUTION":
   w,h,ok:=strings.Cut(value,"x");width,height:=positive(w),positive(h)
   if !ok||width==0||height==0||width>65535||height>65535{return 0,0,errMediaFormat}
   area=width*height
  case "AUDIO","VIDEO","SUBTITLES":return 0,0,errMediaFormat
  case "CLOSED-CAPTIONS":if value!="NONE"{return 0,0,errMediaFormat}
  }
 }
 if bandwidth==0{return 0,0,errMediaFormat}
 return area,bandwidth,nil
}
func selectLiveHLSVariant(raw []byte,base *url.URL,allowed func(*url.URL)bool)(*url.URL,error){
 lines,e:=liveManifestLines(raw);if e!=nil{return nil,e}
 master:=false
 for _,line:=range lines{tag,_,_:=strings.Cut(strings.TrimSpace(line),":");if tag=="#EXT-X-STREAM-INF"{master=true;break}}
 if !master{return nil,nil}
 // Reuse the existing URI sanitizer and allowlist for every reference,
 // including variants we will not play. No master is sent to FFmpeg.
 refs:=map[string]*url.URL{}
 payload,e:=rewriteHLS(bytes.NewReader(raw),base,allowed,func(u *url.URL)(string,error){
  if len(refs)>=maxTargets{return "",ErrLimit}
  id:="/variant/"+strconv.Itoa(len(refs));refs[id]=u;return id,nil
 });if e!=nil{return nil,e}
 var best *url.URL
 var bestArea,bestBandwidth,area,bandwidth int64
 pending:=false
 for _,line:=range strings.Split(string(payload),"\n"){
  if line==""{continue}
  tag,attrs,_:=strings.Cut(line,":")
  switch tag{
  case "#EXTM3U","#EXT-X-VERSION","#EXT-X-INDEPENDENT-SEGMENTS":
   if pending{return nil,errMediaFormat}
  case "#EXT-X-STREAM-INF":
   if pending{return nil,errMediaFormat}
   area,bandwidth,e=liveVariantRank(attrs);if e!=nil{return nil,e};pending=true
  default:
   if strings.HasPrefix(line,"#")||!pending||refs[line]==nil{return nil,errMediaFormat}
   if best==nil||area>bestArea||area==0&&bestArea==0&&bandwidth>bestBandwidth{
    best,bestArea,bestBandwidth=refs[line],area,bandwidth
   }
   pending=false
  }
 }
 if pending||best==nil{return nil,errMediaFormat}
 return best,nil
}
func(p *Provider) resolveLiveHLS(ctx context.Context,u *url.URL)([]byte,*url.URL,*url.URL,error){
 raw,base,e:=p.fetchLiveSourceManifest(ctx,u);if e!=nil{return nil,nil,nil,e}
 selected,e:=selectLiveHLSVariant(raw,base,p.allowedMedia);if e!=nil{return nil,nil,nil,e}
 if selected==nil{
  if e=plainLiveSourceManifest(raw);e!=nil{return nil,nil,nil,e}
  return raw,base,u,nil
 }
 // No recursive masters or external audio/subtitle renditions. Both
 // requests are sequential under the existing single origin lease.
 raw,base,e=p.readLiveSourceManifest(ctx,selected);if e!=nil{return nil,nil,nil,e}
 return raw,base,selected,nil
}
// A typed, sanitized media playlist. URI parsing and authorization remain
// in rewriteHLS; this pass only assigns the correct kind to each reference.
// Ranged resources receive a unique opaque URL for exactly their declared
// slice. The private child reads the complete slice, not the original file.
type liveSourcePart struct{u *url.URL;kind string;start,length int64}
func(p liveSourcePart) rangeHeader()string{
 if p.length==0{return ""}
 return fmt.Sprintf("bytes=%d-%d",p.start,p.start+(p.length-1))
}
// An implicit media offset is legal only after a ranged segment of the
// very same resolved resource. Init ranges must give an explicit offset.
func parseLiveSourceRange(raw string,previous liveSourcePart,u *url.URL)(start,length int64,e error){
 size,offset,explicit:=strings.Cut(raw,"@")
 decimal:=func(v string)bool{
  if v==""{return false};for _,c:=range v{if c<'0'||c>'9'{return false}};return true
 }
 if !decimal(size){return 0,0,errMediaFormat}
 length,e=strconv.ParseInt(size,10,64);if e!=nil||length<=0{return 0,0,errMediaFormat}
 const lastByte=int64(1<<63-1)
 if explicit{
  if !decimal(offset){return 0,0,errMediaFormat}
  start,e=strconv.ParseInt(offset,10,64);if e!=nil||start<0{return 0,0,errMediaFormat}
 }else{
  if previous.u==nil||previous.length<=0||previous.u.String()!=u.String()||previous.start>lastByte-previous.length{return 0,0,errMediaFormat}
  start=previous.start+previous.length
 }
 if start>lastByte-(length-1){return 0,0,errMediaFormat}
 return start,length,nil
}
type liveSourcePlaylist struct{payload []byte;parts map[string]liveSourcePart;last,init liveSourcePart;fmp4,finite bool;runtime int64}
func parseLiveSourcePlaylist(raw []byte,base *url.URL,allowed func(*url.URL)bool,link func(liveSourcePart)string)(liveSourcePlaylist,error){
 var result liveSourcePlaylist
 if e:=plainLiveSourceManifest(raw);e!=nil{return result,e}
 refs:=map[string]*url.URL{}
 payload,e:=rewriteHLS(bytes.NewReader(raw),base,allowed,func(u *url.URL)(string,error){
  if len(refs)>=maxTargets{return "",ErrLimit}
  id:="/part/"+strconv.Itoa(len(refs));refs[id]=u;return id,nil
 });if e!=nil{return result,e}
 result.parts=map[string]liveSourcePart{}
 var out strings.Builder
 var init,previous liveSourcePart
 pendingRange:=""
 var duration float64
 var total float64
 segments:=0
 add:=func(id,kind,rawRange string,prior liveSourcePart)(liveSourcePart,string,error){
  u:=refs[id];if u==nil{return liveSourcePart{},"",errMediaFormat}
  part:=liveSourcePart{u:u,kind:kind}
  if rawRange!=""{
   var e error
   part.start,part.length,e=parseLiveSourceRange(rawRange,prior,u);if e!=nil{return liveSourcePart{},"",e}
   if kind=="mp4"&&part.length>maxManifest{return liveSourcePart{},"",ErrLimit}
  }
  name:=link(part)
  if previous,ok:=result.parts[name];ok&&(previous.kind!=kind||previous.u.String()!=u.String()||previous.start!=part.start||previous.length!=part.length){return liveSourcePart{},"",errMediaFormat}
  result.parts[name]=part;return part,name,nil
 }
 for _,line:=range strings.Split(string(payload),"\n"){
  if line==""{continue}
  if line=="#EXT-X-ENDLIST"{
   if result.finite||duration!=0||pendingRange!=""{return liveSourcePlaylist{},errMediaFormat}
   result.finite=true
  }
  if strings.HasPrefix(line,"#EXTINF:"){
   if result.finite||duration!=0{return liveSourcePlaylist{},errMediaFormat}
   value,_,_:=strings.Cut(strings.TrimPrefix(line,"#EXTINF:"),",")
   n,e:=strconv.ParseFloat(value,64)
   if e!=nil||!(n>0&&n<=vodMaxDuration.Seconds()){return liveSourcePlaylist{},errMediaFormat}
   duration=n
  }
  if line=="#EXT-X-GAP"{return liveSourcePlaylist{},errMediaFormat}
  if strings.HasPrefix(line,"#EXT-X-BYTERANGE:"){
   if pendingRange!=""{return liveSourcePlaylist{},errMediaFormat}
   pendingRange=strings.TrimPrefix(line,"#EXT-X-BYTERANGE:")
   if pendingRange==""{return liveSourcePlaylist{},errMediaFormat}
   continue
  }
  if strings.HasPrefix(line,"#EXT-X-MAP:"){
   if pendingRange!=""||segments>0&&!result.fmp4{return liveSourcePlaylist{},errMediaFormat}
   // The sanitizer already rewrote URI. Accept only the two known quoted
   // attributes (either order), not FFmpeg-specific interpretation.
   attrs:=strings.TrimPrefix(line,"#EXT-X-MAP:")
   id,rg:="",""
   for attrs!=""{
    key,rest,ok:=strings.Cut(attrs,"=\"");if !ok{return liveSourcePlaylist{},errMediaFormat}
    value,tail,ok:=strings.Cut(rest,"\"");if !ok||value==""{return liveSourcePlaylist{},errMediaFormat}
    switch key{
    case "URI":if id!=""{return liveSourcePlaylist{},errMediaFormat};id=value
    case "BYTERANGE":if rg!=""{return liveSourcePlaylist{},errMediaFormat};rg=value
    default:return liveSourcePlaylist{},errMediaFormat
    }
    if tail==""{break}
    if !strings.HasPrefix(tail,",")||len(tail)==1{return liveSourcePlaylist{},errMediaFormat};attrs=tail[1:]
   }
   part,name,e:=add(id,"mp4",rg,liveSourcePart{});if e!=nil{return liveSourcePlaylist{},e}
   init=part;result.fmp4=true
   line="#EXT-X-MAP:URI=\""+name+"\""
  }else if !strings.HasPrefix(line,"#"){
   if result.finite||duration<=0{return liveSourcePlaylist{},errMediaFormat}
   total+=duration;duration=0
   if total>vodMaxDuration.Seconds(){return liveSourcePlaylist{},ErrLimit}
   kind:="ts";if result.fmp4{if init.u==nil{return liveSourcePlaylist{},errMediaFormat};kind="m4s"}
   part,name,e:=add(line,kind,pendingRange,previous);if e!=nil{return liveSourcePlaylist{},e}
   previous=part;pendingRange=""
   result.last,result.init=part,init;segments++;line=name
  }
  out.WriteString(line);out.WriteByte('\n')
  if int64(out.Len())>2*maxManifest{return liveSourcePlaylist{},ErrLimit}
 }
 if segments==0||pendingRange!=""||duration!=0{return liveSourcePlaylist{},errMediaFormat}
 if result.finite{result.runtime=int64(math.Round(total*10000000));if result.runtime<=0{return liveSourcePlaylist{},errMediaFormat}}
 result.payload=[]byte(out.String());return result,nil
}
// Only recognizable complete init files and plausible fragment headers
// are delivered to the private demuxer. FFmpeg still validates media.
func liveFragmentHeader(rd *bufio.Reader)bool{
 h,e:=rd.Peek(8);if e!=nil{return false}
 n:=binary.BigEndian.Uint32(h[:4]);if n<8{return false}
 switch string(h[4:8]){case "styp","sidx","moof","emsg","prft":return true}
 return false
}
func(p *Provider) openLiveSourcePart(ctx context.Context,part liveSourcePart)(io.ReadCloser,error){
 rg:=part.rangeHeader()
 res,e:=p.openMedia(ctx,"GET",part.u,rg);if e!=nil{return nil,e}
 if res.Header.Get("Content-Encoding")!=""&&res.Header.Get("Content-Encoding")!="identity"{res.Body.Close();return nil,ErrOrigin}
 var body io.Reader=res.Body
 if rg!=""{
  span,e:=verifiedPartial(res,rg,0)
  // verifiedPartial permits EOF clamping for normal seeks. An HLS
  // segment, however, must match the complete declared slice exactly.
  if e!=nil||span.start!=part.start||span.length()!=part.length{res.Body.Close();return nil,ErrOrigin}
  body=io.LimitReader(res.Body,part.length)
 }else if res.StatusCode!=200{res.Body.Close();return nil,ErrOrigin}
 if raw:=res.Header.Get("Content-Type");raw!=""&&(validMediaType(raw)==""||manifestType(validMediaType(raw))){res.Body.Close();return nil,errMediaFormat}
 rd:=bufio.NewReaderSize(body,64<<10)
 if part.kind=="mp4"{
  // Use the existing bounded manifest budget for initialization metadata.
  data,e:=io.ReadAll(io.LimitReader(rd,maxManifest+1));res.Body.Close()
  if e!=nil||int64(len(data))>maxManifest||part.length>0&&int64(len(data))!=part.length||!validLiveInit(data){return nil,errMediaFormat}
  return io.NopCloser(bytes.NewReader(data)),nil
 }
 if part.kind=="ts"{
  first,e:=rd.Peek(377)
  if e!=nil||first[0]!=0x47||first[188]!=0x47||first[376]!=0x47{res.Body.Close();return nil,errMediaFormat}
 }else if part.kind!="m4s"||!liveFragmentHeader(rd){res.Body.Close();return nil,errMediaFormat}
 return &liveSourceReader{Reader:rd,Closer:res.Body},nil
}
type liveSourceReader struct{io.Reader;io.Closer}
// Same validated part delivery for the public Direct Play grant and the
// confined FFmpeg reader. No origin URI or client-supplied origin Range.
func serveLiveSourcePart(ctx context.Context,w http.ResponseWriter,r *http.Request,provider *Provider,part liveSourcePart,stall *time.Timer){
 rd,e:=provider.openLiveSourcePart(ctx,part)
 if e!=nil{w.WriteHeader(415);return};defer rd.Close()
 if part.kind=="ts"{w.Header().Set("Content-Type","video/mp2t")}else{w.Header().Set("Content-Type","video/mp4")}
 if part.length>0{w.Header().Set("Content-Length",strconv.FormatInt(part.length,10))}
 w.WriteHeader(200)
 if r.Method=="HEAD"{return}
 buf:=make([]byte,64<<10)
 for ctx.Err()==nil{
  stall.Reset(mediaStall)
  n,e:=rd.Read(buf)
  if n>0{_=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(30*time.Second));if _,err:=w.Write(buf[:n]);err!=nil{return}}
  if e!=nil{return}
 }
}
type privateLiveTarget struct{part liveSourcePart;last time.Time}
type privateLiveHLS struct{
 provider *Provider
 ctx context.Context
 source *url.URL
 host,prefix string
 key []byte
 gate chan struct{}
 targets map[string]privateLiveTarget
 fmp4 bool
}
func(p *privateLiveHLS) ServeHTTP(w http.ResponseWriter,r *http.Request){
 if r.Method!="GET"||r.Host!=p.host||r.URL.RawQuery!=""||r.URL.ForceQuery||r.URL.User!=nil||r.URL.Fragment!=""||(r.URL.Host!=""&&r.URL.Host!=p.host)||(r.URL.Scheme!=""&&r.URL.Scheme!="http"){w.WriteHeader(403);return}
 if !strings.HasPrefix(r.URL.EscapedPath(),p.prefix){w.WriteHeader(403);return}
 name:=strings.TrimPrefix(r.URL.EscapedPath(),p.prefix)
 if name!="source.m3u8"{
  id,kind,ok:=strings.Cut(name,".")
  if !ok||!validID(id)||kind!="ts"&&kind!="mp4"&&kind!="m4s"{w.WriteHeader(404);return}
 }
 if rg:=r.Header.Get("Range");rg!=""&&rg!="bytes=0-"{w.WriteHeader(416);return}
 ctx,cancel:=context.WithCancel(r.Context());defer cancel()
 stop:=context.AfterFunc(p.ctx,cancel);defer stop()
 // The gate also protects targets: all HLS reads use one upstream slot.
 select{case p.gate<-struct{}{}:defer func(){<-p.gate}();case <-ctx.Done():return}
 if ctx.Err()!=nil{return}
 stall:=time.AfterFunc(mediaStall,cancel);defer stall.Stop()
 if name=="source.m3u8"{
  raw,base,e:=p.provider.readLiveSourceManifest(ctx,p.source)
  if e!=nil{w.WriteHeader(502);return}
  now:=time.Now()
  playlist,e:=parseLiveSourcePlaylist(raw,base,p.provider.allowedMedia,func(part liveSourcePart)string{
   id:=stableID(p.key,"private-live-hls",part.kind,part.u.String(),part.rangeHeader())
   return p.prefix+id+"."+part.kind
  })
  if e!=nil||playlist.fmp4!=p.fmp4{w.WriteHeader(415);return}
  for id,v:=range p.targets{if now.Sub(v.last)>mediaIdle{delete(p.targets,id)}}
  count:=len(p.targets)
  for path:=range playlist.parts{if _,ok:=p.targets[strings.TrimPrefix(path,p.prefix)];!ok{count++}}
  if count>maxTargets{w.WriteHeader(503);return}
  for path,part:=range playlist.parts{p.targets[strings.TrimPrefix(path,p.prefix)]=privateLiveTarget{part,now}}
  w.Header().Set("Content-Type","application/vnd.apple.mpegurl")
  _,_=w.Write(playlist.payload);return
 }
 target,ok:=p.targets[name];if !ok{w.WriteHeader(404);return}
 target.last=time.Now();p.targets[name]=target
 serveLiveSourcePart(ctx,w,r,p.provider,target.part,stall)
}
func(b *Bridge) openPrivateLiveHLS(parent context.Context,u *url.URL,fragmented ...bool)([]string,func(),error){
 listener,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{return nil,nil,ErrOrigin}
 token,e:=randomToken();if e!=nil{listener.Close();return nil,nil,ErrOrigin}
 ctx,cancel:=context.WithCancel(parent)
 p:=&privateLiveHLS{provider:b.sourceIn(parent),ctx:ctx,source:u,host:listener.Addr().String(),prefix:"/"+token+"/",key:[]byte(token),gate:make(chan struct{},1),targets:map[string]privateLiveTarget{},fmp4:len(fragmented)>0&&fragmented[0]}
 srv:=&http.Server{Handler:p,ReadHeaderTimeout:3*time.Second,MaxHeaderBytes:8192,ErrorLog:log.New(io.Discard,"",0),BaseContext:func(net.Listener)context.Context{return ctx}}
 done:=make(chan struct{})
 go func(){defer close(done);_=srv.Serve(listener)}()
 var once sync.Once
 closeInput:=func(){once.Do(func(){cancel();_=srv.Close();<-done
  // Wait for the sole origin request to close before releasing its slot.
  p.gate<-struct{}{};<-p.gate
 }) }
 proxy:="http://"+p.host
 args:=[]string{"-protocol_whitelist","http,tcp","-format_whitelist","hls,mpegts,mpegtsraw,mov","-http_proxy",proxy,"-f","hls","-i",proxy+p.prefix+"source.m3u8"}
 return args,closeInput,nil
}

// Public Jellyfin direct-play uses the same typed parser as remux, not the
// permissive generic relay. A finite title must remain finite and retain
// its analysed timeline. All origin work uses the existing grant lease.
func(b *Bridge) directSourceHLS(w http.ResponseWriter,r *http.Request,g *playGrant,s *session,target string,limit int){
 if rg:=r.Header.Get("Range");rg!=""&&rg!="bytes=0-"{w.WriteHeader(416);return}
 var part liveSourcePart
 if target!=""{
  var ok bool
  part,ok=b.media.directSourcePart(g,target);if !ok{w.WriteHeader(404);return}
 }
 ctx,cancel:=mediaContext(r.Context(),g);defer cancel()
 release,e:=b.media.acquire(ctx,s,g,limit);if e!=nil{w.WriteHeader(429);return};defer release()
 defer b.watchMediaSession(ctx,cancel,s)()
 stall:=time.AfterFunc(mediaStall,cancel);defer stall.Stop()
 sandbox(w)
 if target!=""{serveLiveSourcePart(ctx,w,r,b.sourceFor(s),part,stall);return}
 raw,base,e:=b.sourceFor(s).readLiveSourceManifest(ctx,g.source);if e!=nil{w.WriteHeader(502);return}
 // Keep the IDs in the one existing target map; use complete typed URLs
 // so HLS players need not infer the container from a query parameter.
 ids:=map[string]liveSourcePart{}
 playlist,e:=parseLiveSourcePlaylist(raw,base,b.sourceFor(s).allowedMedia,func(part liveSourcePart)string{
  id:=stableID(b.key,"direct-hls",g.id,part.kind,part.u.String(),part.rangeHeader())+"."+part.kind
  ids[id]=part
  return "/Videos/"+g.item+"/live/"+id+"?PlaySessionId="+g.id
 })
 if e!=nil||playlist.fmp4!=g.meta.sourceFMP4||g.meta.kind!="TvChannel"&&(!playlist.finite||playlist.runtime!=g.meta.runtime){w.WriteHeader(415);return}
 if len(g.owner.account.password)>=8&&strings.Contains(string(playlist.payload),g.owner.account.password){w.WriteHeader(415);return}
 if e=b.media.addDirectSourceParts(g,ids);e!=nil{w.WriteHeader(503);return}
 if ctx.Err()!=nil{w.WriteHeader(401);return}
 w.Header().Set("Content-Type","application/vnd.apple.mpegurl");w.Header().Set("Content-Length",strconv.Itoa(len(playlist.payload)))
 w.WriteHeader(200);if r.Method!="HEAD"{_,_=w.Write(playlist.payload)}
}
