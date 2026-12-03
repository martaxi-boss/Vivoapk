package bridge

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)

const deviceHeader = "MediaBrowser Client=\"Jellyfin\", Device=\"Test%20device\", DeviceId=\"d1\", Version=\"1\""
type fixture struct{b *Bridge;server *httptest.Server;calls,listed atomic.Int32;revoked atomic.Bool}
func setup(t *testing.T)*fixture{
 t.Helper()
 f:=&fixture{}
 f.server=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  q:=r.URL.Query();if r.URL.Path!="/player_api.php"||q.Get("password")!="correct-password"{w.WriteHeader(403);return}
  switch q.Get("action"){
  case "":
   f.calls.Add(1)
   if f.revoked.Load(){fmt.Fprint(w,"{\"user_info\":{\"auth\":0,\"status\":\"Disabled\"}}");return}
   fmt.Fprint(w,"{\"user_info\":{\"auth\":1,\"status\":\"Active\",\"exp_date\":null,\"max_connections\":\"1\",\"allowed_output_formats\":[\"ts\"]}}")
  case "get_vod_categories","get_live_categories","get_series_categories":fmt.Fprint(w,"[{\"category_id\":\"7\",\"category_name\":\"Category\"}]")
  case "get_vod_streams":
   f.listed.Add(1)
   fmt.Fprintf(w,"[{\"stream_id\":1,\"name\":%q,\"category_id\":7,\"stream_icon\":\"http://secret.invalid/password\"},{\"stream_id\":\"2\",\"name\":\"Second\",\"category_id\":7},{\"stream_id\":3,\"name\":\"Third\"}]",q.Get("username")+" movie")
  case "get_series":fmt.Fprint(w,"[{\"series_id\":9,\"name\":\"Series\"}]")
  case "get_live_streams":fmt.Fprint(w,"[{\"stream_id\":1,\"name\":\"Channel\",\"num\":1}]")
  default:w.WriteHeader(400)
  }
 }))
 t.Cleanup(f.server.Close)
 p,e:=NewProvider(f.server.URL,true);if e!=nil{t.Fatal(e)}
 f.b,e=New(p,[]byte(strings.Repeat("x",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 return f
}
func call(b *Bridge,method,path,body,header,token string)*httptest.ResponseRecorder{
 r:=httptest.NewRequest(method,path,strings.NewReader(body));if header!=""{r.Header.Set("Authorization",header)}
 if token!=""{r.Header.Set("X-Emby-Token",token)}
 w:=httptest.NewRecorder();b.ServeHTTP(w,r);return w
}
type loginReply struct{AccessToken string;User struct{Id,Name string};ServerId string}
func signIn(t *testing.T,f *fixture,name,device string)loginReply{
 t.Helper()
 body,_:=json.Marshal(map[string]string{"Username":name,"Pw":"correct-password"})
 w:=call(f.b,"POST","/Users/AuthenticateByName",string(body),strings.Replace(deviceHeader,"d1",device,1),"")
 if w.Code!=200{t.Fatalf("login status %d",w.Code)}
 var reply loginReply
 if e:=json.Unmarshal(w.Body.Bytes(),&reply);e!=nil||len(reply.AccessToken)!=32||len(reply.User.Id)!=32{t.Fatal("invalid authentication result")}
 for _,secret:=range []string{"correct-password",f.server.URL,"secret.invalid"}{if strings.Contains(w.Body.String(),secret){t.Fatal("private origin exposed")}}
 return reply
}
func TestDiscoveryAndSessionIsolation(t *testing.T){
 f:=setup(t)
 w:=call(f.b,"GET","/JeLLyFiN/System/Info/Public","","","")
 if w.Code!=200||!strings.Contains(w.Body.String(),"https://bridge.invalid"){t.Fatal("discovery")}
 a:=signIn(t,f,"alice","d1");b:=signIn(t,f,"bob","d2")
 if a.User.Id==b.User.Id||a.AccessToken==b.AccessToken{t.Fatal("identities shared")}
 for _,path:=range []string{"/Users/"+b.User.Id,"/UserViews?UserId="+b.User.Id}{
  if w=call(f.b,"GET",path,"","",a.AccessToken);w.Code!=403{t.Fatalf("cross-user request %d",w.Code)}
 }
 w=call(f.b,"GET","/Users/Me","",strings.Replace(deviceHeader,"d1","d2",1),a.AccessToken)
 if w.Code!=200||!strings.Contains(w.Body.String(),a.User.Id)||strings.Contains(w.Body.String(),b.User.Id){t.Fatal("reopened client lost its token-bound identity")}
 a2:=signIn(t,f,"alice","d1")
 if a2.User.Id!=a.User.Id||a2.AccessToken==a.AccessToken{t.Fatal("unstable ID or reused token")}
 if call(f.b,"GET","/Users/Me","","",a.AccessToken).Code!=401{t.Fatal("replaced token still works")}
 if call(f.b,"POST","/Sessions/Logout","","",a2.AccessToken).Code!=204||call(f.b,"GET","/Users/Me","","",a2.AccessToken).Code!=401{t.Fatal("logout did not revoke")}
 if call(f.b,"GET","/Users/Me","","",b.AccessToken).Code!=200{t.Fatal("other account revoked")}
}
func TestExpirationAndOriginRevocation(t *testing.T){
 f:=setup(t);now:=time.Now();f.b.now=func()time.Time{return now}
 a:=signIn(t,f,"alice","d1")
 f.revoked.Store(true);now=now.Add(61*time.Second)
 if call(f.b,"GET","/Users/Me","","",a.AccessToken).Code!=401{t.Fatal("revocation not enforced")}
 f.revoked.Store(false)
 if call(f.b,"GET","/Users/Me","","",a.AccessToken).Code!=401{t.Fatal("revoked token resurrected")}
 b:=signIn(t,f,"alice","d1");now=now.Add(25*time.Hour)
 if call(f.b,"GET","/Users/Me","","",b.AccessToken).Code!=200{t.Fatal("active device forced to sign in after a day")}
 now=now.Add(sessionTTL+time.Second);f.b.Sweep()
 if call(f.b,"GET","/Users/Me","","",b.AccessToken).Code!=401{t.Fatal("expired local session accepted")}
}
func TestCatalogPagingAndIsolation(t *testing.T){
 f:=setup(t);a:=signIn(t,f,"alice","d1");b:=signIn(t,f,"bob","d2")
 path:="/Items?IncludeItemTypes=Movie&Limit=1&StartIndex=1"
 w:=call(f.b,"GET",path,"","",a.AccessToken)
 var result struct{Items []struct{Id,Name string};TotalRecordCount,StartIndex int}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&result)!=nil||result.TotalRecordCount!=3||result.StartIndex!=1||len(result.Items)!=1||result.Items[0].Name!="Second"{t.Fatalf("bad page: status %d",w.Code)}
 first:=call(f.b,"GET","/Items?IncludeItemTypes=Movie&SearchTerm=alice","","",a.AccessToken)
 if first.Code!=200||!strings.Contains(first.Body.String(),"alice movie")||f.listed.Load()!=1||strings.Contains(first.Body.String(),"secret.invalid"){t.Fatal("catalog not reused, missing result or leaked origin")}
 other:=call(f.b,"GET","/Items?IncludeItemTypes=Movie","","",b.AccessToken)
 if other.Code!=200||strings.Contains(other.Body.String(),"alice movie")||!strings.Contains(other.Body.String(),"bob movie"){t.Fatal("cross-account catalog")}
 if w:=call(f.b,"GET","/Items?IncludeItemTypes=Movie&IsFavorite=true","","",a.AccessToken);w.Code!=200||!strings.Contains(w.Body.String(),"\"TotalRecordCount\":0"){t.Fatal("empty favorites must reflect real user state")}
 if call(f.b,"GET","/Items/00000000000000000000000000000000/PlaybackInfo","","",a.AccessToken).Code!=501{t.Fatal("playback misrepresented")}
 if call(f.b,"GET","/Items/"+result.Items[0].Id,"","",b.AccessToken).Code!=404{t.Fatal("foreign item accessible")}
}
func TestProviderValidationAndRedirect(t *testing.T){
 cases:=[]struct{json string;want error}{
  {"{\"user_info\":{\"auth\":\"1\",\"status\":\"Active\",\"exp_date\":\"1\",\"max_connections\":\"1\"}}",ErrDenied},
  {"{\"user_info\":{\"auth\":1,\"status\":\"Expired\",\"exp_date\":null,\"max_connections\":1}}",ErrDenied},
  {"{\"user_info\":{\"auth\":1,\"status\":\"Active\",\"max_connections\":1}}",ErrOrigin},
  {"{\"user_info\":{\"auth\":1,\"status\":\"Active\",\"exp_date\":null,\"max_connections\":\"1\"}} trailing",ErrOrigin},
 }
 for _,c:=range cases{
  t.Run(c.json,func(t *testing.T){s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){fmt.Fprint(w,c.json)}));defer s.Close()
   p,e:=NewProvider(s.URL,true);if e!=nil{t.Fatal(e)}
   _,e=p.validate(context.Background(),account{"a","p"},time.Now());if e!=c.want{t.Fatalf("unexpected error %v",e)}
  })
 }
 var redirected atomic.Bool
 dst:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){redirected.Store(true)}));defer dst.Close()
 src:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){http.Redirect(w,r,dst.URL,302)}));defer src.Close()
 p,_:=NewProvider(src.URL,true);_,e:=p.validate(context.Background(),account{"a","p"},time.Now())
 if e!=ErrOrigin||redirected.Load(){t.Fatal("unsafe redirect")}
 if _,e=NewProvider(src.URL,false);e==nil{t.Fatal("HTTP not explicitly authorized")}
}
func TestArrayCompleteness(t *testing.T){
 for _,v:=range []string{"[{\"stream_id\":1}", "[{\"stream_id\":1}] garbage","[{\"stream_id\":1}] []"}{
  res:=&http.Response{Body:ioNop(v),ContentLength:int64(len(v))}
  _,e:=decodeBounded(res,1024,func(d *json.Decoder)(int,error){n:=0;e:=eachItem(d,10,func(_ titleWire)error{n++;return nil});return n,e})
  if e==nil{t.Fatal("accepted incomplete/extra JSON")}
 }
 v:="[{},{}]"
 res:=&http.Response{Body:ioNop(v),ContentLength:int64(len(v))}
 _,e:=decodeBounded(res,1024,func(d *json.Decoder)(int,error){return 0,eachItem(d,1,func(_ titleWire)error{return nil})})
 if !errors.Is(e,ErrLimit){t.Fatal("did not reject over-limit list")}
}
type closeReader struct{*strings.Reader}
func(closeReader)Close()error{return nil}
func ioNop(s string)closeReader{return closeReader{strings.NewReader(s)}}

