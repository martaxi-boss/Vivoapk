package jellyfin

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "net/http"
 "sync"
 "testing"
 "time"

 "github.com/jackc/pgx/v5/pgxpool"
 "github.com/moodiness/polyfin/internal/accounts"
 "github.com/moodiness/polyfin/internal/addons"
 "github.com/moodiness/polyfin/internal/iptv"
 "github.com/moodiness/polyfin/internal/secrets"
 "github.com/moodiness/polyfin/internal/stremio/reachtest"
)

func TestSubscriptionDeviceSourcesNativePostgres(t *testing.T){
 var user accounts.User
 var phone,tv addons.Addon
 var network *reachtest.Network
 box,err:=secrets.New(bytes.Repeat([]byte{7},secrets.KeySize))
 if err!=nil{t.Fatal(err)}
 s:=newServerSealingAddons(t,10,"ffprobe-not-installed","ffmpeg-not-installed",nil,box,true,func(o *Options,_ *pgxpool.Pool){
  network=reachtest.New(o.Stremio)
  o.SubscriptionUser=func(u accounts.User)bool{return u.ProviderOnly&&u.ProviderIssuer==accounts.MegaOTTIssuer&&!u.Refused(time.Now())}
  o.SubscriptionLogin=func(_ context.Context,name,password string,d accounts.DeviceInfo,_ string)(accounts.User,error){
   if name!="fixture"||password!="correct horse"{return accounts.User{},accounts.ErrInvalidCredentials}
   u:=user
   u.LoginSource=phone.ID
   if d.DeviceID=="tv-id"{u.LoginSource=tv.ID}
   return u,nil
  }
 })
 ctx:=t.Context()
 settings:=s.store.Settings();settings.PersonalAddons=true
 if _,e:=s.store.UpdateSettings(ctx,settings);e!=nil{t.Fatal(e)}
 var e error
 user,_,e=s.store.ProviderUser(ctx,accounts.ProviderIdentity{Issuer:accounts.MegaOTTIssuer,Subject:"fixture-sub",Name:"fixture-native",ExactSubjectOnly:true},true)
 if e!=nil{t.Fatal(e)}
 user,e=s.store.UpdateUser(ctx,user.ID,accounts.UserChanges{PersonalAddons:new(true),UseSharedAddons:new(false),IsHidden:new(true),RemoteAccess:new(true),LiveTv:new(true),MaxPlaybacks:new(1),EndsAt:new(time.Now().Add(time.Hour))},nil)
 if e!=nil{t.Fatal(e)}
 add:=func(count int)addons.Addon{
  t.Helper()
  // Provision the same sealed, stable commercial namespace as production.
  // An ordinary unsealed Polyfin addon is deliberately not a valid
  // commercial catalogue in the first-login readiness contract.
  scope:=addons.Personal(user.ID)
  spec:=iptv.NewSource{Name:"Fixture",Account:iptv.Account{Kind:addons.KindXtream,Server:network.Public(t,seriesProvider(t,count,1,1)),Username:"user",Password:"secret"},Options:&iptv.OptionsPatch{LiveTv:new(false),Series:new(true)},InitiallyDisabled:true,StableSubscription:true}
  a,e:=s.iptv.Add(ctx,scope,spec,true)
  if e!=nil||a.Enabled||!addons.SubscriptionSourceID(a.ID){t.Fatal("staged commercial source",e)}
  a,e=s.addons.SetEnabled(ctx,scope,a.ID,true)
  if e!=nil{t.Fatal(e)}
  if ready,_,e:=s.iptv.SubscriptionCatalogueReady(ctx,user,a.ID);e!=nil||!ready{t.Fatal("verified catalogue is not ready",ready,e)}
  return a
 }
 phone,tv=add(1),add(3)
 phoneToken,tvToken:=s.signIn("fixture","phone"),s.signIn("fixture","tv")
 if phoneToken==""||tvToken==""||phoneToken==tvToken{t.Fatal("native device login failed")}
 reopened,e:=accounts.Open(ctx,s.pool);if e!=nil{t.Fatal(e)}
 for token,want:=range map[string]accounts.ID{phoneToken:phone.ID,tvToken:tv.ID}{
  d,u,e:=reopened.DeviceByToken(ctx,token,"")
  if e!=nil||u.ID!=user.ID||d.SubscriptionSource==nil||*d.SubscriptionSource!=want||u.MaxPlaybacks!=1{t.Fatal("native source binding or shared quota not persisted")}
 }
 phoneView,tvView:=s.viewsByType(t,phoneToken)["tvshows"],s.viewsByType(t,tvToken)["tvshows"]
 if phoneView==""||tvView==""||phoneView==tvView{t.Fatalf("native views not separated: phone present=%t TV present=%t same=%t",phoneView!="",tvView!="",phoneView==tvView)}
 var a,b QueryResult
 if code:=s.get(t,"/Items?ParentId="+phoneView+"&Limit=20",phoneToken,&a);code!=http.StatusOK||len(a.Items)!=1{t.Fatalf("phone source count: %d / %d",code,len(a.Items))}
 if code:=s.get(t,"/Items?ParentId="+tvView+"&Limit=20",tvToken,&b);code!=http.StatusOK||len(b.Items)!=3{t.Fatalf("TV source count: %d / %d",code,len(b.Items))}
 if a.Items[0].Id==b.Items[0].Id{t.Fatal("distinct native source item IDs collapsed")}
 if code,_:=s.call(http.MethodGet,"/Items/"+b.Items[0].Id,app("phone",phoneToken),nil);code==http.StatusOK{t.Fatal("other origin's item visible")}
 if code,_:=s.call(http.MethodGet,"/Items/"+a.Items[0].Id,app("tv",tvToken),nil);code==http.StatusOK{t.Fatal("other origin's item visible on TV")}
 // The device claims in later requests cannot choose a different source.
 var spoofed QueryResult
 code,body:=s.call(http.MethodGet,"/Items?ParentId="+tvView,app("tv",phoneToken),nil)
 if code==http.StatusOK{
  if err:=json.Unmarshal(body,&spoofed);err==nil&&len(spoofed.Items)>0{t.Fatal("request headers changed source binding")}
 }
 // A state listing must use the same source restriction as a normal
 // listing, even when the account shares its history across devices.
 for _,route:=range []string{"/UserFavoriteItems/","/UserPlayedItems/"} {
  if status,body:=s.call(http.MethodPost,route+a.Items[0].Id,app("phone",phoneToken),nil);status>=300{
   t.Fatalf("mark phone series: %d %s",status,body)
  }
 }
 statePage:=func(token,parent,filter string,want int) QueryResult {
  t.Helper()
  var page QueryResult
  path:="/Items?ParentId="+parent+"&Recursive=true&IncludeItemTypes=Series&SortBy=SortName&Limit=20&Filters="+filter
  if status:=s.get(t,path,token,&page);status!=http.StatusOK||page.TotalRecordCount!=want||len(page.Items)!=want{
   t.Fatalf("series state %s: %d total=%d items=%d want=%d",filter,status,page.TotalRecordCount,len(page.Items),want)
  }
  return page
 }
 if p:=statePage(phoneToken,phoneView,"IsFavorite",1);p.Items[0].Id!=a.Items[0].Id{t.Fatal("favorite changed identity")}
 statePage(phoneToken,phoneView,"IsPlayed",1)
 statePage(phoneToken,phoneView,"IsUnplayed",0)
 statePage(tvToken,tvView,"IsFavorite",0)
 statePage(tvToken,tvView,"IsUnplayed",3)
 var denied QueryResult
 if code:=s.get(t,"/Items?ParentId="+tvView+"&Recursive=true&IncludeItemTypes=Series&Filters=IsUnplayed&Limit=20",phoneToken,&denied);code==http.StatusOK&&(denied.TotalRecordCount!=0||len(denied.Items)!=0){
  t.Fatal("state listing exposed another device's source")
 }
 // A device's replacement native token invalidates its old grant ID.
 newPhone:=s.signIn("fixture","phone")
 if newPhone==phoneToken{t.Fatal("token not rotated")}
 if code,_:=s.call(http.MethodGet,"/Users/Me",app("phone",phoneToken),nil);code!=http.StatusUnauthorized{t.Fatal("old token still active")}
 if code,_:=s.call(http.MethodGet,"/Users/Me",app("tv",tvToken),nil);code!=http.StatusOK{t.Fatal("other device lost session")}
 stale:=user;stale.LoginSource=phone.ID
 if e=s.store.EndProviderSubscription(ctx,user.ID,accounts.MegaOTTIssuer,"fixture-sub",time.Now().Add(-time.Second));e!=nil{t.Fatal(e)}
 fresh,e:=s.store.UpdateUser(ctx,user.ID,accounts.UserChanges{EndsAt:new(time.Now().Add(time.Hour))},nil)
 if e!=nil{t.Fatal(e)}
 info:=accounts.DeviceInfo{DeviceID:"delayed-login",Client:"Jellyfin"}
 if _,_,e=s.store.SignInBoundProviderDevice(ctx,stale,info);!errors.Is(e,accounts.ErrDisabled){t.Fatal("a delayed pre-rotation login issued a new token")}
 fresh.LoginSource=phone.ID
 valid,_,e:=s.store.SignInBoundProviderDevice(ctx,fresh,info)
 if e!=nil||valid==""{t.Fatal("fresh bound login refused")}
 if code,_:=s.call(http.MethodGet,"/Users/Me",app("tv",tvToken),nil);code!=http.StatusUnauthorized{t.Fatal("revoked token survived renewal")}
 // Unlike upstream #1727, a commercial re-login deliberately rotates
 // the native device ID and must not keep multiple active tokens. Prove
 // the existing contract under contention, without changing login.
 var tokens [2]string
 var devices [2]accounts.Device
 var errs [2]error
 var parallel sync.WaitGroup
 parallel.Add(len(tokens))
 info.DeviceID="parallel-commercial-login"
 for i:=range tokens{
  go func(i int){
   defer parallel.Done()
   tokens[i],devices[i],errs[i]=s.store.SignInBoundProviderDevice(ctx,fresh,info)
  }(i)
 }
 parallel.Wait()
 if errs[0]!=nil||errs[1]!=nil||tokens[0]==""||tokens[1]==""||tokens[0]==tokens[1]||devices[0].ID==devices[1].ID{
  t.Fatalf("parallel native device issuance did not rotate: %v",errs)
 }
 active:=0
 for _,token:=range tokens{
  d,u,err:=s.store.DeviceByToken(ctx,token,"")
  if errors.Is(err,accounts.ErrNotFound){continue}
  if err!=nil||u.ID!=fresh.ID||d.SubscriptionSource==nil||*d.SubscriptionSource!=phone.ID{
   t.Fatalf("parallel login resolved incorrectly: %v",err)
  }
  active++
 }
 if active!=1{t.Fatalf("parallel commercial sign-in kept %d active tokens, want one",active)}
}
