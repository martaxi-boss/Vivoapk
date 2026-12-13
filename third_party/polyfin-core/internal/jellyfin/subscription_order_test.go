package jellyfin

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/secrets"
	"github.com/moodiness/polyfin/internal/stremio/reachtest"
)

func TestVivoAPKCompactNameOrderMatchesNative(t *testing.T) {
	now:=time.Date(2026,1,1,0,0,0,0,time.UTC)
	pool:=[]library.Item{
		{ID:accounts.ID{1},Kind:library.KindMovie,Name:"Élan",Added:&now,ProductionYear:2000,CommunityRating:5},
		{ID:accounts.ID{2},Kind:library.KindMovie,Name:"elan",SortName:"ELAN",PremiereDate:&now,CommunityRating:5},
		{ID:accounts.ID{3},Kind:library.KindSeries,Name:"# A",Runtime:time.Hour,ProductionYear:2010},
		{ID:accounts.ID{4},Kind:library.KindMovie,Name:"漢字",Runtime:time.Minute,CommunityRating:8},
		{ID:accounts.ID{5},Kind:library.KindMovie,Name:"Élan",ProductionYear:2000},
	}
	keys:=make([]library.CommercialTitleOrder,len(pool))
	for i,p:=range pool { keys[i]=library.CommercialTitleOrder{ID:p.ID,Kind:p.Kind,Folded:library.NameKey(p),SortName:p.SortName,Added:p.Added,PremiereDate:p.PremiereDate,Year:p.ProductionYear,Rating:p.CommunityRating,Runtime:p.Runtime,Rank:int32(i)} }
	native:=sortedByName(pool,true)
	compact:=compactNameOrder(accounts.ID{},"",keys)
	for _,sort:=range []titleSort{{key:"SortName"},{key:"DateCreated"},{key:"PremiereDate"},{key:"ProductionYear",namesAgainst:true},{key:"CommunityRating"},{key:"Runtime"}} {
		for _,descending:=range []bool{false,true} {
			keep:=func(p library.Item)bool{return p.Kind==library.KindMovie}
			want,n:=native.sortedBy(sort).page(keep,1,3,descending)
			got,m:=compact.sortedBy(sort).compactPage(keep,1,3,descending)
			if n!=m||len(want)!=len(got){t.Fatalf("sort %s count differs",sort.key)}
			for i,p:=range want{if p.ID!=got[i].ID{t.Fatalf("sort %s identity differs",sort.key)}}
			if !slices.Equal(native.keptKeys(keep),compact.keptKeys(keep)){t.Fatal("letters differ")}
		}
	}
}

