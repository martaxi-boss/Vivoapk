package megaott

import (
 "context"
 "errors"
 "hash/fnv"
 "strconv"
 "sync"
 "time"

 "github.com/moodiness/polyfin/internal/accounts"
 "github.com/moodiness/polyfin/internal/addons"
 "github.com/moodiness/polyfin/internal/iptv"
)

const subscriptionIssuer = accounts.MegaOTTIssuer
var ErrSourceChange = errors.New("assigned source change needs safe migration")

// IsSubscriptionUser rejects tokens of local accounts on the customer listener.
func IsSubscriptionUser(u accounts.User) bool {
 return u.ID != (accounts.ID{}) && u.ProviderOnly && u.ProviderIssuer == subscriptionIssuer && !u.IsAdministrator && !u.IsDisabled && !u.TwoStep && u.GroupID == nil
}

type nativeAddons interface {
 Addons(context.Context, addons.Scope) ([]addons.Addon,error)
 SetEnabled(context.Context, addons.Scope, accounts.ID, bool) (addons.Addon,error)
 Remove(context.Context, addons.Scope, accounts.ID) (addons.Addon,error)
}

type nativeSources interface {
 Add(context.Context, addons.Scope, iptv.NewSource, bool) (addons.Addon,error)
 NativeAccount(context.Context, addons.Scope, accounts.ID) (iptv.Account,error)
}

// Provisioner owns commercial sign-in only, using the original account
// store and private IPTV registration. No session, media or SQL importer.
type Provisioner struct {
 resolver *Resolver
 users *accounts.Store
 addons nativeAddons
 sources nativeSources
 locks [64]sync.Mutex
 names [64]sync.Mutex
 now func() time.Time
}

func NewProvisioner(resolver *Resolver, users *accounts.Store, sources *iptv.Service, store *addons.Store) *Provisioner {
 return &Provisioner{resolver:resolver,users:users,sources:sources,addons:store,now:time.Now}
}

// Login is the callback for jellyfin.Options.SubscriptionLogin.
// It never falls back to local passwords for a customer.
func(p *Provisioner) Login(ctx context.Context, username,password string,device accounts.DeviceInfo, agent string)(accounts.User,error){
 if p==nil||p.resolver==nil||p.users==nil||p.sources==nil||p.addons==nil{return accounts.User{},ErrOrigin}
 lock:=p.nameLock(username)
 lock.Lock();defer lock.Unlock()
 if ctx.Err()!=nil{return accounts.User{},ErrOrigin}
 g,e:=p.resolver.Login(ctx,username,password,device,agent,p.now())
 if errors.Is(e,ErrDenied){return accounts.User{},accounts.ErrInvalidCredentials}
 if e!=nil{return accounts.User{},ErrOrigin}
 u,e:=p.provision(ctx,g)
 switch {
 case errors.Is(e,ErrDenied),errors.Is(e,ErrSourceChange): return accounts.User{},accounts.ErrDisabled
 case e!=nil:return accounts.User{},ErrOrigin
 default:return u,nil
 }
}

