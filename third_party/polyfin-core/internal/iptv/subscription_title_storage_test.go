package iptv

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
)

type variantOpeners map[string]privateFixtureOpener

func(o variantOpeners)OpenSource(ctx context.Context,method,address string,headers http.Header,confined bool)(*http.Response,error){
	u,err:=url.Parse(address)
	if err!=nil{return nil,err}
	f,ok:=o[u.Host]
	if !ok{return nil,fmt.Errorf("unknown synthetic origin")}
	return f.OpenSource(ctx,method,address,headers,confined)
}

type variantFixture struct{
	data atomic.Pointer[syntheticServer]
	server *httptest.Server
}

func(f *variantFixture)set(data *synthetic){
	f.data.Store(&syntheticServer{data:data,requests:map[string]int{}})
}

func matchingVariant(t *testing.T,e env,data *synthetic,a addons.Addon,user accounts.User)(addons.Addon,*variantFixture){
	t.Helper()
	ctx:=t.Context()
	f:=new(variantFixture)
	f.set(data)
	f.server=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){f.data.Load().serve(w,r)}))
	t.Cleanup(f.server.Close)
	u,err:=url.Parse(f.server.URL)
	if err!=nil{t.Fatal(err)}
	client:=f.server.Client()
	client.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
	first,ok:=e.service.client.(privateFixtureOpener)
	if !ok{t.Fatal("first fixture opener missing")}
	e.service.client=variantOpeners{first.host:first,u.Host:{host:u.Host,client:client}}
	account,err:=e.service.NativeAccount(ctx,addons.Personal(user.ID),a.ID)
	if err!=nil{t.Fatal(err)}
	account.Server=f.server.URL
	other:=addFixtureVariant(t,e,account,user)
	if other.ID==a.ID{t.Fatal("logical origins must remain distinct")}
	return other,f
}

func addFixtureVariant(t *testing.T,e env,account Account,user accounts.User)addons.Addon{
	t.Helper()
	ctx:=t.Context()
	scope:=addons.Personal(user.ID)
	a,err:=e.service.Add(ctx,scope,NewSource{Name:"Fixture equivalent",Account:account,Options:&OptionsPatch{LiveTv:new(true),Movies:new(true),Series:new(true)},InitiallyDisabled:true,DeferredImport:true,StableSubscription:true},true)
	if err!=nil||a.Enabled{t.Fatal("variant staging failed",err)}
	a,err=e.addons.SetEnabled(ctx,scope,a.ID,true)
	if err!=nil{t.Fatal(err)}
	if err=e.service.RefreshPending(ctx);err!=nil{t.Fatal(err)}
	return a
}

func assertTitleStorage(t *testing.T,e env,owner accounts.ID,sets,refs,physical,logical int){
	t.Helper()
	ctx:=t.Context()
	var a,b,c,d int
	err:=e.service.db.QueryRow(ctx,`SELECT
		(SELECT count(*) FROM vivoapk_title_sets WHERE owner_id=$1),
		(SELECT count(*) FROM vivoapk_title_refs WHERE owner_id=$1),
		(SELECT count(*) FROM vivoapk_title_rows r JOIN vivoapk_title_sets s ON s.id=r.addon_id WHERE s.owner_id=$1),
		(SELECT count(*) FROM vivoapk_iptv_titles t JOIN addons a ON a.id=t.addon_id WHERE a.owner_id=$1)`,owner).Scan(&a,&b,&c,&d)
	if err!=nil||a!=sets||b!=refs||c!=physical||d!=logical{
		t.Fatalf("title storage sets=%d refs=%d physical=%d logical=%d, wanted %d/%d/%d/%d, err=%v",a,b,c,d,sets,refs,physical,logical,err)
	}
}

func assertVariantMovie(t *testing.T,e env,a addons.Addon,owner accounts.ID,term string){
	t.Helper()
	ctx:=t.Context()
	account,err:=e.service.NativeAccount(ctx,addons.Personal(owner),a.ID)
	if err!=nil{t.Fatal(err)}
	page,total,err:=e.service.CatalogWindow(ctx,a.ID,typeMovie,"movies","",term,0,10)
	if err!=nil||total!=1||len(page)!=1{t.Fatal("logical native title missing",total,err)}
	streams,err:=e.service.Streams(ctx,a.ID,page[0].ID)
	if err!=nil||len(streams)!=1||!strings.HasPrefix(streams[0].URL,account.Server+"/movie/user/secret/"){
		t.Fatal("shared title played through another origin",err)
	}
}

