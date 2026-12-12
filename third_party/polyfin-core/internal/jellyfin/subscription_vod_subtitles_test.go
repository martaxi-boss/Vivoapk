package jellyfin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/secrets"
	"github.com/moodiness/polyfin/internal/stremio/reachtest"
)

// Exercise the original VOD mechanisms through a real sealed subscription,
// using exclusively synthetic, locally generated media. Do not change
// the player, subtitle negotiation, access rules or production data.
func TestVivoAPKCommercialVODSubtitleParity(t *testing.T) {
	ffmpeg := os.Getenv("POLYFIN_TEST_FFMPEG")
	if ffmpeg == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set")
	}
	ctx := t.Context()
	dir := t.TempDir()
	captions := []string{"VIVOAPK PORTUGUES FIXTURE", "VIVOAPK ENGLISH FIXTURE"}
	for i, caption := range captions {
		data := "1\n00:00:01,000 --> 00:00:04,000\n" + caption + "\n"
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("sub%d.srt", i)), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	media := map[string][]byte{}
	for _, format := range []struct{ ext, codec, path string }{
		{"mkv", "srt", "/movie/user/secret/11.mkv"},
		{"mp4", "mov_text", "/series/user/secret/13.mp4"},
	} {
		file := filepath.Join(dir, "fixture."+format.ext)
		cmd := exec.CommandContext(ctx, ffmpeg, "-hide_banner", "-loglevel", "error",
			"-f", "lavfi", "-i", "testsrc2=size=320x180:rate=24:duration=6",
			"-f", "lavfi", "-i", "sine=frequency=440:duration=6",
			"-i", filepath.Join(dir, "sub0.srt"), "-i", filepath.Join(dir, "sub1.srt"),
			"-map", "0:v:0", "-map", "1:a:0", "-map", "2:s:0", "-map", "3:s:0",
			"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-c:s", format.codec,
			"-metadata:s:s:0", "language=por", "-metadata:s:s:1", "language=eng", file)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("generate %s fixture: %v %s", format.ext, err, out)
		}
		data, err := os.ReadFile(file)
		if err != nil { t.Fatal(err) }
		media[format.path] = data
	}
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if data, ok := media[r.URL.Path]; ok {
			http.ServeContent(w, r, filepath.Base(r.URL.Path), time.Time{}, bytes.NewReader(data))
			return
		}
		if r.URL.Path != "/player_api.php" || r.URL.Query().Get("username") != "user" || r.URL.Query().Get("password") != "secret" {
			http.NotFound(w, r); return
		}
		var v any
		switch r.URL.Query().Get("action") {
		case "":
			v = map[string]any{"user_info": map[string]any{"auth":1,"max_connections":"1","allowed_output_formats":[]string{"ts"}}}
		case "get_vod_categories", "get_series_categories":
			v = []map[string]any{{"category_id":"1","category_name":"Fixture"}}
		case "get_vod_streams":
			v = []map[string]any{{"stream_id":11,"name":"Fixture Movie","category_id":"1","container_extension":"mkv"}}
		case "get_series":
			v = []map[string]any{{"series_id":12,"name":"Fixture Series","category_id":"1"}}
		case "get_vod_info":
			v = map[string]any{"info":map[string]any{},"movie_data":map[string]any{"stream_id":11,"name":"Fixture Movie","container_extension":"mkv"}}
		case "get_series_info":
			v = map[string]any{"info":map[string]any{},"episodes":map[string]any{"1":[]map[string]any{{"id":"13","episode_num":1,"title":"Fixture Episode","container_extension":"mp4","info":map[string]any{"duration_secs":6}}}}}
		default:
			http.NotFound(w,r); return
		}
		_ = json.NewEncoder(w).Encode(v)
	}))
	t.Cleanup(provider.Close)
	var user accounts.User
	var origin addons.Addon
	var network *reachtest.Network
	box, err := secrets.New(bytes.Repeat([]byte{7}, secrets.KeySize))
	if err != nil { t.Fatal(err) }
	s := newServerSealingAddons(t, 10, filepath.Join(filepath.Dir(ffmpeg), "ffprobe"), ffmpeg, nil, box, true, func(o *Options, _ *pgxpool.Pool) {
		network = reachtest.New(o.Stremio)
		o.SubscriptionUser = func(u accounts.User) bool { return u.ProviderOnly && u.ProviderIssuer == accounts.MegaOTTIssuer && !u.Refused(time.Now()) }
		o.SubscriptionLogin = func(_ context.Context, name, password string, _ accounts.DeviceInfo, _ string) (accounts.User,error) {
			if name != "fixture-vod" || password != "correct horse" { return accounts.User{},accounts.ErrInvalidCredentials }
			u := user
			u.LoginSource = origin.ID
			return u,nil
		}
	})
	s.setting(t, func(settings *accounts.Settings) { settings.PersonalAddons = true; settings.PreferDirectPlay = true })
	user, _, err = s.store.ProviderUser(ctx, accounts.ProviderIdentity{Issuer:accounts.MegaOTTIssuer,Subject:"fixture-subtitles",Name:"fixture-vod",ExactSubjectOnly:true}, true)
	if err != nil { t.Fatal(err) }
	user, err = s.store.UpdateUser(ctx, user.ID, accounts.UserChanges{PersonalAddons:new(true),UseSharedAddons:new(false),IsHidden:new(true),RemoteAccess:new(true),MaxPlaybacks:new(1),EndsAt:new(time.Now().Add(time.Hour))},nil)
	if err != nil { t.Fatal(err) }
	scope := addons.Personal(user.ID)
	origin, err = s.iptv.Add(ctx, scope, iptv.NewSource{Name:"Fixture",Account:iptv.Account{Kind:addons.KindXtream,Server:network.Public(t,provider.URL),Username:"user",Password:"secret"},Options:&iptv.OptionsPatch{LiveTv:new(false),Movies:new(true),Series:new(true)},InitiallyDisabled:true,StableSubscription:true},true)
	if err != nil { t.Fatal(err) }
	origin, err = s.addons.SetEnabled(ctx,scope,origin.ID,true)
	if err != nil { t.Fatal(err) }
	s.handler.Playback.LiveSources(s.iptv.Connections,nil)
	token := s.signIn("fixture-vod","phone")
	auth := strings.Replace(strings.Replace(app("phone",token),"Test App","Jellyfin for Android",1),"1.0.0","2.7.3",1)
	views := s.viewsByType(t,token)
	var movies, series, episodes QueryResult
	if code:=s.get(t,"/Items?ParentId="+views["movies"]+"&Limit=10",token,&movies); code!=http.StatusOK || len(movies.Items)!=1 { t.Fatalf("movie listing: %d / %d",code,len(movies.Items)) }
	if code:=s.get(t,"/Items?ParentId="+views["tvshows"]+"&Limit=10",token,&series); code!=http.StatusOK || len(series.Items)!=1 { t.Fatalf("series listing: %d / %d",code,len(series.Items)) }
	if code:=s.get(t,"/Shows/"+series.Items[0].Id+"/Episodes",token,&episodes); code!=http.StatusOK || len(episodes.Items)!=1 { t.Fatalf("episode listing: %d / %d",code,len(episodes.Items)) }
	profile := playbackSetup{testServer:s}.profile(t,"jellyfin-android-2.7.3-integrated")
	for _, tc := range []struct{ kind, id, codec, ext, origin string }{
		{"movie",movies.Items[0].Id,"subrip","mkv","/movie/user/secret/11.mkv"},
		{"episode",episodes.Items[0].Id,"mov_text","mp4","/series/user/secret/13.mp4"},
	} {
		t.Run(tc.kind,func(t *testing.T){
			status, body := s.call(http.MethodPost,"/Items/"+tc.id+"/PlaybackInfo",auth,map[string]any{"DeviceProfile":profile,"IsPlayback":true})
			var info playbackInfoResponse
			if status!=http.StatusOK || json.Unmarshal(body,&info)!=nil || len(info.MediaSources)!=1 {
				t.Fatalf("native PlaybackInfo: %d",status)
			}
			source := info.MediaSources[0]
			indices := map[string]int{}
			for _, stream := range source.MediaStreams {
				if stream.Type=="Subtitle" && stream.Codec==tc.codec { indices[stream.Language]=stream.Index }
			}
			if len(indices)!=2 { t.Fatalf("native %s subtitle metadata: expected 2 tracks, got %d",tc.codec,len(indices)) }
			pt, ok := indices["por"]
			if !ok { pt,ok=indices["pt"] }
			if !ok { t.Fatal("Portuguese subtitle was not advertised") }
			status,body=s.call(http.MethodPost,"/Items/"+tc.id+"/PlaybackInfo",auth,map[string]any{"DeviceProfile":profile,"IsPlayback":true,"MediaSourceId":source.Id,"SubtitleStreamIndex":pt})
			info=playbackInfoResponse{}
			if status!=http.StatusOK || json.Unmarshal(body,&info)!=nil || len(info.MediaSources)!=1 { t.Fatalf("selected native PlaybackInfo: %d",status) }
			source=info.MediaSources[0]
			if source.DefaultSubtitleStreamIndex==nil || *source.DefaultSubtitleStreamIndex!=pt { t.Fatal("native selected subtitle not preserved") }
			for _,stream:=range source.MediaStreams{
				if stream.Index!=pt || stream.Type!="Subtitle" {continue}
				if stream.DeliveryMethod=="External" {
					status,text:=s.subtitleText(t,stream.DeliveryUrl)
					if status!=http.StatusOK || !strings.Contains(text,captions[0]) {t.Fatalf("native external subtitle text unavailable: %d",status)}
				} else if stream.DeliveryMethod!="Embed" {
					t.Fatalf("native selected subtitle delivery: %q",stream.DeliveryMethod)
				}
			}
			if !source.SupportsDirectPlay || source.Protocol!="File" {t.Fatal("compatible native VOD not offered as original file")}
			q:=url.Values{"static":{"true"},"mediaSourceId":{source.Id},"playSessionId":{info.PlaySessionId},"deviceId":{"phone-id"}}
			status,body=s.call(http.MethodGet,"/Videos/"+tc.id+"/stream?"+q.Encode(),auth,nil)
			if status!=http.StatusOK || !bytes.Equal(body,media[tc.origin]) {t.Fatalf("native direct play modified origin bytes: HTTP %d, received %d, expected %d",status,len(body),len(media[tc.origin]))}
			file:=filepath.Join(dir,"delivered-"+tc.kind+"."+tc.ext)
			if err:=os.WriteFile(file,body,0600);err!=nil{t.Fatal(err)}
			for i,caption:=range captions{
				cmd:=exec.CommandContext(ctx,ffmpeg,"-hide_banner","-loglevel","error","-i",file,"-map",fmt.Sprintf("0:s:%d",i),"-f","srt","-")
				decoded,err:=cmd.Output()
				if err!=nil||!bytes.Contains(decoded,[]byte(caption)){t.Fatalf("native relayed subtitle track %d missing real cues: %v",i,err)}
			}
			report:=map[string]any{"ItemId":tc.id,"MediaSourceId":source.Id,"PlaySessionId":info.PlaySessionId,"PlayMethod":"DirectPlay"}
			if code,_:=s.call(http.MethodPost,"/Sessions/Playing/Stopped",auth,report);code!=http.StatusNoContent{t.Fatal("native stop report",code)}
			t.Logf("COMMERCIAL_VOD_SUBTITLE_PARITY=PASS kind=%s codec=%s",tc.kind,tc.codec)
		})
	}
}
