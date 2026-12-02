// Authorized plain TS HLS input for the existing live conversion engine.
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
 "strings"
 "sync"
 "time"
)
func(p *Provider) readLiveSourceManifest(ctx context.Context,u *url.URL)([]byte,*url.URL,error){
 res,e:=p.openMedia(ctx,"GET",u,"");if e!=nil{return nil,nil,e};defer res.Body.Close()
 if res.StatusCode!=200||res.Header.Get("Content-Encoding")!=""&&res.Header.Get("Content-Encoding")!="identity"{return nil,nil,ErrOrigin}
 raw,e:=io.ReadAll(io.LimitReader(res.Body,maxManifest+1));if e!=nil||int64(len(raw))>maxManifest{return nil,nil,ErrLimit}
 for _,line:=range strings.Split(strings.ReplaceAll(string(raw),"\r\n","\n"),"\n"){
  line=strings.TrimSpace(line)
  tag,_,_:=strings.Cut(line,":")
  switch tag{
  case "#EXT-X-STREAM-INF","#EXT-X-I-FRAME-STREAM-INF","#EXT-X-MEDIA","#EXT-X-MAP","#EXT-X-BYTERANGE","#EXT-X-PART","#EXT-X-PRELOAD-HINT","#EXT-X-RENDITION-REPORT","#EXT-X-SKIP":return nil,nil,errMediaFormat
  case "#EXT-X-KEY":if line!="#EXT-X-KEY:METHOD=NONE"{return nil,nil,errMediaFormat}
  }
 }
 if res.Request==nil||!p.allowedMedia(res.Request.URL){return nil,nil,ErrOrigin}
 return raw,res.Request.URL,nil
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