func removeFixtureVariant(t *testing.T,e env,a addons.Addon,owner accounts.ID){
	t.Helper()
	scope:=addons.Personal(owner)
	if _,err:=e.addons.SetEnabled(t.Context(),scope,a.ID,false);err!=nil{t.Fatal(err)}
	if _,err:=e.addons.Remove(t.Context(),scope,a.ID);err!=nil{t.Fatal(err)}
}

func TestVivoAPKIdenticalVODStorage(t *testing.T){
	e,data,a,user,_,_:=newPrivateCatalogueFixture(t,12,4,50,5)
	ctx:=t.Context()
	if err:=e.service.RefreshPending(ctx);err!=nil{t.Fatal(err)}
	assertTitleStorage(t,e,user.ID,2,2,16,16)
	b,f:=matchingVariant(t,e,data,a,user)
	assertTitleStorage(t,e,user.ID,2,4,16,32)
	assertVariantMovie(t,e,a,user.ID,"Unique Movie Needle")
	assertVariantMovie(t,e,b,user.ID,"Unique Movie Needle")
	changed:=*data
	changed.movies=slices.Clone(data.movies)
	changed.movies[len(changed.movies)-1].Name="VivoFixture Changed Variant Needle"
	f.set(&changed)
	if err:=e.service.Refresh(ctx,addons.Personal(user.ID),b.ID,true);err!=nil{t.Fatal(err)}
	assertTitleStorage(t,e,user.ID,3,4,28,32)
	assertVariantMovie(t,e,a,user.ID,"Unique Movie Needle")
	assertVariantMovie(t,e,b,user.ID,"Changed Variant Needle")
	f.set(data)
	if err:=e.service.Refresh(ctx,addons.Personal(user.ID),b.ID,true);err!=nil{t.Fatal(err)}
	assertTitleStorage(t,e,user.ID,2,4,16,32)
	other,_,err:=e.users.ProviderUser(ctx,accounts.ProviderIdentity{Issuer:accounts.MegaOTTIssuer,Subject:"fixture-second-owner",Name:"fixture-second-owner",ExactSubjectOnly:true},true)
	if err!=nil{t.Fatal(err)}
	other,err=e.users.UpdateUser(ctx,other.ID,accounts.UserChanges{EndsAt:new(time.Now().Add(time.Hour)),MaxPlaybacks:new(1)},nil)
	if err!=nil{t.Fatal(err)}
	account,err:=e.service.NativeAccount(ctx,addons.Personal(user.ID),b.ID)
	if err!=nil{t.Fatal(err)}
	c:=addFixtureVariant(t,e,account,other)
	assertTitleStorage(t,e,other.ID,2,2,16,16)
	assertTitleStorage(t,e,user.ID,2,4,16,32)
	removeFixtureVariant(t,e,a,user.ID)
	assertTitleStorage(t,e,user.ID,2,2,16,16)
	assertVariantMovie(t,e,b,user.ID,"Unique Movie Needle")
	removeFixtureVariant(t,e,b,user.ID)
	assertTitleStorage(t,e,user.ID,0,0,0,0)
	assertTitleStorage(t,e,other.ID,2,2,16,16)
	removeFixtureVariant(t,e,c,other.ID)
	assertTitleStorage(t,e,other.ID,0,0,0,0)
	t.Log("IDENTICAL_VOD_SAME_OWNER=PASS; DIVERGENCE_AND_COLLECTION=PASS; CROSS_OWNER_ISOLATION=PASS")
}

func assertScaleMatchingVariant(t *testing.T,e env,data *synthetic,a addons.Addon,user accounts.User,titles int){
	t.Helper()
	ctx:=t.Context()
	var before,after,bytesDB int64
	if err:=e.service.db.QueryRow(ctx,"SELECT pg_total_relation_size('vivoapk_title_rows')").Scan(&before);err!=nil{t.Fatal(err)}
	b,_:=matchingVariant(t,e,data,a,user)
	assertTitleStorage(t,e,user.ID,2,4,titles,2*titles)
	if err:=e.service.db.QueryRow(ctx,"SELECT pg_total_relation_size('vivoapk_title_rows'),pg_database_size(current_database())").Scan(&after,&bytesDB);err!=nil{t.Fatal(err)}
	t.Logf("SCALE_SHARED_CATALOG logical_titles=%d physical_titles=%d title_bytes_before=%d title_bytes_after=%d database_bytes=%d",2*titles,titles,before,after,bytesDB)
	removeFixtureVariant(t,e,b,user.ID)
	assertTitleStorage(t,e,user.ID,2,2,titles,titles)
}
