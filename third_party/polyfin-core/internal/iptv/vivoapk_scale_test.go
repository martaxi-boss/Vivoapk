package iptv

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/secrets"
	"github.com/moodiness/polyfin/internal/stremio"
)

// Only test code can replace the opener. This fixture accepts precisely its
// local synthetic provider and requires the native confined flag on every call.
// The production constructor still uses the original confined stremio client.
type privateFixtureOpener struct {
	host string
	client *http.Client
}
func (f privateFixtureOpener) OpenSource(ctx context.Context, method, address string, headers http.Header, confined bool) (*http.Response,error) {
	u,err:=url.Parse(address)
	if err!=nil || !confined || method!=http.MethodGet || u.Scheme!="http" || u.Host!=f.host || u.User!=nil || u.Path!="/player_api.php" {
		return nil,fmt.Errorf("unexpected private fixture request")
	}
	req,err:=http.NewRequestWithContext(ctx,method,address,nil)
	if err!=nil{return nil,err}
	req.Header=headers.Clone()
	return f.client.Do(req)
}

func TestVivoAPKPrivateCatalogue(t *testing.T) {
	testPrivateCatalogue(t,12,4,50,5)
}

// Match the observed bridge cardinality through the native private,
// deferred registration and publication path, not a shared synchronous source.
func TestVivoAPKRealScaleCatalog(t *testing.T){
	if os.Getenv("VIVOAPK_SCALE_TEST")!="1"{t.Skip("explicit scale gate")}
	testPrivateCatalogue(t,163466,65713,7611,58)
}

func newPrivateCatalogueFixture(t *testing.T, movieCount, seriesCount, channelCount, groups int) (env, *synthetic, addons.Addon, accounts.User, string, time.Time) {
	t.Helper()
	accounts.LowerPasswordCostForTests()
	e:=newEnv(t)
	ctx:=t.Context()
	box,err:=secrets.New(bytes.Repeat([]byte{7},secrets.KeySize))
	if err!=nil{t.Fatal(err)}
	e.addons=addons.New(e.service.db,stremio.NewClient("test"),addons.Sealing(box))
	e.service.addons=e.addons
	data:=newSynthetic(channelCount,groups).withVOD(movieCount,seriesCount)
	// Distinct names provide exact search assertions without relying on
	// ordering or on a trigram extension.
	data.movies[len(data.movies)-1].Name = "VivoFixture Unique Movie Needle"
	data.series[len(data.series)-1].Name = "VivoFixture Unique Series Needle"
	server:=newSyntheticServer(data,nil)
	server.Start()
	t.Cleanup(server.Close)
	u,err:=url.Parse(server.URL)
	if err!=nil{t.Fatal(err)}
	client:=server.Client()
	client.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
	e.service.client=privateFixtureOpener{host:u.Host,client:client}
	user,_,err:=e.users.ProviderUser(ctx,accounts.ProviderIdentity{Issuer:accounts.MegaOTTIssuer,Subject:"fixture-private-scale",Name:"fixture-private-scale",ExactSubjectOnly:true},true)
	if err!=nil{t.Fatal(err)}
	user,err=e.users.UpdateUser(ctx,user.ID,accounts.UserChanges{EndsAt:new(time.Now().Add(time.Hour)),MaxPlaybacks:new(1)},nil)
	if err!=nil{t.Fatal(err)}
	scope:=addons.Personal(user.ID)
	start:=time.Now()
	a,err:=e.service.Add(ctx,scope,NewSource{Name:"Fixture scale",Account:Account{Kind:addons.KindXtream,Server:server.URL,Username:"user",Password:"secret"},Options:&OptionsPatch{LiveTv:new(true),Movies:new(true),Series:new(true)},InitiallyDisabled:true,DeferredImport:true,StableSubscription:true},true)
	if err!=nil||a.Enabled{t.Fatal("private deferred registration failed",err)}
	var fetched *time.Time
	if err=e.service.db.QueryRow(ctx,"SELECT fetched_at FROM iptv_sources WHERE addon_id=$1",a.ID).Scan(&fetched);err!=nil||fetched!=nil{t.Fatal("catalogue marked complete prematurely",err)}
	if _,err=e.addons.SetEnabled(ctx,scope,a.ID,true);err!=nil{t.Fatal(err)}
	user.LoginSource=a.ID
	token, _, err := e.users.SignInBoundProviderDevice(ctx, user, accounts.DeviceInfo{DeviceID:"fixture-device",Client:"Jellyfin"})
	if err != nil { t.Fatal(err) }
	return e, data, a, user, token, start
}

