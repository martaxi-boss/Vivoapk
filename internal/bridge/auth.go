// Jellyfin MediaBrowser credential parsing adapted from Polyfin v0.100.1,
// internal/jellyfin/auth.go. Copyright (c) 2026 moodiness and contributors.
// MIT; see third_party/polyfin/LICENSE.
package bridge

import (
 "context"
 "crypto/hmac"
 "crypto/rand"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "encoding/binary"
 "net/http"
 "log"
 "net/url"
 "strings"
 "sync"
 "sync/atomic"
 "time"
)

type credentials struct { Client,Device,DeviceID,Version,Token string }
func (c credentials) complete()bool{return c.Client!=""&&c.Device!=""&&c.DeviceID!=""&&c.Version!=""}
func atMost(s string,n int)string{if len(s)>n{return ""};return s}
func parseParameters(input string) credentials {
 var c credentials
 for input!=""{
  input=strings.TrimLeft(input," ,")
  key,rest,found:=strings.Cut(input,"=");if !found{break}
  rest=strings.TrimLeft(rest," ")
  var value string
  if strings.HasPrefix(rest,"\""){
   end:=strings.IndexByte(rest[1:],'"');if end<0{return credentials{}}
   value,input=rest[1:end+1],rest[end+2:]
  }else{value,input,_=strings.Cut(rest,",");value=strings.TrimSpace(value)}
  if decoded,e:=url.QueryUnescape(value);e==nil{value=decoded}else{return credentials{}}
  switch strings.ToLower(strings.TrimSpace(key)){
   case "client":c.Client=atMost(value,256)
   case "device":c.Device=atMost(value,256)
   case "deviceid":c.DeviceID=atMost(value,1024)
   case "version":c.Version=atMost(value,256)
   case "token":c.Token=atMost(value,128)
  }
 }
 return c
}
func query(r *http.Request,name string)string{
 for k,v:=range r.URL.Query(){if strings.EqualFold(k,name)&&len(v)==1{
  switch strings.ToLower(name){
  case "userid","parentid","mediasourceid","seriesid","seasonid","channelid":return clientGUID(v[0])
  case "ids","genreids":return clientGUIDList(v[0])
  }
  return v[0]
 }}
 return ""
}
func readCredentials(r *http.Request) credentials {
 var c credentials
 header:=r.Header.Get("Authorization")
 scheme,params,_:=strings.Cut(strings.TrimSpace(header)," ")
 if strings.EqualFold(scheme,"MediaBrowser")||strings.EqualFold(scheme,"Emby"){
  c=parseParameters(params)
 }else{
  scheme,params,_=strings.Cut(strings.TrimSpace(r.Header.Get("X-Emby-Authorization"))," ")
  if strings.EqualFold(scheme,"MediaBrowser")||strings.EqualFold(scheme,"Emby"){c=parseParameters(params)}
 }
 if c.Token==""{c.Token=query(r,"ApiKey")}
 if c.Token==""{c.Token=r.Header.Get("X-Emby-Token")}
 if c.Token==""{c.Token=r.Header.Get("X-MediaBrowser-Token")}
 if c.Token==""{c.Token=query(r,"api_key")}
 c.Token=atMost(c.Token,128)
 return c
}

func stableID(key []byte,parts ...string)string{
 h:=hmac.New(sha256.New,key)
 for _,p:=range parts{var n [8]byte;binary.BigEndian.PutUint64(n[:],uint64(len(p)));h.Write(n[:]);h.Write([]byte(p))}
 return hex.EncodeToString(h.Sum(nil)[:16])
}
// Jellyfin/Polyfin issue 128-bit access tokens as 32 hex characters.
 // The existing 256-bit VivoAPK tokens remain valid during migration.
