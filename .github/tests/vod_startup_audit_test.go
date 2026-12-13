package jellyfin

// Mandatory performance regression gate using the official Android profile,
// native sealed subscription and synthetic long media with a single-range
// provider. No production media, credentials or provider requests.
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
    "github.com/moodiness/polyfin/internal/subtitles"
)

type startupAuditCounters struct {
    calls, multi, bytes, active, peak atomic.Int64
}
type startupAuditReader struct {
    file *os.File
    ctx context.Context
    count *startupAuditCounters
}
func (r *startupAuditReader) Seek(off int64, whence int) (int64,error) { return r.file.Seek(off,whence) }
func (r *startupAuditReader) Read(p []byte)(int,error) {
    if len(p)>64<<10 { p=p[:64<<10] }
    timer:=time.NewTimer(3*time.Millisecond)
    defer timer.Stop()
    select {case <-r.ctx.Done():return 0,r.ctx.Err();case <-timer.C:}
    n,e:=r.file.Read(p);r.count.bytes.Add(int64(n));return n,e
}
func startupAuditTime(sec int) string {
    return fmt.Sprintf("%02d:%02d:%02d,000",sec/3600,(sec/60)%60,sec%60)
}
func startupAuditFFmpeg(t *testing.T, ffmpeg string,args ...string){
    t.Helper()
    cmd:=exec.CommandContext(t.Context(),ffmpeg,append([]string{"-hide_banner","-loglevel","error","-nostdin","-y"},args...)...)
    if output,err:=cmd.CombinedOutput();err!=nil{t.Fatalf("generate synthetic media: %v %s",err,output)}
}
func startupAuditMedia(t *testing.T,ffmpeg,dir string) map[string]string{
    t.Helper()
    seed:=filepath.Join(dir,"seed.mp4")
    startupAuditFFmpeg(t,ffmpeg,"-f","lavfi","-i","testsrc2=size=320x180:rate=8:duration=2","-f","lavfi","-i","sine=frequency=440:sample_rate=44100:duration=2","-t","2","-c:v","libx264","-preset","ultrafast","-crf","18","-pix_fmt","yuv420p","-g","8","-c:a","aac","-b:a","64k",seed)
    media:=map[string]string{}
    for _,f:=range []struct{ext,codec,path string;duration,tracks,audio int}{
        {"mkv","srt","/movie/user/secret/11.mkv",5166,27,1},
        {"mp4","mov_text","/series/user/secret/13.mp4",3264,30,5},
    }{
        args:=[]string{"-stream_loop","-1","-i",seed}
        for i:=0;i<f.tracks;i++{
            name:=filepath.Join(dir,fmt.Sprintf("%s-%02d.srt",f.ext,i))
            var text strings.Builder
            spacing:=5
            if f.ext=="mp4"&&i<10{spacing=180}
            n:=0
            for sec:=1;sec+2<f.duration;sec+=spacing{
                n++
                fmt.Fprintf(&text,"%d\n%s --> %s\nVIVOAPK STARTUP AUDIT %02d %d\n\n",n,startupAuditTime(sec),startupAuditTime(sec+2),i,n)
            }
            if err:=os.WriteFile(name,[]byte(text.String()),0600);err!=nil{t.Fatal(err)}
            args=append(args,"-i",name)
        }
        args=append(args,"-t",fmt.Sprint(f.duration),"-map","0:v:0")
        for i:=0;i<f.audio;i++{args=append(args,"-map","0:a:0")}
        for i:=0;i<f.tracks;i++{args=append(args,"-map",fmt.Sprintf("%d:s:0",i+1))}
        args=append(args,"-c:v","copy","-c:a","copy","-c:s",f.codec)
        // Keep the ordinary MP4 moov at the end. Dense and sparse cue
        // tracks intentionally differ in their number of source ranges.
        file:=filepath.Join(dir,"long."+f.ext)
        startupAuditFFmpeg(t,ffmpeg,append(args,file)...)
        st,err:=os.Stat(file);if err!=nil{t.Fatal(err)}
        if st.Size()<16<<20{t.Fatalf("synthetic long media too small: %s %d",f.ext,st.Size())}
        t.Logf("STREAMING_AUDIT_FIXTURE kind=%s duration_seconds=%d bytes=%d subtitles=%d audio=%d",f.ext,f.duration,st.Size(),f.tracks,f.audio)
        media[f.path]=file
    }
    media["/movie/user/secret/14.mp4"]=media["/series/user/secret/13.mp4"]
    return media
}

