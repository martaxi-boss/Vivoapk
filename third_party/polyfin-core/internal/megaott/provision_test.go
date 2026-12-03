package megaott

import (
 "context"
 "errors"
 "testing"
 "time"

 "github.com/moodiness/polyfin/internal/accounts"
 "github.com/moodiness/polyfin/internal/addons"
 "github.com/moodiness/polyfin/internal/iptv"
 "github.com/moodiness/polyfin/internal/testdb/migrated"
)

// The double records calls to the native source service. The real original
// PostgreSQL user, expiry and device mechanisms are tested here.
type sourceRecorder struct {
 entries map[accounts.ID][]addons.Addon
 sources map[accounts.ID]iptv.Account
 calls int
 failAdd bool
 failRemove bool
 removed int
 t *testing.T
}

func (s *sourceRecorder) Addons(_ context.Context,scope addons.Scope)([]addons.Addon,error){
 if scope.Owner==nil{s.t.Fatal("shared source access")}
 return s.entries[*scope.Owner],nil
}
func (s *sourceRecorder) Add(_ context.Context,scope addons.Scope,source iptv.NewSource,confined bool)(addons.Addon,error){
 if scope.Owner==nil||!confined||source.Account.Kind!=addons.KindXtream||source.Options==nil||source.Options.Movies==nil||!*source.Options.Movies||source.Options.Series==nil||!*source.Options.Series||source.Options.LiveTv==nil||!*source.Options.LiveTv||source.Guide!=iptv.ProviderGuide(source.Account){s.t.Fatal("invalid native source request")}
 if !source.InitiallyDisabled{s.t.Fatal("catalog not staged disabled")}
 if s.failAdd{return addons.Addon{},ErrOrigin}
 s.calls++
 a:=addons.Addon{ID:accounts.ID{byte(s.calls)},Kind:addons.KindXtream,Enabled:false}
 s.entries[*scope.Owner]=append(s.entries[*scope.Owner],a)
 s.sources[a.ID]=source.Account
 return a,nil
}
func (s *sourceRecorder) SetEnabled(_ context.Context,scope addons.Scope,id accounts.ID,enabled bool)(addons.Addon,error){
 if scope.Owner==nil{return addons.Addon{},ErrDenied}
 for i,entry:=range s.entries[*scope.Owner]{
  if entry.ID==id{entry.Enabled=enabled;s.entries[*scope.Owner][i]=entry;return entry,nil}
 }
 return addons.Addon{},ErrDenied
}
func (s *sourceRecorder) NativeAccount(_ context.Context,scope addons.Scope,id accounts.ID)(iptv.Account,error){
 if scope.Owner!=nil{
  for _,entry:=range s.entries[*scope.Owner]{
   if entry.ID==id{return s.sources[id],nil}
  }
 }
 return iptv.Account{},ErrDenied
}

