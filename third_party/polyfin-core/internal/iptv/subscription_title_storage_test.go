package iptv

import (
	"context"
	"crypto/sha256"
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
	"github.com/moodiness/polyfin/internal/userdata"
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
	live:=len(data.streams)
	assertLiveStorage(t,e,user.ID,1,1,live,live)
	b,f:=matchingVariant(t,e,data,a,user)
	assertTitleStorage(t,e,user.ID,2,4,16,32)
	assertLiveStorage(t,e,user.ID,1,2,live,2*live)
	assertVariantLive(t,e,a,user.ID)
	assertVariantLive(t,e,b,user.ID)
	assertVariantMovie(t,e,a,user.ID,"Unique Movie Needle")
	assertVariantMovie(t,e,b,user.ID,"Unique Movie Needle")
	changed:=*data
	changed.movies=slices.Clone(data.movies)
	changed.movies[len(changed.movies)-1].Name="VivoFixture Changed Variant Needle"
	changed.streams=slices.Clone(data.streams)
	changed.streams[len(changed.streams)-1].Name="VivoFixture Changed Live Channel"
	f.set(&changed)
	if err:=e.service.Refresh(ctx,addons.Personal(user.ID),b.ID,true);err!=nil{t.Fatal(err)}
	assertTitleStorage(t,e,user.ID,3,4,28,32)
	assertLiveStorage(t,e,user.ID,2,2,2*live,2*live)
	assertVariantMovie(t,e,a,user.ID,"Unique Movie Needle")
	assertVariantMovie(t,e,b,user.ID,"Changed Variant Needle")
	f.set(data)
	if err:=e.service.Refresh(ctx,addons.Personal(user.ID),b.ID,true);err!=nil{t.Fatal(err)}
	assertTitleStorage(t,e,user.ID,2,4,16,32)
	assertLiveStorage(t,e,user.ID,1,2,live,2*live)
	other,_,err:=e.users.ProviderUser(ctx,accounts.ProviderIdentity{Issuer:accounts.MegaOTTIssuer,Subject:"fixture-second-owner",Name:"fixture-second-owner",ExactSubjectOnly:true},true)
	if err!=nil{t.Fatal(err)}
	other,err=e.users.UpdateUser(ctx,other.ID,accounts.UserChanges{EndsAt:new(time.Now().Add(time.Hour)),MaxPlaybacks:new(1)},nil)
	if err!=nil{t.Fatal(err)}
	account,err:=e.service.NativeAccount(ctx,addons.Personal(user.ID),b.ID)
	if err!=nil{t.Fatal(err)}
	c:=addFixtureVariant(t,e,account,other)
	assertTitleStorage(t,e,other.ID,2,2,16,16)
	assertTitleStorage(t,e,user.ID,2,4,16,32)
	assertLiveStorage(t,e,other.ID,1,1,live,live)
	assertLiveStorage(t,e,user.ID,1,2,live,2*live)
	removeFixtureVariant(t,e,a,user.ID)
	assertTitleStorage(t,e,user.ID,2,2,16,16)
	assertLiveStorage(t,e,user.ID,1,1,live,live)
	assertVariantLive(t,e,b,user.ID)
	assertVariantMovie(t,e,b,user.ID,"Unique Movie Needle")
	removeFixtureVariant(t,e,b,user.ID)
	assertTitleStorage(t,e,user.ID,0,0,0,0)
	assertLiveStorage(t,e,user.ID,0,0,0,0)
	assertTitleStorage(t,e,other.ID,2,2,16,16)
	assertLiveStorage(t,e,other.ID,1,1,live,live)
	removeFixtureVariant(t,e,c,other.ID)
	assertTitleStorage(t,e,other.ID,0,0,0,0)
	assertLiveStorage(t,e,other.ID,0,0,0,0)
	t.Log("IDENTICAL_LIVE_SAME_OWNER=PASS; LIVE_ORIGIN_ROUTES=PASS; LIVE_COLLECTION=PASS")
	t.Log("IDENTICAL_VOD_SAME_OWNER=PASS; DIVERGENCE_AND_COLLECTION=PASS; CROSS_OWNER_ISOLATION=PASS")
}