func TestRequestGateQueuesOfficialClientBurst(t *testing.T){
 b:=&Bridge{requestGate:make(chan struct{},1)}
 b.requestGate<-struct{}{}
 ctx,cancel:=context.WithTimeout(context.Background(),time.Second);defer cancel()
 acquired:=make(chan bool,1)
 go func(){acquired<-b.acquireRequest(ctx)}()
 select{
 case <-acquired:t.Fatal("saturated request gate rejected or bypassed the queued request")
 case <-time.After(30*time.Millisecond):
 }
 <-b.requestGate
 select{
 case ok:=<-acquired:
  if !ok{t.Fatal("queued request was not admitted after capacity returned")}
 case <-time.After(time.Second):t.Fatal("queued request did not resume")
 }
 <-b.requestGate
 cancelled,cancelNow:=context.WithCancel(context.Background());cancelNow()
 b.requestGate<-struct{}{}
 if b.acquireRequest(cancelled){t.Fatal("cancelled request acquired a saturated gate")}
 <-b.requestGate
 if b.acquireRequest(cancelled){t.Fatal("cancelled request acquired an available gate")}
 if len(b.requestGate)!=0{t.Fatal("gate capacity leaked")}
}

// Exercise the real Jellyfin HTTP catalog handler, not just the semaphore.
func TestOfficialCatalogBurstAfterGateCapacityReturns(t *testing.T){
 f:=setup(t);a:=signIn(t,f,"alice","d1")
 path:="/Items?IncludeItemTypes=Movie&Limit=1"
 if w:=call(f.b,"GET",path,"","",a.AccessToken);w.Code!=200{t.Fatal("warm catalog",w.Code)}
 for i:=0;i<cap(f.b.requestGate);i++{f.b.requestGate<-struct{}{}}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
 const n=16
 started:=make(chan struct{},n);done:=make(chan *httptest.ResponseRecorder,n)
 for i:=0;i<n;i++{go func(){
  r:=httptest.NewRequest("GET",path,nil).WithContext(ctx)
  r.Header.Set("X-Emby-Token",a.AccessToken)
  w:=httptest.NewRecorder();started<-struct{}{};f.b.ServeHTTP(w,r);done<-w
 }()}
 for i:=0;i<n;i++{<-started}
 select{case w:=<-done:t.Fatalf("catalog returned before capacity was released: %d",w.Code);case <-time.After(30*time.Millisecond):}
 for i:=0;i<cap(f.b.requestGate);i++{<-f.b.requestGate}
 for i:=0;i<n;i++{select{
 case w:=<-done:
  if w.Code!=200||!strings.Contains(w.Body.String(),"alice movie"){t.Fatalf("catalog burst response: %d",w.Code)}
 case <-ctx.Done():t.Fatal("catalog burst did not finish")
 }}
 if f.listed.Load()!=1||len(f.b.requestGate)!=0{t.Fatal("duplicate catalog fetch or leaked gate")}
}