func TestNativeProvisionAndPersistentDevice(t *testing.T){
 accounts.LowerPasswordCostForTests()
 ctx:=t.Context()
 pool:=migrated.New(t)
 users,e:=accounts.Open(ctx,pool);if e!=nil{t.Fatal(e)}
 if _,e=users.UpdateSettings(ctx,Policy(users.Settings()));e!=nil{t.Fatal(e)}
 now:=time.Now().UTC().Truncate(time.Second)
 rec:=&sourceRecorder{t:t,entries:map[accounts.ID][]addons.Addon{},sources:map[accounts.ID]iptv.Account{}}
 p:=&Provisioner{users:users,sources:rec,addons:rec,now:func()time.Time{return now}}
 g:=Grant{binding:megaBinding{ID:101,DNS:"https://alpha.zvpnm.com"},expiry:now.Add(time.Hour),connections:1,
 source:iptv.Account{Kind:addons.KindXtream,Server:"https://alpha.zvpnm.com",Username:"alpha",Password:"fixture-only"}}
 u,e:=p.provision(ctx,g);if e!=nil{t.Fatal(e)}
 if u.IsAdministrator||!u.ProviderOnly||!u.IsHidden||u.UseSharedAddons||!u.PersonalAddons||u.MaxPlaybacks!=1||u.EndsAt==nil||!u.EndsAt.Equal(g.Expiry()){t.Fatal("native subscription policy mismatch")}
 u2,e:=p.provision(ctx,g);if e!=nil||u2.ID!=u.ID||rec.calls!=1{t.Fatal("repeated sign-in recreated source")}
 if _,e=users.Authenticate(ctx,u.Name,g.source.Password);!errors.Is(e,accounts.ErrInvalidCredentials){t.Fatal("local password bypass")}
 d:=accounts.DeviceInfo{DeviceID:"device-a",DeviceName:"fixture",Client:"Jellyfin",ClientVersion:"1",RemoteAddress:"192.0.2.1"}
 token,_,e:=users.SignInDevice(ctx,u.ID,d);if e!=nil{t.Fatal(e)}
 reopened,e:=accounts.Open(ctx,pool);if e!=nil{t.Fatal(e)}
 if _,owner,e:=reopened.DeviceByToken(ctx,token,d.RemoteAddress);e!=nil||owner.ID!=u.ID{t.Fatal("native token lost on store reopen")}
 other:=g;other.binding.ID=202;other.source.Username="beta";other.source.Server="https://beta.zvpnm.com";other.binding.DNS=other.source.Server
 v,e:=p.provision(ctx,other);if e!=nil||v.ID==u.ID||rec.calls!=2{t.Fatal("cross-account source ownership")}
 collision:=g;collision.binding.ID=303
 if _,e=p.provision(ctx,collision);e==nil{t.Fatal("identity linked by name")}
 changed:=g;changed.source.Server="https://alpha.daizsmart.com"
 if _,e=p.provision(ctx,changed);!errors.Is(e,ErrSourceChange)||rec.calls!=2{t.Fatal("changed device origin silently replaced")}
 if _,e=users.UpdateUser(ctx,u.ID,accounts.UserChanges{EndsAt:new(now.Add(-time.Second))},nil);e!=nil{t.Fatal(e)}
 if _,_,e=users.DeviceByToken(ctx,token,d.RemoteAddress);!errors.Is(e,accounts.ErrNotFound){t.Fatal("exact expiry did not refuse token")}
}

func TestSubscriptionVariantsNativePostgres(t *testing.T){
 accounts.LowerPasswordCostForTests()
 ctx:=t.Context()
 pool:=migrated.New(t)
 users,e:=accounts.Open(ctx,pool);if e!=nil{t.Fatal(e)}
 if _,e=users.UpdateSettings(ctx,Policy(users.Settings()));e!=nil{t.Fatal(e)}
 now:=time.Now().UTC().Truncate(time.Second)
 rec:=&sourceRecorder{t:t,entries:map[accounts.ID][]addons.Addon{},sources:map[accounts.ID]iptv.Account{}}
 p:=&Provisioner{users:users,sources:rec,addons:rec,now:func()time.Time{return now}}
 g:=Grant{binding:megaBinding{ID:101,DNS:"https://alpha.zvpnm.com",SmartDNS:"https://alpha.daizsmart.com"},expiry:now.Add(time.Hour),connections:1,
 source:iptv.Account{Kind:addons.KindXtream,Server:"https://alpha.zvpnm.com",Username:"alpha",Password:"fixture-only"}}
 first,e:=p.provision(ctx,g);if e!=nil{t.Fatal(e)}
 tv:=g;tv.binding.TV=true;tv.source.Server=g.binding.SmartDNS;tv.connections=2;tv.expiry=now.Add(2*time.Hour)
 second,e:=p.provision(ctx,tv);if e!=nil{t.Fatal(e)}
 if first.ID!=second.ID||first.LoginSource==second.LoginSource||rec.calls!=2||second.MaxPlaybacks!=1||!second.EndsAt.Equal(g.expiry){t.Fatal("variant identity, source or shared entitlement mismatch")}
 again,e:=p.provision(ctx,g);if e!=nil||again.LoginSource!=first.LoginSource||rec.calls!=2{t.Fatal("source duplicated per device")}
 wrong:=tv;wrong.source.Server="https://unassigned.daizsmart.com"
 if _,e=p.provision(ctx,wrong);!errors.Is(e,ErrSourceChange)||rec.calls!=2{t.Fatal("unassigned third source accepted")}

}