func testPrivateCatalogue(t *testing.T,movieCount,seriesCount,channelCount,groups int) {
	t.Helper()
	e, data, a, user, token, start := newPrivateCatalogueFixture(t,movieCount,seriesCount,channelCount,groups)
	ctx := t.Context()
	var err error
	if err=e.service.RefreshPending(ctx);err!=nil{t.Fatal(err)}
	var movies,series,live int
	if err=e.service.db.QueryRow(ctx,"SELECT count(*) FILTER(WHERE type='movie'),count(*) FILTER(WHERE type='series') FROM vivoapk_iptv_titles WHERE addon_id=$1",a.ID).Scan(&movies,&series);err!=nil{t.Fatal(err)}
	if err=e.service.db.QueryRow(ctx,"SELECT count(*) FROM vivoapk_iptv_entries WHERE addon_id=$1",a.ID).Scan(&live);err!=nil{t.Fatal(err)}
	if movies!=movieCount||series!=seriesCount||live!=len(data.streams){t.Fatalf("catalog count mismatch: %d %d %d",movies,series,live)}
	rows,err:=e.service.db.Query(ctx,"SELECT url FROM vivoapk_iptv_entries WHERE addon_id=$1",a.ID)
	if err!=nil{t.Fatal(err)}
	for rows.Next(){
		var stored string
		if err=rows.Scan(&stored);err!=nil{rows.Close();t.Fatal(err)}
		if !secrets.Sealed(stored)||strings.Contains(stored,"/live/user/secret/"){rows.Close();t.Fatal("unsealed Xtream stream address")}
	}
	rows.Close()
	if err=rows.Err();err!=nil{t.Fatal(err)}
	channels,err:=e.service.Channels(ctx,a.ID)
	if err!=nil||len(channels)==0{t.Fatal("published channel catalogue missing",err)}
	streams,err:=e.service.Streams(ctx,a.ID,channels[0].ID)
	if err!=nil||len(streams)==0||!strings.Contains(streams[0].URL,"/live/user/secret/"){t.Fatal("native playback address not restored",err)}
	if err=e.service.ReportStream(ctx,a.ID,channels[0].ID,streams[0].URL,"");err!=nil{t.Fatal(err)}
	var healthy int
	if err=e.service.db.QueryRow(ctx,"SELECT count(*) FROM iptv_streams WHERE addon_id=$1 AND ok_at IS NOT NULL",a.ID).Scan(&healthy);err!=nil||healthy==0{t.Fatal("sealed stream health update missing",err)}
	limit,err:=e.service.Connections(ctx,a.ID)
	if err!=nil||limit.Connections!=1||limit.Subscription!=user.ID{t.Fatal("commercial source quota not bound",err)}
	var size int64
	if err=e.service.db.QueryRow(ctx,"SELECT pg_database_size(current_database())").Scan(&size);err!=nil{t.Fatal(err)}
	t.Logf("SCALE_CATALOG movies=%d series=%d live_entries=%d database_bytes=%d elapsed=%s",movies,series,live,size,time.Since(start))
	// Run the actual native catalogue query without pg_trgm in this test's
	// disposable database, not in production or in the migrated template.
	assertPrivateSearchWithoutTrigram(t, e, a.ID)
	if movieCount >= 1000 {
		assertConcurrentPrivateSearch(t, e, a.ID)
		assertScaleMatchingVariant(t,e,data,a,user,movieCount+seriesCount)
	}
	if movieCount < 1000 {
		assertPrivateFixtureCredentials(t, e, a.ID)
	}
	if err=e.users.EndProviderSubscription(ctx,user.ID,accounts.MegaOTTIssuer,"fixture-private-scale",time.Now().Add(-time.Second));err!=nil{t.Fatal(err)}
	if _,err=e.service.Connections(ctx,a.ID);err==nil{t.Fatal("revoked source quota still grants access")}
	if movieCount < 1000 {
		assertRetiredFixture(t, e, a, user, token)
	}
}


