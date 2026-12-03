package megaott

import (
 "context"
 "encoding/json"
 "errors"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"

 "github.com/moodiness/polyfin/internal/accounts"
 "github.com/moodiness/polyfin/internal/addons"
 "github.com/moodiness/polyfin/internal/iptv"
 "github.com/moodiness/polyfin/internal/testdb/migrated"
)

func TestSubscriptionLifecycleNativePostgres(t *testing.T){
 accounts.LowerPasswordCostForTests()
 ctx:=t.Context()
 pool:=migrated.New(t)
 users,e:=accounts.Open(ctx,pool);if e!=nil{t.Fatal(e)}
 if _,e=users.UpdateSettings(ctx,Policy(users.Settings()));e!=nil{t.Fatal(e)}
 now:=time.Now().UTC().Truncate(time.Second)
 r,e:=NewResolver(megaAPIBase,"fixture",false,"","","");if e!=nil{t.Fatal(e)}
 mode:="valid";calls:=0
 r.meta.client.Transport=roundTripFunc(func(q *http.Request)(*http.Response,error){
  if q.URL.Path!="/api/v1/subscriptions/101"||q.Header.Get("Authorization")!="Bearer fixture"{t.Fatal("not exact subscription")}
  calls++
  w:=httptest.NewRecorder()
  switch mode{
  case "temporary":w.WriteHeader(500);return w.Result(),nil
  case "deleted":w.WriteHeader(404);return w.Result(),nil
  }
  origin:="https://alpha.zvpnm.com"
  if mode=="rotated"{origin="https://alpha.fhvpnw.com"}
  expiry:=now.Add(2*time.Hour)
  _=json.NewEncoder(w).Encode(map[string]any{"type":"M3U","id":101,"username":"alpha","dns_link":origin,"dns_link_for_samsung_lg":"https://alpha.daizsmart.com","expiring_at":expiry.Format(time.RFC3339),"max_connections":"2"})
  return w.Result(),nil
 })
 r.auth.Transport=roundTripFunc(func(q *http.Request)(*http.Response,error){
  if q.URL.Host!="alpha.zvpnm.com"||q.URL.Query().Get("password")!="fixture-only"||q.Header.Get("Authorization")!=""{t.Fatal("unapproved source revalidation")}
  w:=httptest.NewRecorder()
  _=json.NewEncoder(w).Encode(map[string]any{"user_info":map[string]any{"auth":1,"status":"Active","exp_date":nil,"max_connections":"2"}})
  return w.Result(),nil
 })
 rec:=&sourceRecorder{t:t,entries:map[accounts.ID][]addons.Addon{},sources:map[accounts.ID]iptv.Account{}}
 p:=&Provisioner{users:users,resolver:r,sources:rec,addons:rec,now:func()time.Time{return now}}
 g:=Grant{binding:megaBinding{ID:101,DNS:"https://alpha.zvpnm.com",SmartDNS:"https://alpha.daizsmart.com"},expiry:now.Add(time.Hour),connections:2,source:iptv.Account{Kind:addons.KindXtream,Server:"https://alpha.zvpnm.com",Username:"alpha",Password:"fixture-only",UserAgent:r.userAgent}}
 u,e:=p.provision(ctx,g);if e!=nil{t.Fatal(e)}
 device:=accounts.DeviceInfo{DeviceID:"fixture-device",Client:"Jellyfin"}
 token,_,e:=users.SignInProviderDevice(ctx,u.ID,device,subscriptionIssuer);if e!=nil{t.Fatal(e)}
 if e=p.RevalidateSubscriptions(ctx);e!=nil{t.Fatal(e)}
 extended,e:=users.User(ctx,u.ID);if e!=nil||extended.EndsAt==nil||!extended.EndsAt.Equal(now.Add(2*time.Hour)){t.Fatal("renewal not persisted")}
 mode="temporary"
 if e=p.RevalidateSubscriptions(ctx);!errors.Is(e,ErrOrigin){t.Fatal("transient failure not reported")}
 if _,_,e=users.DeviceByToken(ctx,token,"");e!=nil||!rec.entries[u.ID][0].Enabled{t.Fatal("transient failure revoked valid source")}
 mode="rotated"
 if e=p.RevalidateSubscriptions(ctx);e!=nil{t.Fatal(e)}
 if _,_,e=users.DeviceByToken(ctx,token,"");!errors.Is(e,accounts.ErrNotFound)||rec.entries[u.ID][0].Enabled{t.Fatal("changed assigned origin kept active")}
 if _,_,e=users.SignInProviderDevice(ctx,u.ID,device,subscriptionIssuer);!errors.Is(e,accounts.ErrDisabled){t.Fatal("revocation race allowed new token")}
 // Valid renewal on the same assigned source reuses the native source;
 // it does not restore the old signed-in device or old access token.
 mode="valid"
 if _,e=p.provision(ctx,g);e!=nil||rec.calls!=1||!rec.entries[u.ID][0].Enabled{t.Fatal("renewal did not reuse native source")}
 if _,_,e=users.DeviceByToken(ctx,token,"");!errors.Is(e,accounts.ErrNotFound){t.Fatal("old token revived")}
 renewed,_,e:=users.SignInProviderDevice(ctx,u.ID,device,subscriptionIssuer);if e!=nil||renewed==token{t.Fatal("renewal did not issue new token")}
 mode="deleted"
 if e=p.RevalidateSubscriptions(ctx);e!=nil{t.Fatal(e)}
 if _,_,e=users.DeviceByToken(ctx,renewed,"");!errors.Is(e,accounts.ErrNotFound){t.Fatal("removed subscription still signed in")}
 if len(rec.entries[u.ID])!=0{t.Fatal("retired subscription catalog retained")}
 if calls!=4{t.Fatalf("unexpected API requests: %d",calls)}
}
func TestCommercialBackoff(t *testing.T){
 r,e:=NewResolver(megaAPIBase,"fixture",false,"","","");if e!=nil{t.Fatal(e)}
 calls:=0
 r.meta.client.Transport=roundTripFunc(func(q *http.Request)(*http.Response,error){
  calls++
  w:=httptest.NewRecorder();w.Header().Set("Retry-After","3600");w.WriteHeader(429);return w.Result(),nil
 })
 _,e=r.meta.read(context.Background(),"/v1/subscriptions/101",nil)
 if !errors.Is(e,ErrOrigin){t.Fatal("rate limit not transient")}
 _,e=r.meta.read(context.Background(),"/v1/subscriptions/101",nil)
 if !errors.Is(e,ErrOrigin)||calls!=1||r.meta.requestDue(time.Now().Add(59*time.Minute)){t.Fatal("Retry-After bypass")}
}
