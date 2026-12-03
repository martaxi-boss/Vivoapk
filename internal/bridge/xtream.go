// Xtream list and credential handling adapted from Polyfin v0.100.1,
// internal/iptv/source.go and fetch.go. Copyright (c) 2026 moodiness
// and contributors; MIT, see third_party/polyfin/LICENSE.
package bridge

import (
 "context"
 "encoding/json"
 "errors"
 "io"
 "log"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "time"
 "unicode"
 "unicode/utf8"
)

var (
 ErrDenied = errors.New("subscription refused")
 ErrOrigin = errors.New("provider unavailable or invalid response")
 ErrLimit = errors.New("catalog capacity exceeded")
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

type Provider struct { base *url.URL; client, lists, artClient, mediaClient *http.Client; artOrigins, mediaOrigins map[string]bool; mega *megaResolver; userAgent string; confinedArtwork bool }

// Only an operator-configured origin is contacted. Never follow a redirect
// carrying credentials, including same-origin redirects. No proxy from env.
func NewProvider(address string, allowHTTP bool) (*Provider,error) {
 u,err:=url.Parse(strings.TrimRight(address,"/"))
 if err!=nil || u.Hostname()=="" || u.User!=nil || u.RawQuery!="" || u.ForceQuery || u.Fragment!="" || u.Opaque!="" || (u.Scheme!="https" && !(allowHTTP && u.Scheme=="http")) {return nil,ErrOrigin}
 tr:=http.DefaultTransport.(*http.Transport).Clone()
 tr.Proxy=nil
 tr.MaxConnsPerHost=4
 tr.MaxIdleConnsPerHost=2
 tr.ResponseHeaderTimeout=20*time.Second
 noRedirect:=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 listTransport:=tr.Clone();listTransport.ResponseHeaderTimeout=30*time.Second;listTransport.MaxConnsPerHost=2
 return &Provider{base:u,client:&http.Client{Transport:tr,Timeout:45*time.Second,CheckRedirect:noRedirect},lists:&http.Client{Transport:listTransport,Timeout:5*time.Minute,CheckRedirect:noRedirect},artClient:&http.Client{Transport:tr.Clone(),Timeout:20*time.Second,CheckRedirect:noRedirect},artOrigins:map[string]bool{originKey(u):true},mediaOrigins:map[string]bool{originKey(u):true},mediaClient:&http.Client{Transport:mediaTransport(tr),CheckRedirect:noRedirect}},nil
}

func (p *Provider) request(ctx context.Context,a account,action string,extra url.Values) (*http.Response,error) {
 if p.mega!=nil{return nil,ErrOrigin}
 u:=*p.base
 u.Path=strings.TrimRight(u.Path,"/")+"/player_api.php"; u.RawPath=""
 q:=url.Values{"username":{a.name},"password":{a.password}}
 if action!="" {q.Set("action",action)}
 for k,vs:=range extra { if k=="vod_id"||k=="series_id"||k=="stream_id" {q[k]=vs} }
 u.RawQuery=q.Encode()
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,u.String(),nil)
 if e!=nil{return nil,ErrOrigin}
 req.Header.Set("Accept","application/json")
 if p.userAgent!=""{req.Header.Set("User-Agent",p.userAgent)}
 client:=p.client
 switch action{case "get_live_categories","get_live_streams","get_vod_categories","get_vod_streams","get_series_categories","get_series":client=p.lists}
 res,e:=client.Do(req)
 if e!=nil{return nil,ErrOrigin} // net/url errors may contain secrets
 if res.StatusCode!=http.StatusOK {
  res.Body.Close()
  if res.StatusCode==401||res.StatusCode==403{return nil,ErrDenied}
  if action!=""&&(res.StatusCode==429||res.StatusCode==503){
   if after:=providerRetryAfter(res.Header.Get("Retry-After"),time.Now());after>0{return nil,retryOriginError{after}}
  }
  return nil,ErrOrigin
 }
 return res,nil
}

// Require the complete JSON document; a size-limited or partial list must
// never be accepted as the complete catalog.
func decodeBounded[T any](res *http.Response,max int64, read func(*json.Decoder)(T,error))(T,error) {
 var zero T
 defer res.Body.Close()
 if res.ContentLength>max{return zero,catalogCapacity{"response_bytes"}}
 l:=&io.LimitedReader{R:res.Body,N:max+1}
 d:=json.NewDecoder(l)
 v,e:=read(d)
 if e!=nil {
  if l.N<=0{return zero,catalogCapacity{"response_bytes"}}
  if errors.Is(e,ErrLimit)||errors.Is(e,ErrDenied)||errors.Is(e,ErrOrigin){return zero,e}
  var callback catalogBuildError
  if errors.As(e,&callback){return zero,callback.err}
  return zero,ErrOrigin
 }
 var extra json.RawMessage
 if e=d.Decode(&extra);e!=io.EOF||l.N<=0 {if l.N<=0{return zero,catalogCapacity{"response_bytes"}};return zero,ErrOrigin}
 return v,nil
}

