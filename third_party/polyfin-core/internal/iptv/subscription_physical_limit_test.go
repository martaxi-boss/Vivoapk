package iptv

import (
	"errors"
	"testing"

	"github.com/moodiness/polyfin/internal/addons"
)

func TestSubscriptionPhysicalLimitNativePostgres(t *testing.T){
	e,_,a,u,_,_:=newPrivateCatalogueFixture(t,12,4,50,5)
	ctx:=t.Context()
	scope:=addons.Personal(u.ID)
	account,err:=e.service.NativeAccount(ctx,scope,a.ID)
	if err!=nil{t.Fatal(err)}
	// A second assigned origin is staged without network traffic. Its lower
	// positive max_connections must cap the same owner's original origin.
	account.Password="different-fixture-secret"
	second,err:=e.service.Add(ctx,scope,NewSource{Name:"Smart fixture",Account:account,Options:&OptionsPatch{LiveTv:new(true),Movies:new(true),Series:new(true)},InitiallyDisabled:true,DeferredImport:true,StableSubscription:true},true)
	if err!=nil{t.Fatal(err)}
	if _,err=e.addons.SetEnabled(ctx,scope,second.ID,true);err!=nil{t.Fatal(err)}
	if _,err=e.service.db.Exec(ctx,"UPDATE users SET max_playbacks=3 WHERE id=$1",u.ID);err!=nil{t.Fatal(err)}
	if _,err=e.service.db.Exec(ctx,"UPDATE iptv_sources SET max_connections=CASE WHEN addon_id=$1 THEN 3 ELSE 1 END WHERE addon_id IN ($1,$2)",a.ID,second.ID);err!=nil{t.Fatal(err)}
	for _,id:=range []addons.Addon{a,second}{
		limit,err:=e.service.Connections(ctx,id.ID)
		if err!=nil||limit.Connections!=1||limit.Subscription!=u.ID||limit.ExpiresAt==nil{t.Fatal("shared physical limit incorrect",err)}
	}
	if _,err=e.addons.SetEnabled(ctx,scope,second.ID,false);err!=nil{t.Fatal(err)}
	if _,err=e.addons.Remove(ctx,scope,second.ID);err!=nil{t.Fatal(err)}
	if _,err=e.service.Connections(ctx,second.ID);!errors.Is(err,ErrLoginRefused){t.Fatal("removed commercial UUID not refused",err)}
	limit,err:=e.service.Connections(ctx,a.ID)
	if err!=nil||limit.Connections!=3{t.Fatal("removed origin still constrains active origin",err)}
}