func(s *sourceRecorder)Remove(_ context.Context,scope addons.Scope,id accounts.ID)(addons.Addon,error){
 if scope.Owner==nil{return addons.Addon{},ErrDenied}
 if s.failRemove{return addons.Addon{},ErrOrigin}
 for i,entry:=range s.entries[*scope.Owner]{
  if entry.ID!=id{continue}
  if entry.Enabled{s.t.Fatal("removed an active source")}
  entries:=s.entries[*scope.Owner]
  s.entries[*scope.Owner]=append(entries[:i],entries[i+1:]...)
  delete(s.sources,id)
  s.removed++
  return entry,nil
 }
 return addons.Addon{},ErrDenied
}

func TestSubscriptionRotationNativePostgres(t *testing.T){
 accounts.LowerPasswordCostForTests()
 ctx:=t.Context()
 pool:=migrated.New(t)
 users,e:=accounts.Open(ctx,pool);if e!=nil{t.Fatal(e)}
 if _,e=users.UpdateSettings(ctx,Policy(users.Settings()));e!=nil{t.Fatal(e)}
 now:=time.Now().UTC().Truncate(time.Second)
 rec:=&sourceRecorder{t:t,entries:map[accounts.ID][]addons.Addon{},sources:map[accounts.ID]iptv.Account{}}
 p:=&Provisioner{users:users,sources:rec,addons:rec,now:func()time.Time{return now}}
 g:=Grant{binding:megaBinding{ID:101,DNS:"https://alpha.zvpnm.com",SmartDNS:"https://alpha.daizsmart.com"},expiry:now.Add(time.Hour),connections:2,
 source:iptv.Account{Kind:addons.KindXtream,Server:"https://alpha.zvpnm.com",Username:"alpha",Password:"fixture-only"}}
 first,e:=p.provision(ctx,g);if e!=nil{t.Fatal(e)}
 tv:=g;tv.binding.TV=true;tv.source.Server=g.binding.SmartDNS
 second,e:=p.provision(ctx,tv);if e!=nil{t.Fatal(e)}
 token,_,e:=users.SignInProviderDevice(ctx,first.ID,accounts.DeviceInfo{DeviceID:"old-device",Client:"Jellyfin"},subscriptionIssuer)
 if e!=nil{t.Fatal(e)}
 next:=g;next.binding.DNS="https://new.fhvpnw.com";next.source.Server=next.binding.DNS
 next.source.Password="new-verified-password"
 rec.failAdd=true
 if _,e=p.provision(ctx,next);!errors.Is(e,ErrOrigin)||rec.removed!=0||len(rec.entries[first.ID])!=2{t.Fatal("failed replacement destroyed old catalog")}
 if _,_,e=users.DeviceByToken(ctx,token,"");!errors.Is(e,accounts.ErrNotFound){t.Fatal("old session survived verified rotation")}
 for _,a:=range rec.entries[first.ID]{if a.Enabled{t.Fatal("old source still enabled")}}
 rec.failAdd=false;rec.failRemove=true
 if _,e=p.provision(ctx,next);!errors.Is(e,ErrOrigin)||rec.removed!=0||len(rec.entries[first.ID])!=3{t.Fatal("cleanup failure did not preserve bounded staged source")}
 for _,a:=range rec.entries[first.ID]{if a.Enabled{t.Fatal("incomplete replacement enabled")}}
 rec.failRemove=false
 fresh,e:=p.provision(ctx,next)
 if e!=nil||fresh.ID!=first.ID||fresh.LoginSource==first.LoginSource||fresh.LoginSource==second.LoginSource||rec.calls!=3||rec.removed!=2||len(rec.entries[first.ID])!=1||!rec.entries[first.ID][0].Enabled{t.Fatal("rotation did not promote one fresh native source")}
 if fresh.SubscriptionEpoch<=first.SubscriptionEpoch{t.Fatal("revocation generation did not advance")}
 if _,_,e=users.DeviceByToken(ctx,token,"");!errors.Is(e,accounts.ErrNotFound){t.Fatal("revoked session revived")}
 nextTV:=next;nextTV.binding.TV=true;nextTV.source.Server=next.binding.SmartDNS
 joined,e:=p.provision(ctx,nextTV)
 if e!=nil||joined.ID!=fresh.ID||joined.LoginSource==fresh.LoginSource||rec.calls!=4||len(rec.entries[first.ID])!=2{t.Fatal("second origin did not return after fresh authorization")}
}
