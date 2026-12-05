package library

import (
	"bytes"
	"context"
	"errors"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/secrets"
	"github.com/moodiness/polyfin/internal/stremio/reachtest"
)

type commercialGuideEnv struct {
	env
	iptv *iptv.Service
	network *reachtest.Network
	now time.Time
}

func newCommercialGuideEnv(t *testing.T)commercialGuideEnv{
	t.Helper()
	e:=newEnv(t)
	box,err:=secrets.New(bytes.Repeat([]byte{6},secrets.KeySize))
	if err!=nil{t.Fatal(err)}
	network:=reachtest.New(e.service.client)
	e.addons=addons.New(e.service.db,e.service.client,addons.Sealing(box))
	e.service.addons=e.addons
	sources:=iptv.New(e.service.db,e.addons,e.service.client,e.service.logger,e.users.Settings)
	e.service.UseIPTV(sources)
	sources.OnChange(e.service.LineupChanged)
	e.setting(func(s *accounts.Settings){s.PersonalAddons=true})
	now:=time.Now().UTC().Truncate(time.Minute)
	e.service.now=func()time.Time{return now}
	return commercialGuideEnv{env:e,iptv:sources,network:network,now:now}
}

func (e commercialGuideEnv) subscriber(name string)accounts.User{
	e.t.Helper()
	ctx:=e.t.Context()
	u,_,err:=e.users.ProviderUser(ctx,accounts.ProviderIdentity{Issuer:accounts.MegaOTTIssuer,Subject:name,Name:name,ExactSubjectOnly:true},true)
	if err!=nil{e.t.Fatal(err)}
	u,err=e.users.UpdateUser(ctx,u.ID,accounts.UserChanges{EndsAt:new(time.Now().Add(time.Hour)),MaxPlaybacks:new(2),PersonalAddons:new(true),
		UseSharedAddons:new(false),LiveTv:new(true),RemoteAccess:new(true)},nil)
	if err!=nil{e.t.Fatal(err)}
	return u
}

type guideVariant struct{
	body atomic.Pointer[string]
	downloads atomic.Int32
	key addons.LibraryKey
	id accounts.ID
}

func(e commercialGuideEnv)addVariant(u accounts.User,body string,beforeGuide func(),archiveDays ...int)*guideVariant{
	t:=e.t
	t.Helper()
	f:=new(guideVariant)
	f.body.Store(&body)
	server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if r.URL.Query().Get("username")!="user"||r.URL.Query().Get("password")!="secret"{http.NotFound(w,r);return}
		if r.URL.Path=="/xmltv.php"{
			f.downloads.Add(1)
			if beforeGuide!=nil{beforeGuide()}
			w.Header().Set("Content-Type","application/xml")
			_,_=fmt.Fprint(w,*f.body.Load())
			return
		}
		if r.URL.Path!="/player_api.php"{http.NotFound(w,r);return}
		var v any
		switch r.URL.Query().Get("action"){
		case "":v=map[string]any{"user_info":map[string]any{"auth":1,"max_connections":"2","allowed_output_formats":[]string{"ts"}}}
		case "get_live_categories":v=[]map[string]any{{"category_id":"1","category_name":"Fixture TV"}}
		case "get_live_streams":
			stream:=map[string]any{"stream_id":1,"name":"Fixture One","epg_channel_id":"one","category_id":"1","num":1}
			if len(archiveDays)>0 {stream["tv_archive"]=1;stream["tv_archive_duration"]=archiveDays[0]}
			v=[]map[string]any{stream}
		default:http.NotFound(w,r);return
		}
		_=json.NewEncoder(w).Encode(v)
	}))
	t.Cleanup(server.Close)
	account:=iptv.Account{Kind:addons.KindXtream,Server:e.network.Public(t,server.URL),Username:"user",Password:"secret"}
	scope:=addons.Personal(u.ID)
	a,err:=e.iptv.Add(t.Context(),scope,iptv.NewSource{Name:"Fixture EPG",Account:account,Guide:iptv.ProviderGuide(account),
		InitiallyDisabled:true,StableSubscription:true,Options:&iptv.OptionsPatch{LiveTv:new(true),Movies:new(false),Series:new(false)}},true)
	if err!=nil||a.Enabled{t.Fatal("stage commercial guide",err)}
	a,err=e.addons.SetEnabled(t.Context(),scope,a.ID,true)
	if err!=nil{t.Fatal(err)}
	for _,c:=range a.Manifest.Catalogs{
		if c.Type=="tv"{f.key=addons.LibraryKey{AddonID:a.ID,CatalogType:c.Type,CatalogID:c.ID}}
	}
	if f.key.AddonID!=a.ID{t.Fatal("native TV catalog missing")}
	f.id=e.guideOf(scope,f.key).ID
	if f.id==(accounts.ID{}){t.Fatal("native guide missing")}
	return f
}

