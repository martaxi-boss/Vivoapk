// Resolve the authoritative Xtream source of each authorized subscription.
// Contract: https://megaott.net/docs/subscriptions#retrieve-a-subscription-by-username
// The current API supports exact, owner-scoped lookup; do not enumerate users,
// guess subdomains, reuse another customer's host, or mutate subscriptions.
package bridge

import (
 "context"
 "encoding/json"
 "net"
 "net/http"
 "net/netip"
 "net/url"
 "regexp"
 "strconv"
 "strings"
 "time"
)

const megaAPIBase = "https://megaott.net/api"
const maxMegaResponse = 2 << 20

// Normal domains supplied by the owner (panel screenshot, 2026-12-02).
// daizsmart.com is the historical PINK IPTV TV-domain reference, not a
// universal TV hostname. The API's exact two fields remain authoritative.
const normalMegaDomains = "zvpnm.com,pinkiptv.com,fhvpnw.com,fqvpnw.com,beuaya.com"
const smartMegaDomains = "daizsmart.com"

type megaResolver struct {
 base string
 token string
 client *http.Client
 normal, smart []string
 allowHTTP bool
}
type megaBinding struct {
 ID int64
 DNS, SmartDNS string
 TV bool
}
type megaMetadata struct {
 Type string
 ID int64
 Username string
 DNS string `json:"dns_link"`
 SmartDNS string `json:"dns_link_for_samsung_lg"`
 Expires json.RawMessage `json:"expiring_at"`
 Connections wireText `json:"max_connections"`
 // Never decode/store the password, notes or other unrelated personal data.
}
type megaGrant struct {
 binding megaBinding
 expiry time.Time
 connections int
}
var dnsLabel = regexp.MustCompile("^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$")

