package bridge

import (
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "net"
 "net/http"
 "net/http/httptest"
 "net/netip"
 "net/url"
 "os"
 "path/filepath"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)

type megaTestTransport func(*http.Request)(*http.Response,error)
func(f megaTestTransport) RoundTrip(r *http.Request)(*http.Response,error){return f(r)}

func TestMegaAssignedOriginsAndPublicNetwork(t *testing.T){
 p,e:=NewMegaProvider(megaAPIBase,"synthetic-api-token",true,"","smart-extra.example","")
 if e!=nil{t.Fatal(e)}
 for _,domain:=range strings.Split(normalMegaDomains,","){
  raw:="http://generated."+domain
  v:=megaBinding{ID:1,DNS:raw,SmartDNS:"http://generated.daizsmart.com"}
  source,e:=p.boundProvider(&v)
  if e!=nil||source.base.String()!=raw{t.Fatal("normal domain not admitted",domain)}
  if source.allowedMedia(&url.URL{Scheme:"http",Host:"other."+domain}){t.Fatal("unassigned subdomain admitted")}
  v.TV=true;tv,e:=p.boundProvider(&v)
  if e!=nil||tv.base.Host!="generated.daizsmart.com"{t.Fatal("TV subdomain not selected")}
  if tv.allowedMedia(source.base)||source.allowedMedia(tv.base){t.Fatal("origins shared implicitly")}
 }
 for _,raw:=range []string{"http://zvpnm.com.evil.example","http://notzvpnm.com","http://evil.example","http://127.0.0.1","http://10.0.0.1","http://[::1]","http://a.zvpnm.com@evil.example","http://a.zvpnm.com/?password=x","http://a.zvpnm.com/path","ftp://a.zvpnm.com","http://a.zvpnm.com/#x"}{
  if _,e:=assignedOrigin(raw,p.mega.normal,true);e==nil{t.Fatal("unsafe assigned origin accepted",raw)}
 }
 if _,e:=assignedOrigin("http://a.zvpnm.com",p.mega.normal,false);e==nil{t.Fatal("HTTP accepted without opt-in")}
 if _,e:=assignedOrigin("https://a.fqvpnw.com",p.mega.normal,false);e!=nil{t.Fatal("HTTPS refused")}
 if _,e:=p.boundProvider(&megaBinding{ID:1,DNS:"http://a.zvpnm.com",TV:true});e==nil{t.Fatal("missing TV DNS silently replaced")}
 if _,e:=p.boundProvider(&megaBinding{ID:1,DNS:"http://a.zvpnm.com",SmartDNS:"http://a.smart-extra.example",TV:true});e!=nil{t.Fatal("approved additional TV domain ignored")}
 if _,e:=p.boundProvider(&megaBinding{ID:1,DNS:"http://a.zvpnm.com",SmartDNS:"http://a.unknown.example",TV:true});e==nil{t.Fatal("unapproved TV domain admitted")}
 for _,ip:=range []string{"127.0.0.1","10.0.0.1","169.254.169.254","100.64.0.1","192.0.2.1","198.18.0.1","203.0.113.1","::1","fc00::1","fe80::1","::ffff:127.0.0.1","2001:db8::1","64:ff9b::7f00:1"}{
  if publicSourceIP(netip.MustParseAddr(ip)){t.Fatal("nonpublic address accepted",ip)}
 }
 for _,ip:=range []string{"1.1.1.1","8.8.8.8","2606:4700:4700::1111"}{if !publicSourceIP(netip.MustParseAddr(ip)){t.Fatal("public address refused",ip)}}
 if p.allowedArtwork(megaAPIBase)||p.allowedMedia(p.base){t.Fatal("reseller API template can be used as media")}
 if _,e=p.request(context.Background(),account{"synthetic","synthetic"},"",nil);e==nil{t.Fatal("reseller API template can receive Xtream credentials")}
}

func TestMegaTVPlatformSelection(t *testing.T){
 for _,v:=range []struct{client,device,ua string;want bool}{
  {"Jellyfin for Android","Samsung Galaxy","Android",false},
  {"Jellyfin Android TV","Samsung TV","Android",false},
  {"Jellyfin iOS","iPhone","iPhone",false},
  {"Jellyfin Media Player","Windows","Windows NT",false},
  {"Jellyfin Web","Browser","Mozilla/5.0 (SMART-TV; Linux; Tizen 7.0)",true},
  {"Jellyfin Web","Browser","Mozilla/5.0 (Web0S; Linux/SmartTV)",true},
  {"Jellyfin for webOS","LG","",true},
  {"Jellyfin for Samsung","TV","",true},
 }{if smartTVClient(credentials{Client:v.client,Device:v.device},v.ua)!=v.want{t.Fatal("platform mismatch",v.client,v.device)}}
}