func(e commercialGuideEnv)refresh(u accounts.User,f *guideVariant){
	e.t.Helper()
	if err:=e.service.RefreshGuide(e.t.Context(),addons.Personal(u.ID),f.key);err!=nil{e.t.Fatal(err)}
}

func(e commercialGuideEnv)assertGuide(u accounts.User,f *guideVariant,title string){
	t:=e.t
	t.Helper()
	scope:=addons.Personal(u.ID)
	total,channels,err:=e.service.GuideChannels(t.Context(),scope,f.key,"",nil,0,10)
	if err!=nil||total!=1||len(channels)!=1||channels[0].Guide!=f.id||channels[0].Now==nil||channels[0].Now.Title!=title{
		t.Fatalf("logical guide channels total=%d expected current title=%s err=%v",total,title,err)
	}
	ctx:=accounts.WithSubscriptionSource(t.Context(),u.ID,f.key.AddonID)
	items,err:=e.service.Programs(ctx,u,e.now,e.now.Add(time.Second))
	if err!=nil||len(items)!=1||items[0].Name!=title{t.Fatal("native scoped EPG programme missing",programTitles(items),err)}
	if item,err:=e.service.Item(ctx,u,items[0].ID);err!=nil||item.Name!=title{t.Fatal("native programme lookup missing",err)}
}

func(e commercialGuideEnv)assertStorage(owner accounts.ID,sets,refs,programmes,logical int){
	t:=e.t
	t.Helper()
	var a,b,c,d,staging int
	err:=e.service.db.QueryRow(t.Context(),`SELECT
		(SELECT count(*) FROM vivoapk_aux_sets WHERE owner_id=$1 AND kind='epg'),
		(SELECT count(*) FROM vivoapk_guide_refs WHERE owner_id=$1),
		(SELECT count(*) FROM vivoapk_guide_programme_rows p JOIN vivoapk_aux_sets s ON s.id=p.guide_id WHERE s.owner_id=$1),
		(SELECT count(*) FROM vivoapk_live_guide_programmes p JOIN live_guides g ON g.id=p.guide_id
			JOIN addons a ON a.id=g.addon_id WHERE a.owner_id=$1 AND p.generation=g.generation),
		(SELECT count(*) FROM live_guide_programmes p JOIN live_guides g ON g.id=p.guide_id JOIN addons a ON a.id=g.addon_id WHERE a.owner_id=$1)`,
		owner).Scan(&a,&b,&c,&d,&staging)
	if err!=nil||a!=sets||b!=refs||c!=programmes||d!=logical||staging!=0{
		t.Fatalf("EPG sets=%d refs=%d physical=%d logical=%d staging=%d expected %d/%d/%d/%d/0 err=%v",a,b,c,d,staging,sets,refs,programmes,logical,err)
	}
	var channelRows int
	if err:=e.service.db.QueryRow(t.Context(),"SELECT count(*) FROM vivoapk_guide_channel_rows c JOIN vivoapk_aux_sets s ON s.id=c.guide_id WHERE s.owner_id=$1",owner).Scan(&channelRows);err!=nil||channelRows!=sets{
		t.Fatal("EPG channel snapshot rows mismatch",channelRows,err)
	}
	e.assertGuideStageGone()
}

func(e commercialGuideEnv)assertGuideStageGone(){
	e.t.Helper()
	var n int
	if err:=e.service.db.QueryRow(e.t.Context(),`SELECT count(*) FROM pg_class WHERE relpersistence='t'
		AND relname IN ('vivoapk_epg_stage_channels','vivoapk_epg_stage_programmes')`).Scan(&n);err!=nil||n!=0{
		e.t.Fatal("transaction-local EPG tables were not removed",n,err)
	}
}

