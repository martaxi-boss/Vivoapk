package iptv

import (
 "testing"
 "time"

 "github.com/moodiness/polyfin/internal/accounts"
 "github.com/moodiness/polyfin/internal/addons"
)

func TestVivoAPKDeferredNativeCatalog(t *testing.T){
 e:=newEnv(t)
 ctx:=t.Context()
 accounts.LowerPasswordCostForTests()
 u,_,err:=e.users.ProviderUser(ctx,accounts.ProviderIdentity{Issuer:accounts.MegaOTTIssuer,Subject:"fixture-pending",Name:"fixture-pending",ExactSubjectOnly:true},true)
 if err!=nil{t.Fatal(err)}
 u,err=e.users.UpdateUser(ctx,u.ID,accounts.UserChanges{EndsAt:new(time.Now().Add(time.Hour))},nil)
 if err!=nil{t.Fatal(err)}
 // The confined transport refuses a loopback fixture in production.
 // The native source registration itself is deliberately network-free.
 _,account:=syntheticVOD(t,12,4)
 scope:=addons.Personal(u.ID)
 a,err:=e.service.Add(ctx,scope,NewSource{Name:"Fixture",Account:account,Options:&OptionsPatch{LiveTv:new(true),Movies:new(true),Series:new(true)},InitiallyDisabled:true,DeferredImport:true},true)
 if err!=nil||a.Enabled{t.Fatal("deferred registration failed")}
 u.LoginSource=a.ID
 if _,err=e.addons.SetEnabled(ctx,scope,a.ID,true);err!=nil{t.Fatal(err)}
 if _,_,err=e.users.SignInBoundProviderDevice(ctx,u,accounts.DeviceInfo{DeviceID:"fixture-device",Client:"Jellyfin"});err!=nil{t.Fatal(err)}
 // An authorized native source is pending, not falsely marked imported.
 var fetched *time.Time
 if err=e.service.db.QueryRow(ctx,"SELECT fetched_at FROM iptv_sources WHERE addon_id=$1",a.ID).Scan(&fetched);err!=nil||fetched!=nil{t.Fatal("deferred catalog incorrectly marked complete")}
 if err=e.users.EndProviderSubscription(ctx,u.ID,accounts.MegaOTTIssuer,"fixture-pending",time.Now().Add(-time.Second));err!=nil{t.Fatal(err)}
 if err=e.service.RefreshPending(ctx);err!=nil{t.Fatal(err)}
 var checked *time.Time
 if err=e.service.db.QueryRow(ctx,"SELECT checked_at FROM iptv_sources WHERE addon_id=$1",a.ID).Scan(&checked);err!=nil||checked!=nil{t.Fatal("revoked pending source fetched")}
}
