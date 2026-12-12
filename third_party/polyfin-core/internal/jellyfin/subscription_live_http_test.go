package jellyfin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/playback"
	"github.com/moodiness/polyfin/internal/secrets"
	"github.com/moodiness/polyfin/internal/stremio/reachtest"
)

// Real sealed commercial source, PostgreSQL, native device login and
// original Jellyfin HTTP endpoints, at the observed channel cardinality.
// The more expensive multi-million-row refresh fixture stays separate.
func TestVivoAPKCommercialLiveHTTP(t *testing.T) {
	const count=7611
	const mapped=3654
	var user accounts.User
	var origin addons.Addon
	var network *reachtest.Network
	box,err:=secrets.New(bytes.Repeat([]byte{9},secrets.KeySize))
	if err!=nil{t.Fatal(err)}
	s:=newServerSealingAddons(t,10,"ffprobe-not-installed","ffmpeg-not-installed",nil,box,true,func(o *Options,_ *pgxpool.Pool){
		network=reachtest.New(o.Stremio)
		o.SubscriptionUser=func(u accounts.User)bool{return u.ProviderOnly&&u.ProviderIssuer==accounts.MegaOTTIssuer&&!u.Refused(time.Now())}
		o.SubscriptionLogin=func(_ context.Context,name,password string,_ accounts.DeviceInfo,_ string)(accounts.User,error){
			if name!="fixture-live"||password!="correct horse"{return accounts.User{},accounts.ErrInvalidCredentials}
			u:=user;u.LoginSource=origin.ID;return u,nil
		}
	})
	ctx:=t.Context()
	settings:=s.store.Settings();settings.PersonalAddons=true
	if _,err=s.store.UpdateSettings(ctx,settings);err!=nil{t.Fatal(err)}
	user,_,err=s.store.ProviderUser(ctx,accounts.ProviderIdentity{Issuer:accounts.MegaOTTIssuer,Subject:"fixture-live-http",Name:"fixture-live",ExactSubjectOnly:true},true)
	if err!=nil{t.Fatal(err)}
	user,err=s.store.UpdateUser(ctx,user.ID,accounts.UserChanges{PersonalAddons:new(true),UseSharedAddons:new(false),IsHidden:new(true),RemoteAccess:new(true),LiveTv:new(true),MaxPlaybacks:new(1),EndsAt:new(time.Now().Add(time.Hour))},nil)
	if err!=nil{t.Fatal(err)}
	// Real native client logo route, using an authorized public fixture.
	logoBytes := picture(t, 64, 64, 255)
	logoOrigin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !(r.URL.Path == "/channel.png" || strings.HasPrefix(r.URL.Path, "/channel-") && strings.HasSuffix(r.URL.Path, ".png")) || r.URL.RawQuery != "" || r.Header.Get("Authorization") != "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(logoBytes)
	}))
	t.Cleanup(logoOrigin.Close)
	logoBase := network.Public(t, logoOrigin.URL)
	logoURL := logoBase + "/channel.png"
	now:=time.Now().UTC()
	at:=func(d time.Duration)string{return now.Add(d).Format("20060102150405 -0700")}
	var xml strings.Builder
	xml.WriteString("<tv>")
	streams:=make([]map[string]any,0,count)
	const groups = 125
	categories := make([]map[string]any, 0, groups)
	for i := 1; i <= groups; i++ {
		categories = append(categories, map[string]any{"category_id":fmt.Sprint(i), "category_name":fmt.Sprintf("Fixture group %03d",i)})
	}
	for i:=1;i<=count;i++{
		name:=fmt.Sprintf("Fixture TV %05d",i)
		row:=map[string]any{"stream_id":i,"name":name,"category_id":fmt.Sprint((i-1)*groups/count+1),"num":i}
		// Match the production coverage and independent image identities:
		// 7610 of 7611 logos, with one XMLTV fallback and one missing.
		if i != 100 && i != count {
			row["stream_icon"] = logoBase + fmt.Sprintf("/channel-%05d.png", i)
		}
		if i<=mapped{
			id:=fmt.Sprintf("fixture-%05d",i)
			row["epg_channel_id"]=id
			fmt.Fprintf(&xml,"<channel id=\"%s\"><display-name>%s</display-name>",id,name)
			if i==100 {fmt.Fprintf(&xml,"<icon src=\"%s\"/>",logoURL)}
			xml.WriteString("</channel>")
		}
		streams=append(streams,row)
	}
	for i:=1;i<=mapped;i++{
		// The actual Mega OTT guide has no programme categories.
		// Keep the current programme plus six future ones per mapped
		// channel, comparable to the observed 23099 future/current rows.
		fmt.Fprintf(&xml,"<programme channel=\"fixture-%05d\" start=\"%s\" stop=\"%s\"><title>Fixture programme %05d</title></programme>",i,at(-time.Hour),at(time.Hour),i)
		for hour:=1;hour<=6;hour++{
			fmt.Fprintf(&xml,"<programme channel=\"fixture-%05d\" start=\"%s\" stop=\"%s\"><title>Fixture future %05d/%d</title></programme>",i,at(time.Duration(hour)*time.Hour),at(time.Duration(hour+1)*time.Hour),i,hour)
		}
	}
	xml.WriteString("</tv>")
	provider:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if r.URL.Query().Get("username")!="user"||r.URL.Query().Get("password")!="secret"{http.NotFound(w,r);return}
		if r.URL.Path=="/xmltv.php"{w.Header().Set("Content-Type","application/xml");fmt.Fprint(w,xml.String());return}
		if r.URL.Path!="/player_api.php"{http.NotFound(w,r);return}
		var v any
		switch r.URL.Query().Get("action"){
		case "":v=map[string]any{"user_info":map[string]any{"auth":1,"max_connections":"1","allowed_output_formats":[]string{"ts"}}}
		case "get_live_categories":v=categories
		case "get_live_streams":v=streams
		default:http.NotFound(w,r);return
		}
		_ = json.NewEncoder(w).Encode(v)
	}))
	t.Cleanup(provider.Close)
	account:=iptv.Account{Kind:addons.KindXtream,Server:network.Public(t,provider.URL),Username:"user",Password:"secret"}
	scope:=addons.Personal(user.ID)
	origin,err=s.iptv.Add(ctx,scope,iptv.NewSource{Name:"Fixture",Account:account,Guide:iptv.ProviderGuide(account),Options:&iptv.OptionsPatch{LiveTv:new(true),Movies:new(false),Series:new(false)},InitiallyDisabled:true,StableSubscription:true},true)
	if err!=nil{t.Fatal(err)}
	origin,err=s.addons.SetEnabled(ctx,scope,origin.ID,true)
	if err!=nil{t.Fatal(err)}
	var key addons.LibraryKey
	for _,c:=range origin.Manifest.Catalogs{if c.Type=="tv"{key=addons.LibraryKey{AddonID:origin.ID,CatalogType:c.Type,CatalogID:c.ID};break}}
	if key.AddonID!=origin.ID{t.Fatal("native TV catalog missing")}
	if err=s.library.RefreshGuide(ctx,scope,key);err!=nil{t.Fatal(err)}
	token:=s.signIn("fixture-live","phone")
	if token==""{t.Fatal("commercial login missing")}
	// Jellyfin Web's actual global display preference endpoint. Test
	// unsaved, existing unrelated settings, explicit choice and client scope.
	preferencePath := "/DisplayPreferences/usersettings?client=emby"
	readPrefs := func(path string) map[string]*string {
		t.Helper()
		var dto struct { CustomPrefs map[string]*string }
		status, body := s.call(http.MethodGet, path, app("phone",token), nil)
		if status != http.StatusOK || json.Unmarshal(body, &dto) != nil {
			t.Fatalf("native display preference read: %d", status)
		}
		return dto.CustomPrefs
	}
	checkLanding := func(path, want string) {
		t.Helper()
		prefs := readPrefs(path)
		if v := prefs["landing-livetv"]; v == nil || *v != want {
			t.Fatalf("native Live TV landing did not equal %s", want)
		}
	}
	savePrefs := func(values map[string]string) {
		t.Helper()
		if status, _ := s.call(http.MethodPost, preferencePath, app("phone",token), map[string]any{"CustomPrefs": values}); status != http.StatusNoContent {
			t.Fatalf("native display preference write: %d", status)
		}
	}
	checkLanding(preferencePath, "channels")
	if raw, found, err := s.handler.Preferences.Get(ctx,user.ID,displayPreferencesID("usersettings"),"emby"); err != nil || found || len(raw)!=0 {
		t.Fatal("reading default persisted preferences")
	}
	savePrefs(map[string]string{"fixture":"preserved"})
	checkLanding(preferencePath, "channels")
	if v:=readPrefs(preferencePath)["fixture"]; v==nil || *v!="preserved" { t.Fatal("unrelated preference lost") }
	savePrefs(map[string]string{"landing-livetv":"guide","fixture":"preserved"})
	checkLanding(preferencePath, "guide")
	savePrefs(map[string]string{"landing-livetv":"programs","fixture":"preserved"})
	checkLanding(preferencePath, "programs")
	if _, ok := readPrefs("/DisplayPreferences/usersettings?client=other")["landing-livetv"]; ok {
		t.Fatal("commercial web default spilled into another client")
	}
	if _, ok := readPrefs("/DisplayPreferences/another-view?client=emby")["landing-livetv"]; ok {
		t.Fatal("commercial web default spilled into a library preference")
	}
	// Native client saves this choice; the stock Web selects its tab
	// from local storage, not merely from the GET preference response.
	savePrefs(map[string]string{"landing-livetv":"channels","fixture":"preserved"})
	checkLanding(preferencePath,"channels")
	t.Log("COMMERCIAL_NATIVE_LANDING_API=PASS (not a browser navigation test)")
	get:=func(path string)QueryResult{
		t.Helper()
		var result QueryResult
		start:=time.Now()
		if code:=s.get(t,path,token,&result);code!=http.StatusOK{t.Fatalf("native HTTP %s: %d",path,code)}
		t.Logf("LIVE_HTTP path=%s elapsed=%s items=%d total=%d",path,time.Since(start),len(result.Items),result.TotalRecordCount)
		return result
	}
	plain:=get("/LiveTv/Channels?AddCurrentProgram=false")
	if plain.TotalRecordCount!=count||len(plain.Items)!=count{t.Fatal("unpaginated channel list truncated")}
	for _,item:=range plain.Items{if item.CurrentProgram!=nil{t.Fatal("unexpected CurrentProgram")}}
	// Exact stock Web 12.4 channel query shape: no explicit Limit.
	// Keep every channel, not just the first 100 cards the client displays.
	all:=get("/LiveTv/Channels?StartIndex=0&Fields=PrimaryImageAspectRatio&EnableImageTypes=Primary")
	if all.TotalRecordCount!=count||len(all.Items)!=count{t.Fatal("EPG blocked or truncated the full channel list")}
	var guided,unguided int
	for i,item:=range all.Items{
		if item.Id!=plain.Items[i].Id||item.Type!="TvChannel"||plain.Items[i].Type!="TvChannel"{t.Fatal("channel identity/type changed with EPG")}
		if i<count-1{
			if !strings.Contains(item.ImageTags["Primary"],artworkSeparator)||item.ImageTags["Primary"]!=plain.Items[i].ImageTags["Primary"]{t.Fatalf("missing authorized logo on exact unpaginated client request at %d",i)}
		}else if item.ImageTags["Primary"]!=""{t.Fatal("invented logo on unillustrated channel")}
		if item.CurrentProgram!=nil{guided++}else{unguided++}
	}
	// The separate program call proves the full EPG independently of the
	// optional bounded enrichment on a slow runner.
	if guided!=mapped && guided!=0{t.Fatalf("partial current-program enrichment %d",guided)}
	if unguided<count-mapped{t.Fatal("unguided channels disappeared")}
	var importedGroups int
	if err:=s.pool.QueryRow(ctx,"SELECT count(*) FROM iptv_categories WHERE addon_id=$1",origin.ID).Scan(&importedGroups);err!=nil||importedGroups!=groups{
		t.Fatalf("native provider groups: %d / %d (%v)",importedGroups,groups,err)
	}
	// Match the actual client's 100-item channel grid, and compare
	// current programme enrichment with the same authorized plain page.
	pagePlain := get("/LiveTv/Channels?StartIndex=0&Limit=100&AddCurrentProgram=false")
	pageGuide := get("/LiveTv/Channels?StartIndex=0&Limit=100")
	if len(pagePlain.Items)!=100 || len(pageGuide.Items)!=100 || pagePlain.TotalRecordCount!=count || pageGuide.TotalRecordCount!=count {
		t.Fatal("native 100-channel page truncated")
	}
	for i, item := range pageGuide.Items {
		if item.Id!=pagePlain.Items[i].Id || item.Id!=plain.Items[i].Id || pagePlain.Items[i].CurrentProgram!=nil || item.CurrentProgram==nil {
			t.Fatalf("100-channel page identity or current programme changed at %d",i)
		}
		if all.Items[i].CurrentProgram!=nil && item.CurrentProgram.Id!=all.Items[i].CurrentProgram.Id {
			t.Fatalf("current programme identifier changed at %d",i)
		}
		if !strings.Contains(item.ImageTags["Primary"], artworkSeparator) || item.ImageTags["Primary"] != pagePlain.Items[i].ImageTags["Primary"] {
			t.Fatalf("native 100-channel logo tag missing or changed at %d",i)
		}
	}
	first:=get("/LiveTv/Channels?StartIndex=0&Limit=1")
	if len(first.Items)!=1||first.Items[0].CurrentProgram==nil||first.TotalRecordCount!=count{t.Fatal("first guided channel missing")}
	last:=get(fmt.Sprintf("/LiveTv/Channels?StartIndex=%d&Limit=1",count-1))
	if len(last.Items)!=1||last.Items[0].CurrentProgram!=nil||last.TotalRecordCount!=count{t.Fatal("unguided last page missing")}
	if code,_:=s.call(http.MethodPost,"/UserFavoriteItems/"+last.Items[0].Id,app("phone",token),nil);code!=http.StatusOK{t.Fatal("favorite rejected",code)}
	favorites:=get("/LiveTv/Channels?IsFavorite=true")
	if favorites.TotalRecordCount!=1||len(favorites.Items)!=1||favorites.Items[0].Id!=last.Items[0].Id{t.Fatal("unguided favorite missing")}
	p:=get("/LiveTv/Programs?IsAiring=true&Limit=12&EnableImages=false&EnableUserData=false")
	if p.TotalRecordCount!=mapped||len(p.Items)!=12{t.Fatalf("programmes count %d page %d",p.TotalRecordCount,len(p.Items))}
	rec:=get("/LiveTv/Programs/Recommended?IsAiring=true&Limit=12&EnableTotalRecordCount=false&Fields=ChannelInfo,PrimaryImageAspectRatio,MediaSourceCount&EnableImageTypes=Primary,Thumb,Backdrop")
	if len(rec.Items)!=12{t.Fatal("recommended programme page missing")}
	fetchLogo := func(id,tag string) {
		t.Helper()
		if !strings.Contains(tag,artworkSeparator) {t.Fatal("channel logo is not signed for the authorized device")}
		path:="/Items/"+id+"/Images/Primary?"+url.Values{"tag":{tag},"height":{"40"}}.Encode()
		status,body:=s.call(http.MethodGet,path,"",nil)
		if status!=http.StatusOK {t.Fatalf("native signed logo response: %d",status)}
		if img,err:=png.Decode(bytes.NewReader(body));err!=nil||img.Bounds().Dx()==0||img.Bounds().Dy()==0{
			t.Fatal("channel logo response was not a decodable image",err)
		}
	}
	fetchLogo(first.Items[0].Id, first.Items[0].ImageTags["Primary"])
	fetchLogo(all.Items[count-2].Id,all.Items[count-2].ImageTags["Primary"])
	// Exact request captured twice as HTTP 499 in the real Android logs.
	// Unclassified programmes must answer with a normal empty result,
	// not fail or pretend to be a series; channels remain independent.
	started:=time.Now()
	classified:=get("/LiveTv/Programs?Limit=12&HasAired=false&EnableTotalRecordCount=false&IsMovie=false&IsSeries=true&IsNews=false&IsKids=false&IsSports=false&Fields=ChannelInfo&EnableImageTypes=Primary")
	if len(classified.Items)!=0||classified.TotalRecordCount!=0{t.Fatal("unclassified programmes incorrectly matched a positive series filter")}
	if time.Since(started)>10*time.Second{t.Fatal("empty category request exceeded ten seconds")}
	t.Log("COMMERCIAL_NATIVE_UNCLASSIFIED_GUIDE_ANDROID=PASS")
	t.Log("COMMERCIAL_NATIVE_FULL_CHANNEL_ARTWORK=PASS")
	// Channel 100 has only its XMLTV mapping's icon. Keep Polyfin's
	// native fallback as well as a direct provider logo.
	fetchLogo(pageGuide.Items[99].Id,pageGuide.Items[99].ImageTags["Primary"])
	for _, route := range []string{
		"/LiveTv/Programs/Recommended?IsAiring=true&Limit=1&Fields=ChannelInfo&EnableImages=true&EnableUserData=false",
		"/LiveTv/Programs?IsAiring=true&Limit=1&ChannelIds="+first.Items[0].Id+"&Fields=ChannelInfo&EnableImages=true&EnableUserData=false",
		"/LiveTv/Programs?IsAiring=true&Limit=1&ChannelIds="+first.Items[0].Id+"&Fields=ChannelImage&EnableImages=true",
	} {
		result:=get(route)
		if len(result.Items)!=1 {t.Fatal("native programme page missing")}
		item:=result.Items[0]
		if item.ChannelId==nil || item.ChannelPrimaryImageTag=="" || len(item.ImageTags)!=0 {
			t.Fatal("programme did not advertise its real channel logo or invented its own artwork")
		}
		fetchLogo(*item.ChannelId,item.ChannelPrimaryImageTag)
	}
	for _,item:=range rec.Items {
		if item.ChannelId==nil || !strings.Contains(item.ChannelPrimaryImageTag,artworkSeparator) {t.Fatal("official recommended card lacks native channel logo")}
	}
	t.Log("COMMERCIAL_NATIVE_PROGRAMME_CHANNEL_LOGOS=PASS")
	q:=url.Values{"ChannelIds":{first.Items[0].Id},"IsAiring":{"true"},"Limit":{"1"}}
	if got:=get("/LiveTv/Programs?"+q.Encode());len(got.Items)!=1{t.Fatal("channel guide GET missing")}
	var posted QueryResult
	code,body:=s.call(http.MethodPost,"/LiveTv/Programs",app("phone",token),map[string]any{"ChannelIds":[]string{first.Items[0].Id},"IsAiring":true,"Limit":1})
	if code!=http.StatusOK||json.Unmarshal(body,&posted)!=nil||len(posted.Items)!=1{t.Fatal("channel guide POST missing",code)}
	// Force only programme storage to wait, without blocking channel
	// metadata or authentication. The optional guide deadline must not
	// hide an otherwise authorized channel.
	tx,err:=s.pool.Begin(ctx)
	if err!=nil{t.Fatal(err)}
	defer tx.Rollback(ctx)
	if _,err=tx.Exec(ctx,"LOCK TABLE vivoapk_guide_programme_rows IN ACCESS EXCLUSIVE MODE");err!=nil{t.Fatal(err)}
	delayed:=get("/LiveTv/Channels?StartIndex=0&Limit=1")
	if len(delayed.Items)!=1||delayed.Items[0].Id!=first.Items[0].Id||delayed.Items[0].CurrentProgram!=nil||delayed.TotalRecordCount!=count{
		t.Fatal("optional EPG timeout prevented authorized channel access")
	}
	if err=tx.Rollback(ctx);err!=nil{t.Fatal(err)}
	if resumed:=get("/LiveTv/Channels?StartIndex=0&Limit=1");len(resumed.Items)!=1||resumed.Items[0].CurrentProgram==nil{
		t.Fatal("guide enrichment did not recover after the lock")
	}

	// Exercise the exact commercial root grant and URI builder with an
	// authenticated native device; the separate relay test serves bytes.
	device,fresh,err:=s.store.DeviceByToken(ctx,token,"")
	if err!=nil{t.Fatal(err)}
	version:=library.Version{ID:accounts.ID{42}}
	signed:=s.handler.grant(playback.Grant{Version:version.ID,User:fresh.ID,Device:device.ID,Relay:true})
	accepted,err:=s.handler.Playback.Signer().Verify(signed)
	if err!=nil{t.Fatal(err)}
	root:=httptest.NewRequest(http.MethodGet,"https://relay.example/Videos/test/stream.m3u8?"+url.Values{grantParameter:{signed}}.Encode(),nil)
	if one,two:=s.handler.filesGrantForRequest(root,accepted,fresh,version),s.handler.filesGrantForRequest(root,accepted,fresh,version);one!=signed||two!=signed{
		t.Fatal("root reload replaced exact accepted signed grant")
	}
	channel:=accounts.ID{43}
	link:=func()string{return s.handler.liveLink(root,channel,s.handler.filesGrantForRequest(root,accepted,fresh,version))("https://private.example/live/user/password/part.ts","part.ts")}
	if a,b:=link(),link();a!=b||strings.Contains(a,"private.example")||strings.Contains(a,"password"){t.Fatal("root playlist link was unstable or exposed origin")}
	accessOnly:=playback.Grant{Device:device.ID}
	if a,b:=s.handler.filesGrantForRequest(root,accessOnly,fresh,version),s.handler.filesGrantForRequest(root,accessOnly,fresh,version);a==""||a!=b{t.Fatal("token-only root grant was unstable")}

	// Production profile: all channels must survive with the guide disabled,
	// including when the client explicitly requests CurrentProgram.
	s.handler.ChannelsOnly = true
	s.library.UseChannelsOnly()
	views := get("/UserViews")
	var liveViews int
	for _, view := range views.Items {
		if view.CollectionType == "livetv" {
			liveViews++
			if view.Name != "Mega OTT (Live TV)" || view.Type != "UserView" || view.Id != liveTvViewID.String() {
				t.Fatal("commercial Live TV view identity or display name changed", view.Name, view.Type, view.Id)
			}
		}
	}
	if liveViews != 1 { t.Fatal("expected exactly one native Live TV view", liveViews) }
	savePrefs(map[string]string{"landing-livetv":"programs","homesection4":"livetv","homesection5":"nextup","fixture":"preserved"})
	checkLanding(preferencePath,"channels")
	prefs:=readPrefs(preferencePath)
	for _, key:=range []string{"homesection4","homesection5"} {
		if prefs[key]==nil || *prefs[key]!="none" {t.Fatal("disabled home section remained enabled",key)}
	}
	if prefs["fixture"]==nil || *prefs["fixture"]!="preserved" {t.Fatal("unrelated preference lost")}
	// Deliberately lock the EPG table. None of the following requests may
	// depend on it, even with 25k programmes still present in storage.
	locked,err:=s.pool.Begin(ctx)
	if err!=nil{t.Fatal(err)}
	defer locked.Rollback(ctx)
	if _,err=locked.Exec(ctx,"LOCK TABLE vivoapk_guide_programme_rows IN ACCESS EXCLUSIVE MODE");err!=nil{t.Fatal(err)}
	// The commercial menu uses authorized native groups and preserves IDs.
	var grouped struct { QueryResult; Groups []commercialChannelGroup }
	if code:=s.get(t,"/LiveTv/Channels?VivoAPKGroups=true",token,&grouped);code!=http.StatusOK || len(grouped.Groups)!=groups || len(grouped.Items)!=0 || grouped.TotalRecordCount!=count {t.Fatal("native group projection",code,len(grouped.Groups))}
	totalGrouped:=0
	for i,g:=range grouped.Groups {
		if g.Id=="" || g.Name!=fmt.Sprintf("Fixture group %03d",i+1) || g.Count<1 {t.Fatal("group name/order/count",g)}
		totalGrouped+=g.Count
	}
	if totalGrouped!=count {t.Fatal("group counts do not cover the lineup")}
	g:=grouped.Groups[1]
	page:=get("/LiveTv/Channels?VivoAPKGroup="+url.QueryEscape(g.Id)+"&Limit=10")
	if page.TotalRecordCount!=g.Count || len(page.Items)!=10 || page.Items[0].Id!=plain.Items[grouped.Groups[0].Count].Id {t.Fatal("group filter changed native IDs or order")}
	if unknown:=get("/LiveTv/Channels?VivoAPKGroup=unknown&Limit=10");unknown.TotalRecordCount!=0 || len(unknown.Items)!=0 {t.Fatal("unknown group leaked channels")}
	t.Log("COMMERCIAL_NATIVE_PROVIDER_GROUPS=PASS")
	channelsOnly:=get("/LiveTv/Channels?StartIndex=0&Fields=PrimaryImageAspectRatio&EnableImageTypes=Primary&AddCurrentProgram=true")
	if channelsOnly.TotalRecordCount!=count || len(channelsOnly.Items)!=count {t.Fatal("channels-only lineup truncated")}
	for i,item:=range channelsOnly.Items {
		if item.Id!=plain.Items[i].Id || item.Type!="TvChannel" || item.CurrentProgram!=nil {t.Fatalf("channel %d changed or still requires guide",i)}
		// 100's logo existed only in XMLTV; do not make a guide request
		// for it in the channels-only deployment.
		if i!=99 && i!=count-1 && !strings.Contains(item.ImageTags["Primary"],artworkSeparator) {t.Fatalf("provider logo missing at %d",i)}
	}
	for _, path:=range []string{"/LiveTv/Programs?IsAiring=true", "/LiveTv/Programs/Recommended?IsAiring=true", "/Shows/NextUp"} {
		result:=get(path)
		if len(result.Items)!=0 || result.TotalRecordCount!=0 {t.Fatal("disabled feature returned items",path)}
	}
	if status,_:=s.call(http.MethodGet,"/LiveTv/Programs/"+p.Items[0].Id,app("phone",token),nil);status!=http.StatusNotFound {t.Fatal("cached programme still reachable",status)}
	if err=locked.Rollback(ctx);err!=nil{t.Fatal(err)}
	fetchLogo(channelsOnly.Items[0].Id,channelsOnly.Items[0].ImageTags["Primary"])
	t.Log("COMMERCIAL_NATIVE_CHANNELS_ONLY=PASS (full lineup, EPG table locked, no programmes, home sections disabled)")

	// Exercise the real grid query with the existing authenticated test
	// device, whose app label is not a recognized Jellyfin client name.
	// Use the native Items page-size default, not an app-specific policy.
	checkGrid:=func(start,size int,explicit string){
		t.Helper()
		path:=fmt.Sprintf("/LiveTv/Channels?StartIndex=%d&Fields=PrimaryImageAspectRatio&EnableImageTypes=Primary%s",start,explicit)
		got:=get(path)
		want:=min(size,max(0,count-start))
		if got.StartIndex!=start||got.TotalRecordCount!=count||len(got.Items)!=want{t.Fatalf("native grid page start=%d size=%d total=%d expected page=%d",start,len(got.Items),got.TotalRecordCount,want)}
		for i,item:=range got.Items{
			if item.Id!=plain.Items[start+i].Id||item.Type!="TvChannel"||item.CurrentProgram!=nil{t.Fatal("grid changed channel identity or required EPG")}
		}
	}
	checkGrid(0,defaultPageSize,"")
	checkGrid(defaultPageSize,defaultPageSize,"")
	checkGrid(7500,defaultPageSize,"")
	checkGrid(7600,defaultPageSize,"")
	checkGrid(count,defaultPageSize,"")
	checkGrid(25,25,"&Limit=25")
	if full:=get("/LiveTv/Channels");full.TotalRecordCount!=count||len(full.Items)!=count{t.Fatal("whole lineup API changed")}
	if full:=get("/LiveTv/Channels?StartIndex=0&Fields=PrimaryImageAspectRatio&EnableImageTypes=Primary&Limit=-1");full.TotalRecordCount!=count||len(full.Items)!=count{t.Fatal("explicit unlimited lineup changed")}
	t.Log("COMMERCIAL_CHANNEL_GRID_SHARED_PAGING=PASS (native Items default, existing authenticated device, exact query, full total, explicit limit and native lineup preserved)")


	if code,_:=s.call(http.MethodPost,"/Sessions/Logout",app("phone",token),nil);code!=http.StatusNoContent{t.Fatal("logout",code)}
	if code,_:=s.call(http.MethodGet,"/LiveTv/Channels",app("phone",token),nil);code==http.StatusOK{t.Fatal("revoked client could still list live TV")}
	if code,_:=s.call(http.MethodGet,"/LiveTv/Channels?VivoAPKGroups=true",app("phone",token),nil);code==http.StatusOK{t.Fatal("revoked client could still list groups")}
	t.Logf("COMMERCIAL_LIVE_HTTP=PASS channels=%d EPG=%d optional_current=%d",count,mapped,guided)
}