type startupAuditResponse struct {
    kind string
    status int
    firstMS,totalMS int64
    bytes int
    ok bool
}

func TestVivoAPKStreamingStartupAudit(t *testing.T){
    ffmpeg:=os.Getenv("POLYFIN_TEST_FFMPEG")
    if ffmpeg==""{t.Fatal("official FFmpeg required for this audit")}
    ctx:=t.Context()
    dir:=t.TempDir()
    media:=startupAuditMedia(t,ffmpeg,dir)
    counters:=map[string]*startupAuditCounters{}
    for path:=range media{counters[path]=&startupAuditCounters{}}
    provider:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
        if path,ok:=media[r.URL.Path];ok{
            count:=counters[r.URL.Path]
            count.calls.Add(1)
            active:=count.active.Add(1)
            defer count.active.Add(-1)
            for peak:=count.peak.Load();active>peak&&!count.peak.CompareAndSwap(peak,active);peak=count.peak.Load(){}
            timer:=time.NewTimer(75*time.Millisecond)
            defer timer.Stop()
            select{case <-r.Context().Done():return;case <-timer.C:}
            // Model a provider serving one range per HTTP response. A
            // multi-range request receives only its first requested range.
            if v:=r.Header.Get("Range");strings.Contains(v,","){
                count.multi.Add(1)
                r=r.Clone(r.Context())
                r.Header.Set("Range",strings.SplitN(v,",",2)[0])
            }
            file,err:=os.Open(path);if err!=nil{http.Error(w,"fixture unavailable",500);return}
            defer file.Close()
            http.ServeContent(w,r,filepath.Base(path),time.Time{},&startupAuditReader{file,r.Context(),count})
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
			v = map[string]any{"info":map[string]any{},"episodes":map[string]any{"1":[]map[string]any{{"id":"13","episode_num":1,"title":"Fixture Episode","container_extension":"mp4","info":map[string]any{"duration_secs":3264}}}}}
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
	var quotaChecks atomic.Int64
    s.handler.Playback.LiveSources(func(ctx context.Context,id accounts.ID)(iptv.Limit,error){
        bound,err:=s.iptv.Connections(ctx,id)
        if err!=nil{return bound,err}
        if id==origin.ID{
            quotaChecks.Add(1)
            bound.Connections=1
            if bound.Subscription==(accounts.ID{}){bound.Subscription=user.ID}
        }
        return bound,nil
    },nil)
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

    for _,tc:=range []struct{kind,id,path string;selected int}{
        {"mkv_selected",movieID,"/movie/user/secret/11.mkv",2},
        {"mp4_disabled",mp4MovieID,"/movie/user/secret/14.mp4",-1},
        {"mp4_selected",episodes.Items[0].Id,"/series/user/secret/13.mp4",6},
    }{
        t.Run(tc.kind,func(t *testing.T){
            count:=counters[tc.path]
            expected:=make([]byte,2<<20)
            f,e:=os.Open(media[tc.path]);if e!=nil{t.Fatal(e)}
            _,e=io.ReadFull(f,expected);f.Close();if e!=nil{t.Fatal(e)}
            for _,phase:=range []string{"cold","repeat"}{
                phaseCtx,phaseCancel:=context.WithTimeout(ctx,90*time.Second)
                beforeCalls,beforeBytes,beforeMulti:=count.calls.Load(),count.bytes.Load(),count.multi.Load()
                started:=time.Now()
                selected:=tc.selected
                if phase=="repeat" {
                    // Switch to the last embedded track (or enable the
                    // first one after the explicitly disabled playback).
                    switch tc.kind {case "mp4_disabled":selected=6;case "mp4_selected":selected=35;case "mkv_selected":selected=28}
                }
                payload,_:=json.Marshal(map[string]any{"DeviceProfile":profile,"IsPlayback":true,"MediaSourceId":tc.id,"SubtitleStreamIndex":selected})
                req,e:=http.NewRequestWithContext(phaseCtx,http.MethodPost,s.url+"/Items/"+tc.id+"/PlaybackInfo",bytes.NewReader(payload));if e!=nil{phaseCancel();t.Fatal(e)}
                req.Header.Set("Authorization",auth);req.Header.Set("Content-Type","application/json")
                res,e:=testClient.Do(req)
                var info playbackInfoResponse
                status:=0
                if e==nil{status=res.StatusCode;e=json.NewDecoder(res.Body).Decode(&info);res.Body.Close()}
                infoMS:=time.Since(started).Milliseconds()
                data:=map[string]any{"kind":tc.kind,"phase":phase,"playback_info_ms":infoMS,"playback_info_status":status,"origin_calls_before_info":count.calls.Load()-beforeCalls,"origin_bytes_before_info":count.bytes.Load()-beforeBytes}
                if e!=nil||status!=http.StatusOK||len(info.MediaSources)!=1{
                    data["outcome"]="PLAYBACK_INFO_FAILED"
                    encoded,_:=json.Marshal(data);t.Logf("STREAMING_AUDIT_RESULT %s",encoded)
                    phaseCancel()
                    t.Fatalf("long media PlaybackInfo failed: %s %s status=%d err=%v",tc.kind,phase,status,e)
                }
                source:=info.MediaSources[0]
                if source.DefaultSubtitleStreamIndex==nil||*source.DefaultSubtitleStreamIndex!=selected{
                    phaseCancel()
                    t.Fatalf("explicit subtitle selection not honored: %s %s wanted=%d got=%v",tc.kind,phase,selected,source.DefaultSubtitleStreamIndex)
                }
                data["selected_subtitle"]=selected
                data["direct"]=source.SupportsDirectPlay;data["protocol"]=source.Protocol
                var external []string
                totalSub,embedded:=0,0
                for _,stream:=range source.MediaStreams{
                    if stream.Type!="Subtitle"{continue};totalSub++
                    if stream.DeliveryMethod=="Embed"&&!stream.IsExternal&&stream.DeliveryUrl==""&&((tc.kind=="mkv_selected"&&stream.Codec=="subrip")||(tc.kind!="mkv_selected"&&stream.Codec=="mov_text")){embedded++}
                    if stream.DeliveryMethod=="External"&&(stream.Codec=="subrip"||stream.Codec=="srt"||stream.Codec=="webvtt")&&stream.DeliveryUrl!=""{
                        u,e:=url.Parse(stream.DeliveryUrl);if e!=nil{phaseCancel();t.Fatal(e)}
                        external=append(external,s.url+u.RequestURI())
                    }
                }
                data["subtitle_tracks"]=totalSub;data["external_tracks"]=len(external);data["embedded_tracks"]=embedded
                wantTracks:=30
                if tc.kind=="mkv_selected"{wantTracks=27}
                if totalSub!=wantTracks||embedded!=wantTracks||len(external)!=0{
                    phaseCancel()
                    t.Fatalf("long native track contract %s %s: total=%d embed=%d external=%d",tc.kind,phase,totalSub,embedded,len(external))
                }
                q:=url.Values{"static":{"true"},"mediaSourceId":{source.Id},"playSessionId":{info.PlaySessionId},"deviceId":{"phone-id"}}
                addresses:=append([]string{s.url+"/Videos/"+tc.id+"/stream?"+q.Encode()},external...)
                gate:=make(chan struct{})
                results:=make(chan startupAuditResponse,len(addresses))
                mediaCtx,stopMedia:=context.WithTimeout(phaseCtx,35*time.Second)
                for i,address:=range addresses{
                    go func(i int,address string){
                        <-gate
                        row:=startupAuditResponse{kind:"subtitle"}
                        if i==0{row.kind="video"}
                        begun:=time.Now()
                        defer func(){row.totalMS=time.Since(begun).Milliseconds();results<-row}()
                        r,e:=http.NewRequestWithContext(mediaCtx,http.MethodGet,address,nil);if e!=nil{return}
                        if i==0{r.Header.Set("Authorization",auth);r.Header.Set("Range","bytes=0-2097151")}
                        response,e:=testClient.Do(r);if e!=nil{return}
                        defer response.Body.Close()
                        row.status=response.StatusCode
                        var first [1]byte
                        n,e:=io.ReadFull(response.Body,first[:]);row.firstMS=time.Since(begun).Milliseconds()
                        if e!=nil||n!=1{return}
                        limit:=int64(1<<20)
                        if i==0{limit=(2<<20)-1}
                        rest,e:=io.ReadAll(io.LimitReader(response.Body,limit));if e!=nil{return}
                        body:=append(first[:],rest...)
                        row.bytes=len(body)
                        if i==0{
                            row.ok=(row.status==200||row.status==206)&&bytes.Equal(body,expected)
                        }else{
                            cues,e:=subtitles.Parse(body);row.ok=row.status==200&&e==nil&&len(cues)>0
                        }
                    }(i,address)
                }
                close(gate)
                subtitleOK,subtitleFail:=0,0
                var video startupAuditResponse
                var maxSubtitleMS int64
                for range addresses{
                    row:=<-results
                    if row.kind=="video"{video=row;continue}
                    if row.ok{subtitleOK++}else{subtitleFail++}
                    maxSubtitleMS=max(maxSubtitleMS,row.totalMS)
                }
                stopMedia()
                data["video_status"]=video.status;data["video_first_byte_ms"]=video.firstMS;data["video_read_2mib_ms"]=video.totalMS;data["video_bytes"]=video.bytes;data["video_exact"]=video.ok
                data["external_ok"]=subtitleOK;data["external_failed"]=subtitleFail;data["external_max_ms"]=maxSubtitleMS
                data["origin_calls_total"]=count.calls.Load()-beforeCalls;data["origin_bytes_total"]=count.bytes.Load()-beforeBytes
                data["origin_multirange_attempts"]=count.multi.Load()-beforeMulti;data["origin_handler_peak"]=count.peak.Load()
                data["quota_checks"]=quotaChecks.Load()
                data["outcome"]="MEASURED"
                if !video.ok{data["outcome"]="VIDEO_FAILED"}
                // The budgets leave ample margin over the previous
                // measured 5–6 calls, 0.3–1.8 s negotiation and <0.4 s
                // video read; 285+ unnecessary Range calls must fail.
                if !video.ok||video.status!=http.StatusPartialContent||video.firstMS>3000||video.totalMS>6000||infoMS>8000||count.calls.Load()-beforeCalls>16||count.multi.Load()-beforeMulti!=0||count.peak.Load()!=1||subtitleFail!=0 {
                    phaseCancel()
                    encoded,_:=json.Marshal(data);t.Fatalf("STREAMING_AUDIT_RESULT %s: startup regression budget failed",encoded)
                }
                // Compare a seek halfway into the same long original
                // file using the same authorized native play session.
                seekFile,e:=os.Open(media[tc.path]);if e!=nil{phaseCancel();t.Fatal(e)}
                st,e:=seekFile.Stat();if e!=nil{seekFile.Close();phaseCancel();t.Fatal(e)}
                offset:=st.Size()/2
                seekExpected:=make([]byte,256<<10)
                _,e=seekFile.ReadAt(seekExpected,offset);seekFile.Close();if e!=nil{phaseCancel();t.Fatal(e)}
                seekCtx,stopSeek:=context.WithTimeout(phaseCtx,8*time.Second)
                seekReq,e:=http.NewRequestWithContext(seekCtx,http.MethodGet,addresses[0],nil);if e!=nil{stopSeek();phaseCancel();t.Fatal(e)}
                seekReq.Header.Set("Authorization",auth)
                seekReq.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",offset,offset+int64(len(seekExpected))-1))
                seekResp,e:=testClient.Do(seekReq)
                seekOK:=false
                if e==nil{
                    got,readErr:=io.ReadAll(io.LimitReader(seekResp.Body,int64(len(seekExpected))+1))
                    seekResp.Body.Close()
                    seekOK=readErr==nil&&seekResp.StatusCode==http.StatusPartialContent&&bytes.Equal(got,seekExpected)
                }
                stopSeek();phaseCancel()
                data["seek_exact"]=seekOK
                encoded,_:=json.Marshal(data);t.Logf("STREAMING_AUDIT_RESULT %s",encoded)
                if !seekOK{t.Fatal("long media seek failed")}
                report:=map[string]any{"ItemId":tc.id,"MediaSourceId":source.Id,"PlaySessionId":info.PlaySessionId,"PlayMethod":"DirectPlay"}
                if code,_:=s.call(http.MethodPost,"/Sessions/Playing/Stopped",auth,report);code!=http.StatusNoContent{t.Errorf("stop report HTTP %d",code)}
            }
        })
    }
    if quotaChecks.Load()==0{t.Fatal("synthetic physical quota callback was not exercised")}
    t.Log("STREAMING_STARTUP_REGRESSION=PASS; NOT_PHYSICAL_CLIENT_ACCEPTANCE; NO_DEPLOYMENT")
}