type megaFixture struct{
 p *Provider
 b *Bridge
 apiCalls,byID,sourceCalls atomic.Int32
 changed atomic.Bool
 apiStatus atomic.Int32
}
func setupMega(t *testing.T)*megaFixture{
 t.Helper()
 f:=&megaFixture{}
 p,e:=NewMegaProvider(megaAPIBase,"synthetic-bearer",true,"","","")
 if e!=nil{t.Fatal(e)}
 f.p=p
 p.mega.client.Transport=megaTestTransport(func(r *http.Request)(*http.Response,error){
  f.apiCalls.Add(1)
  if r.Method!="GET"||r.URL.Scheme!="https"||r.URL.Host!="megaott.net"||r.Header.Get("Authorization")!="Bearer synthetic-bearer"||r.Header.Get("Accept")!="application/json"||r.URL.Query().Has("password"){t.Error("wrong reseller API request")}
  w:=httptest.NewRecorder()
  status:=int(f.apiStatus.Load())
  if status!=0{w.WriteHeader(status);return w.Result(),nil}
  name:=""
  switch r.URL.Path{
  case "/api/v1/subscriptions/by-username":name=r.URL.Query().Get("username")
  case "/api/v1/subscriptions/101":f.byID.Add(1);name="alpha"
  case "/api/v1/subscriptions/202":f.byID.Add(1);name="beta"
  default:t.Error("unexpected API endpoint",r.URL.Path)
  }
  var id int64;var dns,tv string
  switch name{
  case "alpha":
   id=101;dns="http://alpha.zvpnm.com";tv="http://alpha.daizsmart.com"
   if f.changed.Load(){dns="http://alpha-new.fhvpnw.com"}
  case "beta":id=202;dns="http://beta.beuaya.com";tv="http://beta.daizsmart.com"
  case "duplicate":w.WriteHeader(409);return w.Result(),nil
  default:w.WriteHeader(404);return w.Result(),nil
  }
  w.Header().Set("Content-Type","application/json")
  _=json.NewEncoder(w).Encode(map[string]any{"type":"M3U","id":id,"username":name,"password":"not-the-user-password","dns_link":dns,"dns_link_for_samsung_lg":tv,"expiring_at":time.Now().Add(24*time.Hour).UTC().Format("2006-01-02 15:04:05 GMT-0700"),"max_connections":1})
  return w.Result(),nil
 })
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  f.sourceCalls.Add(1)
  if r.Header.Get("Authorization")!=""||r.Header.Get("User-Agent")!="VivoAPK/1.0"{t.Error("reseller credential or incorrect UA on source")}
  name,label:="",""
  switch r.Host{
  case "alpha.zvpnm.com":name,label="alpha","Alpha Normal"
  case "alpha-new.fhvpnw.com":name,label="alpha","Alpha Changed"
  case "alpha.daizsmart.com":name,label="alpha","Alpha TV"
  case "beta.beuaya.com":name,label="beta","Beta Normal"
  case "beta.daizsmart.com":name,label="beta","Beta TV"
  default:t.Error("unexpected Xtream destination");w.WriteHeader(403);return
  }
  if r.URL.Path=="/movie/"+name+"/correct-password/1.mp4"{
   w.Header().Set("Content-Type","video/mp4")
   fmt.Fprint(w,"synthetic media for "+label);return
  }
  if r.URL.Path!="/player_api.php"||r.URL.Query().Get("username")!=name||r.URL.Query().Get("password")!="correct-password"{w.WriteHeader(403);return}
  switch r.URL.Query().Get("action"){
  case "":fmt.Fprint(w,`{"user_info":{"auth":1,"status":"Active","exp_date":null,"max_connections":"5","allowed_output_formats":["ts"]}}`)
  case "get_vod_categories","get_live_categories","get_series_categories":fmt.Fprint(w,`[{"category_id":"7","category_name":"Category"}]`)
  case "get_vod_streams":_ = json.NewEncoder(w).Encode([]map[string]any{{"stream_id":1,"name":label+" movie","category_id":7,"container_extension":"mp4","stream_icon":"http://"+r.Host+"/poster.jpg"}})
  case "get_live_streams":_ = json.NewEncoder(w).Encode([]map[string]any{{"stream_id":1,"name":label+" channel","num":1}})
  case "get_series":_ = json.NewEncoder(w).Encode([]map[string]any{{"series_id":1,"name":label+" series"}})
  default:w.WriteHeader(400)
  }
 }))
 t.Cleanup(srv.Close)
 dest:=strings.TrimPrefix(srv.URL,"http://")
 // Only the synthetic tests replace DialContext; production retains
 // the public-address pinning constructor. No real provider is contacted.
 for _,client:=range []*http.Client{p.client,p.lists,p.artClient,p.mediaClient}{
  tr:=client.Transport.(*http.Transport)
  tr.DialContext=func(ctx context.Context,network,addr string)(net.Conn,error){
   h,_,e:=net.SplitHostPort(addr)
   if e!=nil{return nil,e}
   switch h{case "alpha.zvpnm.com","alpha-new.fhvpnw.com","alpha.daizsmart.com","beta.beuaya.com","beta.daizsmart.com":return (&net.Dialer{}).DialContext(ctx,network,dest)}
   return nil,ErrOrigin
  }
  t.Cleanup(tr.CloseIdleConnections)
 }
 f.b,e=New(p,bytes.Repeat([]byte("x"),32),"https://bridge.invalid")
 if e!=nil{t.Fatal(e)}
 return f
}
func megaLogin(t *testing.T,b *Bridge,name,pw,device,client,agent string,want int)loginReply{
 t.Helper()
 body,_:=json.Marshal(map[string]string{"Username":name,"Pw":pw})
 r:=httptest.NewRequest("POST","/Users/AuthenticateByName",bytes.NewReader(body))
 r.Header.Set("Authorization",fmt.Sprintf("MediaBrowser Client=%q, Device=%q, DeviceId=%q, Version=\"1\"",client,device,device))
 r.Header.Set("User-Agent",agent)
 w:=httptest.NewRecorder();b.ServeHTTP(w,r)
 if w.Code!=want{t.Fatalf("login status %d, want %d",w.Code,want)}
 var reply loginReply
 if want==200{
  if json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.AccessToken)!=64||len(reply.User.Id)!=32{t.Fatal("invalid native response")}
  for _,secret:=range []string{"correct-password","synthetic-bearer","not-the-user-password","zvpnm.com","beuaya.com","daizsmart.com","megaott.net"}{
   if strings.Contains(w.Body.String(),secret){t.Fatal("native response leaked source data")}
  }
 }
 return reply
}
func TestMegaNativeSessionsCatalogMediaAndQuota(t *testing.T){
 f:=setupMega(t);dir:=t.TempDir();if e:=os.Chmod(dir,0700);e!=nil{t.Fatal(e)}
 if e:=f.b.ConfigureState(dir);e!=nil{t.Fatal(e)}
 a:=megaLogin(t,f.b,"alpha","correct-password","a1","Jellyfin Android","Android",200)
 tv:=megaLogin(t,f.b,"alpha","correct-password","tv1","Jellyfin Web","Tizen",200)
 b:=megaLogin(t,f.b,"beta","correct-password","b1","Jellyfin iOS","iPhone",200)
 if a.User.Id!=tv.User.Id||a.User.Id==b.User.Id{t.Fatal("subscription identity split or shared")}
 sa,st,sb:=fixtureSession(t,f.b,a),fixtureSession(t,f.b,tv),fixtureSession(t,f.b,b)
 if sa.scope==st.scope||sa.stateScope()!=st.stateScope()||sa.stateScope()==sb.stateScope(){t.Fatal("catalog/credential scopes incorrect")}
 if sa.auth.connections!=1||st.auth.connections!=1{t.Fatal("API connection quota not enforced")}
 if f.apiCalls.Load()!=3{t.Fatal("unexpected subscription enumeration")}
 getMovie:=func(x loginReply,label string)string{
  w:=call(f.b,"GET","/Items?IncludeItemTypes=Movie","","",x.AccessToken)
  var out struct{Items []struct{Id,Name string}}
  if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&out)!=nil||len(out.Items)!=1||out.Items[0].Name!=label+" movie"{t.Fatal("incorrect catalog",label,w.Code)}
  if strings.Contains(w.Body.String(),"http://"){t.Fatal("source in catalog")}
  return out.Items[0].Id
 }
 ia,it,ib:=getMovie(a,"Alpha Normal"),getMovie(tv,"Alpha TV"),getMovie(b,"Beta Normal")
 if ia==it||ia==ib||it==ib{t.Fatal("source items shared")}
 if call(f.b,"GET","/Items/"+ia,"","",b.AccessToken).Code!=404||call(f.b,"GET","/Items/"+ia,"","",tv.AccessToken).Code!=404{t.Fatal("cross-origin item disclosed")}
 u,e:=f.b.sourceFor(sa).mediaURL(sa.account,"Movie","1","mp4");if e!=nil{t.Fatal(e)}
 v,e:=f.b.sourceFor(st).mediaURL(st.account,"Movie","1","mp4");if e!=nil{t.Fatal(e)}
 ga,e:=f.b.media.issue(sa,ia,"mp4",u,time.Now(),playMeta{kind:"Movie"});if e!=nil{t.Fatal(e)}
 gt,e:=f.b.media.issue(st,it,"mp4",v,time.Now(),playMeta{kind:"Movie"});if e!=nil{t.Fatal(e)}
 if e=f.b.media.admit(ga,sa.auth.connections,time.Now());e!=nil{t.Fatal(e)}
 if e=f.b.media.admit(gt,st.auth.connections,time.Now());e!=errMediaLimit{t.Fatal("TV bypassed subscription quota")}
 w:=call(f.b,"GET","/Videos/"+ia+"/stream.mp4?PlaySessionId="+ga.id,"","",a.AccessToken)
 if w.Code!=200||!strings.Contains(w.Body.String(),"Alpha Normal"){t.Fatal("normal relay did not use assigned source",w.Code)}
 if _,ok:=f.b.media.report(sa,ga.id,ia,true,false,nil,time.Now());!ok{t.Fatal("stop")}
 w=call(f.b,"GET","/Videos/"+it+"/stream.mp4?PlaySessionId="+gt.id,"","",tv.AccessToken)
 if w.Code!=200||!strings.Contains(w.Body.String(),"Alpha TV"){t.Fatal("TV relay did not use assigned source",w.Code)}
 raw,e:=os.ReadFile(filepath.Join(dir,sessionStoreName));if e!=nil{t.Fatal(e)}
 for _,secret:=range []string{"alpha.zvpnm.com","alpha.daizsmart.com","beta.beuaya.com","correct-password","synthetic-bearer"}{if bytes.Contains(raw,[]byte(secret)){t.Fatal("plaintext session record")}}
 restored,e:=New(f.p,bytes.Repeat([]byte("x"),32),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 if e=restored.ConfigureState(dir);e!=nil{t.Fatal(e)}
 if call(restored,"GET","/Users/Me","","",a.AccessToken).Code!=200||call(restored,"GET","/Users/Me","","",tv.AccessToken).Code!=200||f.byID.Load()!=2{t.Fatal("restored sessions not revalidated by subscription")}
 st=fixtureSession(t,restored,tv)
 if st.provider.base.Host!="alpha.daizsmart.com"{t.Fatal("restored TV DNS lost")}
 f.changed.Store(true);now:=time.Now().Add(61*time.Second);restored.now=func()time.Time{return now}
 if call(restored,"GET","/Users/Me","","",a.AccessToken).Code!=401||call(restored,"GET","/Users/Me","","",tv.AccessToken).Code!=401{t.Fatal("changed assigned origin not revoked across devices")}
 if call(restored,"GET","/Users/Me","","",b.AccessToken).Code!=200{t.Fatal("unrelated subscription revoked")}
}