// Prove the original Polyfin grouping on a private commercial source.
// No heuristics on equal cleaned titles: only verified provider TMDB IDs
// group versions, and missing IDs leave series and movies separate.
func TestVivoAPKCommercialNativeTitleVersions(t *testing.T) {
	e,data,a,user,_,_:=newPrivateCatalogueFixture(t,4,4,2,1)
	ctx:=t.Context()
	data.movies[0].Name,data.movies[0].TMDB="EN - Fixture Movie (2021) 4K","434343"
	data.movies[1].Name,data.movies[1].TMDB="PT - Fixture Movie (2021) FHD","434343"
	data.movies[2].Name,data.movies[2].TMDB="ES - Fixture Movie (2021) HD",""
	data.series[0].Name,data.series[0].TMDB="EN - Fixture Series (2021)","535353"
	data.series[1].Name,data.series[1].TMDB="PT - Fixture Series (2021)","535353"
	data.series[2].Name,data.series[2].TMDB="ES - Fixture Series (2021)",""
	if err:=e.service.RefreshPending(ctx);err!=nil{t.Fatal(err)}
	scope:=addons.Personal(user.ID)
	if err:=e.service.Update(ctx,scope,a.ID,Changes{Options:&OptionsPatch{TitleVersions:new(true)}},true);err!=nil{t.Fatal(err)}
	counts,err:=e.service.vodCounts(ctx,a.ID)
	if err!=nil||counts.Movies!=4||counts.ShownMovies!=3||counts.Series!=4||counts.ShownSeries!=3{
		t.Fatalf("native version grouping (with unverified identities kept separate): %+v %v",counts,err)
	}
	for _,tc:=range []struct{typ string; leader,member,unknown int}{
		{typeMovie,data.movies[0].ID,data.movies[1].ID,data.movies[2].ID},
		{typeSeries,data.series[0].ID,data.series[1].ID,data.series[2].ID},
	}{
		leader:=titleID(a.ID,tc.typ,fmt.Sprint(tc.leader))
		member:=titleID(a.ID,tc.typ,fmt.Sprint(tc.member))
		unknown:=titleID(a.ID,tc.typ,fmt.Sprint(tc.unknown))
		joined,err:=e.service.Grouped(ctx,a.ID,member)
		if err!=nil||joined!=leader{t.Fatal("verified variants did not retain the native group",err)}
		if _,err:=e.service.Meta(ctx,a.ID,unknown);err!=nil{t.Fatal("unverified title was hidden by grouping",err)}
	}
	streams,err:=e.service.Streams(ctx,a.ID,titleID(a.ID,typeMovie,fmt.Sprint(data.movies[0].ID)))
	if err!=nil||len(streams)!=2{t.Fatal("movie languages/qualities were lost",err)}
	// The native library's describedSeries opens the title via Opening(ctx).
	// A plain catalogue read must not eagerly fetch every series' details.
	seriesID := titleID(a.ID, typeSeries, fmt.Sprint(data.series[0].ID))
	listed, err := e.service.Meta(ctx, a.ID, seriesID)
	if err != nil || len(listed.Videos) != 0 {
		t.Fatalf("unopened group unexpectedly loaded episodes: %d (%v)", len(listed.Videos), err)
	}
	meta, err := e.service.Meta(Opening(ctx), a.ID, seriesID)
	if err != nil || len(meta.Videos) == 0 {
		t.Fatal("opened grouped series has no native episodes", err)
	}
	streams, err = e.service.Streams(ctx, a.ID, meta.Videos[0].ID)
	if err != nil || len(streams) != 2 {
		t.Fatal("episode variants were lost", err)
	}
	// Reopening from the sealed detail store must retain the episode IDs.
	cached, err := e.service.Meta(ctx, a.ID, seriesID)
	if err != nil || len(cached.Videos) != len(meta.Videos) {
		t.Fatalf("cached grouped episodes changed: %d / %d (%v)", len(cached.Videos), len(meta.Videos), err)
	}
	for i, video := range meta.Videos {
		if cached.Videos[i].ID != video.ID {
			t.Fatalf("cached episode ID changed at %d", i)
		}
	}
	t.Log("COMMERCIAL_NATIVE_TITLE_VERSIONS=PASS")
}