func(e commercialGuideEnv)remove(u accounts.User,f *guideVariant){
	e.t.Helper()
	scope:=addons.Personal(u.ID)
	if _,err:=e.addons.SetEnabled(e.t.Context(),scope,f.key.AddonID,false);err!=nil{e.t.Fatal(err)}
	if _,err:=e.addons.Remove(e.t.Context(),scope,f.key.AddonID);err!=nil{e.t.Fatal(err)}
}

func TestVivoAPKIdenticalGuideStorage(t *testing.T){
	e:=newCommercialGuideEnv(t)
	u:=e.subscriber("fixture-epg-owner")
	// 48 hours of half-hour programmes; real parser, COPY, guide
	// mappings, native user-scoped programmes and restart-safe SQL.
	var xml strings.Builder
	xml.WriteString(`<tv><channel id="one"><display-name>Fixture One</display-name></channel>`)
	const n=96
	for i:=range n{
		start:=e.now.Add(time.Duration(i)*30*time.Minute)
		xml.WriteString(programme("one",start,start.Add(30*time.Minute),fmt.Sprintf("Fixture P%d",i)))
	}
	xml.WriteString("</tv>")
	body:=xml.String()
	a:=e.addVariant(u,body,nil)
	b:=e.addVariant(u,body,nil)
	e.refresh(u,a)
	e.assertStorage(u.ID,1,1,n,n)
	e.refresh(u,b)
	e.assertStorage(u.ID,1,2,n,2*n)
	if a.downloads.Load()!=1||b.downloads.Load()!=1{t.Fatal("each origin must fetch its own authorized guide")}
	e.assertGuide(u,a,"Fixture P0")
	e.assertGuide(u,b,"Fixture P0")
	changed:=strings.Replace(body,"Fixture P0","Changed P0",1)
	b.body.Store(&changed)
	e.refresh(u,b)
	e.assertStorage(u.ID,2,2,2*n,2*n)
	e.assertGuide(u,a,"Fixture P0")
	e.assertGuide(u,b,"Changed P0")
	empty:="<tv/>"
	b.body.Store(&empty)
	e.refresh(u,b)
	e.assertStorage(u.ID,2,2,2*n,2*n)
	e.assertGuide(u,b,"Changed P0")
	b.body.Store(&body)
	e.refresh(u,b)
	e.assertStorage(u.ID,1,2,n,2*n)
	other:=e.subscriber("fixture-epg-other")
	c:=e.addVariant(other,body,nil)
	e.refresh(other,c)
	e.assertStorage(other.ID,1,1,n,n)
	e.assertStorage(u.ID,1,2,n,2*n)
	e.remove(u,a)
	e.assertStorage(u.ID,1,1,n,n)
	e.assertGuide(u,b,"Fixture P0")
	e.remove(u,b)
	e.assertStorage(u.ID,0,0,0,0)
	e.assertStorage(other.ID,1,1,n,n)
	e.remove(other,c)
	e.assertStorage(other.ID,0,0,0,0)
	t.Log("IDENTICAL_EPG_SAME_OWNER=PASS; NATIVE_PROGRAMME_ACCESS=PASS; EPG_DIVERGENCE_EMPTY_AND_COLLECTION=PASS; EPG_CROSS_OWNER_ISOLATION=PASS")
}