func(p *Provisioner) provision(ctx context.Context,g Grant)(accounts.User,error){
 if g.SubscriptionID()<=0||g.Connections()<=0||(!g.Expiry().IsZero()&&!p.now().Before(g.Expiry())){return accounts.User{},ErrDenied}
 a:=g.Account()
 if a.Kind!=addons.KindXtream||a.Server==""||a.Username==""||a.Password==""{return accounts.User{},ErrOrigin}
 if !verifiedBinding(g){return accounts.User{},ErrSourceChange}
 lock:=p.subscriptionLock(g.SubscriptionID())
 lock.Lock()
 defer lock.Unlock()
 if ctx.Err()!=nil{return accounts.User{},ctx.Err()}
 u,_,e:=p.users.ProviderUser(ctx,accounts.ProviderIdentity{
  Issuer:subscriptionIssuer,Subject:strconv.FormatInt(g.SubscriptionID(),10),
  Name:a.Username,ExactSubjectOnly:true,
 },true)
 if e!=nil{return accounts.User{},ErrOrigin}
 if u.IsAdministrator||!u.ProviderOnly||u.ProviderIssuer!=subscriptionIssuer||u.IsDisabled||u.TwoStep||u.GroupID!=nil||u.Restricted(){
  return accounts.User{},ErrDenied
 }
 if !p.users.Settings().PersonalAddons {return accounts.User{},ErrOrigin}
 scope:=addons.Personal(u.ID)
 owned,e:=p.addons.Addons(ctx,scope)
 if e!=nil{return accounts.User{},ErrOrigin}
 // At most two assigned origins plus one bounded staging source if a
 // previous cleanup was interrupted. Never copy IDs or playback URLs
 // across origins, or edit the credentials of a source in use.
 if len(owned)>3{return accounts.User{},ErrSourceChange}
 var selected addons.Addon
 var stale []addons.Addon
 otherActive:=false
 siblings:=0
 for _,entry:=range owned{
  if entry.Kind!=addons.KindXtream{return accounts.User{},ErrSourceChange}
  stored,e:=p.sources.NativeAccount(ctx,scope,entry.ID)
  if e!=nil{return accounts.User{},ErrOrigin}
  if stored==a{
   if selected.ID!=(accounts.ID{}){return accounts.User{},ErrSourceChange}
   selected=entry
   continue
  }
  same:=stored
  same.Server=a.Server
  if same==a&&assignedPair(g.binding,stored.Server,a.Server){
   siblings++
   if siblings>1{return accounts.User{},ErrSourceChange}
   otherActive=otherActive||entry.Enabled
   continue
  }
  // The new password was checked against the exact, current assigned
  // origin of this immutable subscription ID before provisioning.
  stale=append(stale,entry)
 }
 if selected.ID==(accounts.ID{})&&len(owned)>=3{return accounts.User{},ErrSourceChange}
 rotating:=len(stale)>0
 limit:=min(g.Connections(),accounts.MaxMaxPlaybacks)
 expiry:=g.Expiry()
 now:=p.now()
 // Never increase the commercial limit or extend an existing grant based
 // on just one of two active origins. The scheduled check verifies both.
 if !rotating&&otherActive&&!u.Refused(now){
  if u.MaxPlaybacks>0{limit=min(limit,u.MaxPlaybacks)}
  if u.EndsAt!=nil{expiry=earlierExpiry(expiry,*u.EndsAt)}
 }
 // Renewals must not bring expired device tokens back to life, even when
 // the periodic check has not yet run. A lower quota also retires tokens.
 if rotating||u.Ended(now)||u.MaxPlaybacks>0&&limit<u.MaxPlaybacks{
  subject:=accounts.ProviderSubject{ID:u.ID,Name:u.Name,Subject:strconv.FormatInt(g.SubscriptionID(),10)}
  if e=p.end(ctx,subject,scope,owned,now);e!=nil{return accounts.User{},ErrOrigin}
  selected.Enabled=false
  // Other variants require their own fresh authorization after renewal.
 }
 if selected.ID==(accounts.ID{}){
  if !rotating&&len(owned)>=2{return accounts.User{},ErrSourceChange}
  selected,e=p.sources.Add(ctx,scope,iptv.NewSource{
    InitiallyDisabled:true,DeferredImport:!rotating,StableSubscription:true,Name:"Mega OTT",Account:a,Guide:iptv.ProviderGuide(a),
    Options:&iptv.OptionsPatch{LiveTv:new(true),Movies:new(true),Series:new(true),
      Categories:new(iptv.CategoriesOriginal),Channels:new(iptv.ChannelsOriginal),
      VODLibraries:new(iptv.LibrariesByType)},
   },true)
  if e!=nil||selected.ID==(accounts.ID{})||selected.Enabled{return accounts.User{},ErrOrigin}
 }
 // No deletion before successful native import. All stale sources were
 // disabled and their devices revoked above. Native cleanup is scoped
 // to this account and is retryable; on failure the replacement stays
 // disabled, and the next verified login can complete it.
 for _,old:=range stale{
  if _,e=p.addons.Remove(ctx,scope,old.ID);e!=nil{return accounts.User{},ErrOrigin}
 }
 reenabled:=!selected.Enabled
 if reenabled{
  if _,e=p.addons.SetEnabled(ctx,scope,selected.ID,true);e!=nil{return accounts.User{},ErrOrigin}
 }
 // Preserve the original user, expiry and subscription-wide device quota.
 var rename *string
 if u.Name!=a.Username{rename=&a.Username}
 u,e=p.users.UpdateUser(ctx,u.ID,accounts.UserChanges{
  Name:rename,
  IsHidden:new(true),PersonalAddons:new(true),UseSharedAddons:new(false),
  RemoteAccess:new(true),LiveTv:new(true),ContentDownloading:new(false),
  CanShare:new(false),TorrentStreams:new(false),RemoteControl:new(false),
  SyncPlay:new(accounts.SyncPlayNone),MaxPlaybacks:&limit,
  EndsAt:&expiry,
 },nil)
 if e!=nil||u.Refused(p.now()){
  if reenabled{_,_=p.addons.SetEnabled(context.WithoutCancel(ctx),scope,selected.ID,false)}
  return accounts.User{},ErrOrigin
 }
 u.LoginSource=selected.ID
 return u,nil
}

func(p *Provisioner) nameLock(name string)*sync.Mutex{
 h:=fnv.New64a()
 _,_=h.Write([]byte(name))
 return &p.names[h.Sum64()%uint64(len(p.names))]
}
func(p *Provisioner) subscriptionLock(id int64)*sync.Mutex{
 return &p.locks[uint64(id)%uint64(len(p.locks))]
}

// assignedPair uses the exact authoritative fields of the verified grant,
// never a guessed domain or shared credentials from another subscription.
func assignedPair(b megaBinding,stored,selected string)bool{
 return b.ID>0&&b.DNS!=""&&b.SmartDNS!=""&&b.DNS!=b.SmartDNS&&
  (stored==b.DNS&&selected==b.SmartDNS||stored==b.SmartDNS&&selected==b.DNS)
}
func earlierExpiry(a,b time.Time)time.Time{
 if a.IsZero()||!b.IsZero()&&b.Before(a){return b}
 return a
}

// A grant is constructed by Resolver.resolve only after credential and
// exact DNS verification. Never allow an unbound source to enter rotation.
func verifiedBinding(g Grant)bool{
 wanted:=g.binding.DNS
 if g.binding.TV{wanted=g.binding.SmartDNS}
 return wanted!=""&&g.source.Server==wanted
}
