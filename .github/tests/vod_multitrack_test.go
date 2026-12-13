package jellyfin

// VIVOAPK_TEST_EXPECT_MP4_EMBED_AND_EXTERNAL_FALLBACK=1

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
	"github.com/moodiness/polyfin/internal/subtitles"
)

// Exercise the original VOD mechanisms through a real sealed subscription,
// using exclusively synthetic, locally generated media. Do not change
// the player, subtitle negotiation, access rules or production data.
func TestVivoAPKCommercialVODMultiTrackParity(t *testing.T) {
	ffmpeg := os.Getenv("POLYFIN_TEST_FFMPEG")
	if ffmpeg == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set")
	}
	ctx := t.Context()
	dir := t.TempDir()
	languages := []string{"eng", "spa", "fra", "deu", "ita", "nld", "swe", "dan", "nor", "fin", "por", "pol"}
	captions := make([]string,len(languages))
	for i, lang := range languages { captions[i]=fmt.Sprintf("VIVOAPK FIXTURE %02d %s — tradução çã",i,lang) }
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
		args := []string{"-hide_banner","-loglevel","error",
			"-f","lavfi","-i","testsrc2=size=320x180:rate=24:duration=6",
			"-f","lavfi","-i","sine=frequency=440:duration=6",
			"-f","lavfi","-i","sine=frequency=880:duration=6"}
		for i := range captions { args=append(args,"-i",filepath.Join(dir,fmt.Sprintf("sub%d.srt",i))) }
		args=append(args,"-map","0:v:0","-map","1:a:0","-map","2:a:0")
		for i := range captions { args=append(args,"-map",fmt.Sprintf("%d:s:0",i+3)) }
		args=append(args,"-c:v","libx264","-pix_fmt","yuv420p","-c:a","aac","-c:s",format.codec,
			"-metadata:s:a:0","language=eng","-metadata:s:a:1","language=por")
		for i,lang:=range languages { args=append(args,fmt.Sprintf("-metadata:s:s:%d",i),"language="+lang) }
		args=append(args,file)
		cmd := exec.CommandContext(ctx,ffmpeg,args...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("generate %s fixture: %v %s", format.ext, err, out)
		}
		data, err := os.ReadFile(file)
		if err != nil { t.Fatal(err) }
		media[format.path] = data
	}
	media["/movie/user/secret/14.mp4"]=media["/series/user/secret/13.mp4"]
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
			v = []map[string]any{{"stream_id":11,"name":"Fixture Movie","category_id":"1","container_extension":"mkv"},{"stream_id":14,"name":"Fixture MP4 Movie","category_id":"1","container_extension":"mp4"}}
		case "get_series":
			v = []map[string]any{{"series_id":12,"name":"Fixture Series","category_id":"1"}}
		case "get_vod_info":
			if r.URL.Query().Get("vod_id")=="14" {
				v=map[string]any{"info":map[string]any{},"movie_data":map[string]any{"stream_id":14,"name":"Fixture MP4 Movie","container_extension":"mp4"}}
			} else {
				v=map[string]any{"info":map[string]any{},"movie_data":map[string]any{"stream_id":11,"name":"Fixture Movie","container_extension":"mkv"}}
			}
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
	if code:=s.get(t,"/Items?ParentId="+views["movies"]+"&Limit=10",token,&movies); code!=http.StatusOK || len(movies.Items)!=2 { t.Fatalf("movie listing: %d / %d",code,len(movies.Items)) }
	movieID,mp4MovieID:="",""
	for _,item:=range movies.Items {
		if strings.Contains(item.Name,"MP4") {mp4MovieID=item.Id} else {movieID=item.Id}
	}
	if movieID==""||mp4MovieID==""||movieID==mp4MovieID {t.Fatal("missing separate MKV and MP4 movies")}
	if code:=s.get(t,"/Items?ParentId="+views["tvshows"]+"&Limit=10",token,&series); code!=http.StatusOK || len(series.Items)!=1 { t.Fatalf("series listing: %d / %d",code,len(series.Items)) }
	if code:=s.get(t,"/Shows/"+series.Items[0].Id+"/Episodes",token,&episodes); code!=http.StatusOK || len(episodes.Items)!=1 { t.Fatalf("episode listing: %d / %d",code,len(episodes.Items)) }
	profile := playbackSetup{testServer:s}.profile(t,"jellyfin-android-2.7.3-integrated")
	// Use a second native device on the same isolated test subscription.
	// The Web profile is the original captured Jellyfin 12.4 profile, not a
	// modified profile that forces a subtitle method or transcoding.
	webProfile := playbackSetup{testServer:s}.profile(t,"jellyfin-web-12.4-chrome")
	webToken := s.signIn("fixture-vod","browser")
	webAuth := strings.Replace(strings.Replace(app("browser",webToken),"Test App","Jellyfin Web",1),"1.0.0","12.4.0",1)
	for _, tc := range []struct{ kind, id, codec, ext, origin string }{
		{"movie",movieID,"subrip","mkv","/movie/user/secret/11.mkv"},
		{"mp4movie",mp4MovieID,"mov_text","mp4","/movie/user/secret/14.mp4"},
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
			audio := map[string]int{}
			for i, stream := range source.MediaStreams {
				if stream.Index != i { t.Fatalf("native media index mismatch: position=%d index=%d",i,stream.Index) }
				if stream.Type=="Subtitle" {
					want:=tc.codec
					if stream.Codec!=want {t.Fatalf("Android subtitle MIME codec index=%d got=%q want=%q",stream.Index,stream.Codec,want)}
					indices[stream.Language]=stream.Index
				}
				if stream.Type=="Audio" { audio[stream.Language]=stream.Index }
			}
			if len(indices)!=len(languages) || len(audio)!=2 { t.Fatalf("native track metadata: subtitles=%d audio=%d",len(indices),len(audio)) }
			find:=func(m map[string]int,codes ...string) int {
				for _,code:=range codes { if i,ok:=m[code];ok{return i} }
				t.Fatalf("missing expected language: %v",codes);return -1
			}
			pt,en:=find(indices,"por","pt"),find(indices,"eng","en")
			ptAudio,enAudio:=find(audio,"por","pt"),find(audio,"eng","en")
			if pt<10 || en==pt || ptAudio==enAudio { t.Fatal("fixture did not exercise high track indices") }
			sourceID:=source.Id
			if tc.codec=="mov_text" {
				checked:=0
				for _,stream:=range source.MediaStreams {
					if stream.Type!="Subtitle" {continue}
					if stream.Index<3||stream.Index>=3+len(captions)||stream.Codec!="mov_text"||stream.DeliveryMethod!="Embed"||stream.IsExternal||stream.DeliveryUrl!="" {
						t.Fatalf("incorrect native Android TX3G metadata index=%d codec=%q method=%q",stream.Index,stream.Codec,stream.DeliveryMethod)
					}
					checked++
				}
				if checked!=len(captions) {t.Fatalf("native Android embedded tracks %d/%d",checked,len(captions))}
				t.Logf("COMMERCIAL_ANDROID_MP4_EMBED=PASS kind=%s tracks=%d",tc.kind,checked)
			}
			for _,choice:=range []struct{sub,aud,caption int}{{pt,ptAudio,10},{en,enAudio,0},{-1,enAudio,-1},{pt,ptAudio,10}} {
				status,body=s.call(http.MethodPost,"/Items/"+tc.id+"/PlaybackInfo",auth,map[string]any{"DeviceProfile":profile,"IsPlayback":true,"MediaSourceId":sourceID,"SubtitleStreamIndex":choice.sub,"AudioStreamIndex":choice.aud})
				info=playbackInfoResponse{}
				if status!=http.StatusOK || json.Unmarshal(body,&info)!=nil || len(info.MediaSources)!=1 { t.Fatalf("selected native PlaybackInfo: %d",status) }
				source=info.MediaSources[0]
				if source.Id!=sourceID || source.DefaultSubtitleStreamIndex==nil || *source.DefaultSubtitleStreamIndex!=choice.sub || source.DefaultAudioStreamIndex==nil || *source.DefaultAudioStreamIndex!=choice.aud { t.Fatalf("native selected tracks not preserved: subtitle=%d audio=%d",choice.sub,choice.aud) }
				if choice.sub<0 { continue }
				matched:=false
				for _,stream:=range source.MediaStreams{
					if stream.Index!=choice.sub || stream.Type!="Subtitle" {continue}
					matched=true
					t.Logf("ANDROID_SUBTITLE_DELIVERY kind=%s codec=%s index=%d method=%s",tc.kind,tc.codec,choice.sub,stream.DeliveryMethod)
					if tc.codec=="mov_text" {
						if stream.DeliveryMethod!="Embed"||stream.Codec!="mov_text"||stream.IsExternal||stream.DeliveryUrl!="" {t.Fatalf("selected Android TX3G not embedded: %q",stream.DeliveryMethod)}
					} else if stream.DeliveryMethod!="Embed"||stream.Codec!="subrip"||stream.DeliveryUrl!="" {t.Fatalf("SUBRIP embedded control changed: %q",stream.DeliveryMethod)}
				}
				if !matched { t.Fatal("selected subtitle disappeared") }
			}
			if !source.SupportsDirectPlay || source.Protocol!="File" {t.Fatal("compatible native VOD not offered as original file")}
			q:=url.Values{"static":{"true"},"mediaSourceId":{source.Id},"playSessionId":{info.PlaySessionId},"deviceId":{"phone-id"}}
			status,body=s.call(http.MethodGet,"/Videos/"+tc.id+"/stream?"+q.Encode(),auth,nil)
			if status!=http.StatusOK || !bytes.Equal(body,media[tc.origin]) {t.Fatalf("native direct play modified origin bytes: HTTP %d, received %d, expected %d",status,len(body),len(media[tc.origin]))}
			// The Android player also seeks using the original byte-range endpoint.
			req,err:=http.NewRequestWithContext(ctx,http.MethodGet,s.url+"/Videos/"+tc.id+"/stream?"+q.Encode(),nil)
			if err!=nil{t.Fatal(err)}
			req.Header.Set("Authorization",auth)
			req.Header.Set("Range","bytes=-4096")
			resp,err:=testClient.Do(req)
			if err!=nil{t.Fatal(err)}
			var tail bytes.Buffer
			_,readErr:=tail.ReadFrom(resp.Body)
			resp.Body.Close()
			original:=media[tc.origin]
			if readErr!=nil || resp.StatusCode!=http.StatusPartialContent || len(original)<4096 || !bytes.Equal(tail.Bytes(),original[len(original)-4096:]) { t.Fatalf("native tail range mismatch: HTTP %d",resp.StatusCode) }
			file:=filepath.Join(dir,"delivered-"+tc.kind+"."+tc.ext)
			if err:=os.WriteFile(file,body,0600);err!=nil{t.Fatal(err)}
			for i,caption:=range captions{
				cmd:=exec.CommandContext(ctx,ffmpeg,"-hide_banner","-loglevel","error","-i",file,"-map",fmt.Sprintf("0:s:%d",i),"-f","srt","-")
				decoded,err:=cmd.Output()
				if err!=nil||!bytes.Contains(decoded,[]byte(caption)){t.Fatalf("native relayed subtitle track %d missing real cues: %v",i,err)}
			}
			for i:=0;i<2;i++ {
				cmd:=exec.CommandContext(ctx,ffmpeg,"-hide_banner","-loglevel","error","-xerror","-i",file,"-map",fmt.Sprintf("0:a:%d",i),"-f","null","-")
				if out,err:=cmd.CombinedOutput();err!=nil { t.Fatalf("native audio track %d could not decode: %v %s",i,err,out) }
			}
			report:=map[string]any{"ItemId":tc.id,"MediaSourceId":source.Id,"PlaySessionId":info.PlaySessionId,"PlayMethod":"DirectPlay"}
			if code,_:=s.call(http.MethodPost,"/Sessions/Playing/Stopped",auth,report);code!=http.StatusNoContent{t.Fatal("native stop report",code)}
			// Original Web profile: both Matroska and the new MP4 index
			// must deliver actual WebVTT and TrackEvents, with no remux
			// or pre-seeded extracted rows to manufacture the result.
			for _,choice:=range []struct{sub,aud,caption int}{{pt,ptAudio,10},{en,enAudio,0},{pt,ptAudio,10}} {
				status,body=s.call(http.MethodPost,"/Items/"+tc.id+"/PlaybackInfo",webAuth,map[string]any{"DeviceProfile":webProfile,"IsPlayback":true,"MediaSourceId":sourceID,"SubtitleStreamIndex":choice.sub,"AudioStreamIndex":choice.aud})
				var webInfo playbackInfoResponse
				if status!=http.StatusOK || json.Unmarshal(body,&webInfo)!=nil || len(webInfo.MediaSources)!=1 {
					t.Fatalf("native Web PlaybackInfo: HTTP %d",status)
				}
				ws:=webInfo.MediaSources[0]
				if ws.Id!=sourceID || ws.DefaultSubtitleStreamIndex==nil || *ws.DefaultSubtitleStreamIndex!=choice.sub {
					t.Fatalf("Web selected version or subtitle index differs: index=%d",choice.sub)
				}
				matched:=false
				for _,stream:=range ws.MediaStreams {
					if stream.Type!="Subtitle" || stream.Index!=choice.sub {continue}
					matched=true
					t.Logf("WEB_SUBTITLE_DELIVERY kind=%s codec=%s index=%d method=%s direct=%t transcode=%t",tc.kind,tc.codec,choice.sub,stream.DeliveryMethod,ws.SupportsDirectPlay,ws.SupportsTranscoding)
					if tc.codec=="mov_text"&&(stream.Codec!="webvtt"||stream.IsExternal) {t.Fatalf("Web MP4 output MIME/index metadata incorrect: %q",stream.Codec)}
					if stream.DeliveryMethod!="External" || stream.DeliveryUrl=="" {
						t.Fatalf("Web selected text track not external: index=%d method=%q",choice.sub,stream.DeliveryMethod)
					}
					address,err:=url.Parse(stream.DeliveryUrl)
					if err!=nil || !strings.HasSuffix(address.Path,"/Stream.vtt") {
						t.Fatalf("unexpected native WebVTT address for index=%d",choice.sub)
					}
					if strings.Contains(stream.DeliveryUrl,webToken) {
						t.Fatal("native subtitle address exposed a device token")
					}
					status,vtt:=s.subtitleText(t,stream.DeliveryUrl)
					cues,err:=subtitles.Parse([]byte(vtt))
					if status!=http.StatusOK || err!=nil || len(cues)!=1 {
						t.Fatalf("native WebVTT cues not delivered: index=%d HTTP %d cues=%d",choice.sub,status,len(cues))
					}
					cue:=cues[0]
					if strings.Join(cue.Lines,"\n")!=captions[choice.caption] || cue.Start<900*time.Millisecond || cue.Start>1100*time.Millisecond || cue.End<3900*time.Millisecond || cue.End>4100*time.Millisecond {
						t.Fatalf("native WebVTT selected cue or timing incorrect: index=%d",choice.sub)
					}
					address.Path=strings.TrimSuffix(address.Path,".vtt")+".js"
					address.RawPath=""
					status,events:=s.subtitleText(t,address.String())
					if status!=http.StatusOK || !json.Valid([]byte(events)) || !bytes.Equal([]byte(events),subtitles.TrackEvents(cues)) {
						t.Fatalf("native Web TrackEvents JSON differs from selected VTT cue: index=%d HTTP %d",choice.sub,status)
					}
					t.Logf("COMMERCIAL_WEB_SUBTITLE_CUES=PASS kind=%s index=%d vtt=200 track_events=200",tc.kind,choice.sub)
				}
				if !matched {t.Fatal("Web selected subtitle disappeared")}
				report:=map[string]any{"ItemId":tc.id,"MediaSourceId":ws.Id,"PlaySessionId":webInfo.PlaySessionId,"PlayMethod":"DirectPlay"}
				if code,_:=s.call(http.MethodPost,"/Sessions/Playing/Stopped",webAuth,report);code!=http.StatusNoContent{
					t.Fatal("native Web stop report",code)
				}
			}
			if tc.codec=="mov_text" {
				// The same captured profile with an unverified version
				// must keep the existing external fallback. This is a
				// server compatibility test, not a physical 2.7.2 test.
				legacyAuth:=strings.Replace(auth,"2.7.3","2.7.2",1)
				status,body:=s.call(http.MethodPost,"/Items/"+tc.id+"/PlaybackInfo",legacyAuth,map[string]any{"DeviceProfile":profile,"IsPlayback":true,"MediaSourceId":sourceID,"SubtitleStreamIndex":pt})
				var legacy playbackInfoResponse
				if status!=http.StatusOK||json.Unmarshal(body,&legacy)!=nil||len(legacy.MediaSources)!=1 {t.Fatalf("external fallback PlaybackInfo: %d",status)}
				source:=legacy.MediaSources[0]
				if !source.SupportsDirectPlay||source.Id!=sourceID {t.Fatal("external fallback changed video or source")}
				checked:=0
				for _,stream:=range source.MediaStreams {
					if stream.Type!="Subtitle" {continue}
					captionIndex:=stream.Index-3
					if captionIndex<0||captionIndex>=len(captions)||stream.Codec!="subrip"||stream.DeliveryMethod!="External"||stream.IsExternal||stream.DeliveryUrl==""||stream.TimeBase!="1/1000" {
						t.Fatalf("incorrect Android external subtitle metadata index=%d codec=%q method=%q",stream.Index,stream.Codec,stream.DeliveryMethod)
					}
					address,err:=url.Parse(stream.DeliveryUrl)
					if err!=nil||!strings.HasSuffix(address.Path,"/Stream.srt")||strings.Contains(stream.DeliveryUrl,token) {t.Fatalf("invalid Android SRT URL for index=%d",stream.Index)}
					status,captionText:=s.subtitleText(t,stream.DeliveryUrl)
					cues,err:=subtitles.Parse([]byte(captionText))
					if status!=http.StatusOK||err!=nil||len(cues)!=1 {t.Fatalf("Android SRT missing: index=%d HTTP=%d cues=%d err=%v",stream.Index,status,len(cues),err)}
					cue:=cues[0]
					if strings.Join(cue.Lines,"\n")!=captions[captionIndex]||cue.Start<990*time.Millisecond||cue.Start>1010*time.Millisecond||cue.End<3990*time.Millisecond||cue.End>4010*time.Millisecond {t.Fatalf("wrong Android SRT text/time: index=%d %+v",stream.Index,cue)}
					if checked==0 {
						req,err:=http.NewRequestWithContext(ctx,http.MethodGet,s.url+address.Path,nil)
						if err!=nil {t.Fatal(err)}
						resp,err:=testClient.Do(req)
						if err!=nil {t.Fatal(err)}
						resp.Body.Close()
						if resp.StatusCode>=200&&resp.StatusCode<300 {t.Fatal("unauthorized subtitle delivered")}
					}
					checked++
				}
				if checked!=len(captions) {t.Fatalf("Android verified %d/%d captions",checked,len(captions))}
				t.Logf("COMMERCIAL_ANDROID_MP4_FALLBACK=PASS kind=%s tracks=%d",tc.kind,checked)
				report:=map[string]any{"ItemId":tc.id,"MediaSourceId":source.Id,"PlaySessionId":legacy.PlaySessionId,"PlayMethod":"DirectPlay"}
				if code,_:=s.call(http.MethodPost,"/Sessions/Playing/Stopped",legacyAuth,report);code!=http.StatusNoContent{t.Fatal("fallback stop report",code)}
			}
			t.Logf("COMMERCIAL_VOD_MULTITRACK_PARITY=PASS kind=%s codec=%s subtitles=%d audio=2",tc.kind,tc.codec,len(captions))
		})
	}
}