func newAccessToken()(string,error){
 var b [16]byte
 if _,e:=rand.Read(b[:]);e!=nil{return "",e}
 return hex.EncodeToString(b[:]),nil
}
func accessTokenHash(token string)([32]byte,bool){
 if len(token)!=32&&len(token)!=64{return [32]byte{},false}
 if _,e:=hex.DecodeString(token);e!=nil{return [32]byte{},false}
 return sha256.Sum256([]byte(strings.ToLower(token))),true
}
func randomToken()(string,error){
 var b [32]byte
 if _,e:=rand.Read(b[:]);e!=nil{return "",e}
 return hex.EncodeToString(b[:]),nil
}
type session struct {
 mu sync.Mutex
 account account
 provider *Provider
 binding *megaBinding
 credentialScope,itemNamespace string
 device credentials
 id,uid,scope string
 tokenHash [32]byte
 auth entitlement
 profile *deviceProfile
 caps *sessionCapabilities
 sockets map[*clientSocket]struct{}
 checked,created,lastActivity time.Time
 lastLiveClose atomic.Int64
 ctx context.Context
 cancel context.CancelFunc
}
const maxSessions=64
// As in Polyfin, expiration is based on inactivity, not time since login.
const sessionTTL=30*24*time.Hour
const checkTTL=60*time.Second

func (s *session) expired(now time.Time)bool{return s.ctx.Err()!=nil||now.Sub(s.lastActivity)>=sessionTTL||(!s.auth.expiry.IsZero()&&!now.Before(s.auth.expiry))}
func (b *Bridge) deleteSession(s *session)error{
 b.mu.Lock()
 var e error
 if b.sessions[s.tokenHash]==s{e=b.removeSessionRecordsLocked([]*session{s});delete(b.sessions,s.tokenHash)}
 s.cancel()
 b.mu.Unlock()
 b.dropUnusedCatalog(s.scope)
 return e
}
// A definitive provider refusal invalidates every device with the same
// validated credentials, not just the token that happened to revalidate.
func (b *Bridge) revokeScope(s *session){
 b.mu.Lock();defer b.mu.Unlock()
 var revoked []*session
 scopes:=map[string]bool{s.scope:true}
 for k,old:=range b.sessions{if old.stateScope()==s.stateScope(){delete(b.sessions,k);old.cancel();revoked=append(revoked,old);scopes[old.scope]=true}}
 _=b.removeSessionRecordsLocked(revoked)
 for scope:=range scopes{b.invalidateCatalog(scope)}
}
func (b *Bridge) lookup(r *http.Request)(*session,error){
 c:=readCredentials(r)
 // Fixed labels only, to distinguish a client that did not restore its
 // token from a server-side token/revalidation failure. Never log tokens.
 info:=strings.EqualFold(strings.Trim(r.URL.Path,"/"),"System/Info")||strings.EqualFold(strings.Trim(r.URL.Path,"/"),"jellyfin/System/Info")
 diagnostic:=func(reason string){if info{log.Printf("auth native system info: %s",reason)}}
 hash,ok:=accessTokenHash(c.Token);if !ok{if c.Token==""{diagnostic("missing_token")}else{diagnostic("invalid_token_format")};return nil,ErrDenied}
 b.mu.Lock();s:=b.sessions[hash];b.mu.Unlock()
 if s==nil{diagnostic("unknown_token");return nil,ErrDenied}
 // Like Polyfin signedInCaller/DeviceByToken, the authenticated device
 // is the device that owns this token. An updated or reopened client
 // may send a different device label or ID; that is not another session.
 // All owner/user/scope and subscription checks still use the stored device.
 restored,e:=b.validateSession(r.Context(),s)
 if e!=nil{if errors.Is(e,ErrDenied){diagnostic("subscription_refused")}else{diagnostic("revalidation_unavailable")}}
 return restored,e
}
func(b *Bridge) validateSession(ctx context.Context,s *session)(*session,error){
 s.mu.Lock();defer s.mu.Unlock()
 if s.expired(b.now()){b.deleteSession(s);return nil,ErrDenied}
 if b.now().Sub(s.checked)>=checkTTL{
  a,e:=b.revalidateSource(ctx,s,b.now())
  if e!=nil{if e==ErrDenied{b.revokeScope(s)};return nil,e}
  s.auth=a;s.checked=b.now()
 }
 if s.expired(b.now()){b.deleteSession(s);return nil,ErrDenied}
 s.lastActivity=b.now()
 b.recordActivity(s)
 return s,nil
}