func TestVivoAPKGuideRevocationDuringDownload(t *testing.T){
	e:=newCommercialGuideEnv(t)
	u:=e.subscriber("fixture-epg-revoke")
	ctx:=t.Context()
	body:=`<tv><channel id="one"><display-name>Fixture One</display-name></channel>`+
		programme("one",e.now,e.now.Add(time.Hour),"Old authorization")+"</tv>"
	var once sync.Once
	result:=make(chan error,1)
	a:=e.addVariant(u,body,func(){
		once.Do(func(){
			err:=e.users.EndProviderSubscription(ctx,u.ID,accounts.MegaOTTIssuer,"fixture-epg-revoke",time.Now().Add(-time.Second))
			if err==nil{_,err=e.users.UpdateUser(ctx,u.ID,accounts.UserChanges{EndsAt:new(time.Now().Add(time.Hour))},nil)}
			result<-err
		})
	})
	e.refresh(u,a)
	select{case err:=<-result:if err!=nil{t.Fatal(err)};default:t.Fatal("revocation hook not reached")}
	g:=e.guideOf(addons.Personal(u.ID),a.key)
	if g.Generation!=0||g.FetchedAt!=nil{t.Fatal("revoked guide generation published")}
	e.assertStorage(u.ID,0,0,0,0)
	var staging int
	if err:=e.service.db.QueryRow(ctx,"SELECT count(*) FROM live_guide_channels WHERE guide_id=$1",a.id).Scan(&staging);err!=nil||staging!=0{t.Fatal("revoked guide left staging channels",err)}
	// Renewal must issue a new authorization epoch. Prove that the
	// previous snapshot of the account cannot read even a newly
	// published guide, while its fresh authorized identity can.
	fresh, err := e.users.User(ctx, u.ID)
	if err != nil || fresh.SubscriptionEpoch <= u.SubscriptionEpoch {
		t.Fatal("subscription renewal did not advance authorization", err)
	}
	e.refresh(fresh,a)
	e.assertStorage(u.ID,1,1,1,1)
	staleCtx := accounts.WithSubscriptionSource(ctx,u.ID,a.key.AddonID)
	if items, err := e.service.Programs(staleCtx,u,e.now,e.now.Add(time.Second)); !errors.Is(err,iptv.ErrLoginRefused) || len(items)!=0 {
		t.Fatal("stale authorization read renewed guide", err)
	}
	e.assertGuide(fresh,a,"Old authorization")
	e.remove(fresh,a)
	e.assertStorage(u.ID,0,0,0,0)
	t.Log("EPG_REVOCATION_AND_RENEWAL=PASS")
}


// Exercise the native XMLTV COPY rollback after valid rows and the Replay
// retention of an earlier programme, through the real commercial refresh.
func TestVivoAPKTemporaryGuideRollbackAndReplay(t *testing.T){
	e:=newCommercialGuideEnv(t)
	u:=e.subscriber("fixture-epg-replay")
	prefix:=`<tv><channel id="one"><display-name>Fixture One</display-name></channel>`
	past:=programme("one",e.now.Add(-4*time.Hour),e.now.Add(-3*time.Hour),"Archived programme")
	now:=programme("one",e.now,e.now.Add(time.Hour),"Current programme")
	first:=prefix+past+now+"</tv>"
	a:=e.addVariant(u,first,nil,2)
	e.refresh(u,a)
	e.assertStorage(u.ID,1,1,2,2)
	e.assertGuide(u,a,"Current programme")
	initial:=e.guideOf(addons.Personal(u.ID),a.key)
	// A partial XML document with a valid programme must not replace the
	// previous snapshot. Its COPY rows are rolled back with the temp table.
	broken:=prefix+programme("one",e.now,e.now.Add(time.Hour),"Never publish")+"<programme"
	a.body.Store(&broken)
	e.refresh(u,a)
	status:=e.guideOf(addons.Personal(u.ID),a.key)
	if status.Error!=guideMalformed||status.Generation!=initial.Generation||status.FetchedAt==nil||!status.FetchedAt.Equal(*initial.FetchedAt){
		t.Fatal("partial guide changed the current generation or retry policy",status.Error,status.Generation)
	}
	if _,ok:=e.service.GuideRetry(a.id);!ok{t.Fatal("native retry not recorded")}
	e.assertStorage(u.ID,1,1,2,2)
	e.assertGuide(u,a,"Current programme")
	// The provider no longer gives a past programme still in its archive.
	// Retain it through the native keepArchivedInto SQL against the temp
	// input, and keep the latest current programme.
	updated:=prefix+programme("one",e.now,e.now.Add(time.Hour),"Updated programme")+"</tv>"
	a.body.Store(&updated)
	e.refresh(u,a)
	e.assertStorage(u.ID,1,1,2,2)
	e.assertGuide(u,a,"Updated programme")
	var archived int
	if err:=e.service.db.QueryRow(t.Context(),`SELECT count(*) FROM vivoapk_live_guide_programmes
		WHERE guide_id=$1 AND title='Archived programme'`,a.id).Scan(&archived);err!=nil||archived!=1{
		t.Fatal("native Replay programme was lost",archived,err)
	}
	if _,ok:=e.service.GuideRetry(a.id);ok{t.Fatal("retry not cleared after publication")}
	// A normal repeated update still has only one snapshot.
	e.refresh(u,a)
	e.assertStorage(u.ID,1,1,2,2)
	e.remove(u,a)
	e.assertStorage(u.ID,0,0,0,0)
	t.Log("TEMPORARY_GUIDE_ROLLBACK_REPLAY_AND_CLEANUP=PASS")
}


