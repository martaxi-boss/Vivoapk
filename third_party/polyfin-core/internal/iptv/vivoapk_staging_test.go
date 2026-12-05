package iptv

import (
 "testing"
 "time"

 "github.com/moodiness/polyfin/internal/accounts"
 "github.com/moodiness/polyfin/internal/addons"
)

// Original catalog registration and deletion, not a mock importer. The
// native catalog exists while disabled and is only exposed when enabled.
func TestVivoAPKStagedNativeSource(t *testing.T){
 e:=newEnv(t)
 ctx:=t.Context()
 accounts.LowerPasswordCostForTests()
 user,_,err:=e.users.ProviderUser(ctx,accounts.ProviderIdentity{Issuer:accounts.MegaOTTIssuer,Subject:"fixture-rotation",Name:"fixture-rotation",ExactSubjectOnly:true},true)
 if err!=nil{t.Fatal(err)}
 scope:=addons.Personal(user.ID)
 _,oldAccount:=syntheticVOD(t,12,4)
 opts:=&OptionsPatch{LiveTv:new(true),Movies:new(true),Series:new(true)}
 old,err:=e.service.Add(ctx,scope,NewSource{Name:"Fixture",Account:oldAccount,Options:opts,InitiallyDisabled:true},false)
 if err!=nil||old.Enabled{t.Fatal("first catalog not staged")}
 if kept,err:=e.addons.InScope(ctx,scope,old.ID);err!=nil||kept.Enabled{t.Fatal("disabled state not committed")}
 if _,err=e.addons.SetEnabled(ctx,scope,old.ID,true);err!=nil{t.Fatal(err)}
 user,err=e.users.UpdateUser(ctx,user.ID,accounts.UserChanges{EndsAt:new(time.Now().Add(time.Hour))},nil)
 if err!=nil{t.Fatal(err)}
 user.LoginSource=old.ID
 token,_,err:=e.users.SignInBoundProviderDevice(ctx,user,accounts.DeviceInfo{DeviceID:"fixture-device",Client:"Jellyfin"})
 if err!=nil{t.Fatal(err)}
 if err=e.users.EndProviderSubscription(ctx,user.ID,accounts.MegaOTTIssuer,"fixture-rotation",time.Now().Add(-time.Second));err!=nil{t.Fatal(err)}
 if _,err=e.addons.SetEnabled(ctx,scope,old.ID,false);err!=nil{t.Fatal(err)}
 _,newAccount:=syntheticVOD(t,17,5)
 next,err:=e.service.Add(ctx,scope,NewSource{Name:"Fixture",Account:newAccount,Options:opts,InitiallyDisabled:true},false)
 if err!=nil||next.Enabled||next.ID==old.ID{t.Fatal("new native source not staged separately")}
 if all,err:=e.addons.Addons(ctx,scope);err!=nil||len(all)!=2{t.Fatal("old catalog deleted before validation")}
 if _,err=e.addons.Remove(ctx,scope,old.ID);err!=nil{t.Fatal(err)}
 if _,err=e.addons.SetEnabled(ctx,scope,next.ID,true);err!=nil{t.Fatal(err)}
 all,err:=e.addons.Addons(ctx,scope)
 if err!=nil||len(all)!=1||all[0].ID!=next.ID||!all[0].Enabled{t.Fatal("native cleanup or publication failed")}
 if _,_,err=e.users.DeviceByToken(ctx,token,"");err==nil{t.Fatal("old device token revived")}
}