func assertScaleMatchingVariant(t *testing.T,e env,data *synthetic,a addons.Addon,user accounts.User,titles int){
	t.Helper()
	ctx:=t.Context()
	var before,after,bytesDB int64
	if err:=e.service.db.QueryRow(ctx,"SELECT pg_total_relation_size('vivoapk_title_rows')").Scan(&before);err!=nil{t.Fatal(err)}
	b,_:=matchingVariant(t,e,data,a,user)
	assertTitleStorage(t,e,user.ID,2,4,titles,2*titles)
	live:=len(data.streams)
	assertLiveStorage(t,e,user.ID,1,2,live,2*live)
	var metadataBytes,routeBytes int64
	if err:=e.service.db.QueryRow(ctx,"SELECT pg_total_relation_size('vivoapk_live_rows'),pg_total_relation_size('vivoapk_live_routes')").Scan(&metadataBytes,&routeBytes);err!=nil{t.Fatal(err)}
	t.Logf("SCALE_SHARED_LIVE logical_entries=%d physical_metadata=%d sealed_routes=%d metadata_bytes=%d route_bytes=%d",2*live,live,2*live,metadataBytes,routeBytes)
	if err:=e.service.db.QueryRow(ctx,"SELECT pg_total_relation_size('vivoapk_title_rows'),pg_database_size(current_database())").Scan(&after,&bytesDB);err!=nil{t.Fatal(err)}
	t.Logf("SCALE_SHARED_CATALOG logical_titles=%d physical_titles=%d title_bytes_before=%d title_bytes_after=%d database_bytes=%d",2*titles,titles,before,after,bytesDB)
	removeFixtureVariant(t,e,b,user.ID)
	assertTitleStorage(t,e,user.ID,2,2,titles,titles)
}


// Count physical metadata separately from origin-specific, sealed URLs.
// The original per-origin lineup/health state is intentionally retained.
func assertLiveStorage(t *testing.T,e env,owner accounts.ID,sets,refs,physical,logical int){
	t.Helper()
	var a,b,c,d,urls int
	err:=e.service.db.QueryRow(t.Context(),`SELECT
		(SELECT count(*) FROM vivoapk_aux_sets WHERE owner_id=$1 AND kind='live'),
		(SELECT count(*) FROM vivoapk_live_refs WHERE owner_id=$1),
		(SELECT count(*) FROM vivoapk_live_rows r JOIN vivoapk_aux_sets s ON s.id=r.addon_id WHERE s.owner_id=$1),
		(SELECT count(*) FROM vivoapk_iptv_entries t JOIN addons a ON a.id=t.addon_id WHERE a.owner_id=$1),
		(SELECT count(*) FROM vivoapk_live_routes r JOIN vivoapk_live_refs f ON f.addon_id=r.addon_id WHERE f.owner_id=$1)`,owner).Scan(&a,&b,&c,&d,&urls)
	if err!=nil||a!=sets||b!=refs||c!=physical||d!=logical||urls!=logical{
		t.Fatalf("live storage sets=%d refs=%d physical=%d logical=%d routes=%d, wanted %d/%d/%d/%d, err=%v",a,b,c,d,urls,sets,refs,physical,logical,err)
	}
}

func assertVariantLive(t *testing.T,e env,a addons.Addon,owner accounts.ID){
	t.Helper()
	ctx:=t.Context()
	account,err:=e.service.NativeAccount(ctx,addons.Personal(owner),a.ID)
	if err!=nil{t.Fatal(err)}
	channels,err:=e.service.Channels(ctx,a.ID)
	if err!=nil||len(channels)==0{t.Fatal("shared live list missing",err)}
	streams,err:=e.service.Streams(ctx,a.ID,channels[0].ID)
	if err!=nil||len(streams)==0||!strings.HasPrefix(streams[0].URL,account.Server+"/live/user/secret/"){
		t.Fatal("live metadata used another origin's address",err)
	}
	if err=e.service.ReportStream(ctx,a.ID,channels[0].ID,streams[0].URL,"");err!=nil{t.Fatal(err)}
	var healthy int
	if err=e.service.db.QueryRow(ctx,"SELECT count(*) FROM iptv_streams WHERE addon_id=$1 AND ok_at IS NOT NULL",a.ID).Scan(&healthy);err!=nil||healthy==0{
		t.Fatal("per-origin health did not record",err)
	}
}

