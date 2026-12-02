package bridge

import(
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "net/url"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)
func mediaFixture(t *testing.T,handler http.HandlerFunc)*fixture{
 t.Helper()
 f:=&fixture{}
 f.server=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path=="/player_api.php"{
   if r.URL.Query().Get("password")!="correct-password"{w.WriteHeader(403);return}
   fmt.Fprint(w,"{\"user_info\":{\"auth\":1,\"status\":\"Active\",\"exp_date\":null,\"max_connections\":1,\"allowed_output_formats\":[\"ts\",\"m3u8\"]}}");return
  }
  handler(w,r)
 }))
 t.Cleanup(f.server.Close)
 p,e:=NewProvider(f.server.URL,true);if e!=nil{t.Fatal(e)}
 f.b,e=New(p,[]byte(strings.Repeat("x",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 return f
}
func fixtureSession(t *testing.T,b *Bridge,a loginReply)*session{
 t.Helper()
 r:=httptest.NewRequest("GET","/Users/Me",nil);r.Header.Set("X-Emby-Token",a.AccessToken)
 s,e:=b.lookup(r);if e!=nil{t.Fatal(e)};return s
}
func issueFixture(t *testing.T,f *fixture,s *session,item,kind,key,ext string)*playGrant{
 t.Helper()
 u,e:=f.b.provider.mediaURL(s.account,kind,key,ext);if e!=nil{t.Fatal(e)}
 g,e:=f.b.media.issue(s,item,ext,u,f.b.now());if e!=nil{t.Fatal(e)}
 return g
}
func TestPrivateMediaRangeAndHLS(t *testing.T){
 data:=[]byte("0123456789abcdef")
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path{
  case "/movie/alice/correct-password/1.mp4":
   w.Header().Set("Content-Type","video/mp4")
   http.ServeContent(w,r,"movie.mp4",time.Time{},bytes.NewReader(data))
  case "/live/alice/correct-password/2.m3u8":
   w.Header().Set("Content-Type","application/vnd.apple.mpegurl")
   fmt.Fprint(w,"#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:4\n#EXTINF:4,\nsegment.ts\n")
  case "/live/alice/correct-password/segment.ts":w.Header().Set("Content-Type","video/mp2t");_,_=w.Write(data)
  default:w.WriteHeader(404)
  }
 })
 a:=signIn(t,f,"alice","d1");b:=signIn(t,f,"bob","d2");s:=fixtureSession(t,f.b,a)
 movie:=strings.Repeat("1",32);g:=issueFixture(t,f,s,movie,"Movie","1","mp4")
 path:="/Videos/"+movie+"/stream.mp4?PlaySessionId="+g.id
 if call(f.b,"GET",path,"","",b.AccessToken).Code!=401{t.Fatal("foreign token accepted")}
 if call(f.b,"GET","/Videos/"+movie+"/stream.mp4","","","").Code!=401{t.Fatal("media without grant")}
 r:=httptest.NewRequest("GET",path,nil);r.Header.Set("Range","bytes=4-7")
 w:=httptest.NewRecorder();f.b.ServeHTTP(w,r)
 if w.Code!=206||w.Body.String()!="4567"||w.Header().Get("Content-Range")!="bytes 4-7/16"{t.Fatalf("Range relay failed %d",w.Code)}
 if f.b.provider.mediaClient.Timeout!=0{t.Fatal("continuous media has total timeout")}
 live:=strings.Repeat("2",32);h:=issueFixture(t,f,s,live,"TvChannel","2","m3u8")
 w=call(f.b,"GET","/Videos/"+live+"/stream.m3u8?PlaySessionId="+h.id,"","","")
 if w.Code!=200||strings.Contains(w.Body.String(),"correct-password")||strings.Contains(w.Body.String(),f.server.URL)||strings.Contains(w.Body.String(),"segment.ts"){t.Fatalf("manifest relay %d",w.Code)}
 var link string
 for _,l:=range strings.Split(w.Body.String(),"\n"){if strings.HasPrefix(l,"/Videos/"){link=l}}
 if link==""{t.Fatal("no opaque HLS target")}
 w=call(f.b,"GET",link,"","","")
 if w.Code!=200||!bytes.Equal(w.Body.Bytes(),data){t.Fatal("HLS segment not relayed")}
 if call(f.b,"GET",path,"","","").Code!=401{t.Fatal("old play not canceled on switch")}
 report,_:=json.Marshal(map[string]string{"PlaySessionId":h.id,"ItemId":live})
 if call(f.b,"POST","/Sessions/Playing/Stopped",string(report),"",b.AccessToken).Code!=404{t.Fatal("other user stopped play")}
 if call(f.b,"POST","/Sessions/Playing/Stopped",string(report),"",a.AccessToken).Code!=204||call(f.b,"GET",link,"","","").Code!=401{t.Fatal("stop did not revoke grant")}
}
func TestMediaStopClosesUpstream(t *testing.T){
 began:=make(chan struct{});closed:=make(chan struct{})
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){
  if !strings.HasSuffix(r.URL.Path,"/1.ts"){w.WriteHeader(404);return}
  w.Header().Set("Content-Type","video/mp2t");_,_=w.Write(testLivePackets(32));w.(http.Flusher).Flush()
  close(began);<-r.Context().Done();close(closed)
 })
 a:=signIn(t,f,"alice","d1");s:=fixtureSession(t,f.b,a);item:=strings.Repeat("3",32);g:=issueFixture(t,f,s,item,"TvChannel","1","ts")
 g.meta.kind="TvChannel"
 done:=make(chan struct{})
 go func(){defer close(done);call(f.b,"GET","/Videos/"+item+"/stream.ts?PlaySessionId="+g.id,"","","")}()
 select{case <-began:case <-time.After(3*time.Second):t.Fatal("upstream not opened")}
 body,_:=json.Marshal(map[string]string{"PlaySessionId":g.id,"ItemId":item})
 if call(f.b,"POST","/Sessions/Playing/Stopped",string(body),"",a.AccessToken).Code!=204{t.Fatal("stop rejected")}
 select{case <-closed:case <-time.After(3*time.Second):t.Fatal("upstream not canceled")}
 select{case <-done:case <-time.After(3*time.Second):t.Fatal("relay did not finish")}
 f.b.media.mu.Lock();defer f.b.media.mu.Unlock()
 if f.b.media.total!=0{t.Fatal("connection not released")}
}
func TestMediaAccountConnectionLimit(t *testing.T){
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){w.WriteHeader(404)})
 a:=signIn(t,f,"alice","d1");b:=signIn(t,f,"alice","d2");s1,s2:=fixtureSession(t,f.b,a),fixtureSession(t,f.b,b)
 g1:=issueFixture(t,f,s1,strings.Repeat("1",32),"TvChannel","1","ts")
 g2:=issueFixture(t,f,s2,strings.Repeat("2",32),"TvChannel","2","ts")
 if e:=f.b.media.admit(g1,1,time.Now());e!=nil{t.Fatal(e)}
 if e:=f.b.media.admit(g2,1,time.Now());e!=errMediaLimit{t.Fatal("second device exceeded source limit")}
 release,e:=f.b.media.acquire(context.Background(),s1,g1,1);if e!=nil{t.Fatal(e)};defer release()
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Millisecond);defer cancel()
 if _,e=f.b.media.acquire(ctx,s1,g1,1);e!=errMediaLimit{t.Fatal("second upstream connection exceeded source limit")}
}
func TestHLSRefusesUnsafeManifest(t *testing.T){
 base,_:=url.Parse("https://provider.invalid/live/account/pass/1.m3u8")
 allow:=func(u *url.URL)bool{return u.Host=="provider.invalid"&&u.Scheme=="https"}
 link:=func(u *url.URL)(string,error){return "/opaque/target",nil}
 for _,manifest:=range []string{
  "#EXTM3U\nhttps://other.invalid/private.ts\n",
  "#EXTM3U\n#EXT-X-KEY:METHOD=AES-128,URI=\"secret.key\"\nsegment.ts\n",
  "#EXTM3U\n#EXT-X-DEFINE:NAME=\"x\",VALUE=\"https://provider.invalid/\"\n",
  "#EXTM3U\n#EXT-X-SESSION-DATA:URI=\"private\"\n",
 }{if _,e:=rewriteHLS(strings.NewReader(manifest),base,allow,link);e==nil{t.Fatal("unsafe manifest accepted")}}
 good:="#EXTM3U\n#EXT-X-MAP:URI=\"init.mp4\"\n#EXTINF:4,\nsegment.m4s\n"
 v,e:=rewriteHLS(strings.NewReader(good),base,allow,link)
 if e!=nil||!strings.Contains(string(v),"URI=\"/opaque/target\"")||strings.Contains(string(v),"init.mp4"){t.Fatal("HLS URI attribute not rewritten")}
}
func TestProfileDirectOnly(t *testing.T){
 var a analysis
 a.Format.Name="mpegts";a.Format.BitRate="5000000";a.Streams=[]probeStream{{Index:0,Type:"video",Codec:"h264",Width:1920,Height:1080,Pixel:"yuv420p"},{Index:1,Type:"audio",Codec:"aac",Channels:2,SampleRate:"48000"}}
 p:=&deviceProfile{DirectPlayProfiles:[]directProfile{{Type:"Video",Container:"ts",VideoCodec:"h264",AudioCodec:"aac"}}}
 if !profileAccepts(p,&a,"ts",6000000,nil,nil){t.Fatal("known matching profile")}
 if profileAccepts(p,&a,"ts",4000000,nil,nil){t.Fatal("bitrate cap ignored")}
 p.CodecProfiles=[]codecProfile{{Type:"Video",Codec:"h264",Conditions:[]condition{{Condition:"LessThanEqual",Property:"Height",Value:"720",IsRequired:true}}}}
 if profileAccepts(p,&a,"ts",6000000,nil,nil){t.Fatal("resolution constraint ignored")}
 p.CodecProfiles[0].Conditions[0].Property="UnknownRequiredProperty"
 if profileAccepts(p,&a,"ts",6000000,nil,nil){t.Fatal("unknown required property accepted")}
}


