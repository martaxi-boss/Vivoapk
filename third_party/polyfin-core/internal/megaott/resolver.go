// Package megaott adapts only reseller subscription authorization and
// credential validation to the original Polyfin core. No catalog, media,
// session or Jellyfin implementation lives here.
// Resolver logic preserved from VivoAPK bb9e84788768dce4bd2dd1b366458ea7f186a1f3 internal/bridge/mega.go
// and the authentication subset of internal/bridge/xtream.go.
// Polyfin-derived wire handling: Copyright (c) 2026 moodiness and contributors;
// MIT, see ../../LICENSE.
package megaott

import (
 "context"
 "encoding/json"
 "errors"
 "io"
 "net"
 "net/http"
 "net/netip"
 "net/url"
 "regexp"
 "strconv"
 "strings"
 "sync"
 "time"

 "github.com/jackc/pgx/v5/pgxpool"
 "github.com/moodiness/polyfin/internal/accounts"
 "github.com/moodiness/polyfin/internal/addons"
 "github.com/moodiness/polyfin/internal/iptv"
)

var (
 ErrDenied = errors.New("subscription refused")
 ErrOrigin = errors.New("provider unavailable or invalid response")
)

type wireText string

// Xtream sends identifiers and flags both as strings and as numbers.
func (t *wireText) UnmarshalJSON(b []byte) error {
 var s string
 if json.Unmarshal(b,&s)==nil { *t=wireText(s); return nil }
 var n json.Number
 if json.Unmarshal(b,&n)==nil { *t=wireText(n.String()); return nil }
 return ErrOrigin
}

type account struct { name, password string }
type entitlement struct { expiry time.Time; connections int; formats []string }


