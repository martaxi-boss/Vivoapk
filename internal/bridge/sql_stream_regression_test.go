package bridge

import (
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/polyfiniptv"
)

func TestRealCatalogCapacityRegressionPostgreSQL(t *testing.T){
 f:=&fixture{}
 var failSeries atomic.Bool
 const count=7500
 f.server=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  q:=r.URL.Query()
  if r.URL.Path!="/player_api.php"||q.Get("password")!="correct-password"{w.WriteHeader(403);return}
  switch q.Get("action"){
  case "":fmt.Fprint(w,"{\"user_info\":{\"auth\":1,\"status\":\"Active\",\"exp_date\":null,\"max_connections\":1,\"allowed_output_formats\":[\"ts\"]}}")
  case "get_vod_categories","get_series_categories","get_live_categories":fmt.Fprint(w,"[{\"category_id\":\"7\",\"category_name\":\"Português\"}]")
  case "get_vod_streams":
   f.listed.Add(1);fmt.Fprint(w,"[")
   for i:=1;i<=count;i++{
    if i>1{fmt.Fprint(w,",")}
    poster:="";if i==count{poster=strings.Repeat("x",7000)}
    _=json.NewEncoder(w).Encode(map[string]any{"stream_id":i,"name":fmt.Sprintf("Movie %05d",i),"category_id":7,"stream_icon":poster,"container_extension":"mp4"})
   }
   fmt.Fprint(w,"]")
  case "get_series":
   if failSeries.Load(){fmt.Fprint(w,"[{\"series_id\":9,\"name\":\"Broken\"}");return}
   fmt.Fprint(w,"[{\"series_id\":9,\"name\":\"Series\"}]")
  case "get_live_streams":fmt.Fprint(w,"[{\"stream_id\":1,\"name\":\"Channel\",\"num\":1}]")
  default:w.WriteHeader(400)
  }
 }))
 t.Cleanup(f.server.Close)
 p,e:=NewProvider(f.server.URL,true);if e!=nil{t.Fatal(e)}
 f.b,e=New(p,[]byte(strings.Repeat("k",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 attachTestSQL(t,f.b)
 // More than the old RAM capacity, spanning multiple COPY batches.
 f.b.budget.limit=64<<10
 a:=signIn(t,f,"capacity-fixture","d1")
 w:=call(f.b,"GET","/Items?IncludeItemTypes=Movie&Limit=1&StartIndex=7499","","",a.AccessToken)
 var result struct{Items []struct{Name string};TotalRecordCount int}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&result)!=nil||result.TotalRecordCount!=count||len(result.Items)!=1{t.Fatalf("real capacity regression: %d %d",w.Code,result.TotalRecordCount)}
 for _,path:=range []string{"/Items/Latest?IncludeItemTypes=Movie","/Items/Filters2?IncludeItemTypes=Movie","/LiveTv/Channels","/Items?IncludeItemTypes=Series&Limit=1"}{
  if w:=call(f.b,"GET",path,"","",a.AccessToken);w.Code!=200{t.Fatal("native home/library route",path,w.Code)}
 }
 s:=fixtureSession(t,f.b,a)
 failSeries.Store(true)
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 _,e=f.b.sqlCatalog.store.ReplaceAuthorizedStream(ctx,sqlUUID(s.scope),time.Now().Add(time.Hour),func(typ string,add func(polyfiniptv.Title,polyfiniptv.Entry)error)error{return f.b.streamSQL(ctx,s,typ,add)},func(ctx context.Context)(*time.Time,error){return nil,nil})
 if e==nil{t.Fatal("partial catalog committed")}
 w=call(f.b,"GET","/Items?IncludeItemTypes=Movie&Limit=1","","",a.AccessToken)
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&result)!=nil||result.TotalRecordCount!=count{t.Fatal("last valid snapshot lost on partial download")}
 var staged int
 if e=f.b.sqlCatalog.pool.QueryRow(ctx,"SELECT count(*) FROM pg_class WHERE relname IN ('vivoapk_import_titles','vivoapk_import_entries') AND relpersistence='t'").Scan(&staged);e!=nil||staged!=0{t.Fatal("temporary staging residue",staged,e)}
 t.Log("REAL_CAPACITY_REGRESSION_SQL_BATCHES_COMPLETE_ROLLBACK_NO_RAM=PASS")
}

func TestJellyfinAccessTokenCompatibility(t *testing.T){
 f:=setup(t)
 a:=signIn(t,f,"alice","d1")
 for _,h:=range []string{
  "MediaBrowser Token=\""+strings.ToUpper(a.AccessToken)+"\", DeviceId=\"reopened-webview\"",
  "MediaBrowser Token=\""+a.AccessToken+"\"",
 }{
  if w:=call(f.b,"GET","/System/Info","",h,"");w.Code!=200{t.Fatal("official client token rejected",w.Code)}
 }
 s:=fixtureSession(t,f.b,a)
 legacy:=strings.Repeat("a",64)
 hash,ok:=accessTokenHash(legacy);if !ok{t.Fatal("legacy token")}
 f.b.mu.Lock();delete(f.b.sessions,s.tokenHash);s.tokenHash=hash;f.b.sessions[hash]=s;f.b.mu.Unlock()
 if w:=call(f.b,"GET","/System/Info","","",strings.ToUpper(legacy));w.Code!=200{t.Fatal("old persisted token rejected",w.Code)}
 if w:=call(f.b,"GET","/System/Info","","",strings.Repeat("z",32));w.Code!=401{t.Fatal("invalid token accepted")}
 t.Log("JELLYFIN_NATIVE_32_HEX_LEGACY_64_TOKEN_REOPEN=PASS")
}