func TestMegaLoginDenialsAndServiceErrors(t *testing.T){
 f:=setupMega(t)
 for _,name:=range []string{"absent","duplicate"}{megaLogin(t,f.b,name,"correct-password",name,"Jellyfin","",401)}
 if f.sourceCalls.Load()!=0{t.Fatal("unknown or duplicate username reached source")}
 f.apiStatus.Store(403);megaLogin(t,f.b,"alpha","correct-password","a","Jellyfin","",503)
 if f.sourceCalls.Load()!=0{t.Fatal("API refusal led to guessed source")}
 f.apiStatus.Store(0);megaLogin(t,f.b,"alpha","wrong-password","a","Jellyfin","",401)
 if f.sourceCalls.Load()!=1{t.Fatal("actual Xtream password not checked")}
 // Malformed, expired, wrong-account and unknown selected TV metadata
 // fail before a provider view is created.
 m:=f.p.mega
 v:=megaMetadata{Type:"M3U",ID:101,Username:"alpha",DNS:"http://alpha.zvpnm.com",SmartDNS:"http://alpha.unknown.example",Expires:json.RawMessage("null"),Connections:"1"}
 if _,e:=m.metadata(v,"alpha",101,true,time.Now());e==nil{t.Fatal("unknown TV origin accepted")}
 if _,e:=m.metadata(v,"beta",0,false,time.Now());e!=ErrDenied{t.Fatal("wrong account accepted")}
 v.Expires=json.RawMessage(`"2000-01-01 00:00:00 GMT+0000"`)
 if _,e:=m.metadata(v,"alpha",101,false,time.Now());e!=ErrDenied{t.Fatal("expired subscription accepted")}
}
