package jellyfin

// Loopback-only staging for synthetic TX3G/SUBRIP fixtures; the repository
// is not modified (go -overlay). The actual HTML comes from the users' pinned
// public official Jellyfin Web release. No login or media from production.
import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/json"
	"errors"
 "fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
 "sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/secrets"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/stremio/reachtest"
)

// Only record the HTTP status of the disposable form, never the ID, username, headers or body.
type uiLoginStatus struct { http.ResponseWriter; code int }
func (w *uiLoginStatus) WriteHeader(code int) {w.code=code; w.ResponseWriter.WriteHeader(code)}

func TestVivoAPKLocalSyntheticStage(t *testing.T) {
	root, web, ffmpeg := os.Getenv("VIVOAPK_STAGE_FIXTURES"), os.Getenv("VIVOAPK_STAGE_WEB"), os.Getenv("POLYFIN_TEST_FFMPEG")
	if root == "" || web == "" || ffmpeg == "" {
		t.Fatal("stage requires explicit fixtures, web and FFmpeg")
	}
	ctx := t.Context()
	const userName = "fixture-vod"
	mkvOnly := os.Getenv("VIVOAPK_STAGE_MKV") == "1"
	expectedMovies := 2
	if mkvOnly {
		expectedMovies = 1
	}
	userPass := rand.Text() // generated in process; never printed or written to disk
	const a, b, control = "/movie/fixture/fixture/14.mp4", "/series/fixture/fixture/13.mp4", "/movie/fixture/fixture/11.mkv"
	fixtures := map[string]string{a: "01-MP4-video-audio-texto.mp4", b: "02-MP4-video-texto-audio.mp4", control: "03-MKV-SUBRIP-controlo.mkv"}
	const waiting = "/movie/fixture/fixture/15.mkv"
	quality := os.Getenv("VIVOAPK_QUALITY_CASE")
    if quality != "" {
        if !mkvOnly || (quality != "auto" && quality != "4m" && quality != "175k") { t.Fatal("bad quality control") }
        fixtures[control]="05-MKV-32.mkv"
    }
    tvCase := os.Getenv("VIVOAPK_TEST_TV") != ""
	if tvCase {
		expectedMovies = 3
		fixtures[waiting] = "04-tv-subrip.mkv"
	}
	media := map[string][]byte{}
	for key, file := range fixtures {
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		media[key] = data
	}
	// Only the TV run adds a rolling channel. The stock VOD and iOS
	// controls keep their original account, sources and media files.
	live := os.Getenv("VIVOAPK_STAGE_LIVE") == "1"
	var liveAccess *bool
	formats := []string{"ts"}
	liveParts := make(map[string][]byte)
	const prefix = "/live/fixture/fixture/"
	if live {
		liveAccess = new(true)
		formats = []string{"m3u8"}
		for i := 0; i < 22; i++ {
			name := fmt.Sprintf("part%d.ts", i)
			part, err := os.ReadFile(filepath.Join(root, name))
			if err != nil || len(part) < 10000 {
				t.Fatalf("invalid channel part %d", i)
			}
			liveParts[prefix+name] = part
		}
	}
	started := sync.OnceValue(time.Now)
	var playlists, segments, latest atomic.Int64
	var originNow,originPeak atomic.Int64
 counts := map[string]*atomic.Int64{a:{},b:{},control:{},waiting:{}}
 provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/player_api.php" {
			n := originNow.Add(1)
			defer originNow.Add(-1)
			for top := originPeak.Load(); n > top && !originPeak.CompareAndSwap(top, n); top = originPeak.Load() {
			}
			if data, ok := media[r.URL.Path]; ok {
				counts[r.URL.Path].Add(1)
				http.ServeContent(w, r, fixtures[r.URL.Path], time.Time{}, bytes.NewReader(data))
				return
			}
			if live && r.URL.Path == prefix+"31.m3u8" {
				seq := min(16, int(time.Since(started())/(2*time.Second)))
				playlists.Add(1)
				latest.Store(int64(seq))
				w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
				w.Header().Set("Cache-Control", "no-store")
				fmt.Fprintf(w, "#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:2\n#EXT-X-MEDIA-SEQUENCE:%d\n", seq)
				for i := seq; i < seq+6; i++ {
					fmt.Fprintf(w, "#EXTINF:2.000,\npart%d.ts\n", i)
				}
				return
			}
			if data, ok := liveParts[r.URL.Path]; ok {
				segments.Add(1)
				w.Header().Set("Content-Type", "video/mp2t")
				http.ServeContent(w, r, r.URL.Path, time.Time{}, bytes.NewReader(data))
				return
			}
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		if q.Get("username") != "fixture" || q.Get("password") != "fixture" {
			http.NotFound(w, r)
			return
		}
		var v any
		switch q.Get("action") {
		case "":
			v = map[string]any{"user_info": map[string]any{"auth": 1, "max_connections": "1", "allowed_output_formats": formats}}
		case "get_live_categories", "get_live_streams":
			if !live {
				http.NotFound(w, r)
				return
			}
			if q.Get("action") == "get_live_categories" {
				v = []map[string]any{{"category_id": "1", "category_name": "TV"}}
			} else {
				v = []map[string]any{{"stream_id": 31, "name": "Canal de teste", "category_id": "1", "num": 1}}
			}
		case "get_vod_categories", "get_series_categories":
			v = []map[string]any{{"category_id": "1", "category_name": "Amostras sintéticas"}}
		case "get_vod_streams":
			movies := []map[string]any{
				{"stream_id": 11, "name": "03 MKV SUBRIP controlo", "category_id": "1", "container_extension": "mkv"},
				{"stream_id": 14, "name": "01 MP4 áudio antes do texto", "category_id": "1", "container_extension": "mp4"},
			}
			if tvCase {
				movies = append(movies, map[string]any{"stream_id": 15, "name": "04 TV SubRip", "category_id": "1", "container_extension": "mkv"})
			}
			v = movies[:expectedMovies]
		case "get_series":
			v = []map[string]any{{"series_id": 12, "name": "02 Caso MP4 texto antes do áudio", "category_id": "1"}}
		case "get_vod_info":
			id, ext := 11, "mkv"
			if q.Get("vod_id") == "14" {
				id, ext = 14, "mp4"
			}
			info := map[string]any{}
			if tvCase && q.Get("vod_id") == "15" {
				id = 15
				info["cast"] = "Teste Um, Teste Dois"
				info["director"] = "Teste Tres"
			}
			v = map[string]any{"info": info, "movie_data": map[string]any{"stream_id": id, "container_extension": ext}}
		case "get_series_info":
			v = map[string]any{"info": map[string]any{}, "episodes": map[string]any{"1": []map[string]any{
				{"id": "13", "episode_num": 1, "title": "02 MP4 texto antes do áudio", "container_extension": "mp4", "info": map[string]any{"duration_secs": 70}},
			}}}
		default:
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(v)
	}))
	t.Cleanup(provider.Close)
	var user accounts.User
	var origin addons.Addon
	var network *reachtest.Network
	box, err := secrets.New(func() []byte { key := make([]byte, secrets.KeySize); rand.Read(key); return key }())
	if err != nil {
		t.Fatal(err)
	}
	var uiActive atomic.Bool
 s := newServerSealingAddons(t, 10, filepath.Join(filepath.Dir(ffmpeg), "ffprobe"), ffmpeg, nil, box, true, func(o *Options, _ *pgxpool.Pool) {
		// Install a fail-closed fallback before the documented loopback
		// fixture mapping: no non-fixture source or external DNS is used.
		o.Stremio.WrapDials(func(_ func(netip.Addr) error, _ stremio.Dial) stremio.Dial {
			return func(context.Context, string, string) (net.Conn, error) {
				return nil, errors.New("non-fixture network disabled")
			}
		})
		network = reachtest.New(o.Stremio)
		if (live && os.Getenv("VIVOAPK_TEST_TV") != "") || strings.HasSuffix(os.Getenv("VIVOAPK_TEST_UI"), "/stock/ui.py") {
			o.ChannelsOnly = true
		}
		o.SubscriptionUser = func(u accounts.User) bool {
			return u.ProviderOnly && u.ProviderIssuer == accounts.MegaOTTIssuer && !u.Refused(time.Now())
		}
		o.SubscriptionLogin = func(_ context.Context, name, password string, _ accounts.DeviceInfo, _ string) (accounts.User, error) {

   if name != userName || password != userPass {
				return accounts.User{}, accounts.ErrInvalidCredentials
			}
			u := user
			u.LoginSource = origin.ID
			return u, nil
		}
	})
	s.setting(t, func(settings *accounts.Settings) {
		settings.PersonalAddons = true
		settings.PreferDirectPlay = true
		settings.QuickConnectEnabled = false
		if live {
			settings.LiveTvBufferMinutes = 0
		}
	})
	user, _, err = s.store.ProviderUser(ctx, accounts.ProviderIdentity{Issuer: accounts.MegaOTTIssuer, Subject: "fixture-android-stage", Name: userName, ExactSubjectOnly: true}, true)
	if err != nil {
		t.Fatal(err)
	}
	user, err = s.store.UpdateUser(ctx, user.ID, accounts.UserChanges{PersonalAddons: new(true), UseSharedAddons: new(false), IsHidden: new(true), RemoteAccess: new(true), LiveTv: liveAccess, MaxPlaybacks: new(1), EndsAt: new(time.Now().Add(20 * time.Minute))}, nil)
	if err != nil {
		t.Fatal(err)
	}
	scope := addons.Personal(user.ID)
	origin, err = s.iptv.Add(ctx, scope, iptv.NewSource{
		Name: "Amostras sintéticas", Account: iptv.Account{Kind: addons.KindXtream, Server: network.Public(t, provider.URL), Username: "fixture", Password: "fixture"},
		Options: &iptv.OptionsPatch{LiveTv: new(live), Movies: new(true), Series: new(true)}, InitiallyDisabled: true, StableSubscription: true,
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	origin, err = s.addons.SetEnabled(ctx, scope, origin.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	s.handler.Playback.LiveSources(s.iptv.Connections, nil)
	webFiles := http.StripPrefix("/web/", http.FileServer(http.Dir(web)))

 var uiAttempts atomic.Int64
	// Only the emulator driver receives these counters from its own loopback
	// fixture. The original handler and the production server have no probe.
	tlsCase := os.Getenv("VIVOAPK_WEB_TLS_TEST") == "1"
	androidUI := strings.HasSuffix(os.Getenv("VIVOAPK_TEST_UI"), "/stock/ui.py")
	var wide, turned, narrow, clipped atomic.Int64
 stage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if androidUI && quality!="" && strings.EqualFold(r.URL.Path,"/System/Endpoint") {
            // Simulate a remote network only for the endpoint classification.
            // Still use the official handler, the loopback transport and credentials.
            r.RemoteAddr="192.0.2.11:4444"
        }
        if tlsCase && uiActive.Load() && r.TLS != nil && strings.HasSuffix(r.URL.Path, "/Subtitles/25/0/Stream.js") {
            rec := httptest.NewRecorder()
            s.handler.ServeHTTP(rec,r)
            var reply struct { TrackEvents []struct { StartPositionTicks, EndPositionTicks int64; Text string } }
            parsed := json.Unmarshal(rec.Body.Bytes(), &reply) == nil
            var at int64
            _, _ = fmt.Sscan(r.URL.Query().Get("vivoAt"), &at)
            pt, active := 0, 0
            for _, cue := range reply.TrackEvents {
                if strings.Contains(cue.Text,"PORTUGUES") {
                    pt++
                    if cue.StartPositionTicks <= at*10000 && cue.EndPositionTicks > at*10000 { active++ }
                }
            }
            t.Logf("WEB_PT_READ index=25 window=%t status=%d parsed=%t sec=%d events=%d pt=%d active=%d", r.URL.Query().Get("vivoWindow")=="1", rec.Code, parsed, at/1000, len(reply.TrackEvents), pt, active)
            for k, values := range rec.Header() {for _, value := range values {w.Header().Add(k,value)}}
            w.WriteHeader(rec.Code)
            _,_ = w.Write(rec.Body.Bytes())
            return
        }
        if androidUI && uiActive.Load() && strings.HasPrefix(r.URL.Path, "/__test_layout/") {
			w.Header().Set("Cache-Control", "no-store")
			if r.Method == http.MethodGet && r.URL.Path == "/__test_layout/counts" {
				fmt.Fprintln(w, wide.Load(), turned.Load(), narrow.Load(), clipped.Load())
				return
			}
			if r.Method != http.MethodPost || r.ContentLength > 0 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			switch r.URL.Path {
			case "/__test_layout/wide":
				wide.Add(1)
			case "/__test_layout/turned":
				turned.Add(1)
			case "/__test_layout/narrow":
				narrow.Add(1)
			case "/__test_layout/clipped":
				clipped.Add(1)
			default:
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
  if uiActive.Load() && r.Method=="POST" && strings.HasSuffix(strings.ToLower(r.URL.Path),"/playbackinfo") {
   // Copy only the official stage response. Print track types, indices and delivery
   // of a known fixture, never URLs, names, IDs, headers or authentication material.
   requestBody,err:=io.ReadAll(io.LimitReader(r.Body,2<<20))
   if err!=nil {http.Error(w,"test input",400);return}
   r.Body=io.NopCloser(bytes.NewReader(requestBody))
   var params struct {SubtitleStreamIndex *int;MediaSourceId string; MaxStreamingBitrate *int; DeviceProfile struct{Name string}}
   if tlsCase && r.TLS != nil {
        // The Web SDK can post strings for stream indices and caps.
        var posted playbackInfoRequest
        err := unmarshalBody(requestBody,&posted)
        if !posted.MaxStreamingBitrate.set {
            b := bindErrors{}
            if value, ok := b.int32(r,"maxStreamingBitrate"); ok { posted.MaxStreamingBitrate = looseInt{int64(value), true} }
        }
        c, e := r.Cookie("__Host-VivoText")
        t.Logf("WEB_TLS_PLAYBACK capability=%t bitrate=%d posted=%t", e == nil && c.Value == "1", posted.MaxStreamingBitrate.value, err == nil)
        var caps struct { DeviceProfile struct { MaxStreamingBitrate int64 } }
        if json.Unmarshal(requestBody,&caps)==nil { t.Logf("WEB_TLS_PROFILE_CAP=%d",caps.DeviceProfile.MaxStreamingBitrate) }
   }
   if json.Unmarshal(requestBody,&params)==nil {
    if quality!="" && params.DeviceProfile.Name=="Jellyfin for Android" {
        bps:=0; if params.MaxStreamingBitrate!=nil {bps=*params.MaxStreamingBitrate}
        t.Logf("ANDROID_QUALITY_INPUT mode=%s bitrate=%d",quality,bps)
       }
       idx:="missing"
    if params.SubtitleStreamIndex!=nil {idx=fmt.Sprint(*params.SubtitleStreamIndex)}
    t.Logf("CLIENT_SUBTITLE_REQUEST=%s named=%t",idx,params.MediaSourceId!="")
   }
   config,err:=s.handler.userConfiguration(r.Context(),user.ID)
   if err==nil { t.Logf("TEST_PREFERENCES_ALWAYS_PT=%t",config.SubtitleMode=="Always" && config.SubtitleLanguagePreference=="por") }
   rec:=httptest.NewRecorder();s.handler.ServeHTTP(rec,r)
   for k,v:=range rec.Header(){for _,x:=range v{w.Header().Add(k,x)}}
   if rec.Code==200 {var result struct{MediaSources []struct{SupportsDirectPlay bool; DefaultSubtitleStreamIndex *int; MediaStreams []struct{Index int;Type,Codec,DeliveryMethod string}}}
    if json.Unmarshal(rec.Body.Bytes(),&result)==nil {for _,m:=range result.MediaSources {
     if m.DefaultSubtitleStreamIndex!=nil {t.Logf("SERVER_DEFAULT_SUBTITLE=%d",*m.DefaultSubtitleStreamIndex)};var summary []string
     for _,st:=range m.MediaStreams {typ:=map[string]string{"Video":"V","Audio":"A","Subtitle":"T"}[st.Type];if typ=="" {typ="?"}
      codec:=map[string]string{"h264":"h264","aac":"aac","eac3":"eac3","mov_text":"tx3g","subrip":"srt","webvtt":"vtt"}[st.Codec];if codec==""{codec="other"}
      dm:=map[string]string{"Embed":"embed","External":"external","Encode":"encode","Drop":"drop","":"-"}[st.DeliveryMethod];if dm==""{dm="other"}
      summary=append(summary,fmt.Sprintf("%d:%s:%s:%s",st.Index,typ,codec,dm))
     };t.Logf("SYNTHETIC_OFFICIAL_PLAYBACK_INFO direct=%t tracks=%s",m.SupportsDirectPlay,strings.Join(summary,","))
    }}
   };w.WriteHeader(rec.Code);_,_=w.Write(rec.Body.Bytes());return
  }
  if uiActive.Load() && r.Method=="POST" && strings.HasPrefix(strings.ToLower(r.URL.Path),"/sessions/playing") {
   raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
   r.Body = io.NopCloser(bytes.NewReader(raw))
   var state struct{ PlayMethod string; SubtitleStreamIndex, AudioStreamIndex *int }
   if err != nil || json.Unmarshal(raw, &state) != nil {
    if tlsCase && androidUI { t.Error("malformed Android playback report") }
   } else {
    if state.SubtitleStreamIndex != nil { t.Logf("APK_SUBTITLE_INDEX=%d", *state.SubtitleStreamIndex) } else { t.Log("APK_SUBTITLE_INDEX=none") }
    if state.AudioStreamIndex != nil { t.Logf("APK_AUDIO_INDEX=%d", *state.AudioStreamIndex) }
    // PlaybackStopInfo has no PlayMethod in the official Android SDK.
    // Keep rejecting missing/unknown methods on start and progress, and
    // check a method on Stop as well if a future client supplies one.
    event := map[string]string{
     "/sessions/playing":"start", "/sessions/playing/progress":"progress", "/sessions/playing/stopped":"stop",
    }[strings.ToLower(strings.TrimSuffix(r.URL.Path, "/"))]
    if event == "stop" { t.Log("SYNTHETIC_OFFICIAL_STOP") }
    if event != "stop" || state.PlayMethod != "" {
     method := map[string]string{"DirectPlay":"DirectPlay", "DirectStream":"DirectStream", "Transcode":"Transcode"}[state.PlayMethod]
     if method == "" { method = "unreported" }
     t.Logf("SYNTHETIC_OFFICIAL_EVENT %s method=%s", event, method)
     t.Logf("SYNTHETIC_OFFICIAL_SESSION method=%s", method)
    }
   }
  }
  if uiActive.Load() && r.Method=="POST" && strings.EqualFold(r.URL.Path,"/Users/AuthenticateByName") {
   rw:=&uiLoginStatus{ResponseWriter:w,code:200};s.handler.ServeHTTP(rw,r);uiAttempts.Add(1);t.Logf("OFFICIAL_FORM_HTTP_STATUS=%d",rw.code);return
  }
		w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive")
		w.Header().Set("Cache-Control", "no-store")
		switch {
		case r.URL.Path == "/robots.txt":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, "User-agent: *\nDisallow: /\n")
		case r.URL.Path == "/" || r.URL.Path == "/web":
			http.Redirect(w, r, "/web/", http.StatusFound)
		case strings.HasPrefix(r.URL.Path, "/web/"):
			webFiles.ServeHTTP(w, r)
		default:
			s.handler.ServeHTTP(w, r)
		}
	}))
	t.Cleanup(stage.Close)
	for _, path := range []string{"/web/", "/System/Info/Public", "/robots.txt"} {
		res, err := stage.Client().Get(stage.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil || res.StatusCode != http.StatusOK || len(data) == 0 {
			t.Fatalf("stage %s HTTP %d: %v", path, res.StatusCode, err)
		}
		if !strings.Contains(res.Header.Get("X-Robots-Tag"), "noindex") || res.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("stage privacy headers absent")
		}
		if path == "/robots.txt" && !bytes.Contains(data, []byte("Disallow: /")) {
			t.Fatal("crawler exclusion absent")
		}
		if path == "/web/" && !bytes.Contains(bytes.ToLower(data), []byte("<html")) {
			t.Fatal("wrong Web index")
		}
		t.Logf("stage %s: HTTP %d", path, res.StatusCode)
	}
	s.url = stage.URL // test the same entry point that would be used by a consumer
	if code, _ := s.call(http.MethodPost, "/Users/AuthenticateByName", app("wrong-password", ""), map[string]string{"Username": userName, "Pw": "deliberately-invalid"}); code != http.StatusUnauthorized {
		t.Fatalf("invalid credential accepted or unexpected status: %d", code)
	}
	signInCode, signInBody := s.call(http.MethodPost, "/Users/AuthenticateByName", app("phone", ""), map[string]string{"Username": userName, "Pw": userPass})
	var created AuthenticationResult
	if signInCode != http.StatusOK || json.Unmarshal(signInBody, &created) != nil || created.AccessToken == "" || created.User.Policy.IsAdministrator || !created.User.Policy.IsHidden {
		t.Fatalf("isolated user account contract: HTTP %d", signInCode)
	}
	token := created.AccessToken
 if code,_:=s.call(http.MethodPost, "/Users/Configuration", app("phone",token), map[string]any{"SubtitleMode":"Always","SubtitleLanguagePreference":"por","PlayDefaultAudioTrack":true}); code!=204 {t.Fatalf("language preference %d",code)}
	if code, _ := s.call(http.MethodPost, "/QuickConnect/Initiate", androidHeader(""), nil); code != http.StatusUnauthorized {
		t.Fatalf("unexpected pairing availability HTTP %d", code)
	}
	t.Log("Disposable hidden non-admin account verified")
	views := s.viewsByType(t, token)
	var movies, shows, episodes QueryResult
	if code := s.get(t, "/Items?ParentId="+views["movies"]+"&Limit=10", token, &movies); code != http.StatusOK || len(movies.Items) != expectedMovies {
		t.Fatalf("movie listing HTTP %d / %d", code, len(movies.Items))
	}
	if code := s.get(t, "/Items?ParentId="+views["tvshows"]+"&Limit=10", token, &shows); code != http.StatusOK || len(shows.Items) != 1 {
		t.Fatalf("series listing HTTP %d / %d", code, len(shows.Items))
	}
	if code := s.get(t, "/Shows/"+shows.Items[0].Id+"/Episodes", token, &episodes); code != http.StatusOK || len(episodes.Items) != 1 {
		t.Fatalf("episode listing HTTP %d / %d", code, len(episodes.Items))
	}
	ids := map[string]string{b: episodes.Items[0].Id}
	for _, movie := range movies.Items {
		if strings.HasPrefix(movie.Name, "01") {
			ids[a] = movie.Id
		}
		if strings.HasPrefix(movie.Name, "04") {
			ids[waiting] = movie.Id
		}
		if strings.HasPrefix(movie.Name, "03") {
			ids[control] = movie.Id
		}
	}
	if tlsCase && os.Getenv("VIVOAPK_WEB_CASE") == "mp4" {
        id,e:=accounts.ParseID(ids[a]); if e!=nil {t.Fatal("missing MP4")}
        session:=accounts.WithSubscriptionSource(ctx,user.ID,origin.ID)
        vs,e:=s.handler.Library.Versions(session,user,id)
        if e!=nil || len(vs)!=1 {t.Fatal("expected one MP4 version")}
        av,e:=s.handler.Playback.Analyze(session,vs[0])
        if e!=nil || len(av.Streams)<36 || av.Streams[21].Language!="por" {t.Fatal("missing MP4 PT index")}
    } else if os.Getenv("VIVOAPK_TEST_ANDROID_WEB") == "1" && quality == "" {
        // The details picker needs the original tracks before Play. Probe the
        // short control through Polyfin. No subtitle or selection is seeded.
        id, err := accounts.ParseID(ids[control])
        if err != nil { t.Fatal("missing Web control") }
        session := accounts.WithSubscriptionSource(ctx, user.ID, origin.ID)
        versions, err := s.handler.Library.Versions(session, user, id)
        if err != nil || len(versions) != 1 { t.Fatal("expected a single Web control version") }
        av, err := s.handler.Playback.Analyze(session, versions[0])
        if err != nil || len(av.Streams) != 32 || av.Streams[22].Language != "por" {
            t.Fatal("bad Web control subtitle order")
        }
    }
    if quality!="" {
        id,e:=accounts.ParseID(ids[control]); if e!=nil {t.Fatal("missing quality fixture")}
        session:=accounts.WithSubscriptionSource(ctx,user.ID,origin.ID)
        vs,e:=s.handler.Library.Versions(session,user,id)
        if e!=nil || len(vs)!=1 {t.Fatal("expected one fixture version")}
        av,e:=s.handler.Playback.Analyze(session,vs[0])
        if e!=nil || len(av.Streams)!=35 || av.Streams[25].Language!="por" {t.Fatal("missing original PT index")}
        // Match a pending text index without making a second media request.
        if os.Getenv("VIVOAPK_NATURAL_MKV_INDEX")!="1" {
            if _,e:=s.pool.Exec(ctx,"INSERT INTO media_subtitle_index (version_id,located,awaiting) VALUES ($1,'{}',ARRAY(SELECT generate_series(2,33))) ON CONFLICT (version_id) DO UPDATE SET located=EXCLUDED.located, awaiting=EXCLUDED.awaiting",vs[0].ID); e!=nil {t.Fatal(e)}
        } else if quality!="175k" {t.Fatal("expected the native transcode test")}
        t.Logf("ANDROID_QUALITY_FIXTURE mode=%s rate=%d pt=25",quality,av.Bitrate)
    }
    if tvCase {
        // The detail page already knows the streams. Seed only the index
		// state in this private test database, never the text or a play.
		id, err := accounts.ParseID(ids[waiting])
		if err != nil { t.Fatal("missing TV fixture") }
		session := accounts.WithSubscriptionSource(ctx, user.ID, origin.ID)
		versions, err := s.handler.Library.Versions(session, user, id)
		if err != nil || len(versions) != 1 { t.Fatalf("TV versions=%d error=%v", len(versions), err) }
		v := versions[0]
		av, err := s.handler.Playback.Analyze(session, v)
		if err != nil || len(av.Streams) != 27 { t.Fatalf("TV probe=%d error=%v", len(av.Streams), err) }
		// Stock Tizen has no window consumer. Keep a ready-file control
		// for it, with exactly the same operator actions and OCR checks.
		if os.Getenv("VIVOAPK_TEST_STOCK") != "1" {
			if _, err := s.pool.Exec(ctx, "INSERT INTO media_subtitle_index (version_id,located,awaiting) VALUES ($1,'{}',ARRAY(SELECT generate_series(2,26))) ON CONFLICT (version_id) DO UPDATE SET located=EXCLUDED.located, awaiting=EXCLUDED.awaiting", v.ID); err != nil {
				t.Fatal(err)
			}
			t.Log("TV_SUBRIP_WAITING=25 supplied_cues=0")
		}
	}
	if mkvOnly {
		ids[a] = ids[control]
	}
	for _, check := range []struct{ method, path string }{
		{http.MethodGet, "/Items"},
		{http.MethodGet, "/Videos/" + ids[a] + "/stream?static=true"},
		{http.MethodPost, "/Items/" + ids[a] + "/PlaybackInfo"},
	} {
		if code, _ := s.call(check.method, check.path, "", nil); code != http.StatusUnauthorized {
			t.Fatalf("anonymous authenticated route HTTP %d", code)
		}
	}
	if code, _ := s.call(http.MethodGet, "/ScheduledTasks", app("phone", token), nil); code != http.StatusForbidden {
		t.Fatalf("non-admin settings access HTTP %d", code)
	}
	t.Log("stage authorization: anonymous library, playback and byte stream blocked; admin inaccessible")
	// The driver receives only a local fixture account/passphrase and loopback URL.
	// Use a single unchanged official APK and its normal visible UI. No external server.
	driver:=exec.CommandContext(t.Context(),"python3",os.Getenv("VIVOAPK_TEST_UI"),stage.URL,userName)
	if tlsCase {
		scenario := os.Getenv("VIVOAPK_WEB_CASE")
		webPlayer := os.Getenv("VIVOAPK_TEST_ANDROID_WEB") == "1"
		webValid := (scenario == "mp4" && !mkvOnly && quality == "") || (scenario == "175k" && mkvOnly && quality == "175k")
		nativeValid := (scenario == "native-mp4" && !mkvOnly && quality == "") ||
			((scenario == "native-mkv" || scenario == "baseline-mkv" || scenario == "upright-mkv" || scenario == "locked-mkv") && mkvOnly && quality == "auto")
		if !androidUI || (webPlayer && !webValid) || (!webPlayer && !nativeValid) {
			t.Fatal("expected Android HTTPS playback fixture")
		}
		base := filepath.Join(os.Getenv("RUNNER_TEMP"), "loopback-tls")
		leaf, err := tls.LoadX509KeyPair(filepath.Join(base, "leaf.pem"), filepath.Join(base, "leaf.key"))
		if err != nil { t.Fatal(err) }
		secure := httptest.NewUnstartedServer(stage.Config.Handler)
		secure.TLS = &tls.Config{Certificates: []tls.Certificate{leaf}, MinVersion: tls.VersionTLS12}
		secure.StartTLS()
		t.Cleanup(secure.Close)
		// Host geometry counters remain on the existing local test listener.
		driver.Env = append(os.Environ(), "VIVOAPK_WEB_TLS_ORIGIN="+secure.URL)
	}
	driver.Stdin=strings.NewReader(userPass+"\n")
	driver.Stdout=os.Stdout
	driver.Stderr=os.Stderr
	uiActive.Store(true)
 runErr:=driver.Run();uiActive.Store(false)
 t.Logf("OFFICIAL_FORM_ATTEMPTS=%d",uiAttempts.Load())
 t.Logf("SYNTHETIC_ORIGIN peak=%d ordered=%d interleaved=%d mkv=%d",originPeak.Load(),counts[a].Load(),counts[b].Load(),counts[control].Load())
 if originPeak.Load()!=1 {t.Errorf("synthetic single-connection contract: got %d",originPeak.Load())}
	if live {
		t.Logf("TV_LIVE playlists=%d segments=%d sequence=%d", playlists.Load(), segments.Load(), latest.Load())
		if playlists.Load() < 2 || segments.Load() < 3 || latest.Load() < 2 {
			t.Error("channel did not advance")
		}
	}
	if runErr != nil {
		t.Fatalf("official playback driver: %v", runErr)
	}
	if mkvOnly {
		if counts[control].Load() == 0 || counts[a].Load() != 0 || counts[b].Load() != 0 {
			t.Fatal("expected only MKV source reads")
		}
		return
	}
	if tlsCase {
		if counts[a].Load() == 0 || counts[b].Load() != 0 || counts[control].Load() != 0 {
			t.Fatal("expected only the ordered MP4 over HTTPS")
		}
		return
	}
	// Exercise the iOS native menu on the same MP4 used by the stock Android APK.
	// Ask explicitly for Off and read two independent, real WebVTT renditions.
	for _, profile := range []string{"jellyfin-expo-native", "jellyfin-expo-native-fmp4"} {
		t.Run(profile, func(t *testing.T) {
			auth := strings.Replace(app("phone", token), "Test App", "Jellyfin iOS", 1)
			params := map[string]any{"DeviceProfile": deviceProfile(t,profile), "IsPlayback": true, "SubtitleStreamIndex": -1}
			var probe playbackInfoResponse
			path := "/Items/" + ids[a] + "/PlaybackInfo"
			code, body := s.call(http.MethodPost, path, auth, params)
			if code != 200 || json.Unmarshal(body, &probe) != nil || len(probe.MediaSources) != 1 {
				t.Fatalf("iOS discovery HTTP %d", code)
			}
			params["MediaSourceId"] = probe.MediaSources[0].Id
			code, body = s.call(http.MethodPost, path, auth, params)
			var info playbackInfoResponse
			if code != 200 || json.Unmarshal(body, &info) != nil || len(info.MediaSources) != 1 {
				t.Fatalf("iOS selection HTTP %d", code)
			}
			m := info.MediaSources[0]
			defer func() {
				report := map[string]any{"ItemId": ids[a], "MediaSourceId": m.Id, "PlaySessionId": info.PlaySessionId}
				if stop,_ := s.call(http.MethodPost,"/Sessions/Playing/Stopped",auth,report); stop!=204 { t.Errorf("stop %d",stop) }
			}()
			base, err := url.Parse(s.url + m.TranscodingUrl)
			if err != nil || m.DefaultSubtitleStreamIndex == nil || *m.DefaultSubtitleStreamIndex != -1 ||
				base.Query().Get("SubtitleMethod") != "Hls" || m.DefaultAudioStreamIndex == nil || *m.DefaultAudioStreamIndex != 2 {
				t.Fatalf("Expected iOS HLS menu, off and audio 2, direct=%v hls=%t", m.SupportsDirectPlay, m.TranscodingSubProtocol=="hls")
			}
			status,_,master := fetchText(t,base.String())
			if status!=200 || strings.Count(master,"TYPE=SUBTITLES")!=30 {
				t.Fatalf("iOS master HTTP %d, subtitles=%d",status,strings.Count(master,"TYPE=SUBTITLES"))
			}
			if os.Getenv("AV_SAMPLE_DIR") != "" {
                archiveAppleTest(t,base,master,"long-"+profile)
            }
            for index, want := range map[int]string{21:"TESTE PORTUGUES PT-01",22:"SEGUNDA LEGENDA BRASIL PT02"} {
				found := false
				for _, line := range strings.Split(master,"\n") {
					if !strings.Contains(line,fmt.Sprintf("subtitles%d/main.m3u8",index)) { continue }
					if !strings.Contains(line,"DEFAULT=NO") {t.Fatal("Off changed to default")}
					_,part,_:=strings.Cut(line,"URI=\"")
					path,_,_:=strings.Cut(part,"\"")
					playlist,err:=base.Parse(path)
					if err!=nil || playlist.Host!=base.Host {t.Fatal("invalid rendition")}
					status,_,pl:=fetchText(t,playlist.String())
					if status!=200 {t.Fatalf("iOS playlist HTTP %d",status)}
					for _,v:=range strings.Split(pl,"\n") {
						if strings.HasPrefix(v,"#") || !strings.Contains(v,".vtt") {continue}
						segment,err:=playlist.Parse(v)
						if err!=nil||segment.Host!=base.Host {t.Fatal("invalid segment")}
						status,_,text:=fetchText(t,segment.String())
						if status==200 && strings.Contains(text,"WEBVTT") && strings.Contains(text,want) { found=true; break }
					}
				}
				if !found {t.Errorf("iOS Portuguese cue %d missing",index)} else {t.Logf("IOS_NATIVE_HLS_VISIBLE profile=%s index=%d tracks=30 off=true",profile,index)}
			}
		})
	}
	if originPeak.Load()!=1 { t.Errorf("origin concurrency with native iOS = %d",originPeak.Load()) }
}
