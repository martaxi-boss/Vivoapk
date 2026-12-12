package jellyfin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/secrets"
	"github.com/moodiness/polyfin/internal/stremio/reachtest"
)

// Exercise the actual commercial path, rather than only testing signed
// URLs and null TS packets separately. The media is generated locally by
// the pinned native FFmpeg; no external provider or customer data is used.
func TestVivoAPKCommercialLivePlaybackHTTP(t *testing.T) {
	ffmpeg:=os.Getenv("POLYFIN_TEST_FFMPEG")
	if ffmpeg==""{t.Skip("POLYFIN_TEST_FFMPEG is not set")}
	ctx:=t.Context()
	dir:=t.TempDir()
	// A bounded HLS capture, with an end marker for reproducible probing.
	// The separate rolling HLS regression verifies ongoing reloads.
	cmd:=exec.CommandContext(ctx,ffmpeg,"-hide_banner","-loglevel","error","-f","lavfi","-i","testsrc2=size=320x180:rate=24:duration=6",
		"-f","lavfi","-i","sine=frequency=440:duration=6","-c:v","libx264","-g","48","-pix_fmt","yuv420p","-c:a","aac",
		"-f","hls","-hls_time","2","-hls_list_size","0","-hls_segment_filename",filepath.Join(dir,"part%03d.ts"),filepath.Join(dir,"capture.m3u8"))
	if out,err:=cmd.CombinedOutput();err!=nil{t.Fatalf("generate native media: %v %s",err,out)}
	playlist,err:=os.ReadFile(filepath.Join(dir,"capture.m3u8"))
	if err!=nil{t.Fatal(err)}
	segments:=map[string][]byte{}
	for _,line:=range strings.Split(string(playlist),"\n"){
		name:=strings.TrimSpace(line)
		if !strings.HasPrefix(name,"part")||!strings.HasSuffix(name,".ts"){continue}
		if filepath.Base(name)!=name{t.Fatal("unexpected fixture path")}
		data,err:=os.ReadFile(filepath.Join(dir,name))
		if err!=nil{t.Fatal(err)}
		segments[name]=data
	}
	if len(segments)<3{t.Fatal("fixture must contain at least three real segments")}
	var active,peak,hits atomic.Int32
	var reverseCategories atomic.Bool
	reverseCategories.Store(true)
	provider:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if r.URL.Path=="/player_api.php"{
			q:=r.URL.Query()
			if q.Get("username")!="user"||q.Get("password")!="secret"{http.NotFound(w,r);return}
			var v any
			switch q.Get("action"){
			case "":v=map[string]any{"user_info":map[string]any{"auth":1,"max_connections":"1","allowed_output_formats":[]string{"m3u8"}}}
			case "get_live_categories":
				categories:=[]map[string]any{{"category_id":"1","category_name":"Fixture A"},{"category_id":"2","category_name":"Fixture B"}}
				if reverseCategories.Load(){categories[0],categories[1]=categories[1],categories[0]}
				v=categories
			case "get_live_streams":v=[]map[string]any{{"stream_id":1,"name":"Fixture A","category_id":"1","num":1},{"stream_id":2,"name":"Fixture B","category_id":"2","num":2}}
			default:http.NotFound(w,r);return
			}
			_ = json.NewEncoder(w).Encode(v)
			return
		}
		name,ok:=strings.CutPrefix(r.URL.Path,"/live/user/secret/")
		if !ok||r.URL.RawQuery!=""{http.NotFound(w,r);return}
		n:=active.Add(1)
		defer active.Add(-1)
		for p:=peak.Load();n>p&&!peak.CompareAndSwap(p,n);p=peak.Load(){}
		hits.Add(1)
		if name=="1.m3u8"||name=="2.m3u8"{
			w.Header().Set("Content-Type","application/vnd.apple.mpegurl")
			_,_=w.Write(playlist)
			return
		}
		if data,ok:=segments[name];ok{
			w.Header().Set("Content-Type","video/mp2t")
			http.ServeContent(w,r,name,time.Time{},bytes.NewReader(data))
			return
		}
		http.NotFound(w,r)
	}))
	t.Cleanup(provider.Close)
	var user accounts.User
	var origin addons.Addon
	var network *reachtest.Network
	box,err:=secrets.New(bytes.Repeat([]byte{7},secrets.KeySize))
	if err!=nil{t.Fatal(err)}
	s:=newServerSealingAddons(t,10,filepath.Join(filepath.Dir(ffmpeg),"ffprobe"),ffmpeg,nil,box,true,func(o *Options,_ *pgxpool.Pool){
		network=reachtest.New(o.Stremio)
		o.SubscriptionUser=func(u accounts.User)bool{return u.ProviderOnly&&u.ProviderIssuer==accounts.MegaOTTIssuer&&!u.Refused(time.Now())}
		o.SubscriptionLogin=func(_ context.Context,name,password string,_ accounts.DeviceInfo,_ string)(accounts.User,error){
			if name!="fixture-play"||password!="correct horse"{return accounts.User{},accounts.ErrInvalidCredentials}
			u:=user;u.LoginSource=origin.ID;return u,nil
		}
	})
	s.setting(t,func(settings *accounts.Settings){settings.PersonalAddons=true;settings.PreferDirectPlay=true;settings.LiveTvBufferMinutes=0})
	user,_,err=s.store.ProviderUser(ctx,accounts.ProviderIdentity{Issuer:accounts.MegaOTTIssuer,Subject:"fixture-commercial-play",Name:"fixture-play",ExactSubjectOnly:true},true)
	if err!=nil{t.Fatal(err)}
	user,err=s.store.UpdateUser(ctx,user.ID,accounts.UserChanges{PersonalAddons:new(true),UseSharedAddons:new(false),IsHidden:new(true),RemoteAccess:new(true),LiveTv:new(true),MaxPlaybacks:new(1),EndsAt:new(time.Now().Add(time.Hour))},nil)
	if err!=nil{t.Fatal(err)}
	account:=iptv.Account{Kind:addons.KindXtream,Server:network.Public(t,provider.URL),Username:"user",Password:"secret"}
	scope:=addons.Personal(user.ID)
	origin,err=s.iptv.Add(ctx,scope,iptv.NewSource{Name:"Fixture",Account:account,Options:&iptv.OptionsPatch{LiveTv:new(true),Movies:new(false),Series:new(false)},InitiallyDisabled:true,StableSubscription:true},true)
	if err!=nil{t.Fatal(err)}
	origin,err=s.addons.SetEnabled(ctx,scope,origin.ID,true)
	if err!=nil{t.Fatal(err)}
	// Match main.go's authoritative native quota resolver; the upstream
	// generic test helper does not attach it by default.
	s.handler.Playback.LiveSources(s.iptv.Connections,nil)
	token:=s.signIn("fixture-play","tv")
	device,_,err:=s.store.DeviceByToken(ctx,token,"")
	if err!=nil{t.Fatal(err)}
	var channels QueryResult
	if code:=s.get(t,"/LiveTv/Channels?AddCurrentProgram=false",token,&channels);code!=http.StatusOK||len(channels.Items)!=2{
		t.Fatal("commercial native channel listing",code)
	}
	// The raw category response is intentionally unlike the stream list.
	// Import and subsequent authorized refresh must follow it without
	// changing channel IDs or recreating a parallel catalogue.
	if channels.Items[0].Name!="Fixture B" || channels.Items[1].Name!="Fixture A" {t.Fatal("provider category order lost during import")}
	original:=map[string]string{channels.Items[0].Name:channels.Items[0].Id,channels.Items[1].Name:channels.Items[1].Id}
	reverseCategories.Store(false)
	if err:=s.iptv.Refresh(ctx,scope,origin.ID,true);err!=nil{t.Fatal("category refresh",err)}
	if code:=s.get(t,"/LiveTv/Channels?AddCurrentProgram=false",token,&channels);code!=http.StatusOK||len(channels.Items)!=2||channels.Items[0].Name!="Fixture A"||channels.Items[1].Name!="Fixture B"{t.Fatal("provider order not refreshed",code)}
	for _,item:=range channels.Items{if original[item.Name]!=item.Id{t.Fatal("category order changed native channel identity")}}
	t.Log("COMMERCIAL_XTREAM_CATEGORY_ORDER=PASS")
	profile,err:=os.ReadFile(filepath.Join(playbackFixtures,"profiles","jellyfin-web-chrome.json"))
	if err!=nil{t.Fatal(err)}
	serverURL,err:=url.Parse(s.url)
	if err!=nil{t.Fatal(err)}
	fetch:=func(target string)([]byte,*url.URL){
		t.Helper()
		u,err:=url.Parse(target)
		if err!=nil{t.Fatal(err)}
		u=serverURL.ResolveReference(u)
		if u.Host!=serverURL.Host||u.Scheme!=serverURL.Scheme||strings.Contains(u.String(),"/live/user/secret/"){
			t.Fatal("playback URL exposed or left the native server")
		}
		response,err:=testClient.Get(u.String())
		if err!=nil{t.Fatal("native playback request",err)}
		defer response.Body.Close()
		data,err:=io.ReadAll(io.LimitReader(response.Body,8<<20))
		if err!=nil||response.StatusCode!=http.StatusOK||len(data)==0{t.Fatal("native playback response",response.StatusCode,err)}
		return data,u
	}
	var last string
	decoded:=0
	for _,channel:=range channels.Items{
		status,body:=s.call(http.MethodPost,"/Items/"+channel.Id+"/PlaybackInfo",app("tv",token),
			map[string]any{"DeviceProfile":json.RawMessage(profile),"IsPlayback":true,"AutoOpenLiveStream":true})
		var info playbackInfoResponse
		if status!=http.StatusOK||json.Unmarshal(body,&info)!=nil||len(info.MediaSources)!=1{
			t.Fatal("actual commercial PlaybackInfo failed",status)
		}
		source:=info.MediaSources[0]
		if !source.IsInfiniteStream||!source.SupportsDirectPlay||source.RunTimeTicks!=nil{t.Fatal("compatible native HLS did not direct play")}
		var h264,aac bool
		for _,track:=range source.MediaStreams{
			if track.Type=="Video"&&track.Codec=="h264"{h264=true}
			if track.Type=="Audio"&&track.Codec=="aac"{aac=true}
		}
		if !h264||!aac{t.Fatal("native probe did not identify original H264/AAC")}
		report:=map[string]any{"ItemId":channel.Id,"MediaSourceId":source.Id,"PlaySessionId":info.PlaySessionId,"PlayMethod":"DirectPlay"}
		if code,_:=s.call(http.MethodPost,"/Sessions/Playing",app("tv",token),report);code!=http.StatusNoContent{t.Fatal("native play report",code)}
		raw,root:=fetch(source.Path)
		if !bytes.HasPrefix(raw,[]byte("#EXTM3U"))||bytes.Contains(raw,[]byte("/live/user/secret/"))||bytes.Contains(raw,[]byte(account.Server)){
			t.Fatal("native HLS playlist missing or exposes provider")
		}
		n:=0
		for _,line:=range strings.Split(string(raw),"\n"){
			line=strings.TrimSpace(line)
			if line==""||strings.HasPrefix(line,"#"){continue}
			u,err:=root.Parse(line)
			if err!=nil{t.Fatal(err)}
			data,served:=fetch(u.String())
			last=served.String()
			matched:=false
			for _,original:=range segments{if bytes.Equal(data,original){matched=true;break}}
			if !matched{t.Fatal("native direct play modified origin segment bytes")}
			file:=filepath.Join(dir,fmt.Sprintf("delivered-%d.ts",decoded))
			if err=os.WriteFile(file,data,0600);err!=nil{t.Fatal(err)}
			decode:=exec.CommandContext(ctx,ffmpeg,"-hide_banner","-loglevel","error","-xerror","-i",file,"-map","0:v:0","-map","0:a:0","-f","null","-")
			if out,err:=decode.CombinedOutput();err!=nil{t.Fatalf("relayed audio/video could not be decoded: %v %s",err,out)}
			decoded++;n++
		}
		if n<3{t.Fatal("not all real HLS segments were delivered")}
		if code,_:=s.call(http.MethodPost,"/Sessions/Playing/Stopped",app("tv",token),report);code!=http.StatusNoContent{t.Fatal("native stop report",code)}
		if _,playing:=s.handler.sessions.Playing(device.ID);playing{t.Fatal("native session remained playing after stop")}
	}
	if decoded<6||peak.Load()>1||active.Load()!=0||last==""{t.Fatal("channel switch, media delivery or physical quota failed",decoded,peak.Load(),active.Load())}
	if code,_:=s.call(http.MethodPost,"/Sessions/Logout",app("tv",token),nil);code!=http.StatusNoContent{t.Fatal("native logout",code)}
	before:=hits.Load()
	response,err:=testClient.Get(last)
	if err!=nil{t.Fatal(err)}
	response.Body.Close()
	if response.StatusCode==http.StatusOK||hits.Load()!=before{t.Fatal("revoked segment reached provider")}
	t.Logf("COMMERCIAL_NATIVE_DECODED_LIVE=PASS channels=2 segments=%d peak_physical=%d",decoded,peak.Load())
}
