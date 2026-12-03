package bridge

import(
 "bytes"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "sync/atomic"
 "testing"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/polyfinsource"
)

func attachSourceCache(t *testing.T,b *Bridge)string{
 t.Helper()
 dir:=filepath.Join(t.TempDir(),"sources")
 if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
 if e:=b.ConfigureSourceCache(dir);e!=nil{t.Fatal(e)}
 t.Cleanup(b.CloseSourceCache)
 return dir
}

func TestNativePolyfinSourceCache(t *testing.T){
 data:=bytes.Repeat([]byte("0123456789abcdef"),int(probeRequest*3/16))
 var reads atomic.Int32
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){
  reads.Add(1)
  span,ok:=requestedSpan(r.Header.Get("Range"),int64(len(data)))
  if !ok||span.length()>probeRequest{w.WriteHeader(416);return}
  w.Header().Set("Content-Type","video/mp4")
  http.ServeContent(w,r,"movie.mp4",time.Time{},bytes.NewReader(data))
 })
 dir:=attachSourceCache(t,f.b)
 a:=signIn(t,f,"alice","d1");b:=signIn(t,f,"bob","d2")
 issue:=func(reply loginReply)*playGrant{
  s:=fixtureSession(t,f.b,reply);item:=strings.Repeat("3",32)
  u,e:=f.b.provider.mediaURL(s.account,"Movie","1","mp4");if e!=nil{t.Fatal(e)}
  g,e:=f.b.media.issue(s,item,"mp4",u,f.b.now(),playMeta{kind:"Movie",size:int64(len(data))});if e!=nil{t.Fatal(e)}
  return g
 }
 first,other:=issue(a),issue(b)
 get:=func(g *playGrant,reply loginReply,rg string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest("GET","/Videos/"+g.item+"/stream.mp4?PlaySessionId="+g.id,nil)
  r.Header.Set("Range",rg);r.Header.Set("X-Emby-Token",reply.AccessToken)
  w:=httptest.NewRecorder();f.b.ServeHTTP(w,r);return w
 }
 // Polyfin firstRead accounts for first-time bytes at block granularity,
 // not individual offsets. Consume the entire first block before checking
 // its hit counter; overlapping partial reads alone need not increase it.
 if w:=get(first,a,"bytes=0-1048575");w.Code!=206||!bytes.Equal(w.Body.Bytes(),data[:probeRequest])||reads.Load()!=1{t.Fatal("first cached byte range",w.Code,reads.Load())}
 if w:=get(first,a,"bytes=16-31");w.Code!=206||!bytes.Equal(w.Body.Bytes(),data[16:32])||reads.Load()!=1{t.Fatal("cache hit did not reuse original block",w.Code,reads.Load())}
 if w:=get(first,b,"bytes=10-20");w.Code!=401||reads.Load()!=1{t.Fatal("foreign grant accepted",w.Code)}
 if w:=get(other,b,"bytes=10-20");w.Code!=206||reads.Load()!=2{t.Fatal("foreign account reused cache",w.Code,reads.Load())}
 if u:=f.b.media.sourceCache.Usage();u.Limit!=source.OffBytes||u.Used!=2*probeRequest||u.Hits<=0||u.Kept!=2{t.Fatal("Off usage or isolation",u)}
 stop:=func(g *playGrant,reply loginReply){
  body,_:=json.Marshal(map[string]string{"PlaySessionId":g.id,"ItemId":g.item})
  if w:=call(f.b,"POST","/Sessions/Playing/Stopped",string(body),"",reply.AccessToken);w.Code!=204{t.Fatal("stop status",w.Code)}
 }
 stop(first,a)
 if w:=get(first,a,"bytes=10-20");w.Code!=401{t.Fatal("stopped cache grant still served",w.Code)}
 if u:=f.b.media.sourceCache.Usage();u.Used!=probeRequest||u.Kept!=1{t.Fatal("scope stop removed wrong blocks",u)}
 if w:=call(f.b,"POST","/Sessions/Logout","","",b.AccessToken);w.Code!=204{t.Fatal("logout",w.Code)}
 if u:=f.b.media.sourceCache.Usage();u.Used!=0||u.Kept!=0{t.Fatal("revocation retained blocks",u)}
 if files,e:=os.ReadDir(dir);e!=nil||len(files)!=0{t.Fatal("cache folder not empty",e)}
 t.Log("POLYFIN_OFF_2GB_CACHE_VERIFIED_RANGE_HITS_SCOPE_STOP_LOGOUT=PASS")
}

func TestSourceCacheRestartAndGuard(t *testing.T){
 root:=t.TempDir()
 dir:=filepath.Join(root,"sources");if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
 old:=filepath.Join(dir,strings.Repeat("a",32)+".blocks");if e:=os.Mkdir(old,0700);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(old,"0"),[]byte("discard on startup"),0600);e!=nil{t.Fatal(e)}
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){w.WriteHeader(500)})
 if e:=f.b.ConfigureSourceCache(dir);e!=nil{t.Fatal(e)}
 t.Cleanup(f.b.CloseSourceCache)
 if _,e:=os.Lstat(old);!os.IsNotExist(e){t.Fatal("old cache survived startup")}
 unexpected:=filepath.Join(dir,"protected")
 if e:=os.WriteFile(unexpected,[]byte("keep"),0600);e!=nil{t.Fatal(e)}
 if e:=checkSourceCacheDir(dir);e==nil{t.Fatal("unrecognized contents accepted")}
 if raw,e:=os.ReadFile(unexpected);e!=nil||string(raw)!="keep"{t.Fatal("guard removed unrelated state")}
 t.Log("POLYFIN_OFF_STARTUP_CLEANUP_PRIVATE_DIRECTORY_GUARD=PASS")
}
