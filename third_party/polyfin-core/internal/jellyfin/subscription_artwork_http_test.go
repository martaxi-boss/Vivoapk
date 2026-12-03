package jellyfin

import (
	"context"
	"encoding/json"
	"io"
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
	"github.com/moodiness/polyfin/internal/stremio/reachtest"
)

// Real HTTP routes, native item listings and native device grants. The
// confined client maps only documented fixture addresses to local servers.
func TestSubscriptionArtworkHTTP(t *testing.T) {
	var user accounts.User
	var normal, smart addons.Addon
	var network *reachtest.Network
	s := newProbingServer(t,10,"ffprobe-not-installed",func(o *Options,_ *pgxpool.Pool){
		network=reachtest.New(o.Stremio)
		o.SubscriptionUser=func(u accounts.User)bool{return u.ProviderOnly && u.ProviderIssuer==accounts.MegaOTTIssuer && !u.Refused(time.Now())}
		o.SubscriptionLogin=func(_ context.Context,name,password string,d accounts.DeviceInfo,_ string)(accounts.User,error){
			if name!="fixture-art"||password!="correct horse"{return accounts.User{},accounts.ErrInvalidCredentials}
			u:=user
			u.LoginSource=normal.ID
			if d.DeviceID=="tv-id"{u.LoginSource=smart.ID}
			return u,nil
		}
	})
	ctx:=t.Context()
	settings:=s.store.Settings()
	settings.PersonalAddons=true
	if _,err:=s.store.UpdateSettings(ctx,settings);err!=nil{t.Fatal(err)}
	var err error
	user,_,err=s.store.ProviderUser(ctx,accounts.ProviderIdentity{Issuer:accounts.MegaOTTIssuer,Subject:"fixture-art-sub",Name:"fixture-art",ExactSubjectOnly:true},true)
	if err!=nil{t.Fatal(err)}
	user,err=s.store.UpdateUser(ctx,user.ID,accounts.UserChanges{PersonalAddons:new(true),UseSharedAddons:new(false),IsHidden:new(true),RemoteAccess:new(true),LiveTv:new(true),MaxPlaybacks:new(1),EndsAt:new(time.Now().Add(time.Hour))},nil)
	if err!=nil{t.Fatal(err)}
	png:=picture(t,20,30,255)
	art:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if r.URL.Path!="/poster.png" && r.URL.Path!="/logo.png"{http.NotFound(w,r);return}
		if r.Header.Get("Authorization")!="" || r.URL.RawQuery!=""{t.Error("private authorization sent to artwork host")}
		w.Header().Set("Content-Type","image/png")
		_,_=w.Write(png)
	}))
	t.Cleanup(art.Close)
	artBase:=network.Public(t,art.URL)
	add:=func(name string)addons.Addon{
		t.Helper()
		provider:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
			if r.URL.Path!="/player_api.php"||r.URL.Query().Get("username")!="user"||r.URL.Query().Get("password")!="secret"{http.NotFound(w,r);return}
			var v any
			switch r.URL.Query().Get("action"){
			case "":
				v=map[string]any{"user_info":map[string]any{"auth":1,"max_connections":"1","allowed_output_formats":[]string{"ts"}}}
			case "get_live_categories","get_vod_categories","get_series_categories":
				v=[]map[string]any{{"category_id":"1","category_name":"Fixture"}}
			case "get_live_streams":
				v=[]map[string]any{{"stream_id":10,"name":name+" Channel","stream_icon":artBase+"/logo.png","category_id":"1","num":1}}
			case "get_vod_streams":
				v=[]map[string]any{{"stream_id":11,"name":name+" Movie","stream_icon":artBase+"/poster.png","category_id":"1","container_extension":"mp4"}}
			case "get_series":
				v=[]map[string]any{{"series_id":12,"name":name+" Series","cover":artBase+"/poster.png","category_id":"1"}}
			default: http.NotFound(w,r);return
			}
			_ = json.NewEncoder(w).Encode(v)
		}))
		t.Cleanup(provider.Close)
		a,err:=s.iptv.Add(ctx,addons.Personal(user.ID),iptv.NewSource{Name:name,Account:iptv.Account{Kind:addons.KindXtream,Server:network.Public(t,provider.URL),Username:"user",Password:"secret"},Options:&iptv.OptionsPatch{LiveTv:new(true),Movies:new(true),Series:new(true)}},true)
		if err!=nil{t.Fatal("confined synthetic artwork source",err)}
		return a
	}
	normal,smart=add("Normal"),add("Smart")
	phoneToken,tvToken:=s.signIn("fixture-art","phone"),s.signIn("fixture-art","tv")
	items:=func(token string)[]BaseItemDto{
		t.Helper()
		var result []BaseItemDto
		views:=s.viewsByType(t,token)
		for _, kind:=range []string{"movies","tvshows"}{
			var page QueryResult
			if views[kind]==""||s.get(t,"/Items?ParentId="+views[kind]+"&Limit=10",token,&page)!=http.StatusOK||len(page.Items)!=1{
				t.Fatalf("native %s artwork listing missing",kind)
			}
			result=append(result,page.Items[0])
		}
		var channels QueryResult
		if s.get(t,"/LiveTv/Channels",token,&channels)!=http.StatusOK||len(channels.Items)!=1{t.Fatal("native channel logo listing missing")}
		return append(result,channels.Items[0])
	}
	phone,tv:=items(phoneToken),items(tvToken)
	paths:=func(item BaseItemDto)(string,string){
		t.Helper()
		tag:=item.ImageTags["Primary"]
		if !strings.Contains(tag,artworkSeparator){t.Fatal("native item did not receive a device-scoped tag")}
		base:="/Items/"+item.Id+"/Images/Primary"
		return base,base+"?tag="+url.QueryEscape(tag)
	}
	fetch:=func(path,token,device string,want int){
		t.Helper()
		req,err:=http.NewRequestWithContext(ctx,http.MethodGet,s.url+path,nil)
		if err!=nil{t.Fatal(err)}
		if token!=""{req.Header.Set("Authorization",app(device,token))}
		res,err:=testClient.Do(req)
		if err!=nil{t.Fatal(err)}
		defer res.Body.Close()
		body,err:=io.ReadAll(res.Body)
		if err!=nil||res.StatusCode!=want{t.Fatalf("artwork response=%d want=%d err=%v",res.StatusCode,want,err)}
		if want==http.StatusOK && (!strings.Contains(res.Header.Get("Cache-Control"),"no-store")||!strings.Contains(res.Header.Get("Content-Type"),"image/")||len(body)==0){t.Fatal("private artwork response or cache policy invalid")}
	}
	var old []string
	for i,item:=range phone{
		raw,signed:=paths(item)
		otherRaw,otherSigned:=paths(tv[i])
		if item.Id==tv[i].Id{t.Fatal("different sources collapsed item IDs")}
		fetch(raw,"","",http.StatusNotFound)
		fetch(raw,phoneToken,"phone",http.StatusOK)
		fetch(signed,"","",http.StatusOK)
		fetch(signed,tvToken,"tv",http.StatusNotFound)
		fetch(otherRaw,phoneToken,"phone",http.StatusNotFound)
		fetch(otherSigned,"","",http.StatusOK)
		old=append(old,signed)
	}
	if status,_:=s.call(http.MethodPost,"/Sessions/Logout",app("phone",phoneToken),nil);status!=http.StatusNoContent{t.Fatal("native logout",status)}
	for _, path:=range old{fetch(path,"","",http.StatusNotFound)}
	phoneToken=s.signIn("fixture-art","phone")
	fresh:=items(phoneToken)
	for i,item:=range fresh{
		_,signed:=paths(item)
		fetch(signed,"","",http.StatusOK)
		fetch(old[i],"","",http.StatusNotFound)
	}
	if err:=s.store.EndProviderSubscription(ctx,user.ID,accounts.MegaOTTIssuer,"fixture-art-sub",time.Now().Add(-time.Second));err!=nil{t.Fatal(err)}
	for _, list:=range [][]BaseItemDto{fresh,tv}{
		for _, item:=range list{_,signed:=paths(item);fetch(signed,"","",http.StatusNotFound)}
	}
}