func (p *Provider) validate(ctx context.Context,a account,now time.Time)(entitlement,error) {
 res,e:=p.request(ctx,a,"",nil); if e!=nil{return entitlement{},e}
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

// Polyfin v0.100.1 internal/iptv/fetch.go text: optional descriptive
// scalar fields may be numbers, strings or absent. Keep wireText strict
// for authentication and entitlement. MIT, third_party/polyfin/LICENSE.
type catalogText string
func(t *catalogText) UnmarshalJSON(b []byte) error {
 var v wireText
 if v.UnmarshalJSON(b)!=nil{*t="";return nil}
 *t=catalogText(v);return nil
}

// Polyfin v0.100.1 internal/iptv/m3u.go heading (MIT).
func catalogHeading(name string) bool {
 const decoration = "#=-*~_:|/\\<>[](){}"
 run,alphanumeric:=0,false
 for _,r:=range name{
  switch{
  case unicode.IsLetter(r)||unicode.IsDigit(r):alphanumeric,run=true,0
  case strings.ContainsRune(decoration,r)||unicode.Is(unicode.So,r)||unicode.Is(unicode.Pd,r):
   run++;if run>=3{return true}
  default:run=0
  }
 }
 return !alphanumeric
}

type categoryWire struct {
 ID catalogText `json:"category_id"`
 Name string `json:"category_name"`
}
type titleWire struct {
 StreamID catalogText `json:"stream_id"`
 SeriesID catalogText `json:"series_id"`
 Number catalogText `json:"num"`
 Name string
 Category catalogText `json:"category_id"`
 Icon string `json:"stream_icon"`
 Cover string
 Extension string `json:"container_extension"`
 EPG string `json:"epg_channel_id"`
 Added catalogText
 Year catalogText
 Modified catalogText `json:"last_modified"`
}
const maxVODListBytes int64=400<<20
const maxLiveListBytes int64=100<<20
const maxTitles=400000
const maxChannels=100000
const maxCategories=10000

// Adapted streaming JSON array decoder. Close token and EOF are checked.
func eachItem[T any](d *json.Decoder,limit int,add func(T)error) error {
 return eachCatalogItem(d,limit,false,add)
}
func eachCatalogItem[T any](d *json.Decoder,limit int,allowNull bool,add func(T)error) error {
 t,e:=d.Token();if e!=nil{return ErrOrigin}
 if allowNull&&t==nil{return nil}
 if t!=json.Delim('['){return ErrOrigin}
 for n:=0;d.More();n++ {
  if n>=limit{return catalogCapacity{"wire_items"}}
  var v T
  if e=d.Decode(&v);e!=nil{return ErrOrigin}
  if e=add(v);e!=nil{return e}
 }
 t,e=d.Token();if e!=nil||t!=json.Delim(']'){return ErrOrigin}
 return nil
}

// Read the response incrementally. A complete, immutable snapshot is published
// only after JSON closure, EOF, capacity and unique-ID validation.
func (p *Provider) load(ctx context.Context,a account,kind string,id func(string,string)string,retainedLimit int64)(*part,error){
 builder:=newPartBuilder(kind,retainedLimit)
 e:=p.walkCatalog(ctx,a,kind,builder.addCategory,func(x catalogItem,category string)error{
  return builder.add(id(kind,x.key),x.key,x.name,x.category,x.number,x.image,x.extension,x.epg,x.modified,x.added,x.year)
 })
 if e!=nil{return nil,e}
 return builder.finish()
}

// The single bounded Xtream decoder feeds the original Polyfin SQL
// importer in production. The compact builder is retained for existing
// regression tests and the request-scoped live guide only.
func (p *Provider) walkCatalog(ctx context.Context,a account,kind string,addCategory func(string,string)error,add func(catalogItem,string)error)error{
 var ca,li string
 limit,byteLimit:=maxTitles,maxVODListBytes
 switch kind {
 case "Movie": ca,li="get_vod_categories","get_vod_streams"
 case "Series": ca,li="get_series_categories","get_series"
 case "TvChannel": ca,li="get_live_categories","get_live_streams";limit,byteLimit=maxChannels,maxLiveListBytes
 default:return ErrOrigin
 }
 names:=map[string]string{};order:=[]string{}
 res,e:=p.request(ctx,a,ca,nil);if e!=nil{catalogLoadDiagnostic(kind,"categories request",e);return e}
 _,e=decodeBounded(res,8<<20,func(d *json.Decoder)(int,error){
  return 0,eachCatalogItem(d,maxCategories,true,func(v categoryWire)error{
   k:=string(v.ID);if k==""||len(k)>128||strings.ContainsRune(k,0){return nil}
   if _,ok:=names[k];!ok{order=append(order,k)}
   names[k]=catalogLabel(v.Name);return nil
  })
 });if e!=nil{catalogLoadDiagnostic(kind,"categories decode",e);return e}
 if addCategory!=nil{for _,k:=range order{if e=addCategory(k,names[k]);e!=nil{catalogLoadDiagnostic(kind,"categories build",e);return e}}}
 res,e=p.request(ctx,a,li,nil);if e!=nil{catalogLoadDiagnostic(kind,"titles request",e);return e}
 seen:=map[string]struct{}{}
 _,e=decodeBounded(res,byteLimit,func(d *json.Decoder)(int,error){
  // Polyfin bounds accepted titles, not skipped headings/duplicates.
  // Wire bytes remain bounded by the original response size.
  return 0,eachItem(d,int(byteLimit),func(v titleWire)error{
   if ctx.Err()!=nil{return ErrOrigin}
   k:=string(v.StreamID);if kind=="Series"{k=string(v.SeriesID)}
   name:=catalogLabel(v.Name)
   if k==""||catalogHeading(name)||strings.ContainsRune(k,0)||len(k)>128{return nil}
   if _,ok:=seen[k];ok{return nil};if len(seen)>=limit{return catalogCapacity{"accepted_items"}};seen[k]=struct{}{}
   image:=strings.TrimSpace(v.Icon);if image==""{image=strings.TrimSpace(v.Cover)}
   added,_:=strconv.ParseInt(string(v.Added),10,64)
   year,_:=strconv.Atoi(string(v.Year));if year<1800||year>3000{year=0}
   if added<0||added>253402300799{added=0}
   item:=catalogItem{kind:kind,key:k,name:name,category:string(v.Category),number:string(v.Number),image:image,extension:strings.Trim(strings.TrimSpace(v.Extension),"."),epg:strings.TrimSpace(v.EPG),modified:string(v.Modified),added:added,year:year}
   // An unusable optional field must not reject an entire valid list.
   // Preserve the title/key and bounded metadata, never truncate a URL.
   item.image=catalogOptional(item.image,4096)
   item.number=catalogOptional(item.number,4096)
   item.epg=catalogOptional(item.epg,4096)
   item.modified=catalogOptional(item.modified,4096)
   item.extension=catalogOptional(item.extension,128)
   if e:=add(item,names[item.category]);e!=nil{return catalogBuildError{e}};return nil
  })
 })
 if e!=nil{catalogLoadDiagnostic(kind,"titles decode/build",e)}else{log.Printf("catalog %s complete: accepted=%d",kind,len(seen))}
 return e
}

// Bound display labels at UTF-8 rune boundaries. SQL cannot represent NUL.
// Keep full identity and every valid title even with malformed optional metadata.
func catalogLabel(v string)string{
 v=strings.TrimSpace(strings.ReplaceAll(v,"\x00",""))
 if len(v)>4096{v=v[:4096];for !utf8.ValidString(v){v=v[:len(v)-1]}}
 return v
}
func catalogOptional(v string,max int)string{
 if len(v)>max||strings.ContainsRune(v,0){return ""}
 return v
}
type catalogBuildError struct{err error}
func(c catalogBuildError)Error()string{return "catalog callback failed"}
func(c catalogBuildError)Unwrap()error{return c.err}
type catalogCapacity struct{reason string}
func(c catalogCapacity) Error()string{return "catalog capacity: "+c.reason}
func(c catalogCapacity) Unwrap()error{return ErrLimit}

type retryOriginError struct{after time.Duration}
func(retryOriginError)Error()string{return ErrOrigin.Error()}
func(retryOriginError)Unwrap()error{return ErrOrigin}
func providerRetryAfter(raw string,now time.Time)time.Duration{
 raw=strings.TrimSpace(raw)
 if n,e:=strconv.ParseInt(raw,10,64);e==nil&&n>0&&n<=int64((1<<63-1)/time.Second){return time.Duration(n)*time.Second}
 if at,e:=http.ParseTime(raw);e==nil&&at.After(now){return at.Sub(now)}
 return 0
}

// Never log provider addresses, response bodies, account identifiers or
// net/url errors: only a fixed operation and error class.
func catalogLoadDiagnostic(kind,stage string,e error){
 reason:="invalid_or_unavailable"
 if errors.Is(e,ErrLimit){reason="capacity";var limit catalogCapacity;if errors.As(e,&limit){reason="capacity_"+limit.reason}}
 if errors.Is(e,ErrDenied){reason="denied"}
 log.Printf("catalog %s %s: %s",kind,stage,reason)
}

func mediaTransport(base *http.Transport)*http.Transport{
 tr:=base.Clone();tr.DisableCompression=true;tr.ResponseHeaderTimeout=20*time.Second;tr.MaxConnsPerHost=32;tr.MaxIdleConnsPerHost=8;return tr
}
