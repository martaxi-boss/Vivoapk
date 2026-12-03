package bridge

import (
 "archive/zip"
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "net/url"
 "strings"
 "sync/atomic"
 "testing"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/polyfiniptv"
)

type artworkRoundTripFunc func(*http.Request)(*http.Response,error)
func(f artworkRoundTripFunc)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}

func TestConfinedProviderArtworkPostgreSQL(t *testing.T){
 f:=&fixture{}
 var fetched atomic.Int32
 const poster="https://cdn.example.org/poster.png"
 const logo="https://cdn.example.net/logo.png"
 f.server=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  q:=r.URL.Query()
  if r.URL.Path!="/player_api.php"||q.Get("password")!="correct-password"{w.WriteHeader(403);return}
  switch q.Get("action"){
  case "":fmt.Fprint(w,`{"user_info":{"auth":1,"status":"Active","exp_date":null,"max_connections":1}}`)
  case "get_vod_categories","get_series_categories","get_live_categories":fmt.Fprint(w,"[]")
  case "get_vod_streams":fmt.Fprintf(w,`[{"stream_id":1,"name":"Movie","stream_icon":%q,"container_extension":"mp4"},{"stream_id":2,"name":"Private","stream_icon":"http://127.0.0.1/art.png"},{"stream_id":3,"name":"Credential","stream_icon":"https://cdn.example.org/aa/correct-password/art.png"}]`,poster)
  case "get_series":fmt.Fprintf(w,`[{"series_id":4,"name":"Series","cover":%q}]`,poster)
  case "get_live_streams":fmt.Fprintf(w,`[{"stream_id":5,"name":"Channel","stream_icon":%q}]`,logo)
  default:w.WriteHeader(400)
  }
 }))
 t.Cleanup(f.server.Close)
 p,e:=NewProvider(f.server.URL,true);if e!=nil{t.Fatal(e)}
 p.confinedArtwork=true
 p.artClient=&http.Client{Transport:artworkRoundTripFunc(func(r *http.Request)(*http.Response,error){
  if r.URL.String()!=poster&&r.URL.String()!=logo{t.Fatal("unapproved artwork target")}
  if r.Header.Get("Authorization")!=""||r.Header.Get("Cookie")!=""||r.Header.Get("Referer")!=""{t.Fatal("credentials in CDN request")}
  fetched.Add(1)
  data:=[]byte{137,80,78,71,13,10,26,10,0,0,0,0}
  return &http.Response{StatusCode:200,Header:http.Header{"Content-Type":{"image/png"}},ContentLength:int64(len(data)),Body:io.NopCloser(bytes.NewReader(data)),Request:r},nil
 }),CheckRedirect:confinedArtworkRedirect}
 f.b,e=New(p,bytes.Repeat([]byte("p"),32),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 attachTestSQL(t,f.b)
 a:=signIn(t,f,"alice","d1");b:=signIn(t,f,"bob","d2")
 type item struct{Id,Name string;ImageTags map[string]string;PrimaryImageAspectRatio float64}
 get:=func(path string)[]item{
  t.Helper();w:=call(f.b,"GET",path,"","",a.AccessToken);var r struct{Items []item}
  if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&r)!=nil{t.Fatal("artwork list",w.Code)}
  if strings.Contains(w.Body.String(),"cdn.example")||strings.Contains(w.Body.String(),"correct-password"){t.Fatal("source exposure")}
  return r.Items
 }
 all:=append(get("/Items?IncludeItemTypes=Movie"),get("/Items?IncludeItemTypes=Series")...)
 all=append(all,get("/LiveTv/Channels")...)
 count:=0
 for _,v:=range all{
  tag:=v.ImageTags["Primary"]
  if v.Name=="Private"||v.Name=="Credential"{if tag!=""{t.Fatal("private or credential URL accepted")};continue}
  if tag==""{t.Fatal("public CDN poster discarded",v.Name)}
  if (v.Name=="Movie"||v.Name=="Series")&&v.PrimaryImageAspectRatio==0{t.Fatal("poster layout hint absent")}
  path:="/Items/"+v.Id+"/Images/Primary?tag="+tag
  if w:=call(f.b,"GET",path,"","","");w.Code!=200||w.Header().Get("Content-Type")!="image/png"{t.Fatal("native signed image",v.Name,w.Code)}
  if w:=call(f.b,"GET",path,"","",b.AccessToken);w.Code!=404{t.Fatal("foreign image access",w.Code)}
  count++
 }
 if count!=3||fetched.Load()!=3{t.Fatal("image fetch count",count,fetched.Load())}
 for _,raw:=range []string{"http://127.0.0.1/x","http://[::1]/x","http://cdn.example.org:22/x","file:///etc/passwd","https://u:p@cdn.example.org/x","https://cdn.example.org/x?password=correct-password"}{
  if sqlArtwork(p,account{"alice","correct-password"},raw)!=""{t.Fatal("unsafe artwork accepted")}
 }
 req,_:=http.NewRequest("GET","https://cdn.example.net/new.png",nil);req.Header.Set("Referer",poster);req.Header.Set("Authorization","private")
 if e=confinedArtworkRedirect(req,nil);e!=nil||req.Header.Get("Referer")!=""||req.Header.Get("Authorization")!=""{t.Fatal("redirect confinement")}
 req.URL,_=url.Parse("http://127.0.0.1/x")
 if confinedArtworkRedirect(req,nil)==nil{t.Fatal("private redirect")}
 t.Log("REAL_PROVIDER_CDN_ARTWORK_SQL_TAGS_CONFINE_ISOLATE=PASS")
}

