package iptv

import (
	"fmt"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
)

// Read PostgreSQL tuple transaction IDs, not just row counts: a refresh
// that UPDATEs unchanged values must fail even when the catalogue looks
// identical. Only test fixtures, no provider credentials or real media.
func lineupTupleVersions(t *testing.T, e env, source accounts.ID) map[string]string {
	t.Helper()
	got := map[string]string{}
	for _, table := range []struct{ name, key string }{
		{"iptv_categories", "key"},
		{"iptv_lineup", "id"},
		{"iptv_streams", "key"},
	} {
		var n int
		var rows string
		q := fmt.Sprintf("SELECT count(*), coalesce(jsonb_object_agg(%s,xmin::text),'{}'::jsonb)::text FROM %s WHERE addon_id=$1",table.key,table.name)
		if err:=e.service.db.QueryRow(t.Context(),q,source).Scan(&n,&rows);err!=nil||n==0{
			t.Fatalf("fixture %s: rows=%d err=%v",table.name,n,err)
		}
		got[table.name]=rows
	}
	return got
}

func assertLineupTuplesUnchanged(t *testing.T,e env,source accounts.ID,before map[string]string){
	t.Helper()
	after:=lineupTupleVersions(t,e,source)
	for table,version:=range before{
		if after[table]!=version{t.Errorf("%s rewrote unchanged tuples",table)}
	}
}

func TestVivoAPKUnchangedLineupWritesNothing(t *testing.T){
	t.Parallel()
	e:=newEnv(t)
	ctx,scope:=t.Context(),addons.Shared()
	first:=entry("News","Alpha","1.ts",`tvg-logo="https://logos.example/alpha.png"`)
	second:=entry("News","Bravo","2.ts")
	body:="#EXTM3U\n"+first+second
	list:=newPlaylistServer(t,body)
	source:=must(e.service.Add(ctx,scope,NewSource{Name:"Fixture",Account:Account{Kind:addons.KindM3U,URL:list.url}},false)).ID
	alpha:=byName(e.lineup(source),"Alpha")
	if alpha.ID==(accounts.ID{}){t.Fatal("missing fixture channel")}
	must(e.service.UpdateChannel(ctx,scope,source,alpha.ID,ChannelChanges{Name:&Nullable[string]{Value:new("Alpha custom")},Enabled:new(false)}))
	before:=lineupTupleVersions(t,e,source)
	if err:=e.service.Refresh(ctx,scope,source,false);err!=nil{t.Fatal(err)}
	assertLineupTuplesUnchanged(t,e,source,before)
	// Change the provider's logo without changing its identity or the
	// administrator's override. A subsequent refresh must settle again.
	changed:=entry("News","Alpha","1.ts",`tvg-logo="https://logos.example/new.png"`)
	list.set("#EXTM3U\n"+changed+second,0)
	if err:=e.service.Refresh(ctx,scope,source,false);err!=nil{t.Fatal(err)}
	var logo string
	var enabled bool
	if err:=e.service.db.QueryRow(ctx,"SELECT provider_logo,enabled FROM iptv_lineup WHERE addon_id=$1 AND item_id=$2",source,alpha.ID).Scan(&logo,&enabled);err!=nil||logo!="https://logos.example/new.png"||enabled{
		t.Fatalf("changed provider row or override not retained: %v",err)
	}
	after:=lineupTupleVersions(t,e,source)
	if after["iptv_lineup"]==before["iptv_lineup"]{t.Fatal("changed channel was not written")}
	for _,table:=range []string{"iptv_categories","iptv_streams"}{if after[table]!=before[table]{t.Errorf("unrelated %s rewritten",table)}}
	if err:=e.service.Refresh(ctx,scope,source,false);err!=nil{t.Fatal(err)}
	assertLineupTuplesUnchanged(t,e,source,after)
}

func TestVivoAPKUnchangedSealedLineupWritesNothing(t *testing.T){
	e,data,a,user,_,_:=newPrivateCatalogueFixture(t,12,4,50,5)
	ctx:=t.Context()
	data.streams[0].Logo="https://logos.example/private/fixture.png"
	if err:=e.service.RefreshPending(ctx);err!=nil{t.Fatal(err)}
	before:=lineupTupleVersions(t,e,a.ID)
	if err:=e.service.Refresh(ctx,addons.Personal(user.ID),a.ID,true);err!=nil{t.Fatal(err)}
	assertLineupTuplesUnchanged(t,e,a.ID,before)
	assertTitleStorage(t,e,user.ID,2,2,16,16)
	assertLiveStorage(t,e,user.ID,1,1,len(data.streams),len(data.streams))
	assertVariantLive(t,e,a,user.ID)
}