func validSourceHost(host string) bool {
 if len(host)>253 || !strings.Contains(host,".") || net.ParseIP(host)!=nil {return false}
 for _,label:=range strings.Split(strings.ToLower(host),"."){if !dnsLabel.MatchString(label){return false}}
 return true
}
func domainList(defaults,extra string)([]string,error){
 var out []string
 seen:=map[string]bool{}
 for _,d:=range strings.Split(defaults+","+extra,","){
  d=strings.ToLower(strings.TrimSpace(d));if d==""{continue}
  if !validSourceHost(d)||len(out)>=64{return nil,ErrOrigin}
  if !seen[d]{out=append(out,d);seen[d]=true}
 }
 return out,nil
}
func assignedOrigin(raw string,domains []string,allowHTTP bool)(*url.URL,error){
 if raw==""||len(raw)>1024||strings.TrimSpace(raw)!=raw{return nil,ErrOrigin}
 u,e:=url.Parse(raw)
 if e!=nil||u.User!=nil||u.Opaque!=""||u.RawQuery!=""||u.ForceQuery||u.Fragment!=""||u.RawPath!=""||(u.Path!=""&&u.Path!="/")||u.Scheme!="https"&&!(allowHTTP&&u.Scheme=="http"){return nil,ErrOrigin}
 host:=strings.ToLower(u.Hostname());if !validSourceHost(host){return nil,ErrOrigin}
 if port:=u.Port();port!=""{n,e:=strconv.Atoi(port);if e!=nil||n<1||n>65535{return nil,ErrOrigin}}
 if len(domains)>0{
  allowed:=false
  for _,d:=range domains{if host==d||strings.HasSuffix(host,"."+d){allowed=true;break}}
  if !allowed{return nil,ErrOrigin}
 }
 u.Host=strings.ToLower(u.Host);u.Path=""
 return u,nil
}
func smartTVClient(c credentials,agent string)bool{
 // Only platform selection, never an authorization claim. Native Android
 // TV is not Samsung Tizen or LG webOS. Phone model names alone are not TV.
 if strings.Contains(strings.ToLower(c.Client),"android"){return false}
 s:=strings.ToLower(c.Client+" "+c.Device+" "+agent)
 for _,mark:=range []string{"tizen","webos","web0s","netcast","samsung smart tv","samsung tv","lg smart tv","lg tv","jellyfin for samsung","jellyfin for lg","jellyfin samsung","jellyfin lg"}{
  if strings.Contains(s,mark){return true}
 }
 return false
}
var deniedIPPrefixes=[]netip.Prefix{
 netip.MustParsePrefix("0.0.0.0/8"),netip.MustParsePrefix("100.64.0.0/10"),
 netip.MustParsePrefix("192.0.0.0/24"),netip.MustParsePrefix("192.0.2.0/24"),
 netip.MustParsePrefix("192.88.99.0/24"),netip.MustParsePrefix("198.18.0.0/15"),
 netip.MustParsePrefix("198.51.100.0/24"),netip.MustParsePrefix("203.0.113.0/24"),
 netip.MustParsePrefix("240.0.0.0/4"),netip.MustParsePrefix("2001::/23"),
 netip.MustParsePrefix("2001:db8::/32"),netip.MustParsePrefix("2002::/16"),
 netip.MustParsePrefix("3fff::/20"),
}
var globalIPv6=netip.MustParsePrefix("2000::/3")
func publicSourceIP(ip netip.Addr)bool{
 ip=ip.Unmap()
 if !ip.IsValid()||!ip.IsGlobalUnicast()||ip.IsPrivate()||ip.IsLoopback()||ip.IsLinkLocalUnicast()||ip.Zone()!=""{return false}
 if ip.Is6()&&!globalIPv6.Contains(ip){return false}
 for _,p:=range deniedIPPrefixes{if p.Contains(ip){return false}}
 return true
}
// Validate every DNS answer and dial the checked literal IP. This prevents
// private-network and DNS-rebinding connections, preserves URL Host and TLS
// verification, and never uses an ambient HTTP proxy or redirects for login.
func publicSourceDial(ctx context.Context,network,address string)(net.Conn,error){
 host,port,e:=net.SplitHostPort(address);if e!=nil{return nil,ErrOrigin}
 ips,e:=net.DefaultResolver.LookupNetIP(ctx,"ip",host)
 if e!=nil||len(ips)==0||len(ips)>32{return nil,ErrOrigin}
 for _,ip:=range ips{if !publicSourceIP(ip){return nil,ErrOrigin}}
 d:=net.Dialer{Timeout:8*time.Second,KeepAlive:30*time.Second}
 for _,ip:=range ips{
  ip=ip.Unmap()
  if network=="tcp4"&&!ip.Is4()||network=="tcp6"&&!ip.Is6(){continue}
  conn,e:=d.DialContext(ctx,network,net.JoinHostPort(ip.String(),port));if e==nil{return conn,nil}
  if ctx.Err()!=nil{return nil,ErrOrigin}
 }
 return nil,ErrOrigin
}
// NewMegaProvider is the production constructor. NewProvider remains the
// Xtream transport constructor used for verified offline fixtures. The
// template is never an Xtream/media destination: each successful login
// receives an immutable, separately allowlisted provider view.
func NewMegaProvider(base,token string,allowHTTP bool,extraNormal,extraSmart,userAgent string)(*Provider,error){
 if strings.TrimRight(base,"/")!=megaAPIBase||token==""||len(token)>4096||strings.ContainsAny(token,"\r\n\x00 \t"){return nil,ErrOrigin}
 normal,e:=domainList(normalMegaDomains,extraNormal);if e!=nil{return nil,e}
 smart,e:=domainList(smartMegaDomains+","+strings.Join(normal,","),extraSmart);if e!=nil{return nil,e}
 if userAgent==""{userAgent="VivoAPK/1.0"}
 if len(userAgent)>256{return nil,ErrOrigin};for _,c:=range userAgent{if c<32||c>126{return nil,ErrOrigin}}
 p,e:=NewProvider(megaAPIBase,false);if e!=nil{return nil,e}
 for _,client:=range []*http.Client{p.client,p.lists,p.artClient,p.mediaClient}{
  tr,ok:=client.Transport.(*http.Transport);if !ok{return nil,ErrOrigin}
  tr.Proxy=nil;tr.DialContext=publicSourceDial;tr.DialTLSContext=nil;tr.DialTLS=nil
 }
 apiTransport:=p.client.Transport.(*http.Transport).Clone()
 apiTransport.MaxConnsPerHost=2
 p.mega=&megaResolver{base:megaAPIBase,token:token,allowHTTP:allowHTTP,normal:normal,smart:smart,client:&http.Client{Transport:apiTransport,Timeout:10*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}}
 p.artOrigins=map[string]bool{};p.mediaOrigins=map[string]bool{};p.userAgent=userAgent
 // As in the original Polyfin confined artwork fetch, a provider poster
 // may be on a public CDN different from its authenticated media origin.
 // Only this artwork client accepts such catalogue references; its
 // transport already validates and pins every public DNS answer.
 p.confinedArtwork=true
 p.artClient.CheckRedirect=confinedArtworkRedirect
 artTransport:=p.artClient.Transport.(*http.Transport)
 artTransport.MaxResponseHeaderBytes=64<<10
 return p,nil
}
func (m *megaResolver) read(ctx context.Context,path string,q url.Values)(megaMetadata,error){
 var zero megaMetadata
 ctx,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
 u:=m.base+path;if len(q)>0{u+="?"+q.Encode()}
 r,e:=http.NewRequestWithContext(ctx,http.MethodGet,u,nil);if e!=nil{return zero,ErrOrigin}
 r.Header.Set("Accept","application/json")
 r.Header.Set("Authorization","Bearer "+m.token)
 res,e:=m.client.Do(r);if e!=nil{return zero,ErrOrigin}
 if res.StatusCode!=200{
  res.Body.Close()
  switch res.StatusCode{case 404,409,422:return zero,ErrDenied}
  // A reseller-token refusal is a configuration/upstream failure, not
  // a definitive invalid customer password. Do not retry another origin.
  return zero,ErrOrigin
 }
 return decodeBounded(res,maxMegaResponse,func(d *json.Decoder)(megaMetadata,error){var v megaMetadata;e:=d.Decode(&v);return v,e})
}
func (m *megaResolver) metadata(v megaMetadata,name string,id int64,tv bool,now time.Time)(megaGrant,error){
 var out megaGrant
 if !strings.EqualFold(v.Type,"m3u")||v.ID<=0||v.Username!=name||id>0&&id!=v.ID{return out,ErrDenied}
 normal,e:=assignedOrigin(v.DNS,m.normal,m.allowHTTP);if e!=nil{return out,e}
 out.binding=megaBinding{ID:v.ID,DNS:normal.String(),TV:tv}
 if v.SmartDNS!=""{
  // Preserve the second authoritative field even when using a normal
  // device. Only selecting it authorizes a connection to a TV host.
  tvOrigin,e:=assignedOrigin(v.SmartDNS,nil,m.allowHTTP);if e!=nil{return out,e}
  out.binding.SmartDNS=tvOrigin.String()
 }
 if tv{if _,e=m.selected(out.binding);e!=nil{return out,e}}
 if len(v.Expires)==0{return out,ErrOrigin}
 if string(v.Expires)!="null"{
  var raw string;if json.Unmarshal(v.Expires,&raw)!=nil{return out,ErrOrigin}
  expiry,e:=time.Parse("2006-01-02 15:04:05 GMT-0700",raw)
  if e!=nil{expiry,e=time.Parse(time.RFC3339,raw)}
  if e!=nil{return out,ErrOrigin}
  if !now.Before(expiry){return out,ErrDenied};out.expiry=expiry
 }
 n,e:=strconv.Atoi(string(v.Connections));if e!=nil||n<0{return out,ErrOrigin}
 out.connections=n
 return out,nil
}
func (m *megaResolver) selected(v megaBinding)(*url.URL,error){
 if v.ID<=0{return nil,ErrOrigin}
 if _,e:=assignedOrigin(v.DNS,m.normal,m.allowHTTP);e!=nil{return nil,e}
 if v.SmartDNS!=""{if _,e:=assignedOrigin(v.SmartDNS,nil,m.allowHTTP);e!=nil{return nil,e}}
 if v.TV{return assignedOrigin(v.SmartDNS,m.smart,m.allowHTTP)}
 return assignedOrigin(v.DNS,m.normal,m.allowHTTP)
}
func (p *Provider) boundProvider(v *megaBinding)(*Provider,error){
 if p.mega==nil{if v!=nil{return nil,ErrOrigin};return p,nil}
 if v==nil{return nil,ErrOrigin}
 selected,e:=p.mega.selected(*v);if e!=nil{return nil,e}
 q:=*p;q.base=selected;q.mega=nil
 q.artOrigins=map[string]bool{originKey(selected):true}
 q.mediaOrigins=map[string]bool{originKey(selected):true}
 for origin:=range p.artOrigins{q.artOrigins[origin]=true}
 for origin:=range p.mediaOrigins{q.mediaOrigins[origin]=true}
 return &q,nil
}
func effectiveEntitlement(a entitlement,g megaGrant)entitlement{
 if !g.expiry.IsZero()&&(a.expiry.IsZero()||g.expiry.Before(a.expiry)){a.expiry=g.expiry}
 if g.connections<a.connections{a.connections=g.connections}
 return a
}
func(b *Bridge) sourceFor(s *session)*Provider{
 if s!=nil&&s.provider!=nil{return s.provider}
 return b.provider
}
type sourceContextKey struct{}
func(b *Bridge) withSource(ctx context.Context,s *session)context.Context{
 return context.WithValue(ctx,sourceContextKey{},b.sourceFor(s))
}
func(b *Bridge) sourceIn(ctx context.Context)*Provider{
 if p,ok:=ctx.Value(sourceContextKey{}).(*Provider);ok&&p!=nil{return p}
 return b.provider
}
func(b *Bridge) loginSource(ctx context.Context,a account,c credentials,agent string,now time.Time)(*Provider,*megaBinding,entitlement,error){
 p:=b.provider
 if p.mega==nil{ent,e:=p.validate(ctx,a,now);return p,nil,ent,e}
 if len([]rune(a.name))>191{return nil,nil,entitlement{},ErrDenied}
 m:=p.mega
 v,e:=m.read(ctx,"/v1/subscriptions/by-username",url.Values{"username":{a.name}})
 if e!=nil{return nil,nil,entitlement{},e}
 grant,e:=m.metadata(v,a.name,0,smartTVClient(c,agent),now);if e!=nil{return nil,nil,entitlement{},e}
 source,e:=p.boundProvider(&grant.binding);if e!=nil{return nil,nil,entitlement{},e}
 authCtx,cancel:=context.WithTimeout(ctx,12*time.Second);defer cancel()
 auth,e:=source.validate(authCtx,a,now);if e!=nil{return nil,nil,entitlement{},e}
 return source,&grant.binding,effectiveEntitlement(auth,grant),nil
}
func(b *Bridge) revalidateSource(ctx context.Context,s *session,now time.Time)(entitlement,error){
 p:=b.sourceFor(s);m:=b.provider.mega
 if m==nil{return p.validate(ctx,s.account,now)}
 if s.binding==nil||p==b.provider{return entitlement{},ErrOrigin}
 v,e:=m.read(ctx,"/v1/subscriptions/"+strconv.FormatInt(s.binding.ID,10),nil);if e!=nil{return entitlement{},e}
 fresh,e:=m.metadata(v,s.account.name,s.binding.ID,s.binding.TV,now);if e!=nil{return entitlement{},e}
 selected,e:=m.selected(fresh.binding);if e!=nil{return entitlement{},e}
 // Never switch an authenticated stream/catalog to a new host in flight.
 // A changed assigned origin requires native sign-in again.
 if selected.String()!=p.base.String(){return entitlement{},ErrDenied}
 authCtx,cancel:=context.WithTimeout(ctx,12*time.Second);defer cancel()
 auth,e:=p.validate(authCtx,s.account,now);if e!=nil{return entitlement{},e}
 return effectiveEntitlement(auth,fresh),nil
}
// User ID and connection accounting are subscription-wide. Catalog and item
// IDs additionally bind the exact origin, because different DNS variants
// are not proven to use interchangeable IDs. Preferences remain per login.
func(b *Bridge) sessionIdentity(s *session){
 if s.binding==nil{
  s.uid=stableID(b.key,"user",b.provider.base.String(),s.account.name)
  s.scope=stableID(b.key,"catalog-scope",b.provider.base.String(),s.account.name,s.account.password)
  s.credentialScope=s.scope;s.itemNamespace=s.uid;return
 }
 id:=strconv.FormatInt(s.binding.ID,10)
 s.uid=stableID(b.key,"mega-subscription",b.provider.base.String(),id)
 s.credentialScope=stableID(b.key,"mega-credentials",s.uid,s.account.name,s.account.password)
 source:=b.sourceFor(s).base.String()
 s.scope=stableID(b.key,"mega-catalog",s.credentialScope,source)
 s.itemNamespace=stableID(b.key,"mega-items",s.uid,source)
}
func(s *session) stateScope()string{if s.credentialScope!=""{return s.credentialScope};return s.scope}
func(s *session) itemScope()string{if s.itemNamespace!=""{return s.itemNamespace};return s.uid}