func TestOriginalXMLTVStreamBatchesZIPAndRollback(t *testing.T){
 now:=time.Now().UTC().Truncate(time.Second)
 from,to:=now.Add(-guidePast),now.Add(guideAhead)
 f:=&fixture{}
 var malformed atomic.Bool
 const count=2200
 f.server=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  q:=r.URL.Query()
  if q.Get("password")!="correct-password"{w.WriteHeader(403);return}
  if r.URL.Path=="/xmltv.php"{
   var data bytes.Buffer;z:=zip.NewWriter(&data);out,e:=z.Create("guide.xml");if e!=nil{t.Error(e);return}
   fmt.Fprint(out,`<?xml version="1.0" encoding="ISO-8859-1"?><tv><channel id="epg.a"><display-name>Channel A</display-name></channel>`)
   for i:=0;i<count;i++{
    start:=now.Add(time.Duration(i)*time.Minute);end:=start.Add(time.Minute)
    fmt.Fprintf(out,`<programme channel="epg.a" start="%s" stop="%s"><title>Not&iacute;cias %d</title></programme>`,start.Format("20060102150405 -0700"),end.Format("20060102150405 -0700"),i)
   }
   if !malformed.Load(){fmt.Fprint(out,"</tv>")}
   if e=z.Close();e!=nil{t.Error(e);return}
   w.Header().Set("Content-Type","application/zip");_,_=w.Write(data.Bytes());return
  }
  switch q.Get("action"){
  case "":fmt.Fprint(w,`{"user_info":{"auth":1,"status":"Active","exp_date":null,"max_connections":1}}`)
  case "get_vod_categories","get_series_categories","get_live_categories","get_vod_streams","get_series":fmt.Fprint(w,"[]")
  case "get_live_streams":fmt.Fprint(w,`[{"stream_id":1,"name":"Channel","epg_channel_id":"epg.a"}]`)
  default:w.WriteHeader(400)
  }
 }))
 t.Cleanup(f.server.Close)
 p,e:=NewProvider(f.server.URL,true);if e!=nil{t.Fatal(e)}
 f.b,e=New(p,bytes.Repeat([]byte("z"),32),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 attachTestSQL(t,f.b)
 // The guide is now independent of the playback/cache RAM budget.
 f.b.budget.limit=64<<10
 a:=signIn(t,f,"guide-stream","d1")
 path:="/LiveTv/Programs?Limit=1"
 w:=call(f.b,"GET",path,"","",a.AccessToken)
 var result struct{Items []struct{Name string};TotalRecordCount int}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&result)!=nil||result.TotalRecordCount!=count||len(result.Items)!=1||!strings.HasPrefix(result.Items[0].Name,"Notícias"){t.Fatalf("native guide %d %d",w.Code,result.TotalRecordCount)}
 s:=fixtureSession(t,f.b,a)
 malformed.Store(true)
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 _,e=f.b.sqlCatalog.store.ReplaceGuideStream(ctx,sqlUUID(s.scope),now.Add(time.Hour),from,to,[]string{"epg.a"},func(add func(polyfiniptv.Programme)error)(bool,error){return p.streamXMLTV(ctx,s.account,[]string{"epg.a"},from,to,add)},func(context.Context)error{return nil})
 if e==nil{t.Fatal("partial guide committed")}
 w=call(f.b,"GET",path,"","",a.AccessToken)
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&result)!=nil||result.TotalRecordCount!=count{t.Fatal("valid guide lost")}
 var staged int
 if e=f.b.sqlCatalog.pool.QueryRow(ctx,"SELECT count(*) FROM pg_class WHERE relname='vivoapk_import_guide' AND relpersistence='t'").Scan(&staged);e!=nil||staged!=0{t.Fatal("guide staging residue",staged,e)}
 t.Log("ORIGINAL_XMLTV_ZIP_CHARSET_ENTITIES_SQL_BATCHES_ROLLBACK=PASS")
}