// Even independent origins must not reserve multiple full-size staging
// workspaces in the same process. Cancellation while queued must not
// download anything, replace the current generation or leak a slot.
func TestVivoAPKCommercialGuideImportSlot(t *testing.T){
	e:=newCommercialGuideEnv(t)
	u:=e.subscriber("fixture-epg-slot")
	scope:=addons.Personal(u.ID)
	ctx:=t.Context()
	body:=`<tv><channel id="one"><display-name>Fixture One</display-name></channel>`+
		programme("one",e.now,e.now.Add(time.Hour),"Current programme")+"</tv>"
	entered:=make(chan struct{})
	release:=make(chan struct{})
	var released,blocked sync.Once
	unblock:=func(){released.Do(func(){close(release)})}
	defer unblock()
	// The first HTTP request blocks without holding a subscription row lock.
	a:=e.addVariant(u,body,func(){blocked.Do(func(){close(entered);<-release})})
	b:=e.addVariant(u,body,nil)
	finished:=make(chan error,1)
	go func(){finished<-e.service.RefreshGuide(ctx,scope,a.key)}()
	select{case <-entered:case <-time.After(10*time.Second):t.Fatal("first EPG download did not start")}
	wait,cancel:=context.WithTimeout(ctx,150*time.Millisecond)
	err:=e.service.RefreshGuide(wait,scope,b.key)
	cancel()
	if !errors.Is(err,context.DeadlineExceeded)||b.downloads.Load()!=0{
		t.Fatal("second commercial EPG downloaded despite the occupied slot",err)
	}
	unblock()
	select{
	case err:=<-finished:if err!=nil{t.Fatal(err)}
	case <-time.After(20*time.Second):t.Fatal("first EPG did not finish")
	}
	e.assertStorage(u.ID,1,1,1,1)
	e.refresh(u,b)
	e.assertStorage(u.ID,1,2,1,2)
	e.assertGuide(u,b,"Current programme")
	e.remove(u,a)
	e.remove(u,b)
	e.assertStorage(u.ID,0,0,0,0)
	t.Log("COMMERCIAL_EPG_SINGLE_IMPORT_AND_CANCEL=PASS")
}


func TestVivoAPKPrivateGuideArtwork(t *testing.T) {
	e := newCommercialGuideEnv(t)
	u := e.subscriber("fixture-epg-artwork")
	const marker = "fixture-guide-private"
	channel := "https://images.example/user/"+marker+"/channel.png"
	icon := "https://images.example/episode.png?password="+marker
	body := `<tv><channel id="one"><display-name>Fixture One</display-name><icon src="`+channel+`"/></channel>`+
		strings.Replace(programme("one",e.now.Add(-time.Minute),e.now.Add(time.Hour),"Fixture Artwork"),"</programme>",`<icon src="`+icon+`"/></programme>`,1)+"</tv>"
	a := e.addVariant(u,body,nil)
	b := e.addVariant(u,body,nil)
	for _, f := range []*guideVariant{a,b} {
		e.refresh(u,f)
		total, channels, err := e.service.GuideChannels(t.Context(),addons.Personal(u.ID),f.key,"",nil,0,10)
		if err != nil || total != 1 || len(channels) != 1 || channels[0].Icon != channel {
			t.Fatal("guide channel icon not restored",err)
		}
		ctx := accounts.WithSubscriptionSource(t.Context(),u.ID,f.key.AddonID)
		// Native uses a separate indexed reader for windows <= airingSpan.
		// Exercise both readers, the identifier lookup and the artwork
		// relay. No private address is allowed in the persisted snapshot.
		for _, span := range []time.Duration{time.Second, 2 * time.Hour} {
			items, err := e.service.Programs(ctx, u, e.now, e.now.Add(span))
			if err != nil || len(items) != 1 || items[0].Images.Primary != icon {
				t.Fatalf("guide programme icon not restored for window %s: count=%d err=%v", span, len(items), err)
			}
			item, err := e.service.Item(ctx, u, items[0].ID)
			if err != nil || item.Images.Primary != icon {
				t.Fatal("guide programme detail icon not restored", err)
			}
			image, confined, err := e.service.ProgramArtwork(ctx, items[0].ID, "Primary")
			if err != nil || image != icon || !confined {
				t.Fatal("guide programme artwork relay input not restored or confined", err)
			}
		}
	}
	e.assertStorage(u.ID,1,2,1,2)
	for _, table := range []string{"vivoapk_guide_channel_rows","vivoapk_guide_programme_rows"} {
		var n int
		if err := e.service.db.QueryRow(t.Context(),"SELECT count(*) FROM "+table+" r JOIN vivoapk_aux_sets s ON s.id=r.guide_id WHERE s.owner_id=$1 AND (NOT starts_with(r.icon,$2) OR strpos(r.icon,$3)>0)",u.ID,addons.GuideArtworkPrefix,marker).Scan(&n); err != nil || n!=0 {
			t.Fatal("private guide artwork was not sealed",err)
		}
	}
}


