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
 t *testing.T
}

func (s *sourceRecorder) Addons(_ context.Context,scope addons.Scope)([]addons.Addon,error){
 if scope.Owner==nil{s.t.Fatal("shared source access")}
 return s.entries[*scope.Owner],nil
}
func (s *sourceRecorder) Add(_ context.Context,scope addons.Scope,source iptv.NewSource,confined bool)(addons.Addon,error){
 if scope.Owner==nil||!confined||source.Account.Kind!=addons.KindXtream||source.Options==nil||source.Options.Movies==nil||!*source.Options.Movies||source.Options.Series==nil||!*source.Options.Series||source.Options.LiveTv==nil||!*source.Options.LiveTv||source.Guide!=iptv.ProviderGuide(source.Account){s.t.Fatal("invalid native source request")}
 s.calls++
 a:=addons.Addon{ID:accounts.ID{byte(s.calls)},Kind:addons.KindXtream,Enabled:true}
 s.entries[*scope.Owner]=[]addons.Addon{a}
 s.sources[a.ID]=source.Account
 return a,nil
}
func (s *sourceRecorder) SetEnabled(_ context.Context,scope addons.Scope,id accounts.ID,enabled bool)(addons.Addon,error){
 if scope.Owner==nil||len(s.entries[*scope.Owner])!=1||s.entries[*scope.Owner][0].ID!=id{return addons.Addon{},ErrDenied}
 s.entries[*scope.Owner][0].Enabled=enabled
 return s.entries[*scope.Owner][0],nil
}
func (s *sourceRecorder) NativeAccount(_ context.Context,scope addons.Scope,id accounts.ID)(iptv.Account,error){
 if scope.Owner==nil||len(s.entries[*scope.Owner])!=1||s.entries[*scope.Owner][0].ID!=id{return iptv.Account{},ErrDenied}
 return s.sources[id],nil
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
 g:=Grant{binding:megaBinding{ID:101},expiry:now.Add(time.Hour),connections:1,
 source:iptv.Account{Kind:addons.KindXtream,Server:"https://alpha.zvpnm.com",Username:"alpha",Password:"fixture-only"}}
 u,e:=p.provision(ctx,g);if e!=nil{t.Fatal(e)}
 if u.IsAdministrator||!u.ProviderOnly||!u.IsHidden||u.UseSharedAddons||!u.PersonalAddons||u.MaxPlaybacks!=1||u.EndsAt==nil||!u.EndsAt.Equal(g.Expiry()){t.Fatal("native subscription policy mismatch")}
 u2,e:=p.provision(ctx,g);if e!=nil||u2.ID!=u.ID||rec.calls!=1{t.Fatal("repeated sign-in recreated source")}
 if _,e=users.Authenticate(ctx,u.Name,g.source.Password);!errors.Is(e,accounts.ErrInvalidCredentials){t.Fatal("local password bypass")}
 d:=accounts.DeviceInfo{DeviceID:"device-a",DeviceName:"fixture",Client:"Jellyfin",ClientVersion:"1",RemoteAddress:"192.0.2.1"}
 token,_,e:=users.SignInDevice(ctx,u.ID,d);if e!=nil{t.Fatal(e)}
 reopened,e:=accounts.Open(ctx,pool);if e!=nil{t.Fatal(e)}
 if _,owner,e:=reopened.DeviceByToken(ctx,token,d.RemoteAddress);e!=nil||owner.ID!=u.ID{t.Fatal("native token lost on store reopen")}
 other:=g;other.binding.ID=202;other.source.Username="beta";other.source.Server="https://beta.zvpnm.com"
 v,e:=p.provision(ctx,other);if e!=nil||v.ID==u.ID||rec.calls!=2{t.Fatal("cross-account source ownership")}
 collision:=g;collision.binding.ID=303
 if _,e=p.provision(ctx,collision);e==nil{t.Fatal("identity linked by name")}
 changed:=g;changed.source.Server="https://alpha.daizsmart.com"
 if _,e=p.provision(ctx,changed);!errors.Is(e,ErrSourceChange)||rec.calls!=2{t.Fatal("changed device origin silently replaced")}
 if _,e=users.UpdateUser(ctx,u.ID,accounts.UserChanges{EndsAt:new(now.Add(-time.Second))},nil);e!=nil{t.Fatal(e)}
 if _,_,e=users.DeviceByToken(ctx,token,d.RemoteAddress);!errors.Is(e,accounts.ErrNotFound){t.Fatal("exact expiry did not refuse token")}
}