// A genuine sealed subscription, original HTTP routes, a list larger
// than StoredNamePool, late pages and source-bound records.
func TestVivoAPKCommercialCompleteOrder(t *testing.T) {
	const count=50007
	var user accounts.User
	var origin addons.Addon
	var network *reachtest.Network
	box,err:=secrets.New(bytes.Repeat([]byte{9},secrets.KeySize))
	if err!=nil{t.Fatal(err)}
	s:=newServerSealingAddons(t,10,"ffprobe-not-installed","ffmpeg-not-installed",nil,box,true,func(o *Options,_ *pgxpool.Pool){
		network=reachtest.New(o.Stremio)
		o.SubscriptionUser=func(u accounts.User)bool{return u.ProviderOnly&&u.ProviderIssuer==accounts.MegaOTTIssuer&&!u.Refused(time.Now())}
		o.SubscriptionLogin=func(_ context.Context,name,password string,_ accounts.DeviceInfo,_ string)(accounts.User,error){
			if name!="fixture"||password!="correct horse"{return accounts.User{},accounts.ErrInvalidCredentials}
			u:=user;u.LoginSource=origin.ID;return u,nil
		}
	})
	ctx:=t.Context()
	settings:=s.store.Settings();settings.PersonalAddons=true
	if _,err=s.store.UpdateSettings(ctx,settings);err!=nil{t.Fatal(err)}
	user,_,err=s.store.ProviderUser(ctx,accounts.ProviderIdentity{Issuer:accounts.MegaOTTIssuer,Subject:"fixture-complete-order",Name:"fixture-complete-order",ExactSubjectOnly:true},true)
	if err!=nil{t.Fatal(err)}
	user,err=s.store.UpdateUser(ctx,user.ID,accounts.UserChanges{PersonalAddons:new(true),UseSharedAddons:new(false),IsHidden:new(true),RemoteAccess:new(true),LiveTv:new(true),MaxPlaybacks:new(1),EndsAt:new(time.Now().Add(time.Hour))},nil)
	if err!=nil{t.Fatal(err)}
	movies:=make([]sortedMovie,count)
	for i:=range movies { movies[i]=sortedMovie{name:fmt.Sprintf("Fixture %06d",count-i),year:"2020",rating:"7"} }
	origin,err=s.iptv.Add(ctx,addons.Personal(user.ID),iptv.NewSource{Name:"Fixture",Account:iptv.Account{Kind:addons.KindXtream,Server:network.Public(t,sortingProvider(t,movies)),Username:"user",Password:"secret"},Options:&iptv.OptionsPatch{Movies:new(true),LiveTv:new(false),Series:new(false)},InitiallyDisabled:true,StableSubscription:true},true)
	if err!=nil{t.Fatal(err)}
	origin,err=s.addons.SetEnabled(ctx,addons.Personal(user.ID),origin.ID,true)
	if err!=nil{t.Fatal(err)}
	token:=s.signIn("fixture","phone")
	parent:=s.viewsByType(t,token)["movies"]
	if parent==""{t.Fatal("missing commercial movies view")}
	var before,after int
	var last, penultimate string
	if err:=s.pool.QueryRow(ctx,"SELECT count(*) FROM items").Scan(&before);err!=nil{t.Fatal(err)}
	for _,tc:=range []struct{order string;start,first int}{
		{"Ascending",0,1},{"Ascending",count-2,count-1},{"Descending",0,count},{"Descending",count-2,2},
	}{
		q:=url.Values{"ParentId":{parent},"IncludeItemTypes":{"Movie"},"Recursive":{"true"},"SortBy":{"SortName"},"SortOrder":{tc.order},"StartIndex":{strconv.Itoa(tc.start)},"Limit":{"2"}}
		var page QueryResult
		if code:=s.get(t,"/Items?"+q.Encode(),token,&page);code!=http.StatusOK||page.TotalRecordCount!=count||len(page.Items)!=2||page.Items[0].Name!=fmt.Sprintf("Fixture %06d",tc.first){
			t.Fatalf("complete ordered page %s %d: status=%d count=%d items=%d",tc.order,tc.start,code,page.TotalRecordCount,len(page.Items))
		}
		if page.Items[0].Id==page.Items[1].Id{t.Fatal("page collapsed native identities")}
		if tc.order == "Ascending" && tc.start == count-2 {
			penultimate, last = page.Items[0].Id, page.Items[1].Id
		}
	}
	// Exercise the exact original HTTP routes across the full compact order.
	// Both marked titles are beyond the old 2,000-title state scan.
	if last == "" || penultimate == "" { t.Fatal("missing marked identities") }
	post := func(path string) {
		t.Helper()
		if code, answer := s.call(http.MethodPost, path, app("phone", token), nil); code >= 300 {
			t.Fatalf("mark %s: %d %s", path, code, answer)
		}
	}
	post("/UserPlayedItems/"+penultimate+"?datePlayed=2025-01-01T10:00:00Z")
	post("/UserPlayedItems/"+last+"?datePlayed=2025-01-02T10:00:00Z")
	post("/UserFavoriteItems/"+last)
	check := func(filter, value, sortBy, sortOrder string, start, total int, want ...int) {
		t.Helper()
		q := url.Values{"ParentId": {parent}, "IncludeItemTypes": {"Movie"}, "Recursive": {"true"},
			"SortBy": {sortBy}, "SortOrder": {sortOrder}, "StartIndex": {strconv.Itoa(start)}, "Limit": {"2"}}
		if filter != "" { q.Set(filter, value) }
		var page QueryResult
		if status := s.get(t, "/Items?"+q.Encode(), token, &page); status != http.StatusOK || page.TotalRecordCount != total ||
			page.StartIndex != start || len(page.Items) != len(want) {
			t.Fatalf("state page %v: status=%d count=%d start=%d items=%d; want count=%d items=%d",
				q, status, page.TotalRecordCount, page.StartIndex, len(page.Items), total, len(want))
		}
		for i, n := range want {
			if got := page.Items[i].Name; got != fmt.Sprintf("Fixture %06d", n) {
				t.Fatalf("state page %v item %d: %s, want %d", q, i, got, n)
			}
		}
	}
	check("Filters", "IsUnplayed", "SortName", "Ascending", count-4, count-2, count-3, count-2)
	check("IsPlayed", "false", "SortName", "Ascending", count-2, count-2)
	check("Filters", "IsPlayed", "SortName", "Descending", 0, 2, count, count-1)
	check("IsFavorite", "true", "SortName", "Ascending", 0, 1, count)
	check("IsFavorite", "false", "SortName", "Ascending", count-3, count-1, count-2, count-1)
	check("", "", "DatePlayed,SortName", "Descending,Ascending", 0, count, count, count-1)
	check("", "", "DatePlayed,SortName", "Descending,Ascending", 2, count, 1, 2)
	post("/Polyfin/UserItems/"+penultimate+"/Hidden")
	check("Filters", "IsPlayed", "SortName", "Ascending", 0, 1, count)
	check("Filters", "IsUnplayed", "SortName", "Ascending", count-4, count-2, count-3, count-2)
	if err:=s.pool.QueryRow(ctx,"SELECT count(*) FROM items").Scan(&after);err!=nil{t.Fatal(err)}
	if after-before>100{t.Fatalf("sorting materialized %d full records instead of requested pages",after-before)}
	t.Logf("COMMERCIAL_COMPLETE_ORDER=PASS titles=%d new_records=%d",count,after-before)
}