// Compare the optimized commercial window with the original native query
// over the same authorized mapping, including overlap, category filtering,
// no-category programmes, limit, exact boundaries and source isolation.
func TestVivoAPKCommercialGuideWindowMatchesNative(t *testing.T) {
	e := newCommercialGuideEnv(t)
	u := e.subscriber("fixture-window-owner")
	other := e.subscriber("fixture-window-other")
	now := e.now
	movie := strings.Replace(programme("one", now, now.Add(time.Hour), "Movie now"), "</programme>", "<category>Movie</category></programme>", 1)
	body := `<tv><channel id="one"><display-name>Fixture One</display-name></channel>` +
		programme("one", now.Add(-20*time.Hour), now.Add(3*time.Hour), "Long programme") +
		programme("one", now.Add(-time.Hour), now, "Ends now") + movie +
		programme("one", now.Add(time.Hour), now.Add(2*time.Hour), "Next hour") + "</tv>"
	a := e.addVariant(u, body, nil)
	b := e.addVariant(other, strings.Replace(body, "Movie now", "Other owner's movie", 1), nil)
	e.refresh(u, a)
	e.refresh(other, b)
	ctx := accounts.WithSubscriptionSource(t.Context(), u.ID, a.key.AddonID)
	v, err := e.service.view(ctx, u)
	if err != nil { t.Fatal(err) }
	all, _ := e.service.channels(ctx, v)
	if len(all) != 1 { t.Fatalf("authorized channel count: %d", len(all)) }
	channels := map[string]Item{all[0].StremioID: all[0]}
	for _, q := range []GuideQuery{
		{From: now, To: now.Add(time.Second)},
		{From: now.Add(-time.Second), To: now},
		{From: now, To: now.Add(3*time.Hour)},
		{From: now, To: now.Add(3*time.Hour), Limit: 1},
		{From: now, To: now.Add(3*time.Hour), Keep: func(p Item) bool { return slices.Contains(p.Genres, "Movie") }},
		{From: now, To: now.Add(3*time.Hour), RequireCategories:true, Keep: func(p Item) bool { return slices.Contains(p.Genres, "Movie") }},
	} {
		keep := q.Keep
		if keep == nil { keep = func(Item) bool { return true } }
		// The unbound context selects the original SQL only; the view and
		// channel mapping are the very same authorized fixture.
		want, err := e.service.guidePrograms(t.Context(), v, channels, nil, q, keep)
		if err != nil { t.Fatal(err) }
		got, err := e.service.guidePrograms(ctx, v, channels, nil, q, keep)
		if err != nil { t.Fatal(err) }
		if len(want)==0 || !slices.Equal(programKeys(got), programKeys(want)) {
			t.Fatalf("commercial window differs: got %v want %v", programKeys(got), programKeys(want))
		}
		for i, p := range got {
			if p.ID != want[i].ID || !slices.Equal(p.Genres, want[i].Genres) || p.Name == "Other owner's movie" {
				t.Fatal("programme identity, categories or source isolation changed")
			}
		}
		actual, err := e.service.Guide(ctx, u, q)
		if err != nil || !slices.Equal(programKeys(actual), programKeys(want)) {
			t.Fatalf("native guide API path differs: %v / %v / %v", programKeys(actual), programKeys(want), err)
		}
	}
	t.Log("COMMERCIAL_EPG_WINDOW_EQUIVALENCE=PASS")
}
