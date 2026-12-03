// Private media relay, modeled on the Polyfin v0.100.1 playback grants,
// Range forwarding and signed HLS links. VOD may use the original transient source cache.
package bridge

import(
 "bufio"
 "context"
 "errors"
 "io"
 "mime"
 "net/http"
 "net/url"
 "regexp"
 "strconv"
 "strings"
 "sync"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/polyfinaccounts"
 "github.com/martaxi-boss/Vivoapk/internal/polyfinsource"
)
const mediaIdle=90*time.Second
const mediaStall=45*time.Second
const maxGrants=128
const maxTargets=4096
const maxManifest int64=2<<20
var errMediaLimit=errors.New("source connection limit")
var errMediaFormat=errors.New("no compatible media")
var errMediaGrant=errors.New("invalid playback grant")
type mediaTarget struct{u *url.URL;last time.Time;part liveSourcePart}
type playGrant struct{
 id,item,format string
 owner *session
 source *url.URL
 ctx context.Context
 cancel context.CancelFunc
 active bool
 inFlight int
 touched time.Time
 targets map[string]mediaTarget
 meta playMeta
 position int64
 hasPosition bool
 lastSaved time.Time
 remux remuxPlan
 live *liveRemux
 prepared *preparedLive
 cacheID accounts.ID
}
type mediaManager struct{
 mu sync.Mutex
 grants map[string]*playGrant
 connections map[string]int
 total int
 grantLimit,originLimit int
 changed chan struct{}
 probeGate chan struct{}
 probePath,remuxPath string
 videoCaps videoConversionCaps
 budget *resourceBudget
 analysis map[analysisKey]cachedAnalysis
 sourceCache *source.Cache
}
func newMediaManager(budget *resourceBudget)*mediaManager{return &mediaManager{budget:budget,grantLimit:maxGrants,originLimit:32,grants:map[string]*playGrant{},connections:map[string]int{},changed:make(chan struct{}),probeGate:make(chan struct{},2),analysis:map[analysisKey]cachedAnalysis{}}}
func(m *mediaManager) signal(){close(m.changed);m.changed=make(chan struct{})}
func(m *mediaManager) remove(g *playGrant){g.cancel();if m.grants[g.id]==g{if m.sourceCache!=nil&&g.cacheID!=(accounts.ID{}){m.sourceCache.Forget(g.cacheID)};if g.meta.kind=="TvChannel"&&(g.active||g.inFlight>0||g.prepared!=nil){g.owner.lastLiveClose.Store(time.Now().UnixNano())};delete(m.grants,g.id);if g.live!=nil{g.live.clear();m.budget.release(remuxBudget)};if g.meta.vod!=nil{g.meta.vod.closeInit(m.budget);m.budget.release(g.meta.vod.cost())};if g.meta.subtitles!=nil{g.meta.subtitles.close(m.budget)};if g.meta.fonts!=nil{g.meta.fonts.close(m.budget)}};m.signal()}
func(m *mediaManager) pruneLocked(now time.Time){
 for _,g:=range m.grants{if g.ctx.Err()!=nil||g.inFlight==0&&now.Sub(g.touched)>mediaIdle{m.remove(g)}}
 for k,v:=range m.analysis{if !now.Before(v.until){delete(m.analysis,k)}}
}
func(m *mediaManager) prune(now time.Time){m.mu.Lock();defer m.mu.Unlock();m.pruneLocked(now)}
func(m *mediaManager) revoke(scope string){
 m.mu.Lock();defer m.mu.Unlock()
 for _,g:=range m.grants{if g.owner.scope==scope{m.remove(g)}}
 for k:=range m.analysis{if k.scope==scope{delete(m.analysis,k)}}
}
type playMeta struct{kind string;runtime,size int64;remux *remuxPlan;vod *vodPlan;subtitles *subtitleSet;fonts *fontSet;generation *byte;master *hlsVariant;tracks *trackReport;sourceHLS,sourceFMP4 bool}
type playReport struct{item string;meta playMeta;position int64;save,active bool}
func(m *mediaManager) issue(s *session,item,format string,u *url.URL,now time.Time,metadata ...playMeta)(*playGrant,error){
 token,e:=randomToken();if e!=nil{return nil,ErrOrigin}
 ctx,cancel:=context.WithCancel(s.ctx)
 g:=&playGrant{id:token,item:item,format:format,owner:s,source:u,ctx:ctx,cancel:cancel,touched:now,targets:map[string]mediaTarget{}}
 if len(metadata)>0{g.meta=metadata[0];if g.meta.remux!=nil{g.remux=*g.meta.remux;if g.meta.vod==nil{g.live=newLiveRemux();g.live.fmp4=g.remux.outputContainer()=="mp4"}}}
 m.mu.Lock();defer m.mu.Unlock();m.pruneLocked(now)
 for _,old:=range m.grants{if old.owner==s&&!old.active{m.remove(old)}}
 if s.ctx.Err()!=nil||len(m.grants)>=m.grantLimit{cancel();return nil,ErrLimit}
 retained:=int64(0)
 if g.live!=nil{
  // Both copying and encoding live streams share the existing retained
  // bytes and per-subscription source limits. These are not CPU limits.
  for _,old:=range m.grants{if old.owner==s&&old.live!=nil{m.remove(old)}}
  retained+=remuxBudget
 }
 if g.meta.vod!=nil{retained+=g.meta.vod.cost()}
 // Promoted whole tracks are immutable and may be seeded in the
 // new grant before issue. Charge them before the old grant is retired.
 if g.meta.subtitles!=nil{retained+=g.meta.subtitles.cost()+g.meta.subtitles.cachedBytes}
 if g.meta.fonts!=nil{retained+=g.meta.fonts.cost()}
 if !m.budget.reserve(retained){cancel();return nil,ErrLimit}
 if m.sourceCache!=nil&&(g.meta.kind=="Movie"||g.meta.kind=="Episode")&&g.meta.size>0{g.cacheID=grantSourceID(g.id)}
 m.grants[token]=g
 return g,nil
}
func(m *mediaManager) get(id,item string,owner *session,now time.Time)*playGrant{
 m.mu.Lock();defer m.mu.Unlock();m.pruneLocked(now)
 if id!=""{
  g:=m.grants[id];if g==nil||g.item!=item||owner!=nil&&g.owner!=owner{return nil}
  g.touched=now;return g
 }
 if owner==nil{return nil}
 var latest *playGrant
 for _,g:=range m.grants{if g.owner==owner&&g.item==item&&(latest==nil||g.touched.After(latest.touched)){latest=g}}
 if latest!=nil{latest.touched=now}
 return latest
}
func(m *mediaManager) stopOther(s *session,item string){
 m.mu.Lock();defer m.mu.Unlock()
 for _,g:=range m.grants{if g.owner==s&&g.item!=item&&(g.active||g.prepared!=nil){m.remove(g)}}
}
func(m *mediaManager) admit(g *playGrant,limit int,now time.Time)error{
 m.mu.Lock();defer m.mu.Unlock();m.pruneLocked(now)
 if m.grants[g.id]!=g||g.ctx.Err()!=nil{return errMediaGrant}
 if limit<=0{return errMediaLimit}
 if !g.active{
  n:=0
  for _,old:=range m.grants{if old.active&&old.owner.uid==g.owner.uid&&old.owner!=g.owner{n++}}
  if n>=limit{return errMediaLimit}
  for _,old:=range m.grants{if old!=g&&old.owner==g.owner&&old.active{m.remove(old)}}
  g.active=true
 }
 g.touched=now
 return nil
}
// All real upstream requests (including probes and HLS segments) count
// against the subscription, independently of API/catalog request gates.
func(m *mediaManager) acquire(ctx context.Context,s *session,g *playGrant,limit int)(func(),error){
 if limit<=0{return nil,errMediaLimit}
 wait,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
 for{
  m.mu.Lock()
  if ctx.Err()!=nil||s.ctx.Err()!=nil||g!=nil&&m.grants[g.id]!=g{m.mu.Unlock();return nil,errMediaGrant}
  if m.total<m.originLimit&&m.connections[s.uid]<limit{
   m.total++;m.connections[s.uid]++
   if g!=nil{g.inFlight++;g.touched=time.Now()}
   m.mu.Unlock()
   return func(){m.mu.Lock();defer m.mu.Unlock();if g!=nil&&g.meta.kind=="TvChannel"&&g.ctx.Err()!=nil{s.lastLiveClose.Store(time.Now().UnixNano())};m.total--;m.connections[s.uid]--;if m.connections[s.uid]==0{delete(m.connections,s.uid)};if g!=nil{g.inFlight--;g.touched=time.Now()};m.signal()},nil
  }
  ch:=m.changed;m.mu.Unlock()
  select{case <-ch:case <-wait.Done():return nil,errMediaLimit;case <-s.ctx.Done():return nil,errMediaGrant}
 }
}
func(m *mediaManager) overLimit(uid string,limit int)bool{
 m.mu.Lock();defer m.mu.Unlock()
 n:=0;for _,g:=range m.grants{if g.active&&g.owner.uid==uid&&g.ctx.Err()==nil{n++}}
 return n>limit||m.connections[uid]>limit
}
func(m *mediaManager) report(s *session,id,item string,stop,failed bool,position *int64,now time.Time)(playReport,bool){
 m.mu.Lock();defer m.mu.Unlock()
 var g *playGrant
 if id!=""{g=m.grants[id];if g==nil||g.owner!=s||item!=""&&g.item!=item{return playReport{},false}
 }else{
  if item==""{return playReport{},false}
  for _,v:=range m.grants{if v.owner==s&&v.item==item&&v.active{g=v;break}}
 }
 if g==nil||g.ctx.Err()!=nil{return playReport{},false}
 // A reported failed play invalidates the previously analysed metadata,
 // so a provider codec/layout change is not cached for the whole TTL.
 if failed{for key:=range m.analysis{if key.scope==s.scope&&key.item==g.item{delete(m.analysis,key)}}}
 if position!=nil&&*position>=0&&(g.meta.runtime==0||*position<=g.meta.runtime){g.position=*position;g.hasPosition=true}
 // Do not write history for probes, abandoned grants or failed playback.
 // Coalesce progress to at most one save per 10 s; Stop is always final.
 save:=g.active&&g.hasPosition&&!failed&&(g.meta.kind=="Movie"||g.meta.kind=="Episode")&&(stop||g.lastSaved.IsZero()||now.Sub(g.lastSaved)>=10*time.Second)
 out:=playReport{item:g.item,meta:g.meta,position:g.position,save:save,active:g.active&&!failed}
 if save{g.lastSaved=now}
 if stop{m.remove(g)}else{g.touched=now}
 return out,true
}
// An explicit keepalive or encoder stop is scoped to the authenticated
// device and opaque grant. A stop for a direct file is a no-op, as in
// Polyfin's StopRemux; the normal Stopped report records playback history.
func(m *mediaManager) ping(s *session,id string,now time.Time)bool{
 m.mu.Lock();defer m.mu.Unlock();m.pruneLocked(now)
 g:=m.grants[id];if g==nil||g.owner!=s||g.ctx.Err()!=nil{return false}
 g.touched=now
 if g.live!=nil{g.live.mu.Lock();g.live.last=time.Now();g.live.mu.Unlock()}
 return true
}
func(m *mediaManager) stopEncoding(s *session,id string,now time.Time)bool{
 if id==""{return true}
 m.mu.Lock();defer m.mu.Unlock();m.pruneLocked(now)
 g:=m.grants[id];if g==nil||g.owner!=s{return false}
 if g.live!=nil||g.meta.vod!=nil{m.remove(g)}
 return true
}
func(m *mediaManager) target(g *playGrant,id string)*url.URL{
 m.mu.Lock();defer m.mu.Unlock();v,ok:=g.targets[id];if !ok{return nil};v.last=time.Now();g.targets[id]=v;return v.u
}
func(m *mediaManager) addTargets(g *playGrant,targets map[string]*url.URL)error{
 m.mu.Lock();defer m.mu.Unlock();if m.grants[g.id]!=g{return errMediaGrant}
 now:=time.Now();for k,v:=range g.targets{if now.Sub(v.last)>mediaIdle{delete(g.targets,k)}}
 n:=0;for k:=range targets{if _,ok:=g.targets[k];!ok{n++}}
 if len(g.targets)+n>maxTargets{return ErrLimit}
 for k,v:=range targets{g.targets[k]=mediaTarget{u:v,last:now}}
 return nil
}
func(m *mediaManager) directSourcePart(g *playGrant,id string)(liveSourcePart,bool){
 m.mu.Lock();defer m.mu.Unlock()
 if m.grants[g.id]!=g{return liveSourcePart{},false}
 v,ok:=g.targets[id];if !ok||v.part.u==nil{return liveSourcePart{},false}
 v.last=time.Now();g.targets[id]=v;return v.part,true
}
func(m *mediaManager) addDirectSourceParts(g *playGrant,parts map[string]liveSourcePart)error{
 m.mu.Lock();defer m.mu.Unlock()
 if m.grants[g.id]!=g{return errMediaGrant}
 now:=time.Now()
 // Keep all bounded finite-title links for seeking after a pause.
 if g.meta.kind=="TvChannel"{for id,v:=range g.targets{if now.Sub(v.last)>mediaIdle{delete(g.targets,id)}}}
 count:=len(g.targets);for id:=range parts{if _,ok:=g.targets[id];!ok{count++}}
 if count>maxTargets{return ErrLimit}
 for id,part:=range parts{g.targets[id]=mediaTarget{u:part.u,last:now,part:part}}
 return nil
}
func(p *Provider) ConfigureMediaOrigins(addresses string)error{
 for _,raw:=range strings.Split(addresses,","){
  raw=strings.TrimSpace(raw);if raw==""{continue}
  u,e:=url.Parse(raw)
  if e!=nil||u.Hostname()==""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||(u.Path!=""&&u.Path!="/")||u.Scheme!="https"&&u.Scheme!="http"{return ErrOrigin}
  p.mediaOrigins[originKey(u)]=true
 }
 return nil
}
func(p *Provider) allowedMedia(u *url.URL)bool{return p.mega==nil&&u!=nil&&u.Hostname()!=""&&u.User==nil&&u.Fragment==""&&u.Opaque==""&&len(u.String())<=8192&&p.mediaOrigins[originKey(u)]}
func safePathPart(s string)bool{return s!=""&&s!="."&&s!=".."&&len(s)<=512&&!strings.ContainsAny(s,"\x00\r\n/\\")}
func mediaExt(s string)string{
 s=strings.ToLower(strings.TrimPrefix(strings.TrimSpace(s),"."))
 switch s{case "mp4","mkv","webm","avi","mov","mpeg","mpg","ts","m2ts","m3u8":return s};return ""
}
func(p *Provider) mediaURL(a account,kind,key,ext string)(*url.URL,error){
 if p.mega!=nil{return nil,ErrOrigin}
 folder:="";switch kind{case "Movie":folder="movie";case "Episode":folder="series";case "TvChannel":folder="live"}
 ext=mediaExt(ext)
 if folder==""||ext==""||!safePathPart(a.name)||!safePathPart(a.password)||!safePathPart(key){return nil,errMediaFormat}
 u:=*p.base
 raw:=strings.TrimRight(u.EscapedPath(),"/")+"/"+folder+"/"+url.PathEscape(a.name)+"/"+url.PathEscape(a.password)+"/"+url.PathEscape(key)+"."+ext
 path,e:=url.PathUnescape(raw);if e!=nil{return nil,ErrOrigin};u.Path,u.RawPath,u.RawQuery=path,raw,""
 if !p.allowedMedia(&u){return nil,ErrOrigin};return &u,nil
}
var byteRange=regexp.MustCompile("^bytes=(?:[0-9]+-[0-9]*|-[0-9]+)$")
var contentRange=regexp.MustCompile("^bytes (?:[0-9]+-[0-9]+|\\*)/(?:[0-9]+|\\*)$")
func(p *Provider) openMedia(ctx context.Context,method string,u *url.URL,rangeHeader string)(*http.Response,error){
 if !p.allowedMedia(u)||rangeHeader!=""&&!byteRange.MatchString(rangeHeader){return nil,ErrOrigin}
 // Only GET/HEAD media may follow an origin redirect. The API login,
 // catalog and artwork transports remain unchanged. No ambient headers,
 // Referer, cookies or Basic credentials are forwarded.
 if method!="GET"&&method!="HEAD"{return nil,ErrOrigin}
 current:=u
 seen:=map[string]bool{}
 for hop:=0;hop<=3;hop++{
  if seen[current.String()]{return nil,ErrOrigin};seen[current.String()]=true
  req,e:=http.NewRequestWithContext(ctx,method,current.String(),nil);if e!=nil{return nil,ErrOrigin}
  if p.userAgent!=""{req.Header.Set("User-Agent",p.userAgent)}
  req.Header.Set("Accept-Encoding","identity");if rangeHeader!=""{req.Header.Set("Range",rangeHeader)}
  res,e:=p.mediaClient.Do(req);if e!=nil{return nil,ErrOrigin}
  switch res.StatusCode{
  case 301,302,303,307,308:
   next,e:=res.Location();res.Body.Close()
   if hop==3||e!=nil||!p.allowedMedia(next)||current.Scheme=="https"&&next.Scheme!="https"{return nil,ErrOrigin}
   current=next
  default:return res,nil
  }
 }
 return nil,ErrOrigin
}
func mediaContext(parent context.Context,g *playGrant)(context.Context,context.CancelFunc){
 ctx,cancel:=context.WithCancel(parent);stop:=context.AfterFunc(g.ctx,cancel);return ctx,func(){stop();cancel()}
}
func validMediaType(raw string)string{
 t,_,e:=mime.ParseMediaType(raw);if e!=nil{return ""}
 t=strings.ToLower(t)
 if strings.HasPrefix(t,"video/")||strings.HasPrefix(t,"audio/"){return t}
 switch t{case "application/octet-stream","application/vnd.apple.mpegurl","application/x-mpegurl","application/mp4":return t};return ""
}
func manifestType(t string)bool{return t=="application/vnd.apple.mpegurl"||t=="application/x-mpegurl"||t=="audio/mpegurl"||t=="audio/x-mpegurl"}
func sandbox(w http.ResponseWriter){w.Header().Set("Content-Security-Policy","default-src 'none'; sandbox");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Cache-Control","private, no-store")}
// Only standard plain HLS is supported here. Encrypted manifests and
// unknown URI-bearing tags are explicitly refused, not bypassed.
func rewriteHLS(body io.Reader,base *url.URL,allowed func(*url.URL)bool,link func(*url.URL)(string,error))([]byte,error){
 raw,e:=io.ReadAll(io.LimitReader(body,maxManifest+1));if e!=nil||int64(len(raw))>maxManifest{return nil,ErrLimit}
 lines,e:=liveManifestLines(raw);if e!=nil{return nil,e}
 if len(lines)==0||strings.TrimSpace(lines[0])!="#EXTM3U"{return nil,errMediaFormat}
 resolve:=func(raw string)(string,error){u,e:=url.Parse(strings.TrimSpace(raw));if e!=nil{return "",errMediaFormat};u=base.ResolveReference(u);if !allowed(u){return "",errMediaFormat};return link(u)}
 var out strings.Builder
 for _,line:=range lines{
  if len(line)>65536{return nil,ErrLimit};line=strings.TrimSpace(line);if line==""{continue}
  if !strings.HasPrefix(line,"#"){v,e:=resolve(line);if e!=nil{return nil,e};out.WriteString(v);out.WriteByte('\n');continue}
  if !strings.HasPrefix(line,"#EXT"){continue}
  tag,_,_:=strings.Cut(line,":")
  switch tag{
  case "#EXT-X-KEY":if line!="#EXT-X-KEY:METHOD=NONE"{return nil,errMediaFormat}
  case "#EXT-X-MAP","#EXT-X-MEDIA","#EXT-X-I-FRAME-STREAM-INF","#EXT-X-PART","#EXT-X-PRELOAD-HINT","#EXT-X-RENDITION-REPORT":
   if strings.Contains(line,"{$")||strings.Contains(line,"VIVOAPK_LINK"){return nil,errMediaFormat}
   for strings.Contains(line,"URI="){
    at:=strings.Index(line,"URI=");if at+4>=len(line)||line[at+4]!='"'{return nil,errMediaFormat}
    rest:=line[at+5:];end:=strings.IndexByte(rest,'"');if end<0{return nil,errMediaFormat}
    v,e:=resolve(rest[:end]);if e!=nil{return nil,e};line=line[:at]+"VIVOAPK_LINK=\""+v+"\""+rest[end+1:]
   }
  case "#EXTM3U","#EXT-X-VERSION","#EXT-X-TARGETDURATION","#EXT-X-MEDIA-SEQUENCE","#EXT-X-DISCONTINUITY-SEQUENCE","#EXT-X-DISCONTINUITY","#EXT-X-ENDLIST","#EXT-X-PLAYLIST-TYPE","#EXT-X-INDEPENDENT-SEGMENTS","#EXT-X-STREAM-INF","#EXT-X-BYTERANGE","#EXT-X-PROGRAM-DATE-TIME","#EXT-X-GAP","#EXT-X-START","#EXT-X-SERVER-CONTROL","#EXT-X-PART-INF","#EXT-X-SKIP","#EXTINF":
   if strings.Contains(line,"URI=")||strings.Contains(line,"{$"){return nil,errMediaFormat}
   if tag=="#EXTINF"{if i:=strings.IndexByte(line,',');i>=0{line=line[:i+1]}} // omit free-text segment label
  default:return nil,errMediaFormat
  }
  if strings.Contains(strings.ToLower(line),"http://")||strings.Contains(strings.ToLower(line),"https://"){return nil,errMediaFormat}
  line=strings.ReplaceAll(line,"VIVOAPK_LINK=","URI=")
  out.WriteString(line);out.WriteByte('\n')
 }
 if int64(out.Len())>2*maxManifest{return nil,ErrLimit};return []byte(out.String()),nil
}
func(b *Bridge) relayHLS(w http.ResponseWriter,r *http.Request,g *playGrant,res *http.Response,body io.Reader){
 targets:=map[string]*url.URL{}
 payload,e:=rewriteHLS(body,res.Request.URL,b.sourceFor(g.owner).allowedMedia,func(u *url.URL)(string,error){
  id:=stableID(b.key,"hls-target",g.id,u.String())
  if len(targets)>=maxTargets&&targets[id]==nil{return "",ErrLimit};targets[id]=u
  return "/Videos/"+g.item+"/live/"+id+"?PlaySessionId="+g.id,nil
 })
 if e!=nil{w.WriteHeader(415);return};if e=b.media.addTargets(g,targets);e!=nil{w.WriteHeader(503);return}
 if g.ctx.Err()!=nil{w.WriteHeader(401);return}
 // Do not return source credentials accidentally included in free-text
 // provider attributes. Short credentials are not embedded by the relay.
 if len(g.owner.account.password)>=8&&strings.Contains(string(payload),g.owner.account.password){w.WriteHeader(415);return}
 sandbox(w);w.Header().Set("Content-Type","application/vnd.apple.mpegurl");w.Header().Set("Content-Length",strconv.Itoa(len(payload)))
 _,_=w.Write(payload)
}
// The same periodic authorization and connection-limit checks are used by
// both the original byte relay and Direct Play live TS.
func(b *Bridge) watchMediaSession(ctx context.Context,cancel context.CancelFunc,s *session)func(){
 done:=make(chan struct{})
 go func(){ticker:=time.NewTicker(30*time.Second);defer ticker.Stop();defer close(done)
  for{select{case <-ctx.Done():return;case <-ticker.C:
   check,stop:=context.WithTimeout(ctx,25*time.Second);_,e:=b.validateSession(check,s);stop()
   if e!=nil{cancel();return}
   s.mu.Lock();n:=s.auth.connections;s.mu.Unlock()
   if n<=0||b.media.overLimit(s.uid,n){cancel();return}
  }}
 }()
 return func(){cancel();<-done}
}
func(b *Bridge) stream(w http.ResponseWriter,r *http.Request,item,target string){b.streamRoute(w,r,item,target,nil)}
func(b *Bridge) streamRoute(w http.ResponseWriter,r *http.Request,item,target string,hls *vodHLSRoute){
 id:=query(r,"PlaySessionId");if id!=""&&len(id)!=64{w.WriteHeader(401);return}
 if hls!=nil{
  var e error;id,_,e=singleParam(r,"PlaySessionId");if e!=nil||id!=""&&len(id)!=64{w.WriteHeader(401);return}
 }
 var owner *session
 if readCredentials(r).Token!=""{var e error;owner,e=b.lookup(r);if e!=nil{failure(w,e);return}}
 g:=b.media.get(id,item,owner,b.now());if g==nil{w.WriteHeader(401);return}
 s,e:=b.validateSession(r.Context(),g.owner);if e!=nil{failure(w,e);return}
 if hls!=nil{
  if uid:=query(r,"UserId");uid!=""&&!strings.EqualFold(uid,s.uid){w.WriteHeader(403);return}
  if !hls.valid(g){w.WriteHeader(404);return}
 }
 address:=g.source;if target!=""&&!(g.meta.sourceHLS&&g.meta.remux==nil){address=b.media.target(g,target);if address==nil{w.WriteHeader(404);return}}
 rg:=r.Header.Get("Range");if len(rg)>256||rg!=""&&!byteRange.MatchString(rg){w.WriteHeader(416);return}
 s.mu.Lock();limit:=s.auth.connections;s.mu.Unlock()
 // HEAD for an already verified raw TS grant describes the stream;
 // it must neither claim the prepared input nor evict a running play.
 if g.meta.kind=="TvChannel"&&g.format=="ts"&&g.live==nil&&target==""&&r.Method=="HEAD"{
  if rg!=""&&rg!="bytes=0-"{w.WriteHeader(416);return}
  if limit<=0{w.WriteHeader(429);return}
  sandbox(w);w.Header().Set("Content-Type","video/mp2t");w.WriteHeader(200);return
 }
 if e=b.media.admit(g,limit,b.now());e!=nil{w.WriteHeader(429);return}
 if hls!=nil{
  ctx,cancel:=mediaContext(r.Context(),g);defer cancel()
  b.vodHLS(ctx,w,r,g,limit,hls);return
 }
 if g.live!=nil{if target!=""{w.WriteHeader(404);return};b.remuxStream(w,r,g,limit);return}
 if g.meta.sourceHLS&&g.meta.remux==nil{b.directSourceHLS(w,r,g,s,target,limit);return}
 ctx,cancel:=mediaContext(r.Context(),g);defer cancel()
 if g.meta.vod!=nil{if target!=""{w.WriteHeader(404);return};b.vodStream(ctx,w,r,g,limit);return}
 if g.meta.size>0&&target==""{b.streamFile(ctx,w,r,g,s);return}
 // An analyzed live TS feed has no seekable byte range or fixed length.
 // A from-start Range request is the same as a normal live GET.
 if g.meta.kind=="TvChannel"&&g.format=="ts"&&target==""&&r.Method=="GET"&&(rg==""||rg=="bytes=0-"){
  b.streamDirectLive(ctx,w,g);return
 }
 release,e:=b.media.acquire(ctx,s,g,limit);if e!=nil{w.WriteHeader(429);return};defer release()
 rc:=http.NewResponseController(w);_=rc.SetWriteDeadline(time.Now().Add(60*time.Second))
 stall:=time.AfterFunc(mediaStall,cancel);defer stall.Stop()
 res,e:=b.sourceFor(s).openMedia(ctx,r.Method,address,rg);if e!=nil{w.WriteHeader(502);return};defer res.Body.Close()
 if res.StatusCode==401||res.StatusCode==403{w.WriteHeader(403);return}
 if res.StatusCode==429{w.WriteHeader(429);return}
 if res.StatusCode==416{if v:=res.Header.Get("Content-Range");contentRange.MatchString(v){w.Header().Set("Content-Range",v)};w.WriteHeader(416);return}
 if res.StatusCode!=200&&res.StatusCode!=206{w.WriteHeader(502);return}
 if enc:=res.Header.Get("Content-Encoding");enc!=""&&enc!="identity"{w.WriteHeader(502);return}
 var span byteSpan
 length:=res.ContentLength
 if res.StatusCode==206{
  span,e=verifiedPartial(res,rg,0);if e!=nil{w.WriteHeader(502);return};length=span.length()
 }
 typ:=validMediaType(res.Header.Get("Content-Type"))
 rawType,_,_:=mime.ParseMediaType(res.Header.Get("Content-Type"))
 if typ==""&&res.Header.Get("Content-Type")!=""&&rawType!="text/plain"{w.WriteHeader(415);return}
 defer b.watchMediaSession(ctx,cancel,s)()
 var body io.Reader=res.Body
 if length>=0{body=io.LimitReader(body,length)}
 reader:=bufio.NewReaderSize(body,64<<10)
 if r.Method!="HEAD"{
  prefix,_:=reader.Peek(7)
  if span.start==0&&string(prefix)=="#EXTM3U"||manifestType(typ)||strings.HasSuffix(address.Path,".m3u8"){
   if res.StatusCode!=200{w.WriteHeader(502);return};b.relayHLS(w,r,g,res,reader);return
  }
  // An arbitrary byte-range seek can legitimately begin with these bytes.
  if span.start==0&&len(prefix)>0&&(strings.HasPrefix(strings.TrimSpace(string(prefix)),"<")||strings.HasPrefix(strings.TrimSpace(string(prefix)),"{")){w.WriteHeader(502);return}
 }
 if rawType=="text/plain"{w.WriteHeader(415);return}
 sandbox(w)
 if typ==""{typ="application/octet-stream"}
 if r.Method=="HEAD"&&(manifestType(typ)||strings.HasSuffix(address.Path,".m3u8")){w.Header().Set("Content-Type","application/vnd.apple.mpegurl");w.WriteHeader(200);return}
 if res.StatusCode==206{w.Header().Set("Content-Range",res.Header.Get("Content-Range"))}
 w.Header().Set("Content-Type",typ);if length>=0{w.Header().Set("Content-Length",strconv.FormatInt(length,10))}
 if res.StatusCode==206||strings.EqualFold(res.Header.Get("Accept-Ranges"),"bytes"){w.Header().Set("Accept-Ranges","bytes")}
 w.WriteHeader(res.StatusCode);if r.Method=="HEAD"{return}
 buf:=make([]byte,64<<10)
 for{
  if ctx.Err()!=nil{return};stall.Reset(mediaStall)
  n,e:=reader.Read(buf)
  if n>0{_=rc.SetWriteDeadline(time.Now().Add(30*time.Second));if _,err:=w.Write(buf[:n]);err!=nil{return};if g.format=="ts"||target!=""{_=rc.Flush()}}
  if e!=nil{return}
 }
}
func(b *Bridge) reportPlay(w http.ResponseWriter,r *http.Request,s *session,stop bool){
 var v struct{PlaySessionId,ItemId,MediaSourceId string;PositionTicks *int64;Failed bool;AudioStreamIndex,SubtitleStreamIndex *int}
 if e:=decodeRequest(w,r,&v,64<<10);e!=nil||v.PositionTicks!=nil&&(*v.PositionTicks<0||*v.PositionTicks>864000000000000){w.WriteHeader(400);return}
 report,ok:=b.media.report(s,v.PlaySessionId,clientGUID(v.ItemId),stop,v.Failed,v.PositionTicks,b.now());if !ok{w.WriteHeader(404);return}
 if report.save&&s.ctx.Err()==nil{
  _,e:=b.state.change(s.stateScope(),report.item,report.meta.kind,func(m *userMark){
   m.Last=b.now().Unix();m.Runtime=report.meta.runtime
   complete:=stop&&m.Runtime>0&&report.position>=m.Runtime-m.Runtime/10
   if complete{m.Played=true;m.Position=0;if m.Count<1000000{m.Count++}}else{m.Played=false;m.Position=report.position}
  });if e!=nil{failure(w,e);return}
  b.notifyUserData(s,report.item)
 }
 // Remember only indices verified on an active, authorized grant.
 // A preference failure must not stop successful playback.
 if report.active&&report.meta.tracks!=nil&&s.ctx.Err()==nil&&(v.MediaSourceId==""||clientGUID(v.MediaSourceId)==report.item){
  audio:=v.AudioStreamIndex
  if report.meta.remux!=nil&&audio!=nil&&*audio!=report.meta.remux.audio{audio=nil}
  b.state.rememberTracks(s.stateScope(),report.meta.tracks,audio,v.SubtitleStreamIndex)
 }
 w.WriteHeader(204)
}
func mediaFailure(w http.ResponseWriter,e error){
 switch{case errors.Is(e,ErrDenied),errors.Is(e,errMediaGrant):w.WriteHeader(401);case errors.Is(e,errMediaLimit):w.WriteHeader(429);case errors.Is(e,errNotFound):w.WriteHeader(404);case errors.Is(e,errMediaFormat):writeJSON(w,200,map[string]any{"MediaSources":[]any{},"ErrorCode":"NoCompatibleStream"});default:w.WriteHeader(503)}
}