// Synthetic packet framing only; real image/audio decode is in Media CI.
func testLivePackets(count int)[]byte{
 data:=make([]byte,count*tsPacket)
 for i:=0;i<count;i++{data[i*tsPacket]=0x47;data[i*tsPacket+3]=0x10|byte(i%16)}
 return data
}
func TestDirectLivePacketSniffAndRefusal(t *testing.T){
 data:=testLivePackets(32)
 if at,ok:=liveTSStart(data);!ok||at!=0{t.Fatal("aligned TS not recognized")}
 if at,ok:=liveTSStart(append([]byte{1,2,3},data...));!ok||at!=3{t.Fatal("TS synchronization failed")}
 if _,ok:=liveTSStart([]byte("<html>error</html>"));ok{t.Fatal("non-media recognized as TS")}
 for _,status:=range []int{401,403,429,503,200}{
  t.Run(fmt.Sprint(status),func(t *testing.T){
   var requests atomic.Int32
   f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){
    requests.Add(1)
    if status!=200{w.WriteHeader(status);return}
    w.Header().Set("Content-Type","video/mp2t")
    _,_=w.Write(bytes.Repeat([]byte("provider error page"),300))
   })
   a:=signIn(t,f,"alice","d1");s:=fixtureSession(t,f.b,a);item:=strings.Repeat("4",32);g:=issueFixture(t,f,s,item,"TvChannel","1","ts");g.meta.kind="TvChannel"
   path:="/Videos/"+item+"/stream.ts?PlaySessionId="+g.id
   w:=call(f.b,"GET",path,"","","")
   want:=status;if want==401{want=403};if want==200{want=415}
   if w.Code!=want||w.Body.Len()!=0||requests.Load()!=1{t.Fatalf("status=%d requests=%d unexpected body=%d",w.Code,requests.Load(),w.Body.Len())}
   f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock()
   if active!=0{t.Fatal("refusal leaked slot")}
  })
 }
}
func TestDirectLiveStartupCancellation(t *testing.T){
 began,closed:=make(chan struct{}),make(chan struct{})
 var requests atomic.Int32
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){
  if requests.Add(1)!=1{w.WriteHeader(502);return}
  w.Header().Set("Content-Type","video/mp2t");w.(http.Flusher).Flush()
  close(began);<-r.Context().Done();close(closed)
 })
 a:=signIn(t,f,"alice","d1");s:=fixtureSession(t,f.b,a);item:=strings.Repeat("5",32);g:=issueFixture(t,f,s,item,"TvChannel","1","ts");g.meta.kind="TvChannel"
 done:=make(chan struct{})
 go func(){defer close(done);call(f.b,"GET","/Videos/"+item+"/stream.ts?PlaySessionId="+g.id,"","","")}()
 select{case <-began:case <-time.After(3*time.Second):t.Fatal("opening not started")}
 body,_:=json.Marshal(map[string]string{"PlaySessionId":g.id,"ItemId":item})
 if call(f.b,"POST","/Sessions/Playing/Stopped",string(body),"",a.AccessToken).Code!=204{t.Fatal("Stop")}
 select{case <-closed:case <-time.After(3*time.Second):t.Fatal("startup source not closed")}
 select{case <-done:case <-time.After(3*time.Second):t.Fatal("startup relay not stopped")}
 if requests.Load()!=1{t.Fatal("retried after Stop")}
 f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock()
 if active!=0{t.Fatal("startup slot leaked")}
}

