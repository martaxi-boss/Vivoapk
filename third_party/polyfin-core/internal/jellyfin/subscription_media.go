package jellyfin

import (
 "context"
 "net/http"
 "sync"

 "github.com/moodiness/polyfin/internal/accounts"
 "github.com/moodiness/polyfin/internal/library"
)

// A request lease cancels only the in-flight HTTP media requests of the
// native device. It contains no token, provider URL, catalogue or session
// record. The original signed grants and device tables remain authoritative.
type subscriptionLeaseKey struct{}
type subscriptionLease struct{
 cancel context.CancelFunc
 device accounts.ID
 bound bool
}
type subscriptionMedia struct{
 mu sync.Mutex
 requests map[accounts.ID]map[*subscriptionLease]struct{}
}
func(m *subscriptionMedia)begin(r *http.Request)(*http.Request,func()){
 ctx,cancel:=context.WithCancel(r.Context())
 l:=&subscriptionLease{cancel:cancel}
 return r.WithContext(context.WithValue(ctx,subscriptionLeaseKey{},l)),func(){
  cancel()
  m.mu.Lock()
  defer m.mu.Unlock()
  if l.bound{
   delete(m.requests[l.device],l)
   if len(m.requests[l.device])==0{delete(m.requests,l.device)}
  }
 }
}
func(m *subscriptionMedia)revoke(device accounts.ID){
 m.mu.Lock()
 defer m.mu.Unlock()
 for l:=range m.requests[device]{l.cancel()}
 delete(m.requests,device)
}
func(h *Handler)bindSubscriptionMedia(r *http.Request,user accounts.User,device accounts.ID)bool{
 if h.SubscriptionUser==nil{return true}
 if device==(accounts.ID{})||!h.SubscriptionUser(user)||user.Refused(h.now()){return false}
 l,ok:=r.Context().Value(subscriptionLeaseKey{}).(*subscriptionLease)
 if !ok||r.Context().Err()!=nil{return false}
 m:=&h.subscriptionMedia
 m.mu.Lock()
 if l.bound{
  same:=l.device==device
  m.mu.Unlock()
  return same&&r.Context().Err()==nil
 }
 if m.requests==nil{m.requests=map[accounts.ID]map[*subscriptionLease]struct{}{}}
 if m.requests[device]==nil{m.requests[device]=map[*subscriptionLease]struct{}{}}
 m.requests[device][l]=struct{}{}
 l.device,l.bound=device,true
 m.mu.Unlock()
 // Register before rechecking the native sign-in: concurrent revocation
 // either sees this lease or the recheck sees the deleted native device.
 signed,e:=h.Accounts.SignedIn(r.Context(),device)
 if e!=nil||!signed||r.Context().Err()!=nil{l.cancel();return false}
 native,e:=h.Accounts.Device(r.Context(),device)
 if e!=nil||!h.attachSubscriptionSource(r,user,native){l.cancel();return false}
 if user.EndsAt!=nil{
  ctx,cancel:=context.WithDeadline(r.Context(),*user.EndsAt)
  // Parent cancellation frees the deadline timer at request completion.
  if ctx.Err()!=nil{cancel();return false}
  *r=*r.WithContext(ctx)
 }
 return true
}

func(h *Handler)stopSubscriptionPlayback(device accounts.SignedOutDevice){
 h.titles.mu.Lock()
 played:=h.titles.plays[device.ID]
 delete(h.titles.plays,device.ID)
 h.titles.mu.Unlock()
 // A device can sign out before its first playback report. The title
 // entry is optional, but the live session and served grants must always
 // be released. Reports on other devices never wait for this device.
 var sessions []string
 if played!=nil{
  played.mu.Lock()
  defer played.mu.Unlock()
  sessions=played.sessions
 }
 if h.Playback!=nil{
  ctx:=context.WithValue(context.Background(),callerKey{},caller{User:accounts.User{ID:device.UserID},Device:accounts.Device{ID:device.ID}})
  for _,session:=range sessions{
   if h.ownsPlaySession(ctx,session){h.Playback.StopRemux(session)}
  }
  if current,ok:=h.sessions.Playing(device.ID);ok&&current.PlaySessionID!=""&&h.ownsPlaySession(ctx,current.PlaySessionID){
   h.Playback.StopRemux(current.PlaySessionID)
  }
 }
 h.sessions.Stop(device.ID)
 h.served.stopped(device.UserID,device.ID)
}

// Device source is the sealed native sign-in's association, not the
// untrusted app headers of subsequent requests.
func(h *Handler)attachSubscriptionSource(r *http.Request,user accounts.User,device accounts.Device)bool{
 if h.SubscriptionUser==nil{return true}
 if device.UserID!=user.ID||device.SubscriptionSource==nil||*device.SubscriptionSource==(accounts.ID{}){return false}
 if selected,ok:=accounts.SubscriptionSource(r.Context(),user.ID);ok{
  if selected!=*device.SubscriptionSource{return false}
  if epoch,ok:=accounts.SubscriptionMediaEpoch(r.Context(),user.ID);ok{return epoch==user.SubscriptionEpoch}
 }
 ctx:=accounts.WithSubscriptionSource(r.Context(),user.ID,*device.SubscriptionSource)
 ctx=accounts.WithSubscriptionMediaEpoch(ctx,user.ID,user.SubscriptionEpoch)
 *r=*r.WithContext(library.PerRequest(ctx))
 return true
}
