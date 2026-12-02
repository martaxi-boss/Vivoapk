// Authorized MPEG-TS HLS input for the existing live conversion engine.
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
 "io"
 "log"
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
  case "#EXT-X-STREAM-INF","#EXT-X-I-FRAME-STREAM-INF","#EXT-X-MEDIA","#EXT-X-MAP","#EXT-X-BYTERANGE","#EXT-X-PART","#EXT-X-PRELOAD-HINT","#EXT-X-RENDITION-REPORT","#EXT-X-SKIP":return errMediaFormat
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
type privateLiveHLS struct{
 provider *Provider
 ctx context.Context
 source *url.URL
 host,prefix string
 key []byte
 gate chan struct{}
 targets map[string]mediaTarget
}
func(p *privateLiveHLS) ServeHTTP(w http.ResponseWriter,r *http.Request){
 if r.Method!="GET"||r.Host!=p.host||r.URL.RawQuery!=""||r.URL.ForceQuery||r.URL.User!=nil||r.URL.Fragment!=""||(r.URL.Host!=""&&r.URL.Host!=p.host)||(r.URL.Scheme!=""&&r.URL.Scheme!="http"){w.WriteHeader(403);return}
 if !strings.HasPrefix(r.URL.EscapedPath(),p.prefix){w.WriteHeader(403);return}
 name:=strings.TrimPrefix(r.URL.EscapedPath(),p.prefix)
 if name!="source.m3u8"&&(!strings.HasSuffix(name,".ts")||!validID(strings.TrimSuffix(name,".ts"))){w.WriteHeader(404);return}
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
  targets:=map[string]mediaTarget{}
  now:=time.Now()
  payload,e:=rewriteHLS(bytes.NewReader(raw),base,p.provider.allowedMedia,func(u *url.URL)(string,error){
   id:=stableID(p.key,"private-live-hls",u.String())
   if len(targets)>=maxTargets&&targets[id].u==nil{return "",ErrLimit}
   targets[id]=mediaTarget{u,now}
   return p.prefix+id+".ts",nil
  })
  if e!=nil||len(targets)==0{w.WriteHeader(415);return}
  for id,v:=range p.targets{if now.Sub(v.last)>mediaIdle{delete(p.targets,id)}}
  count:=len(p.targets);for id:=range targets{if p.targets[id].u==nil{count++}}
  if count>maxTargets{w.WriteHeader(503);return}
  for id,v:=range targets{p.targets[id]=v}
  w.Header().Set("Content-Type","application/vnd.apple.mpegurl")
  _,_=w.Write(payload);return
 }
 id:=strings.TrimSuffix(name,".ts")
 target,ok:=p.targets[id];if !ok{w.WriteHeader(404);return}
 target.last=time.Now();p.targets[id]=target
 res,e:=p.provider.openMedia(ctx,"GET",target.u,"")
 if e!=nil{w.WriteHeader(502);return};defer res.Body.Close()
 if res.StatusCode!=200||res.Header.Get("Content-Encoding")!=""&&res.Header.Get("Content-Encoding")!="identity"{w.WriteHeader(502);return}
 if raw:=res.Header.Get("Content-Type");raw!=""&&(validMediaType(raw)==""||manifestType(validMediaType(raw))){w.WriteHeader(415);return}
 rd:=bufio.NewReaderSize(res.Body,64<<10)
 // Do not feed a nested, unexamined playlist to the child.
 first,e:=rd.Peek(377)
 if e!=nil||first[0]!=0x47||first[188]!=0x47||first[376]!=0x47{w.WriteHeader(415);return}
 w.Header().Set("Content-Type","video/mp2t")
 buf:=make([]byte,64<<10)
 for ctx.Err()==nil{
  stall.Reset(mediaStall)
  n,e:=rd.Read(buf)
  if n>0{_=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(30*time.Second));if _,err:=w.Write(buf[:n]);err!=nil{return}}
  if e!=nil{return}
 }
}
func(b *Bridge) openPrivateLiveHLS(parent context.Context,u *url.URL)([]string,func(),error){
 listener,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{return nil,nil,ErrOrigin}
 token,e:=randomToken();if e!=nil{listener.Close();return nil,nil,ErrOrigin}
 ctx,cancel:=context.WithCancel(parent)
 p:=&privateLiveHLS{provider:b.provider,ctx:ctx,source:u,host:listener.Addr().String(),prefix:"/"+token+"/",key:[]byte(token),gate:make(chan struct{},1),targets:map[string]mediaTarget{}}
 srv:=&http.Server{Handler:p,ReadHeaderTimeout:3*time.Second,MaxHeaderBytes:8192,ErrorLog:log.New(io.Discard,"",0),BaseContext:func(net.Listener)context.Context{return ctx}}
 done:=make(chan struct{})
 go func(){defer close(done);_=srv.Serve(listener)}()
 var once sync.Once
 closeInput:=func(){once.Do(func(){cancel();_=srv.Close();<-done
  // Wait for the sole origin request to close before releasing its slot.
  p.gate<-struct{}{};<-p.gate
 }) }
 proxy:="http://"+p.host
 args:=[]string{"-protocol_whitelist","http,tcp","-format_whitelist","hls,mpegts,mpegtsraw","-http_proxy",proxy,"-f","hls","-i",proxy+p.prefix+"source.m3u8"}
 return args,closeInput,nil
}
