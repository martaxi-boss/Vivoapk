package bridge

import (
 "bytes"
 "compress/gzip"
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "sync"
 "testing"
 "time"
)
func guideDocument(now time.Time)string{
 start:=now.Add(-10*time.Minute).Format("20060102150405 -0700")
 end:=now.Add(30*time.Minute).Format("20060102150405 -0700")
 later:=now.Add(60*time.Minute).Format("20060102150405 -0700")
 return fmt.Sprintf("<?xml version=\"1.0\"?><tv><channel id=\"epg.a\"><display-name>Channel A</display-name></channel><programme channel=\"epg.a\" start=\"%s\" stop=\"%s\"><title lang=\"en\">News</title><title lang=\"pt\">Notícias</title><desc>Programa A</desc><category>News</category></programme><programme channel=\"epg.a\" start=\"%s\" stop=\"%s\"><title>Documentário</title></programme><programme channel=\"epg.b\" start=\"%s\" stop=\"%s\"><title>Programa B</title></programme><programme channel=\"foreign\" start=\"%s\" stop=\"%s\"><title>Não autorizado</title></programme></tv>",start,end,end,later,start,end,start,end)
}
func TestXMLTVGuideIsolationPagingAndCache(t *testing.T){testXMLTVGuide(t,false)}
func TestXMLTVGuidePostgreSQL(t *testing.T){testXMLTVGuide(t,true)}
func testXMLTVGuide(t *testing.T,sqlMode bool){
 now:=time.Date(2026,12,2,12,0,0,0,time.UTC)
 var xmlCalls atomic.Int32
 f:=&fixture{}
 f.server=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  q:=r.URL.Query()
  if q.Get("password")!="correct-password"{w.WriteHeader(403);return}
  if r.URL.Path=="/xmltv.php"{
   xmlCalls.Add(1);w.Header().Set("Content-Type","application/xml")
   if q.Get("username")=="none"{w.WriteHeader(404);return}
   fmt.Fprint(w,guideDocument(now));return
  }
  if r.URL.Path!="/player_api.php"{w.WriteHeader(404);return}
  switch q.Get("action"){
  case "":fmt.Fprint(w,"{\"user_info\":{\"auth\":1,\"status\":\"Active\",\"exp_date\":null,\"max_connections\":1}}")
  case "get_live_categories","get_vod_categories","get_series_categories","get_vod_streams","get_series":fmt.Fprint(w,"[]")
  case "get_live_streams":
   id:="epg.a";if q.Get("username")=="bob"{id="epg.b"}
   fmt.Fprintf(w,"[{\"stream_id\":1,\"name\":\"Channel\",\"num\":1,\"epg_channel_id\":%q}]",id)
  default:w.WriteHeader(400)
  }
 }))
 t.Cleanup(f.server.Close)
 p,e:=NewProvider(f.server.URL,true);if e!=nil{t.Fatal(e)}
 f.b,e=New(p,[]byte(strings.Repeat("x",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 f.b.now=func()time.Time{return now}
 if sqlMode{attachTestSQL(t,f.b)}
 a:=signIn(t,f,"alice","d1");b:=signIn(t,f,"bob","d2");c:=signIn(t,f,"alice","d3");none:=signIn(t,f,"none","d4")
 type programme struct{Id,Name,ChannelId,Overview string;IsNews bool}
 type page struct{Items []programme;TotalRecordCount,StartIndex int}
 parse:=func(w *httptest.ResponseRecorder)page{
  t.Helper();var p page
  if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&p)!=nil{t.Fatalf("guide status %d: %s",w.Code,w.Body.String())}
  if strings.Contains(w.Body.String(),"correct-password")||strings.Contains(w.Body.String(),f.server.URL){t.Fatal("origin exposed")}
  return p
 }
 path:="/LiveTv/Programs"
 if call(f.b,"GET",path,"","","").Code!=401{t.Fatal("anonymous guide")}
 first:=parse(call(f.b,"GET",path+"?Limit=1","","",a.AccessToken))
 if first.TotalRecordCount!=2||len(first.Items)!=1||first.Items[0].Name!="Notícias"||!first.Items[0].IsNews{t.Fatal("first page or localization")}
 next:=parse(call(f.b,"GET",path+"?Limit=1&StartIndex=1","","",c.AccessToken))
 if next.TotalRecordCount!=2||len(next.Items)!=1||next.Items[0].Name!="Documentário"||next.Items[0].Id==first.Items[0].Id||xmlCalls.Load()!=1{t.Fatal("second page/cache")}
 body,_:=json.Marshal(map[string]any{"UserId":a.User.Id,"ChannelIds":[]string{first.Items[0].ChannelId},"IsAiring":true,"SortBy":[]string{"StartDate"},"Limit":10})
 current:=parse(call(f.b,"POST",path,string(body),"",a.AccessToken))
 if current.TotalRecordCount!=1||current.Items[0].Id!=first.Items[0].Id{t.Fatal("POST query / airing")}
 w:=call(f.b,"GET","/LiveTv/Programs/"+first.Items[0].Id,"","",a.AccessToken);var single programme
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&single)!=nil||single.Id!=first.Items[0].Id{t.Fatal("program by ID")}
 req:=httptest.NewRequest("GET","/Items/"+first.Items[0].Id,nil);req.Header.Set("X-Emby-Token",a.AccessToken)
 ss,e:=f.b.lookup(req);if e!=nil{t.Fatal(e)};item,e:=f.b.playable(req,ss,first.Items[0].Id);if e!=nil||item.kind!="TvChannel"||item.key!="1"{t.Fatal("current program playback lookup")}
 if _,e=f.b.playable(req,ss,next.Items[0].Id);e!=errMediaFormat{t.Fatal("future program was treated as live")}
 if call(f.b,"GET","/LiveTv/Programs/"+single.Id,"","",b.AccessToken).Code!=404{t.Fatal("foreign program by ID")}
 other:=parse(call(f.b,"GET",path,"","",b.AccessToken))
 if other.TotalRecordCount!=1||other.Items[0].Name!="Programa B"||other.Items[0].ChannelId==first.Items[0].ChannelId{t.Fatal("foreign programme leaked")}
 if call(f.b,"POST",path,string(body),"",b.AccessToken).Code!=403{t.Fatal("foreign user in POST")}
 if parse(call(f.b,"GET",path+"?ChannelIds="+first.Items[0].ChannelId,"","",b.AccessToken)).TotalRecordCount!=0{t.Fatal("foreign channel filter")}
 if parse(call(f.b,"GET",path+"?IsNews=true","","",a.AccessToken)).TotalRecordCount!=1{t.Fatal("guide category filter")}
 if parse(call(f.b,"GET",path,"","",none.AccessToken)).TotalRecordCount!=0{t.Fatal("missing guide")}
 if parse(call(f.b,"GET",path,"","",none.AccessToken)).TotalRecordCount!=0||xmlCalls.Load()!=3{t.Fatal("negative cache")}
 if call(f.b,"GET","/LiveTv/GuideInfo","","",a.AccessToken).Code!=200{t.Fatal("guide info")}
 if sqlMode{
  old:=f.b
  f.b,e=New(p,[]byte(strings.Repeat("x",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
  f.b.now=func()time.Time{return now};attachTestSQL(t,f.b)
  fresh:=signIn(t,f,"alice","d1")
  persisted:=parse(call(f.b,"GET",path+"?Limit=1","","",fresh.AccessToken))
  if persisted.TotalRecordCount!=2||persisted.Items[0].Id!=single.Id||xmlCalls.Load()!=3{t.Fatal("persistent guide after restart")}
  f.b=old
  t.Log("POSTGRESQL_NATIVE_GUIDE_GENERATION_PAGING_RESTART_ISOLATION=PASS")
 }
 if call(f.b,"POST","/Sessions/Logout","","",a.AccessToken).Code!=204||call(f.b,"GET",path,"","",a.AccessToken).Code!=401{t.Fatal("guide remained accessible after logout")}
}
func TestXMLTVCompletenessGzipAndLimits(t *testing.T){
 now:=time.Date(2026,12,2,12,0,0,0,time.UTC)
 doc:=guideDocument(now)
 keys:=map[string]uint32{"epg.a":1}
 var zipped bytes.Buffer
 z:=gzip.NewWriter(&zipped);if _,e:=z.Write([]byte(doc));e!=nil{t.Fatal(e)};if e:=z.Close();e!=nil{t.Fatal(e)}
 v,e:=readGuide(context.Background(),&zipped,keys,now,fullCacheBudget)
 if e!=nil||len(v.rows)!=2||v.str(v.rows[0].title)!="Notícias"{t.Fatal("gzip guide")}
 for _,bad:=range []string{"<html/>",strings.TrimSuffix(doc,"</tv>"),doc+"<tv/>","<tv><channel>"+strings.Repeat("x",guideElementLimit+1)+"</channel></tv>"}{
  if _,e:=readGuide(context.Background(),strings.NewReader(bad),keys,now,fullCacheBudget);e==nil{t.Fatal("malformed/oversized XML accepted")}
 }
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if _,e:=readGuide(ctx,strings.NewReader(doc),keys,now,fullCacheBudget);e==nil{t.Fatal("canceled XML load accepted")}
}


// Exercise the exact home ordering: Jellyfin Web waits for its On Now
// probe before it starts Latest Media. Slow XMLTV must not block it.
func TestPolyfinHomeGuideDoesNotBlockLatest(t *testing.T){testHomeGuide(t,false)}
func TestSQLHomeGuideDoesNotBlockLatest(t *testing.T){testHomeGuide(t,true)}
func testHomeGuide(t *testing.T,sqlMode bool){
 now:=time.Now().UTC()
 var once sync.Once
 entered:=make(chan struct{});unblock:=make(chan struct{})
 var releaseOnce sync.Once
 releaseXML:=func(){releaseOnce.Do(func(){close(unblock)})}
 f:=&fixture{}
 f.server=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  q:=r.URL.Query()
  if q.Get("password")!="correct-password"{w.WriteHeader(403);return}
  if r.URL.Path=="/xmltv.php"{
   once.Do(func(){close(entered)})
   select{case <-unblock:case <-r.Context().Done():return}
   fmt.Fprint(w,guideDocument(now));return
  }
  switch q.Get("action"){
  case "":fmt.Fprint(w,`{"user_info":{"auth":1,"status":"Active","exp_date":null,"max_connections":1}}`)
  case "get_live_categories","get_vod_categories","get_series_categories":fmt.Fprint(w,"[]")
  case "get_live_streams":fmt.Fprint(w,`[{"stream_id":1,"name":"Channel A","epg_channel_id":"epg.a"}]`)
  case "get_vod_streams":fmt.Fprint(w,`[{"stream_id":2,"name":"Real movie","added":1700000000}]`)
  case "get_series":fmt.Fprint(w,`[{"series_id":3,"name":"Real series","added":1700000001}]`)
  default:w.WriteHeader(400)
  }
 }))
 t.Cleanup(f.server.Close);defer releaseXML()
 p,e:=NewProvider(f.server.URL,true);if e!=nil{t.Fatal(e)}
 f.b,e=New(p,bytes.Repeat([]byte("x"),32),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 if sqlMode{attachTestSQL(t,f.b)}
 a:=signIn(t,f,"alice","d1")
 defer func(){call(f.b,"POST","/Sessions/Logout","","",a.AccessToken)}()
 path:="/LiveTv/Programs/Recommended?IsAiring=true&Limit=1"
 if w:=call(f.b,"GET",path,"","","");w.Code!=401{t.Fatal("anonymous On Now",w.Code)}
 probe:=make(chan *httptest.ResponseRecorder,1)
 go func(){probe<-call(f.b,"GET",path,"","",a.AccessToken)}()
 select{
 case w:=<-probe:if w.Code!=200||!strings.Contains(w.Body.String(),"\"TotalRecordCount\":0"){t.Fatal("cold On Now",w.Code)}
 case <-time.After(time.Second):t.Fatal("On Now blocked the home")
 }
 select{case <-entered:case <-time.After(time.Second):t.Fatal("guide refresh not queued")}
 for _,kind:=range []string{"Movie","Series"}{
  w:=call(f.b,"GET","/Items/Latest?IncludeItemTypes="+kind+"&Limit=16","","",a.AccessToken)
  if w.Code!=200||!strings.Contains(w.Body.String(),"Real "+strings.ToLower(kind)){t.Fatal("native latest row",kind,w.Code)}
 }
 releaseXML()
 deadline:=time.After(3*time.Second)
 for{
  w:=call(f.b,"GET",path,"","",a.AccessToken)
  if w.Code!=200{t.Fatal("On Now status",w.Code)}
  if strings.Contains(w.Body.String(),"Notícias"){break}
  select{case <-deadline:t.Fatal("kept programme not available");case <-time.After(10*time.Millisecond):}
 }
}
