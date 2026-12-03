// Provider artwork is fetched only on demand. A short-lived session-bound
// tag authorizes image requests by clients that cannot attach API headers.
package bridge

import(
 "context"
 "crypto/subtle"
 "io"
 "net/http"
 "log"
 "strconv"
 "net/url"
 "strings"
 "time"
)

const maxArtworkBytes int64=8<<20

func(p *Provider) ConfigureArtworkOrigins(addresses string)error{
 for _,raw:=range strings.Split(addresses,","){
  raw=strings.TrimSpace(raw);if raw==""{continue}
  u,e:=url.Parse(raw)
  if e!=nil||u.Hostname()==""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||(u.Path!=""&&u.Path!="/")||u.Scheme!="https"&&u.Scheme!="http"{return ErrOrigin}
  p.artOrigins[originKey(u)]=true
 }
 return nil
}
func originKey(u *url.URL)string{return strings.ToLower(u.Scheme)+"://"+strings.ToLower(u.Host)}
// Match the original Polyfin confined artwork semantics, with the
// existing publicSourceDial DNS/private-network guard. References are
// obtained solely from an authorized provider list/detail, never from
// a URL supplied by a Jellyfin client.
func publicArtworkURL(u *url.URL)bool{
 if u==nil||u.User!=nil||u.Opaque!=""||u.Fragment!=""||u.ForceQuery||u.Scheme!="https"&&u.Scheme!="http"||!validSourceHost(u.Hostname())||len(u.String())>4096{return false}
 port:=u.Port()
 return port==""||u.Scheme=="http"&&port=="80"||u.Scheme=="https"&&port=="443"
}
func confinedArtworkRedirect(req *http.Request,via []*http.Request)error{
 if len(via)>3||!publicArtworkURL(req.URL)||req.Method!=http.MethodGet{return http.ErrUseLastResponse}
 // Never relay an upstream URL, account credential or API header to
 // a redirected CDN via Referer, cookies or authorization.
 req.Header.Del("Referer");req.Header.Del("Authorization");req.Header.Del("Cookie");req.Header.Del("X-Emby-Token");req.Header.Del("X-Emby-Authorization")
 return nil
}
func(p *Provider) allowedArtwork(address string)bool{
 u,e:=url.Parse(address)
 if p.mega!=nil||e!=nil||u.Hostname()==""||u.User!=nil||u.Fragment!=""||u.Opaque!=""||len(address)>4096||u.Scheme!="http"&&u.Scheme!="https"{return false}
 if p.artOrigins[originKey(u)]{return true}
 return p.confinedArtwork&&publicArtworkURL(u)
}
func(b *Bridge) artTag(s *session,id,kind string)string{return s.id+stableID(b.key,"artwork",s.scope,s.id,id,kind)}
func(b *Bridge) setArt(s *session,v map[string]any,id,primary,backdrop string){
 tags:=map[string]string{}
 if sqlArtwork(b.sourceFor(s),s.account,primary)!=""{tags["Primary"]=b.artTag(s,id,"primary")}
 if len(tags)>0{
  v["ImageTags"]=tags
  if kind,ok:=v["Type"].(string);ok&&(kind=="Movie"||kind=="Series"||kind=="Season"){v["PrimaryImageAspectRatio"]=float64(2)/3}
 }
 if sqlArtwork(b.sourceFor(s),s.account,backdrop)!=""{v["BackdropImageTags"]=[]string{b.artTag(s,id,"backdrop")}}
}
func(b *Bridge) artworkSession(r *http.Request,id,kind string)(*session,error){
 if readCredentials(r).Token!=""{return b.lookup(r)}
 tag:=query(r,"tag");if len(tag)!=64{return nil,ErrDenied}
 b.mu.Lock();var s *session
 for _,candidate:=range b.sessions{if candidate.id==tag[:32]{s=candidate;break}}
 b.mu.Unlock()
 if s==nil||subtle.ConstantTimeCompare([]byte(tag),[]byte(b.artTag(s,id,kind)))!=1{return nil,ErrDenied}
 return b.validateSession(r.Context(),s)
}
func(b *Bridge) artworkAddress(r *http.Request,s *session,id,kind string)(string,error){
 if d,c,e:=b.resolveChild(r,s,id);e==nil{
  if kind!="primary"{return "",errNotFound}
  if c.season{return d.seasons[c.index].image,nil};return d.episodes[c.index].image,nil
 }else if e!=errNotFound{return "",e}
 x,release,e:=b.findItem(r,s,id,false);if e!=nil{return "",e};defer release()
 if d:=b.cachedDetails(s,id);d!=nil{
  if kind=="primary"&&b.sourceFor(s).allowedArtwork(d.info.poster){return d.info.poster,nil}
  if kind=="backdrop"&&b.sourceFor(s).allowedArtwork(d.info.backdrop){return d.info.backdrop,nil}
 }
 if kind=="primary"&&b.sourceFor(s).allowedArtwork(x.image){return x.image,nil}
 if x.kind!="Movie"&&x.kind!="Series"{return "",errNotFound}
 d,e:=b.getDetails(r,s,x);if e!=nil{return "",e}
 if kind=="primary"{return d.info.poster,nil};if kind=="backdrop"{return d.info.backdrop,nil}
 return "",errNotFound
}
func(b *Bridge) artwork(w http.ResponseWriter,r *http.Request,id,kind string){
 if len(id)!=32||(kind!="primary"&&kind!="backdrop"){w.WriteHeader(404);return}
 s,e:=b.artworkSession(r,id,kind);if e!=nil{failure(w,e);return}
 // Native home rows request many images at once. Keep the existing
 // capacity but let the browser queue requests instead of losing posters.
 wait,stopWait:=context.WithTimeout(r.Context(),30*time.Second);defer stopWait()
 select{case b.artGate<-struct{}{}:defer func(){<-b.artGate}();case <-wait.Done():if r.Context().Err()==nil{w.WriteHeader(503)};return;case <-s.ctx.Done():w.WriteHeader(401);return}
 address,e:=b.artworkAddress(r,s,id,kind);if e!=nil{catalogFailure(w,e);return}
 if sqlArtwork(b.sourceFor(s),s.account,address)==""{w.WriteHeader(404);return}
 ctx,cancel:=context.WithTimeout(r.Context(),20*time.Second);defer cancel()
 stop:=context.AfterFunc(s.ctx,cancel);defer stop()
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,address,nil);if e!=nil{w.WriteHeader(502);return}
 req.Header.Set("Accept","image/jpeg,image/png,image/webp,image/gif")
 if agent:=b.sourceFor(s).userAgent;agent!=""{req.Header.Set("User-Agent",agent)}
 // Reuse the confined transport for every redirect, but also check the
 // final address for account fields before the request can be sent.
 p:=b.sourceFor(s)
 client:=*p.artClient
 if p.confinedArtwork{
  prior:=client.CheckRedirect
  client.CheckRedirect=func(req *http.Request,via []*http.Request)error{
   if sqlArtwork(p,s.account,req.URL.String())==""{return http.ErrUseLastResponse}
   if prior==nil{return http.ErrUseLastResponse}
   return prior(req,via)
  }
 }
 res,e:=client.Do(req);if e!=nil{log.Print("artwork fetch: unavailable");w.WriteHeader(502);return};defer res.Body.Close()
 if res.StatusCode!=200||res.ContentLength>maxArtworkBytes{
  log.Printf("artwork fetch: upstream_status_%d",res.StatusCode);w.WriteHeader(502);return
 }
 data,e:=io.ReadAll(io.LimitReader(res.Body,maxArtworkBytes+1));if e!=nil||int64(len(data))>maxArtworkBytes||len(data)==0{w.WriteHeader(502);return}
 mime:=http.DetectContentType(data)
 switch mime{case "image/jpeg","image/png","image/webp","image/gif":default:w.WriteHeader(415);return}
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 w.Header().Set("Content-Type",mime)
 w.Header().Set("Content-Length",strconv.Itoa(len(data)))
 w.Header().Set("X-Content-Type-Options","nosniff")
 w.Header().Set("Cache-Control","private, no-store")
 if r.Method=="HEAD"{w.WriteHeader(200);return}
 _,_=w.Write(data)
}