const megaAPIBase = "https://megaott.net/api"
const maxMegaResponse = 2 << 20
// A fresh provider confirmation is required at least daily, even for
// subscriptions without a reported expiry. This is local authorization,
// not a change to the commercial subscription expiry.
const maxAuthorizationAge=24*time.Hour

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
 retryMu sync.Mutex
 retryUntil time.Time
 failures int
 retryDB *pgxpool.Pool
 retrySaveFailed bool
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
func smartTVClient(c accounts.DeviceInfo,agent string)bool{
 // Only platform selection, never an authorization claim. Native Android
 // TV is not Samsung Tizen or LG webOS. Phone model names alone are not TV.
 if strings.Contains(strings.ToLower(c.Client),"android"){return false}
 s:=strings.ToLower(c.Client+" "+c.DeviceName+" "+agent)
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

func (m *megaResolver) read(ctx context.Context,path string,q url.Values)(megaMetadata,error){
 var zero megaMetadata
 if !m.requestDue(time.Now()){return zero,ErrOrigin}
 ctx,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
 u:=m.base+path;if len(q)>0{u+="?"+q.Encode()}
 r,e:=http.NewRequestWithContext(ctx,http.MethodGet,u,nil);if e!=nil{return zero,ErrOrigin}
 r.Header.Set("Accept","application/json")
 r.Header.Set("Authorization","Bearer "+m.token)
 res,e:=m.client.Do(r);if e!=nil{return zero,ErrOrigin}
 if res.StatusCode!=200{
  res.Body.Close()
  if res.StatusCode==http.StatusTooManyRequests||res.StatusCode==http.StatusServiceUnavailable{m.backoff(time.Now(),res.Header.Get("Retry-After"))}
  if res.StatusCode==404 || strings.HasSuffix(path,"/by-username")&&(res.StatusCode==409||res.StatusCode==422){return zero,ErrDenied}
  // A reseller-token refusal is a configuration/upstream failure, not
  // a definitive invalid customer password. Do not retry another origin.
  return zero,ErrOrigin
 }
 v,e:=decodeBounded(res,maxMegaResponse,func(d *json.Decoder)(megaMetadata,error){var v megaMetadata;e:=d.Decode(&v);return v,e})
 if e==nil{m.clearBackoff(time.Now())}
 return v,e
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


// Resolver uses two independent confined HTTP clients. The reseller bearer
// is sent only to the exact authorized API. The customer's own password is
// used solely for the selected assigned Xtream origin.
type Resolver struct {
 meta *megaResolver
 auth *http.Client
 userAgent string
}

func confinedClient(timeout time.Duration) *http.Client {
 tr := http.DefaultTransport.(*http.Transport).Clone()
 tr.Proxy = nil
 tr.DialContext = publicSourceDial
 tr.DialTLSContext = nil
 tr.DialTLS = nil
 tr.MaxConnsPerHost = 2
 tr.MaxIdleConnsPerHost = 2
 tr.ResponseHeaderTimeout = 10*time.Second
 tr.MaxResponseHeaderBytes = 64<<10
 return &http.Client{Transport: tr, Timeout: timeout,
  CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func NewResolver(base, token string, allowHTTP bool, extraNormal, extraSmart, userAgent string) (*Resolver,error) {
 if strings.TrimRight(base,"/")!=megaAPIBase || token=="" || len(token)>4096 || strings.ContainsAny(token,"\r\n\x00 \t") { return nil,ErrOrigin }
 normal,e:=domainList(normalMegaDomains,extraNormal);if e!=nil{return nil,e}
 smart,e:=domainList(smartMegaDomains+","+strings.Join(normal,","),extraSmart);if e!=nil{return nil,e}
 if userAgent==""{userAgent="VivoAPK/1.0"}
 if len(userAgent)>256{return nil,ErrOrigin}
 for _,c:=range userAgent{if c<32||c>126{return nil,ErrOrigin}}
 return &Resolver{meta:&megaResolver{base:megaAPIBase,token:token,allowHTTP:allowHTTP,normal:normal,smart:smart,client:confinedClient(10*time.Second)},auth:confinedClient(12*time.Second),userAgent:userAgent},nil
}

// Grant deliberately has no public fields that JSON could serialize. The
// native source constructor is the only intended consumer of Account.
type Grant struct {
 binding megaBinding
 expiry time.Time
 connections int
 source iptv.Account
}

func (g Grant) SubscriptionID() int64 { return g.binding.ID }
func (g Grant) Expiry() time.Time { return g.expiry }
func (g Grant) Connections() int { return g.connections }
func (g Grant) Account() iptv.Account { return g.source }
func (g Grant) String() string { return "Mega OTT grant (redacted)" }
func (g Grant) GoString() string { return g.String() }

// Login resolves the exact subscription and validates the password supplied
// by the client. A successful result is suitable for the native IPTV
// importer's Account argument, not a second catalog or media engine.
func (r *Resolver) Login(ctx context.Context, username,password string, device accounts.DeviceInfo, agent string, now time.Time) (Grant,error) {
 if username==""||password==""||len([]rune(username))>191||len(password)>4096||
 strings.TrimSpace(username)!=username||strings.TrimSpace(password)!=password||
 strings.ContainsAny(username+password,"\r\n\x00") {return Grant{},ErrDenied}
 v,e:=r.meta.read(ctx,"/v1/subscriptions/by-username",url.Values{"username":{username}})
 if e!=nil{return Grant{},e}
 return r.resolve(ctx,v,username,password,0,smartTVClient(device,agent),now)
}

// Revalidate checks the same immutable subscription ID, not a new account
// with the same name. When an assigned DNS changes the returned grant is
// a verified candidate for native source Update; the caller must not
// switch an already active playback or assume IDs are interchangeable.
func (r *Resolver) Revalidate(ctx context.Context, previous Grant, now time.Time) (Grant,error) {
 if previous.binding.ID<=0{return Grant{},ErrDenied}
 v,e:=r.meta.read(ctx,"/v1/subscriptions/"+strconv.FormatInt(previous.binding.ID,10),nil)
 if e!=nil{return Grant{},e}
 return r.resolve(ctx,v,previous.source.Username,previous.source.Password,previous.binding.ID,previous.binding.TV,now)
}

func (r *Resolver) resolve(ctx context.Context,v megaMetadata,username,password string,id int64,tv bool,now time.Time)(Grant,error){
 meta,e:=r.meta.metadata(v,username,id,tv,now);if e!=nil{return Grant{},e}
 origin,e:=r.meta.selected(meta.binding);if e!=nil{return Grant{},e}
 p:=authSource{base:origin,client:r.auth,userAgent:r.userAgent,limited:func(header string){r.meta.backoff(time.Now(),header)}}
 auth,e:=p.validate(ctx,account{name:username,password:password},now);if e!=nil{return Grant{},e}
 if !meta.expiry.IsZero()&&(auth.expiry.IsZero()||meta.expiry.Before(auth.expiry)){auth.expiry=meta.expiry}
 if meta.connections<auth.connections{auth.connections=meta.connections}
 if deadline:=now.Add(maxAuthorizationAge);auth.expiry.IsZero()||deadline.Before(auth.expiry){auth.expiry=deadline}
 return Grant{binding:meta.binding,expiry:auth.expiry,connections:auth.connections,
 source:iptv.Account{Kind:addons.KindXtream,Server:origin.String(),Username:username,Password:password,UserAgent:r.userAgent}},nil
}

type authSource struct{base *url.URL;client *http.Client;userAgent string;limited func(string)}
func(p *authSource)request(ctx context.Context,a account)(*http.Response,error){
 u:=*p.base;u.Path="/player_api.php";u.RawPath=""
 u.RawQuery=url.Values{"username":{a.name},"password":{a.password}}.Encode()
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,u.String(),nil);if e!=nil{return nil,ErrOrigin}
 req.Header.Set("Accept","application/json");req.Header.Set("User-Agent",p.userAgent)
 res,e:=p.client.Do(req);if e!=nil{return nil,ErrOrigin}
 if res.StatusCode!=http.StatusOK{if p.limited!=nil&&(res.StatusCode==http.StatusTooManyRequests||res.StatusCode==http.StatusServiceUnavailable){p.limited(res.Header.Get("Retry-After"))};res.Body.Close();if res.StatusCode==401||res.StatusCode==403{return nil,ErrDenied};return nil,ErrOrigin}
 return res,nil
}

// The complete bounded response is required. Errors deliberately never
// contain a provider URL, query, password or reseller bearer.
func decodeBounded[T any](res *http.Response,max int64,read func(*json.Decoder)(T,error))(T,error){
 var zero T
 defer res.Body.Close()
 if res.ContentLength>max{return zero,ErrOrigin}
 l:=&io.LimitedReader{R:res.Body,N:max+1}
 d:=json.NewDecoder(l)
 v,e:=read(d);if e!=nil{return zero,ErrOrigin}
 var extra json.RawMessage
 if e=d.Decode(&extra);e!=io.EOF||l.N<=0{return zero,ErrOrigin}
 return v,nil
}

func (p *authSource) validate(ctx context.Context,a account,now time.Time)(entitlement,error) {
 res,e:=p.request(ctx,a); if e!=nil{return entitlement{},e}
 type reply struct {
  UserInfo struct {
   Auth wireText
   Status string
   Expiry json.RawMessage `json:"exp_date"`
   Max wireText `json:"max_connections"`
   Formats []string `json:"allowed_output_formats"`
  } `json:"user_info"`
 }
 v,e:=decodeBounded(res,256<<10,func(d *json.Decoder)(reply,error){var v reply;e:=d.Decode(&v);return v,e})
 if e!=nil{return entitlement{},e}
 u:=v.UserInfo
 if u.Auth!="1"||!strings.EqualFold(strings.TrimSpace(u.Status),"Active"){return entitlement{},ErrDenied}
 var expires time.Time
 // A present JSON null denotes an account with no reported expiry.
 // Missing/malformed fields are not treated as an unlimited subscription.
 if string(u.Expiry)!="null" {
  var t wireText
  if len(u.Expiry)==0||json.Unmarshal(u.Expiry,&t)!=nil{return entitlement{},ErrOrigin}
  n,e:=strconv.ParseInt(string(t),10,64)
  if e!=nil||n<=0{return entitlement{},ErrOrigin}
  expires=time.Unix(n,0)
  if !now.Before(expires){return entitlement{},ErrDenied}
 }
 n,e:=strconv.Atoi(string(u.Max));if e!=nil||n<0{return entitlement{},ErrOrigin}
 return entitlement{expiry:expires,connections:n,formats:u.Formats},nil
}


// Apply the native 5/15/60 minute backoff to the commercial API too.
// An outstanding Retry-After is never cleared by an in-flight success.
func(m *megaResolver)requestDue(now time.Time)bool{
 m.retryMu.Lock();defer m.retryMu.Unlock()
 return !m.retrySaveFailed&&!now.Before(m.retryUntil)
}
func(m *megaResolver)backoff(now time.Time,header string){
 m.retryMu.Lock();defer m.retryMu.Unlock()
 var after time.Duration
 if seconds,e:=strconv.ParseInt(strings.TrimSpace(header),10,64);e==nil&&seconds>0{
  after=time.Duration(min(seconds,int64((1<<63-1)/time.Second)))*time.Second
 }else if date,e:=http.ParseTime(header);e==nil&&date.After(now){after=date.Sub(now)}
 m.failures=min(m.failures+1,3)
 until:=now.Add(iptv.Backoff(m.failures,12*time.Hour,after))
 if until.After(m.retryUntil){m.retryUntil=until}
 m.persistRetry()
}
func(m *megaResolver)clearBackoff(now time.Time){
 m.retryMu.Lock();defer m.retryMu.Unlock()
 if !now.Before(m.retryUntil)&&m.failures!=0{m.retryUntil=time.Time{};m.failures=0;m.persistRetry()}
}

// CheckStored revalidates the original, sealed native source by its exact
// commercial subscription ID. Never follows a changed host or substitutes
// the Smart TV origin for the normal origin (or vice versa).
func(r *Resolver)CheckStored(ctx context.Context,id int64,a iptv.Account,now time.Time)(Grant,error){
 if id<=0||a.Kind!=addons.KindXtream||a.Username==""||a.Password==""{return Grant{},ErrOrigin}
 v,e:=r.meta.read(ctx,"/v1/subscriptions/"+strconv.FormatInt(id,10),nil)
 if e!=nil{return Grant{},e}
 // An inconsistent API response is not evidence of cancellation.
 if v.ID!=id||v.Username!=a.Username{return Grant{},ErrOrigin}
 meta,e:=r.meta.metadata(v,a.Username,id,false,now)
 if e!=nil{return Grant{},e}
 tv:=a.Server!=meta.binding.DNS
 if tv && (meta.binding.SmartDNS==""||a.Server!=meta.binding.SmartDNS){return Grant{},ErrSourceChange}
 g,e:=r.resolve(ctx,v,a.Username,a.Password,id,tv,now)
 if e!=nil{return Grant{},e}
 if g.source.Server!=a.Server{return Grant{},ErrSourceChange}
 return g,nil
}

// BindRetryState loads the same commercial API's last backoff from the
// native database before accepting requests. No provider credential or
// user identity is stored here. A write failure refuses further calls.
func(r *Resolver)BindRetryState(ctx context.Context,pool *pgxpool.Pool)error{
 if r==nil||r.meta==nil||pool==nil{return ErrOrigin}
 m:=r.meta
 m.retryMu.Lock();defer m.retryMu.Unlock()
 var until *time.Time
 var failures int
 if err:=pool.QueryRow(ctx,"SELECT retry_until, failures FROM vivoapk_provider_retry WHERE singleton").Scan(&until,&failures);err!=nil{return ErrOrigin}
 if until!=nil{m.retryUntil=*until}
 m.failures=failures;m.retryDB=pool;m.retrySaveFailed=false
 return nil
}
func(m *megaResolver)persistRetry(){
 if m.retryDB==nil{return}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
 var until *time.Time
 if !m.retryUntil.IsZero(){until=&m.retryUntil}
 _,err:=m.retryDB.Exec(ctx,"UPDATE vivoapk_provider_retry SET retry_until=$1, failures=$2 WHERE singleton",until,m.failures)
 m.retrySaveFailed=err!=nil
}
