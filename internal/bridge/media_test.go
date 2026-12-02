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
  w.Header().Set("Content-Type","video/mp2t");_,_=w.Write(bytes.Repeat([]byte{0x47},188));w.(http.Flusher).Flush()
  close(began);<-r.Context().Done();close(closed)
 })
 a:=signIn(t,f,"alice","d1");s:=fixtureSession(t,f.b,a);item:=strings.Repeat("3",32);g:=issueFixture(t,f,s,item,"TvChannel","1","ts")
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
