package jellyfin

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/mosaic"
	"github.com/moodiness/polyfin/internal/secrets"
	"github.com/moodiness/polyfin/internal/stremio/reachtest"
)

// Real HTTP routes, native item listings and native device grants. The
// confined client maps only documented fixture addresses to local servers.
func TestSubscriptionArtworkHTTP(t *testing.T) {
	var user accounts.User
	var normal, smart addons.Addon
	var network *reachtest.Network
	box,err:=secrets.New(bytes.Repeat([]byte{9},secrets.KeySize))
	if err!=nil{t.Fatal(err)}
	s := newServerSealingAddons(t,10,"ffprobe-not-installed","ffmpeg-not-installed",nil,box,true,func(o *Options,_ *pgxpool.Pool){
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
	user,_,err=s.store.ProviderUser(ctx,accounts.ProviderIdentity{Issuer:accounts.MegaOTTIssuer,Subject:"fixture-art-sub",Name:"fixture-art",ExactSubjectOnly:true},true)
	if err!=nil{t.Fatal(err)}
	user,err=s.store.UpdateUser(ctx,user.ID,accounts.UserChanges{PersonalAddons:new(true),UseSharedAddons:new(false),IsHidden:new(true),RemoteAccess:new(true),LiveTv:new(true),MaxPlaybacks:new(1),EndsAt:new(time.Now().Add(time.Hour))},nil)
	if err!=nil{t.Fatal(err)}
	png:=picture(t,20,30,255)
	var deadHits, deadMovieHits atomic.Int64
	art:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if r.URL.Path=="/dead.png"{deadHits.Add(1);http.NotFound(w,r);return}
		if r.URL.Path=="/dead-movie-backdrop.png"{deadMovieHits.Add(1);http.NotFound(w,r);return}
		if r.URL.Path!="/poster.png" && r.URL.Path!="/logo.png"{http.NotFound(w,r);return}
		if r.Header.Get("Authorization")!="" || r.URL.RawQuery!=""{t.Error("private authorization sent to artwork host")}
		w.Header().Set("Content-Type","image/png")
		_,_=w.Write(png)
	}))
	t.Cleanup(art.Close)
	artBase:=network.Public(t,art.URL)
	var reduced atomic.Bool
	registration:=map[string]iptv.NewSource{}
	add:=func(name string)addons.Addon{
		t.Helper()
		provider:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
			if r.URL.Path!="/player_api.php"||r.URL.Query().Get("username")!="user"||r.URL.Query().Get("password")!="secret"{http.NotFound(w,r);return}
			var v any
			switch r.URL.Query().Get("action"){
			case "":
				v=map[string]any{"user_info":map[string]any{"auth":1,"max_connections":"1","allowed_output_formats":[]string{"ts"}}}
			case "get_live_categories":
				if name=="Normal" && reduced.Load() {
					v=[]map[string]any{{"category_id":"2","category_name":"Reduced"}}
				} else {
					v=[]map[string]any{{"category_id":"1","category_name":"Fixture"}}
				}
			case "get_vod_categories","get_series_categories":
				v=[]map[string]any{{"category_id":"1","category_name":"Fixture"}}
			case "get_live_streams":
				if name=="Normal" && reduced.Load() {
					v=[]map[string]any{{"stream_id":20,"name":"Replacement Channel","stream_icon":artBase+"/logo.png","category_id":"2","num":1}}
				} else {
					v=[]map[string]any{{"stream_id":10,"name":name+" Channel","stream_icon":artBase+"/logo.png","category_id":"1","num":1}}
				}
			case "get_vod_streams":
				v=[]map[string]any{{"stream_id":11,"name":name+" Movie","stream_icon":artBase+"/poster.png","category_id":"1","container_extension":"mp4"}}
			case "get_series":
				v=[]map[string]any{{"series_id":12,"name":name+" Series","cover":artBase+"/poster.png","category_id":"1"}}
			case "get_vod_info":
				v=map[string]any{"info":map[string]any{"movie_image":artBase+"/poster.png","backdrop_path":[]string{artBase+"/dead-movie-backdrop.png"}},"movie_data":map[string]any{"stream_id":11,"name":name+" Movie","container_extension":"mp4"}}
			case "get_series_info":
				// One episode with its own image, another with only the
				// series' existing poster: the reported home-row case.
				v=map[string]any{
					"info":map[string]any{"cover":artBase+"/poster.png"},
					"episodes":map[string]any{"1":[]map[string]any{
						{"id":"13","episode_num":1,"title":"Without thumbnail","container_extension":"mp4","info":map[string]any{"duration_secs":2700,"releasedate":"2020-01-01"}},
						{"id":"14","episode_num":2,"title":"With thumbnail","container_extension":"mp4","info":map[string]any{"movie_image":artBase+"/logo.png","duration_secs":2700,"releasedate":"2020-01-02"}},
						{"id":"15","episode_num":3,"title":"Dead thumbnail","container_extension":"mp4","info":map[string]any{"movie_image":artBase+"/dead.png","duration_secs":2700,"releasedate":"2020-01-03"}},
					}},
				}
			default: http.NotFound(w,r);return
			}
			_ = json.NewEncoder(w).Encode(v)
		}))
		t.Cleanup(provider.Close)
		spec:=iptv.NewSource{Name:name,Account:iptv.Account{Kind:addons.KindXtream,Server:network.Public(t,provider.URL),Username:"user",Password:"secret"},Options:&iptv.OptionsPatch{LiveTv:new(true),Movies:new(true),Series:new(true)},InitiallyDisabled:true,StableSubscription:true}
		registration[name]=spec
		a,err:=s.iptv.Add(ctx,addons.Personal(user.ID),spec,true)
		if err!=nil||a.Enabled{t.Fatal("confined staged artwork source",err)}
		a,err=s.addons.SetEnabled(ctx,addons.Personal(user.ID),a.ID,true)
		if err!=nil{t.Fatal(err)}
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
	requestArtwork:=func(path,token,device string)(int,http.Header,[]byte){
		t.Helper()
		req,err:=http.NewRequestWithContext(ctx,http.MethodGet,s.url+path,nil)
		if err!=nil{t.Fatal(err)}
		if token!=""{req.Header.Set("Authorization",app(device,token))}
		res,err:=testClient.Do(req)
		if err!=nil{t.Fatal(err)}
		defer res.Body.Close()
		body,err:=io.ReadAll(res.Body)
		if err!=nil{t.Fatal(err)}
		return res.StatusCode,res.Header.Clone(),body
	}
	fetch:=func(path,token,device string,want int)(http.Header,[]byte){
		t.Helper()
		status,header,body:=requestArtwork(path,token,device)
		if status!=want{t.Fatalf("artwork response=%d want=%d",status,want)}
		if want==http.StatusOK && (!strings.Contains(header.Get("Cache-Control"),"no-store")||!strings.Contains(header.Get("Content-Type"),"image/")||len(body)==0){t.Fatal("private artwork response or cache policy invalid")}
		return header,body
	}
	// Exercise actual signed library artwork through the original HTTP route.
	s.handler.ChannelsOnly=true
	var views QueryResult
	if code:=s.get(t,"/UserViews",phoneToken,&views);code!=http.StatusOK { t.Fatal("commercial library views",code) }
	if len(views.Items)<3 || views.Items[0].CollectionType!="livetv" || views.Items[1].CollectionType!="movies" || views.Items[2].CollectionType!="tvshows" {
		t.Fatal("commercial native default must be TV, movies, series")
	}
	want:=map[string]string{"movies":mosaic.EmblemVivoMovies,"tvshows":mosaic.EmblemVivoSeries,"livetv":mosaic.EmblemVivoLive}
	names:=map[string]string{"movies":"Filmes","tvshows":"Séries","livetv":"TV ao vivo"}
	for _,view:=range views.Items {
		emblem,ok:=want[view.CollectionType]
		if !ok { continue }
		delete(want,view.CollectionType)
		if view.Name!=names[view.CollectionType] {t.Fatalf("native commercial view name: %q",view.Name)}
		wantType := "CollectionFolder"
		if view.CollectionType == "livetv" { wantType = "UserView" }
		if view.Type != wantType { t.Fatalf("native commercial view type: %q", view.Type) }
		var details BaseItemDto
		if code:=s.get(t,"/Items/"+view.Id,phoneToken,&details);code!=http.StatusOK||details.Name!=view.Name||details.Id!=view.Id{t.Fatalf("native view details name/identity: status=%d name=%q",code,details.Name)}
		if details.ImageTags["Primary"]!=view.ImageTags["Primary"]{t.Fatal("native view details artwork differs from listing",view.CollectionType)}
		// Native lookup-by-identifier uses the same item presentation.
		var byID QueryResult
		if code:=s.get(t,"/Items?Ids="+view.Id,phoneToken,&byID);code!=http.StatusOK||len(byID.Items)!=1||byID.Items[0].Name!=view.Name||byID.Items[0].Id!=view.Id{t.Fatalf("native view lookup name/identity: status=%d",code)}
		raw,signed:=paths(view)
		tag:=view.ImageTags["Primary"]
		if !strings.HasPrefix(tag,library.ImageTag(library.EmblemImage(emblem).URL())+artworkSeparator) {
			t.Fatal("commercial tile tag",view.CollectionType)
		}
		resp,err:=testClient.Get(s.url+signed)
		if err!=nil {t.Fatal(err)}
		img,decodeErr:=jpeg.Decode(resp.Body)
		resp.Body.Close()
		if resp.StatusCode!=http.StatusOK || decodeErr!=nil || img.Bounds().Dx()!=1920 || img.Bounds().Dy()!=1080 {t.Fatal("native tile decode",view.CollectionType,resp.StatusCode,decodeErr)}
		fetch(raw,"","",http.StatusNotFound)
		fetch(signed,tvToken,"tv",http.StatusNotFound)
	}
	if len(want)!=0 {t.Fatal("commercial library missing",want)}
	// Reproduce Jellyfin's actual /UserItems/Resume home query. No fake
	// thumbnails, media playback, new endpoint, or cross-device grant.
	var episodes QueryResult
	if code:=s.get(t,"/Shows/"+phone[1].Id+"/Episodes",phoneToken,&episodes);code!=http.StatusOK||len(episodes.Items)!=3{
		t.Fatalf("fixture series episodes missing: status=%d count=%d",code,len(episodes.Items))
	}
	for _,episode:=range episodes.Items {
		if code,_:=s.call(http.MethodPost,"/UserItems/"+episode.Id+"/UserData",app("phone",phoneToken),map[string]any{"PlayCount":1,"PlaybackPositionTicks":int64(1200000000)});code!=http.StatusOK{t.Fatal("fixture episode resume",code)}
	}
	var resumes QueryResult
	if code:=s.get(t,"/UserItems/Resume?IncludeItemTypes=Episode&Fields=PrimaryImageAspectRatio&EnableImageTypes=Primary,Backdrop,Thumb&EnableTotalRecordCount=false",phoneToken,&resumes);code!=http.StatusOK||len(resumes.Items)!=3{
		t.Fatalf("native episode resume listing: status=%d count=%d",code,len(resumes.Items))
	}
	// Filter by the real series and keep both the page order and the device grant.
	for _, tc := range []struct {
		token string
		want  int
	}{{phoneToken, 3}, {tvToken, 0}} {
		var page QueryResult
		path := "/UserItems/Resume?IncludeItemTypes=Episode&StartIndex=1&Limit=1&ParentId=" + phone[1].Id
		if code := s.get(t, path, tc.token, &page); code != http.StatusOK || page.TotalRecordCount != tc.want {
			t.Fatalf("device series history: status=%d total=%d expected=%d", code, page.TotalRecordCount, tc.want)
		}
		if tc.want == 0 && len(page.Items) != 0 {
			t.Fatal("a different device received the phone's episode")
		}
		if tc.want > 0 && (len(page.Items) != 1 || page.Items[0].Id != resumes.Items[1].Id || page.Items[0].UserData.PlaybackPositionTicks != 1200000000) {
			t.Fatal("series page changed the selected episode or its resume point")
		}
	}
	var deadEpisodePath string
	for _,episode:=range resumes.Items{
		if episode.UserData.PlaybackPositionTicks!=1200000000{t.Fatal("episode progress changed")}
		if episode.IndexNumber!=nil && *episode.IndexNumber==1{
			if episode.ImageTags["Primary"]!=""||episode.PrimaryImageItemId!=phone[1].Id||episode.PrimaryImageTag==""||episode.PrimaryImageTag!=episode.SeriesPrimaryImageTag{t.Fatal("missing native landscape fallback reference")}
			path:="/Items/"+episode.PrimaryImageItemId+"/Images/Primary?tag="+url.QueryEscape(episode.PrimaryImageTag)
			fetch(path,"","",http.StatusOK)
			fetch(path,tvToken,"tv",http.StatusNotFound)
		}else if episode.IndexNumber!=nil && *episode.IndexNumber==3{
			if episode.ImageTags["Primary"]==""{t.Fatal("dead thumbnail fixture not advertised")}
			_,deadEpisodePath=paths(episode)
		}else{
			if episode.ImageTags["Primary"]==""||episode.PrimaryImageTag!=""{t.Fatal("real episode thumbnail replaced")}
			_,signed:=paths(episode)
			fetch(signed,"","",http.StatusOK)
		}
	}
	// The actual native Home renderer prefers a listed Backdrop, then
	// Primary. A failed provider image must return the real authorized
	// alternative instead of a black card. Use fresh signed native URLs.
	if deadEpisodePath==""{t.Fatal("missing dead episode fixture")}
	beforeDead:=deadHits.Load()
	fetch(deadEpisodePath,tvToken,"tv",http.StatusNotFound)
	if deadHits.Load()!=beforeDead{t.Fatal("foreign device reached provider artwork")}
	episodeHeader,episodeBytes:=fetch(deadEpisodePath,"","",http.StatusOK)
	if deadHits.Load()<=beforeDead{t.Fatal("dead thumbnail fallback was not exercised")}
	_,seriesPrimary:=paths(phone[1])
	seriesHeader,seriesBytes:=fetch(seriesPrimary,"","",http.StatusOK)
	if !bytes.Equal(episodeBytes,seriesBytes)||episodeHeader.Get("ETag")==""||episodeHeader.Get("ETag")!=seriesHeader.Get("ETag"){t.Fatal("failed episode did not receive its actual series poster")}
	// The native dead-image cache is URL-keyed. Use distinct failed
	// provider URLs for episode and movie so the previous request cannot
	// suppress the movie's backdrop before the real Home query sees it.
	var movie BaseItemDto
	if code:=s.get(t,"/Items/"+phone[0].Id,phoneToken,&movie);code!=http.StatusOK{t.Fatal("movie details",code)}
	if len(movie.BackdropImageTags)==0{t.Fatal("movie backdrop fixture missing")}
	if !strings.HasPrefix(movie.BackdropImageTags[0],library.ImageTag(artBase+"/dead-movie-backdrop.png")+artworkSeparator){t.Fatal("movie did not advertise its distinct signed backdrop")}
	if code,_:=s.call(http.MethodPost,"/UserItems/"+movie.Id+"/UserData",app("phone",phoneToken),map[string]any{"PlayCount":1,"PlaybackPositionTicks":int64(1200000000)});code!=http.StatusOK{t.Fatal("movie resume",code)}
	var movieResume QueryResult
	if code:=s.get(t,"/UserItems/Resume?IncludeItemTypes=Movie&Fields=PrimaryImageAspectRatio&EnableImageTypes=Primary,Backdrop,Thumb&EnableTotalRecordCount=false",phoneToken,&movieResume);code!=http.StatusOK||len(movieResume.Items)!=1||movieResume.Items[0].Id!=movie.Id||movieResume.Items[0].UserData.PlaybackPositionTicks!=1200000000{t.Fatal("native movie resume identity/history changed",code)}
	resumeMovie:=movieResume.Items[0]
	if len(resumeMovie.BackdropImageTags)==0||resumeMovie.BackdropImageTags[0]!=movie.BackdropImageTags[0]{t.Fatal("native resume backdrop missing before download")}
	moviePath:="/Items/"+resumeMovie.Id+"/Images/Backdrop?tag="+url.QueryEscape(resumeMovie.BackdropImageTags[0])
	beforeMovieDead:=deadMovieHits.Load()
	fetch(moviePath,tvToken,"tv",http.StatusNotFound)
	if deadMovieHits.Load()!=beforeMovieDead{t.Fatal("foreign device reached movie backdrop")}
	// Native lookup may fail before downloading (the listing and the
	// artwork resolver can have different available metadata), or the
	// provider may return 404. Either failure must reproduce the black
	// card without our recovery, and neither requires another upstream
	// request if the native negative cache already knows the failure.
	// Disable only the commercial presentation switch in this isolated
	// fixture; the original subscription image authorization remains.
	s.handler.ChannelsOnly=false
	nativeStatus,nativeHeader,_:=requestArtwork(moviePath,"","")
	s.handler.ChannelsOnly=true
	if !retryCommercialArtwork(nativeStatus)||strings.HasPrefix(nativeHeader.Get("Content-Type"),"image/"){t.Fatalf("native movie backdrop did not reproduce missing artwork: status=%d",nativeStatus)}
	t.Logf("native movie backdrop before fallback: status=%d origin_attempts=%d",nativeStatus,deadMovieHits.Load()-beforeMovieDead)
	movieHeader,movieBytes:=fetch(moviePath,"","",http.StatusOK)
	_,moviePrimary:=paths(resumeMovie)
	primaryHeader,primaryBytes:=fetch(moviePrimary,"","",http.StatusOK)
	if !bytes.Equal(movieBytes,primaryBytes)||!bytes.Equal(primaryBytes,png)||movieHeader.Get("ETag")==""||movieHeader.Get("ETag")!=primaryHeader.Get("ETag"){t.Fatal("movie fallback did not return the actual native movie poster")}
	// Authorization must still hold after a successful recovery.
	fetch(moviePath,tvToken,"tv",http.StatusNotFound)
	t.Log("COMMERCIAL_FAILED_RESUME_ARTWORK_FALLBACK=PASS")
	t.Log("COMMERCIAL_NATIVE_LIBRARY_NAMES_AND_EPISODE_RESUME_ARTWORK=PASS")
	s.handler.ChannelsOnly=false
	t.Log("COMMERCIAL_NATIVE_LIBRARY_ARTWORK=PASS")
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
	// Mark the film, series and channel through the original Jellyfin HTTP
	// API; set the film's history/resume using its native user data route.
	phoneSocket, _, err := s.openSocket(t, phoneToken)
	if err != nil { t.Fatal(err) }
	tvSocket, _, err := s.openSocket(t, tvToken)
	if err != nil { t.Fatal(err) }
	for _, socket := range []*appSocket{phoneSocket,tvSocket} {
		if got:=socket.next(t);got.MessageType!="ForceKeepAlive"{t.Fatal("native keepalive missing",got.MessageType)}
		if got:=socket.next(t);got.MessageType!="LibraryChanged"{t.Fatal("native catalogue notification missing",got.MessageType)}
	}
	if status,_:=s.call(http.MethodPost,"/UserFavoriteItems/"+fresh[0].Id,app("phone",phoneToken),nil);status!=http.StatusOK{t.Fatal("favorite rejected",status)}
	change:=phoneSocket.changed(t)
	if len(change.UserDataList)!=1 || change.UserDataList[0].ItemId!=fresh[0].Id || !change.UserDataList[0].IsFavorite {
		t.Fatal("source-bound personal notification incorrect")
	}
	tvSocket.quiet(t)
	_ = phoneSocket.conn.CloseNow()
	_ = tvSocket.conn.CloseNow()
	for _,item:=range fresh[1:]{
		if status,_:=s.call(http.MethodPost,"/UserFavoriteItems/"+item.Id,app("phone",phoneToken),nil);status!=http.StatusOK{t.Fatal("favorite rejected",status)}
	}
	if status,_:=s.call(http.MethodPost,"/UserItems/"+fresh[0].Id+"/UserData",app("phone",phoneToken),map[string]any{"PlayCount":3,"PlaybackPositionTicks":int64(1200000000)});status!=http.StatusOK{t.Fatal("personal playback data rejected",status)}
	if err:=s.store.EndProviderSubscription(ctx,user.ID,accounts.MegaOTTIssuer,"fixture-art-sub",time.Now().Add(-time.Second));err!=nil{t.Fatal(err)}
	for _, list:=range [][]BaseItemDto{fresh,tv}{
		for _, item:=range list{_,signed:=paths(item);fetch(signed,"","",http.StatusNotFound)}
	}
	// Exactly the production native removal path, including leftover cleanup.
	s.addons.SetCleanup(s.library.CleanRemoved)
	scope:=addons.Personal(user.ID)
	oldNormal,oldSmart:=normal.ID,smart.ID
	for _, id:=range []accounts.ID{oldNormal,oldSmart}{
		if _,err:=s.addons.SetEnabled(ctx,scope,id,false);err!=nil{t.Fatal(err)}
		if _,err:=s.addons.Remove(ctx,scope,id);err!=nil{t.Fatal(err)}
		var rows int
		if err:=s.pool.QueryRow(ctx,"SELECT count(*) FROM vivoapk_iptv_titles WHERE addon_id=$1",id).Scan(&rows);err!=nil||rows!=0{t.Fatal("retired catalogue remains",err)}
	}
	user,err=s.store.UpdateUser(ctx,user.ID,accounts.UserChanges{EndsAt:new(time.Now().Add(time.Hour))},nil)
	if err!=nil{t.Fatal(err)}
	renew:=func(name string,expected accounts.ID)addons.Addon{
		t.Helper()
		a,err:=s.iptv.Add(ctx,scope,registration[name],true)
		if err!=nil||a.ID!=expected||a.Enabled{t.Fatal("same verified source lost native identity",err)}
		a,err=s.addons.SetEnabled(ctx,scope,a.ID,true)
		if err!=nil{t.Fatal(err)}
		return a
	}
	normal,smart=renew("Normal",oldNormal),renew("Smart",oldSmart)
	renewedToken:=s.signIn("fixture-art","phone")
	renewed:=items(renewedToken)
	for n,item:=range renewed{
		if item.Id!=fresh[n].Id{t.Fatal("native item identity changed on exact-source renewal")}
		var data UserItemData
		if code:=s.get(t,"/UserItems/"+item.Id+"/UserData",renewedToken,&data);code!=http.StatusOK||!data.IsFavorite{t.Fatalf("native favorite lost: status=%d",code)}
		if n==0&&(data.PlayCount!=3||data.PlaybackPositionTicks!=1200000000){t.Fatal("native history/resume lost")}
		_,oldTag:=paths(fresh[n])
		fetch(oldTag,"","",http.StatusNotFound)
	}
	if code,_:=s.call(http.MethodGet,"/Users/Me",app("phone",phoneToken),nil);code!=http.StatusUnauthorized{t.Fatal("retired token revived")}
	otherToken:=s.signIn("fixture-art","tv")
	for _,item:=range items(otherToken){
		var data UserItemData
		if code:=s.get(t,"/UserItems/"+item.Id+"/UserData",otherToken,&data);code!=http.StatusOK||data.IsFavorite{t.Fatal("personal state crossed origin")}
	}
	t.Log("EXACT_SOURCE_RENEWAL_PERSONAL_DATA=PASS")

	// Refresh the exact device-bound catalogue through the original importer.
	// Age only the isolated fixture's timestamp past the manual cooldown.
	s.handler.ChannelsOnly=true
	if _,err:=s.pool.Exec(ctx,"UPDATE iptv_sources SET checked_at=$2 WHERE addon_id=$1",normal.ID,time.Now().Add(-2*time.Minute));err!=nil{t.Fatal(err)}
	reduced.Store(true)
	const refresh="/Polyfin/LiveTv/Refresh"
	if status,_:=s.call(http.MethodPost,refresh,app("phone",phoneToken),nil);status!=http.StatusUnauthorized{t.Fatal("retired token allowed refresh",status)}
	if status,_:=s.call(http.MethodPost,refresh+"?sourceId="+smart.ID.String(),app("phone",renewedToken),nil);status!=http.StatusOK{t.Fatal("bound refresh failed",status)}
	var groups struct{ Groups []commercialChannelGroup; TotalRecordCount int }
	if status:=s.get(t,"/LiveTv/Channels?VivoAPKGroups=true&AddCurrentProgram=false",renewedToken,&groups);status!=http.StatusOK||groups.TotalRecordCount!=1||len(groups.Groups)!=1||groups.Groups[0].Name!="Reduced"{t.Fatal("removed group remains or replacement missing",status,groups)}
	newPhone:=items(renewedToken)
	if newPhone[0].Id!=renewed[0].Id||newPhone[1].Id!=renewed[1].Id||newPhone[2].Id==renewed[2].Id||newPhone[2].Name!="Replacement Channel"{t.Fatal("catalogue replacement or VOD identity incorrect")}
	unchanged:=items(otherToken)
	for n,item:=range unchanged{if item.Id!=tv[n].Id{t.Fatal("refresh crossed device source")}}
	if status,_:=s.call(http.MethodPost,refresh,app("phone",renewedToken),nil);status!=http.StatusTooManyRequests{t.Fatal("manual refresh cooldown missing",status)}
	t.Log("COMMERCIAL_NATIVE_CATALOGUE_REFRESH_AND_ORDER=PASS")
}
