package megaott

import (
 "context"
 "errors"
 "strconv"
 "sync"
 "time"

 "github.com/moodiness/polyfin/internal/accounts"
 "github.com/moodiness/polyfin/internal/addons"
 "github.com/moodiness/polyfin/internal/iptv"
)

const subscriptionIssuer = "urn:vivoapk:megaott"
var ErrSourceChange = errors.New("assigned source change needs safe migration")

// IsSubscriptionUser rejects tokens of local accounts on the customer listener.
func IsSubscriptionUser(u accounts.User) bool {
 return u.ID != (accounts.ID{}) && u.ProviderOnly && u.ProviderIssuer == subscriptionIssuer && !u.IsAdministrator && !u.IsDisabled && !u.TwoStep && u.GroupID == nil
}

type nativeAddons interface {
 Addons(context.Context, addons.Scope) ([]addons.Addon,error)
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
 now func() time.Time
}

func NewProvisioner(resolver *Resolver, users *accounts.Store, sources *iptv.Service, store *addons.Store) *Provisioner {
 return &Provisioner{resolver:resolver,users:users,sources:sources,addons:store,now:time.Now}
}

// Login is the callback for jellyfin.Options.SubscriptionLogin.
// It never falls back to local passwords for a customer.
func(p *Provisioner) Login(ctx context.Context, username,password string,device accounts.DeviceInfo, agent string)(accounts.User,error){
 if p==nil||p.resolver==nil||p.users==nil||p.sources==nil||p.addons==nil{return accounts.User{},ErrOrigin}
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
 lock:=&p.locks[uint64(g.SubscriptionID())%uint64(len(p.locks))]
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
 switch len(owned){
 case 0:
  // All three types must be explicit; the original default is TV only.
  if _,e=p.sources.Add(ctx,scope,iptv.NewSource{
    Name:"Mega OTT",Account:a,Guide:iptv.ProviderGuide(a),
    Options:&iptv.OptionsPatch{LiveTv:new(true),Movies:new(true),Series:new(true),
      Categories:new(iptv.CategoriesOriginal),Channels:new(iptv.ChannelsOriginal),
      VODLibraries:new(iptv.LibrariesByType)},
   },true);e!=nil{return accounts.User{},ErrOrigin}
 case 1:
  // Refuse conflicting source variants until native routing and safe
  // rotation are certified. Never replace another device's active source.
  if owned[0].Kind!=addons.KindXtream||!owned[0].Enabled{return accounts.User{},ErrSourceChange}
  kept,e:=p.sources.NativeAccount(ctx,scope,owned[0].ID)
  if e!=nil{return accounts.User{},ErrOrigin}
  if kept!=a{return accounts.User{},ErrSourceChange}
 default:
  return accounts.User{},ErrSourceChange
 }
 // Original account restrictions and exact expiry. No raw bearer or
 // customer password goes into the user table. MaxPlaybacks bounds devices,
 // not all upstream connections; that requires separate acceptance.
 u,e=p.users.UpdateUser(ctx,u.ID,accounts.UserChanges{
  IsHidden:new(true),PersonalAddons:new(true),UseSharedAddons:new(false),
  RemoteAccess:new(true),LiveTv:new(true),ContentDownloading:new(false),
  CanShare:new(false),TorrentStreams:new(false),RemoteControl:new(false),
  SyncPlay:new(accounts.SyncPlayNone),MaxPlaybacks:new(min(g.Connections(),accounts.MaxMaxPlaybacks)),
  EndsAt:new(g.Expiry()),
 },nil)
 if e!=nil||u.Refused(p.now()){return accounts.User{},ErrOrigin}
 return u,nil
}