func TestVivoAPKPersonalProjectionAndReadiness(t *testing.T){
	e,data,a,user,_,_:=newPrivateCatalogueFixture(t,12,4,50,5)
	ctx:=t.Context()
	if ready,_,err:=e.service.SubscriptionCatalogueReady(ctx,user,a.ID);err!=nil||ready{
		t.Fatal("first catalogue reported ready before import",ready,err)
	}
	if err:=e.service.RefreshPending(ctx);err!=nil{t.Fatal(err)}
	if ready,_,err:=e.service.SubscriptionCatalogueReady(ctx,user,a.ID);err!=nil||!ready{
		t.Fatal("committed catalogue not ready",ready,err)
	}
	stale:=user
	stale.SubscriptionEpoch++
	if _,_,err:=e.service.SubscriptionCatalogueReady(ctx,stale,a.ID);err==nil{
		t.Fatal("old authorization accepted by readiness")
	}
	b,f:=matchingVariant(t,e,data,a,user)
	item:=func(source accounts.ID)accounts.ID{
		key:="movie|"+titleID(source,typeMovie,fmt.Sprint(data.movies[0].ID))
		sum:=sha256.Sum256([]byte("polyfin:item:"+key))
		var id accounts.ID
		copy(id[:],sum[:16])
		if _,err:=e.service.db.Exec(ctx,"INSERT INTO items(id,key,kind,data) VALUES($1,$2,'movie','{\"kind\":\"movie\"}')",id,key);err!=nil{t.Fatal(err)}
		return id
	}
	x,y:=item(a.ID),item(b.ID)
	if x==y{t.Fatal("different media identities collapsed")}
	store:=userdata.New(e.service.db)
	ca:=accounts.WithSubscriptionSource(ctx,user.ID,a.ID)
	cb:=accounts.WithSubscriptionSource(ctx,user.ID,b.ID)
	if _,err:=store.Change(ca,user.ID,[]userdata.Item{{ID:x}},func(d *userdata.Data){
		d.Favorite=true
		d.Position=20*time.Minute
		d.Runtime=90*time.Minute
	});err!=nil{t.Fatal(err)}
	got,err:=store.Get(cb,user.ID,[]accounts.ID{y})
	if err!=nil||!got[y].Favorite||got[y].Position!=20*time.Minute{t.Fatal("equal origins did not share state",got,err)}
	ids, err := store.ResumeIDs(cb, user.ID, false)
	if err != nil || !slices.Contains(ids, y) {
		t.Fatal("resume lost the equivalent device's movie", ids, err)
	}
	if _,err:=store.Change(cb,user.ID,[]userdata.Item{{ID:y}},func(d *userdata.Data){
		d.Favorite=false
		d.Position=0
	});err!=nil{t.Fatal(err)}
	got,err=store.Get(ca,user.ID,[]accounts.ID{x})
	if err!=nil||got[x].Favorite||got[x].Position!=0{t.Fatal("explicit clear lost to older peer",got,err)}
	ids, err = store.ResumeIDs(ca, user.ID, true)
	if err != nil || slices.Contains(ids, x) || slices.Contains(ids, y) {
		t.Fatal("cleared position returned in resume", ids, err)
	}
	changed:=*data
	changed.movies=slices.Clone(data.movies)
	changed.movies[len(changed.movies)-1].Name="Different authorized catalogue"
	f.set(&changed)
	if err:=e.service.Refresh(ctx,addons.Personal(user.ID),b.ID,true);err!=nil{t.Fatal(err)}
	got,err=store.Get(ca,user.ID,[]accounts.ID{x})
	if err!=nil||!got[x].Favorite||got[x].Position!=20*time.Minute{t.Fatal("divergent catalogues still project personal state",got,err)}
	ids, err = store.ResumeIDs(ca, user.ID, false)
	if err != nil || !slices.Contains(ids, x) || slices.Contains(ids, y) {
		t.Fatal("diverged histories were merged", ids, err)
	}
	var options []string
	if err:=e.service.db.QueryRow(ctx,"SELECT reloptions FROM pg_class WHERE oid='vivoapk_title_rows'::regclass").Scan(&options);err!=nil||!slices.Contains(options,"autovacuum_vacuum_scale_factor=0.05"){
		t.Fatal("snapshot local maintenance missing",options,err)
	}
}
