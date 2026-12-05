package megaott

import (
 "context"
 "encoding/json"
 "errors"
 "net/http"
 "net/http/httptest"
 "net/netip"
 "strings"
 "testing"
 "time"

 "github.com/moodiness/polyfin/internal/accounts"
 "github.com/moodiness/polyfin/internal/addons"
)

type roundTripFunc func(*http.Request)(*http.Response,error)
func (f roundTripFunc) RoundTrip(r *http.Request)(*http.Response,error){return f(r)}

func TestNativeGrant(t *testing.T){
 r,e:=NewResolver(megaAPIBase,"fixture-bearer",true,"","","");if e!=nil{t.Fatal(e)}
 now:=time.Now().UTC().Truncate(time.Second)
 changed:=false
 r.meta.client.Transport=roundTripFunc(func(q *http.Request)(*http.Response,error){
  if q.URL.Host!="megaott.net"||q.Header.Get("Authorization")!="Bearer fixture-bearer"||q.URL.Query().Has("password"){t.Fatal("reseller request scope")}
  if q.URL.Path!="/api/v1/subscriptions/by-username"&&q.URL.Path!="/api/v1/subscriptions/101"{t.Fatal("unexpected subscription route")}
  if q.URL.Path=="/api/v1/subscriptions/by-username"&&q.URL.Query().Get("username")!="alpha"{t.Fatal("wrong name")}
  origin:="https://alpha.zvpnm.com";if changed{origin="https://alpha-new.fhvpnw.com"}
  w:=httptest.NewRecorder()
  _=json.NewEncoder(w).Encode(map[string]any{"type":"M3U","id":101,"username":"alpha","password":"ignore-this","dns_link":origin,"dns_link_for_samsung_lg":"https://alpha.daizsmart.com","expiring_at":now.Add(time.Hour).Format(time.RFC3339),"max_connections":"2"})
  return w.Result(),nil
 })
 r.auth.Transport=roundTripFunc(func(q *http.Request)(*http.Response,error){
  if q.Header.Get("Authorization")!=""||q.URL.Path!="/player_api.php"||q.URL.Query().Get("username")!="alpha"||q.URL.Query().Has("action"){t.Fatal("wrong Xtream authentication request")}
  w:=httptest.NewRecorder()
  if q.URL.Query().Get("password")!="correct"{w.WriteHeader(403);return w.Result(),nil}
  _=json.NewEncoder(w).Encode(map[string]any{"user_info":map[string]any{"auth":1,"status":"Active","exp_date":nil,"max_connections":"5"}})
  return w.Result(),nil
 })
 ctx:=context.Background()
 g,e:=r.Login(ctx,"alpha","correct",accounts.DeviceInfo{Client:"Jellyfin Android",DeviceName:"Samsung phone"},"Android",now)
 if e!=nil||g.SubscriptionID()!=101||g.Connections()!=2||!g.Expiry().Equal(now.Add(time.Hour))||g.Account().Kind!=addons.KindXtream||g.Account().Server!="https://alpha.zvpnm.com"{t.Fatal("native source grant mismatch")}
 if g.Account().Password!="correct"{t.Fatal("provider metadata replaced supplied password")}
 if _,e=r.Login(ctx,"alpha","wrong",accounts.DeviceInfo{},"",now);!errors.Is(e,ErrDenied){t.Fatal("wrong password accepted")}
 tv,e:=r.Login(ctx,"alpha","correct",accounts.DeviceInfo{Client:"Jellyfin for webOS",DeviceName:"LG"},"",now)
 if e!=nil||tv.Account().Server!="https://alpha.daizsmart.com"||tv.SubscriptionID()!=g.SubscriptionID(){t.Fatal("incorrect TV grant")}
 changed=true
 fresh,e:=r.Revalidate(ctx,g,now)
 if e!=nil||fresh.Account().Server!="https://alpha-new.fhvpnw.com"||g.Account().Server==fresh.Account().Server{t.Fatal("DNS revalidation mismatch")}
 if strings.Contains(g.String(),"correct")||strings.Contains(g.GoString(),"zvpnm"){t.Fatal("grant representation leaks")}
 if _,e=r.Revalidate(ctx,g,now.Add(2*time.Hour));!errors.Is(e,ErrDenied){t.Fatal("expired subscription accepted")}
}

func TestResolverGuards(t *testing.T){
 r,e:=NewResolver(megaAPIBase,"fixture",false,"","","");if e!=nil{t.Fatal(e)}
 for _,raw:=range []string{"http://alpha.zvpnm.com","https://zvpnm.com.evil.example","https://127.0.0.1","https://a.zvpnm.com/?password=x","https://a.zvpnm.com/path"}{
  if _,e:=assignedOrigin(raw,r.meta.normal,false);e==nil{t.Fatal("unsafe origin accepted")}
 }
 for _,raw:=range []string{"127.0.0.1","10.0.0.1","169.254.169.254","::1","fc00::1","64:ff9b::7f00:1"}{
  if publicSourceIP(netip.MustParseAddr(raw)){t.Fatal("private address accepted")}
 }
 if _,e:=NewResolver("https://other.example/api","fixture",false,"","","");e==nil{t.Fatal("unexpected reseller API accepted")}
}

func TestNativePolicy(t *testing.T){
 s:=Policy(accounts.Settings{CacheSizeGB:30,SourceCacheDays:7,PreloadWholeFiles:true,PreloadNextEpisodes:true,LiveTvBufferMinutes:30,LiveTvRefreshHours:1,SendToSource:accounts.SendToSourceEveryone,Recording:true})
 if s.SourceCachePreset!=accounts.SourceCacheOff||s.CacheSizeGB!=2||s.SourceCacheDays!=0||s.SourceCacheCreditDays!=0||s.PreloadWholeFiles||s.PreloadNextEpisodes||s.LiveTvBufferMinutes!=0||s.LiveTvRefreshHours!=12||s.SendToSource!=accounts.SendToSourceNone||!s.PreferDirectPlay||s.Recording||s.Backups||s.Trickplay||s.ChapterImages||s.ConvertedDownloads||s.RemuxDB{t.Fatal("native resource policy mismatch")}
}
