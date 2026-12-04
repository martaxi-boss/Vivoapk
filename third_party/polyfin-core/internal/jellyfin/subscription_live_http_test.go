package jellyfin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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
	now:=time.Now().UTC()
	at:=func(d time.Duration)string{return now.Add(d).Format("20060102150405 -0700")}
	var xml strings.Builder
	xml.WriteString("<tv>")
	streams:=make([]map[string]any,0,count)
	for i:=1;i<=count;i++{
		name:=fmt.Sprintf("Fixture TV %05d",i)
		row:=map[string]any{"stream_id":i,"name":name,"category_id":"1","num":i}
		if i<=mapped{
			id:=fmt.Sprintf("fixture-%05d",i)
			row["epg_channel_id"]=id
			fmt.Fprintf(&xml,"<channel id=\"%s\"><display-name>%s</display-name></channel>",id,name)
		}
		streams=append(streams,row)
	}
	for i:=1;i<=mapped;i++{
		fmt.Fprintf(&xml,"<programme channel=\"fixture-%05d\" start=\"%s\" stop=\"%s\"><title>Fixture programme %05d</title><category>Sports</category></programme>",i,at(-time.Hour),at(time.Hour),i)
	}
	xml.WriteString("</tv>")
	provider:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if r.URL.Query().Get("username")!="user"||r.URL.Query().Get("password")!="secret"{http.NotFound(w,r);return}
		if r.URL.Path=="/xmltv.php"{w.Header().Set("Content-Type","application/xml");fmt.Fprint(w,xml.String());return}
		if r.URL.Path!="/player_api.php"{http.NotFound(w,r);return}
		var v any
		switch r.URL.Query().Get("action"){
		case "":v=map[string]any{"user_info":map[string]any{"auth":1,"max_connections":"1","allowed_output_formats":[]string{"ts"}}}
		case "get_live_categories":v=[]map[string]any{{"category_id":"1","category_name":"Fixture TV"}}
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
	all:=get("/LiveTv/Channels")
	if all.TotalRecordCount!=count||len(all.Items)!=count{t.Fatal("EPG blocked or truncated the full channel list")}
	var guided,unguided int
	for i,item:=range all.Items{
		if item.Id!=plain.Items[i].Id{t.Fatal("channel identity changed with EPG")}
		if item.CurrentProgram!=nil{guided++}else{unguided++}
	}
	// The separate program call proves the full EPG independently of the
	// optional bounded enrichment on a slow runner.
	if guided!=mapped && guided!=0{t.Fatalf("partial current-program enrichment %d",guided)}
	if unguided<count-mapped{t.Fatal("unguided channels disappeared")}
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
	rec:=get("/LiveTv/Programs/Recommended?IsAiring=true&Limit=12&EnableTotalRecordCount=false")
	if len(rec.Items)!=12{t.Fatal("recommended programme page missing")}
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

	if code,_:=s.call(http.MethodPost,"/Sessions/Logout",app("phone",token),nil);code!=http.StatusNoContent{t.Fatal("logout",code)}
	if code,_:=s.call(http.MethodGet,"/LiveTv/Channels",app("phone",token),nil);code==http.StatusOK{t.Fatal("revoked client could still list live TV")}
	t.Logf("COMMERCIAL_LIVE_HTTP=PASS channels=%d EPG=%d optional_current=%d",count,mapped,guided)
}
