// Xtream list and credential handling adapted from Polyfin v0.100.1,
// internal/iptv/source.go and fetch.go. Copyright (c) 2026 moodiness
// and contributors; MIT, see third_party/polyfin/LICENSE.
package bridge

import (
 "context"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "time"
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

type Provider struct { base *url.URL; client *http.Client }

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
 return &Provider{base:u,client:&http.Client{Transport:tr,Timeout:45*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}},nil
}

func (p *Provider) request(ctx context.Context,a account,action string,extra url.Values) (*http.Response,error) {
 u:=*p.base
 u.Path=strings.TrimRight(u.Path,"/")+"/player_api.php"; u.RawPath=""
 q:=url.Values{"username":{a.name},"password":{a.password}}
 if action!="" {q.Set("action",action)}
 for k,vs:=range extra { if k=="vod_id"||k=="series_id"||k=="stream_id" {q[k]=vs} }
 u.RawQuery=q.Encode()
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,u.String(),nil)
 if e!=nil{return nil,ErrOrigin}
 req.Header.Set("Accept","application/json")
 res,e:=p.client.Do(req)
 if e!=nil{return nil,ErrOrigin} // net/url errors may contain secrets
 if res.StatusCode!=http.StatusOK {
  res.Body.Close()
  if res.StatusCode==401||res.StatusCode==403{return nil,ErrDenied}
  return nil,ErrOrigin
 }
 return res,nil
}

// Require the complete JSON document; a size-limited or partial list must
// never be accepted as the complete catalog.
func decodeBounded[T any](res *http.Response,max int64, read func(*json.Decoder)(T,error))(T,error) {
 var zero T
 defer res.Body.Close()
 if res.ContentLength>max{return zero,ErrLimit}
 l:=&io.LimitedReader{R:res.Body,N:max+1}
 d:=json.NewDecoder(l)
 v,e:=read(d)
 if e!=nil {if errors.Is(e,ErrLimit)||l.N<=0{return zero,ErrLimit};return zero,ErrOrigin}
 var extra json.RawMessage
 if e=d.Decode(&extra);e!=io.EOF||l.N<=0 {if l.N<=0{return zero,ErrLimit};return zero,ErrOrigin}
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

type categoryWire struct {
 ID wireText `json:"category_id"`
 Name string `json:"category_name"`
}
type titleWire struct {
 StreamID wireText `json:"stream_id"`
 SeriesID wireText `json:"series_id"`
 Number wireText `json:"num"`
 Name string
 Category wireText `json:"category_id"`
 Icon string `json:"stream_icon"`
 Cover string
 Extension string `json:"container_extension"`
 EPG string `json:"epg_channel_id"`
}
type catalogItem struct { id, key, kind, name, category, number, image, extension, epg string }
type part struct { items []catalogItem; cost int64; until time.Time }

const maxPartCost int64=48<<20
const maxListBytes int64=64<<20
const maxTitles=200000

// Adapted streaming JSON array decoder. Close token and EOF are checked.
func eachItem[T any](d *json.Decoder,limit int,add func(T)error) error {
 t,e:=d.Token();if e!=nil||t!=json.Delim('['){return ErrOrigin}
 for n:=0;d.More();n++ {
  if n>=limit{return ErrLimit}
  var v T
  if e=d.Decode(&v);e!=nil{return ErrOrigin}
  if e=add(v);e!=nil{return e}
 }
 t,e=d.Token();if e!=nil||t!=json.Delim(']'){return ErrOrigin}
 return nil
}

func (p *Provider) load(ctx context.Context,a account,kind string,id func(string,string)string)(*part,error){
 var ca,li string
 switch kind {
 case "Movie": ca,li="get_vod_categories","get_vod_streams"
 case "Series": ca,li="get_series_categories","get_series"
 case "TvChannel": ca,li="get_live_categories","get_live_streams"
 default:return nil,ErrOrigin
 }
 res,e:=p.request(ctx,a,ca,nil);if e!=nil{return nil,e}
 names,e:=decodeBounded(res,8<<20,func(d *json.Decoder)(map[wireText]string,error){
  m:=map[wireText]string{}
  e:=eachItem(d,20000,func(v categoryWire)error{if len(v.ID)>128||len(v.Name)>4096{return ErrLimit};m[v.ID]=v.Name;return nil})
  return m,e
 });if e!=nil{return nil,e}
 res,e=p.request(ctx,a,li,nil);if e!=nil{return nil,e}
 return decodeBounded(res,maxListBytes,func(d *json.Decoder)(*part,error){
  out:=&part{items:[]catalogItem{}}
  seen:=map[string]struct{}{}
  e:=eachItem(d,maxTitles,func(v titleWire)error{
   k:=string(v.StreamID);if kind=="Series"{k=string(v.SeriesID)}
   if k==""||strings.TrimSpace(v.Name)==""||strings.ContainsRune(k,0){return ErrOrigin}
   if len(k)>128{return ErrLimit}
   if _,ok:=seen[k];ok{return ErrOrigin}
   seen[k]=struct{}{}
   image:=v.Icon;if image==""{image=v.Cover}
   item:=catalogItem{id:id(kind,k),key:k,kind:kind,name:v.Name,category:names[v.Category],number:string(v.Number),image:image,extension:v.Extension,epg:v.EPG}
   for _,s:=range []string{item.name,item.category,item.number,item.image,item.extension,item.epg}{if len(s)>4096{return ErrLimit}}
   out.cost+=int64(512+len(item.id)+len(k)+len(kind)+len(item.name)+len(item.category)+len(item.number)+len(image)+len(item.extension)+len(item.epg))
   if out.cost>maxPartCost{return ErrLimit}
   out.items=append(out.items,item)
   return nil
  })
  return out,e
 })
}