func TestEstimatedBitrateAndAudioDTO(t *testing.T){
 var a analysis;a.Format.Name="mpegts"
 a.Streams=[]probeStream{{Index:0,Type:"video",Codec:"h264",Width:1920,Height:1080},{Index:1,Type:"audio",Codec:"aac",Channels:2}}
 a.Streams[1].Tags.Language="por";a.Streams[1].Tags.Title="Português"
 p:=&deviceProfile{DirectPlayProfiles:[]directProfile{{Type:"Video",Container:"ts",VideoCodec:"h264",AudioCodec:"aac"}},TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Container:"ts",VideoCodec:"h264",AudioCodec:"aac"}}}
 if countedSourceBitrate(&a)!=10_000_000||!profileAccepts(p,&a,"ts",12_000_000,nil,nil)||profileAccepts(p,&a,"ts",5_000_000,nil,nil){t.Fatal("unknown bitrate limit")}
 if plan,ok:=copyVideoPlan(p,&a,playbackRequest{},12_000_000);!ok||plan.encode!=nil{t.Fatal("unnecessary video conversion")}
 if a.Format.BitRate!=""{t.Fatal("estimated rate advertised as measured")}
 dto:=a.Streams[1].dto();if dto["Language"]!="por"||dto["Title"]!="Português"||dto["DisplayTitle"]!="Português"{t.Fatal("language metadata lost")}
}
func TestMediaRedirectOnlyAllowedOrigins(t *testing.T){
 var hits atomic.Int32
 target:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  hits.Add(1);if r.Header.Get("Range")!="bytes=0-9"||r.Header.Get("Referer")!=""||r.Header.Get("Authorization")!=""{t.Error("wrong redirected headers")}
  w.Header().Set("Content-Range","bytes 0-9/20");w.Header().Set("Content-Length","10");w.WriteHeader(206);_,_=w.Write([]byte("0123456789"))
 }));defer target.Close()
 origin:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){http.Redirect(w,r,target.URL+"/media",302)}));defer origin.Close()
 p,e:=NewProvider(origin.URL,true);if e!=nil{t.Fatal(e)}
 u,_:=url.Parse(origin.URL+"/live/private")
 if res,e:=p.openMedia(context.Background(),"GET",u,"bytes=0-9");e==nil{res.Body.Close();t.Fatal("foreign redirect accepted")}
 if hits.Load()!=0{t.Fatal("foreign target contacted")}
 if e=p.ConfigureMediaOrigins(target.URL);e!=nil{t.Fatal(e)}
 res,e:=p.openMedia(context.Background(),"GET",u,"bytes=0-9");if e!=nil{t.Fatal(e)};defer res.Body.Close()
 if _,e=verifiedPartial(res,"bytes=0-9",20);e!=nil||hits.Load()!=1||res.Request.URL.Host==u.Host{t.Fatal("authorized redirect or range invalid")}
}
