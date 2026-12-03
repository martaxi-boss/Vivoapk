package bridge

import(
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
)
func TestDetailsAndArtwork(t *testing.T){testDetailsAndArtwork(t,false)}
func TestDetailsAndArtworkPostgreSQL(t *testing.T){testDetailsAndArtwork(t,true)}
func testDetailsAndArtwork(t *testing.T,sqlMode bool){
 f:=&fixture{}
 var detailCalls atomic.Int32
 f.server=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path=="/art.png"{w.Header().Set("Content-Type","image/png");_,_=w.Write([]byte{137,80,78,71,13,10,26,10,0,0,0,0});return}
  q:=r.URL.Query()
  if r.URL.Path!="/player_api.php"||q.Get("password")!="correct-password"{w.WriteHeader(403);return}
  switch q.Get("action"){
  case "":fmt.Fprint(w,"{\"user_info\":{\"auth\":1,\"status\":\"Active\",\"exp_date\":null,\"max_connections\":1}}")
  case "get_vod_categories","get_series_categories","get_live_categories":fmt.Fprint(w,"[]")
  case "get_vod_streams":fmt.Fprintf(w,"[{\"stream_id\":1,\"name\":\"Movie\",\"container_extension\":\"mp4\",\"stream_icon\":%q}]",f.server.URL+"/art.png")
  case "get_series":fmt.Fprintf(w,"[{\"series_id\":9,\"name\":\"Series\",\"cover\":%q}]",f.server.URL+"/art.png")
  case "get_live_streams":fmt.Fprint(w,"[]")
  case "get_vod_info":
   if q.Get("vod_id")!="1"{w.WriteHeader(400);return}
   detailCalls.Add(1);fmt.Fprint(w,"{\"info\":{\"plot\":\"Original movie synopsis\",\"duration_secs\":\"600\",\"rating\":\"8.5\"},\"movie_data\":{\"container_extension\":\"mp4\"}}")
  case "get_series_info":
   if q.Get("series_id")!="9"{w.WriteHeader(400);return}
   detailCalls.Add(1);fmt.Fprintf(w,"{\"info\":{\"plot\":\"Original series synopsis\"},\"seasons\":[{\"season_number\":1,\"cover\":%q}],\"episodes\":{\"1\":[{\"id\":\"81\",\"episode_num\":2,\"title\":\"Second episode\",\"container_extension\":\"mkv\",\"info\":{\"duration_secs\":1200}},{\"id\":80,\"episode_num\":\"1\",\"title\":\"First episode\",\"container_extension\":\"mp4\",\"info\":{\"movie_image\":%q,\"plot\":\"Episode synopsis\"}}],\"2\":[{\"id\":90,\"episode_num\":1,\"title\":\"Other season\",\"container_extension\":\"mp4\"}]}}",f.server.URL+"/art.png",f.server.URL+"/art.png")
  default:w.WriteHeader(400)
  }
 }))
 defer f.server.Close()
 p,e:=NewProvider(f.server.URL,true);if e!=nil{t.Fatal(e)}
 f.b,e=New(p,[]byte(strings.Repeat("x",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 if sqlMode{attachTestSQL(t,f.b)}
 a:=signIn(t,f,"alice","d1");b:=signIn(t,f,"bob","d2")
 type item struct{Id,Name,Type,SeriesId,SeasonId,ParentId,Overview string;IndexNumber,ParentIndexNumber int;ImageTags map[string]string;RunTimeTicks int64}
 type list struct{Items []item;TotalRecordCount int}
 getList:=func(path string)list{t.Helper();w:=call(f.b,"GET",path,"","",a.AccessToken);var l list;if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&l)!=nil{t.Fatalf("list failed %d",w.Code)};return l}
 movie:=getList("/Items?IncludeItemTypes=Movie").Items[0]
 series:=getList("/Items?IncludeItemTypes=Series").Items[0]
 if detailCalls.Load()!=0{t.Fatal("listing eagerly fetched details")}
 if movie.ImageTags["Primary"]==""||strings.Contains(movie.ImageTags["Primary"],f.server.URL){t.Fatal("missing or leaking artwork tag")}
 w:=call(f.b,"GET","/Items/"+movie.Id,"","",a.AccessToken)
 var mv item;if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&mv)!=nil||mv.Overview!="Original movie synopsis"||mv.RunTimeTicks!=6000000000{t.Fatal("movie details")}
 seasons:=getList("/Shows/"+series.Id+"/Seasons")
 if seasons.TotalRecordCount!=2||seasons.Items[0].IndexNumber!=1{t.Fatal("season hierarchy")}
 episodes:=getList("/Shows/"+series.Id+"/Episodes?SeasonId="+seasons.Items[0].Id)
 if episodes.TotalRecordCount!=2||episodes.Items[0].Name!="First episode"||episodes.Items[0].SeasonId!=seasons.Items[0].Id||episodes.Items[0].SeriesId!=series.Id{t.Fatal("episode hierarchy")}
 e1:=episodes.Items[0]
 w=call(f.b,"GET","/Items/"+e1.Id,"","",a.AccessToken)
 var ep item;if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&ep)!=nil||ep.Overview!="Episode synopsis"{t.Fatal("episode detail")}
 if detailCalls.Load()!=2{t.Fatal("repeated details fetch")}
 hint:=call(f.b,"GET","/Search/Hints?SearchTerm=First&IncludeItemTypes=Episode&ParentId="+seasons.Items[0].Id,"","",a.AccessToken)
 var hs struct{SearchHints []struct{Id,ItemId,Series string;IndexNumber,ParentIndexNumber int};TotalRecordCount int}
 if hint.Code!=200||json.Unmarshal(hint.Body.Bytes(),&hs)!=nil||hs.TotalRecordCount!=1||len(hs.SearchHints)!=1||hs.SearchHints[0].Id!=e1.Id||hs.SearchHints[0].ItemId!=e1.Id||hs.SearchHints[0].Series!="Series"||hs.SearchHints[0].IndexNumber!=1||hs.SearchHints[0].ParentIndexNumber!=1{t.Fatal("known episode search hint",hint.Code,hint.Body.String())}
 if detailCalls.Load()!=2{t.Fatal("search hints refetched series details")}
 w=call(f.b,"GET","/Items/"+e1.Id+"/Ancestors","","",a.AccessToken)
 var parents []item
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&parents)!=nil||len(parents)!=4||parents[0].Id!=seasons.Items[0].Id||parents[1].Id!=series.Id||parents[2].Type!="CollectionFolder"||parents[3].Type!="UserRootFolder"{t.Fatal("episode ancestors",w.Code,w.Body.String())}
 if detailCalls.Load()!=2{t.Fatal("ancestors unnecessarily refreshed details")}
 w=call(f.b,"GET","/Items/Counts","","",a.AccessToken)
 var counts navigationCounts
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&counts)!=nil||counts.MovieCount!=1||counts.SeriesCount!=1||counts.EpisodeCount!=3||counts.ItemCount!=7{t.Fatal("known episode counts",w.Code,w.Body.String())}
 // New process: no detail cache, same signing key, same authorized account.
 old:=f.b;f.b,e=New(p,[]byte(strings.Repeat("x",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 if sqlMode{attachTestSQL(t,f.b)}
 fresh:=signIn(t,f,"alice","d1")
 if sqlMode{
  hint:=call(f.b,"GET","/Search/Hints?SearchTerm=First&IncludeItemTypes=Episode&ParentId="+seasons.Items[0].Id,"","",fresh.AccessToken)
  if hint.Code!=200||!strings.Contains(hint.Body.String(),e1.Id){t.Fatal("persistent episode search after restart",hint.Code,hint.Body.String())}
 }
 w=call(f.b,"GET","/Items/"+e1.Id,"","",fresh.AccessToken)
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&ep)!=nil||ep.Id!=e1.Id||detailCalls.Load()!=map[bool]int32{false:3,true:2}[sqlMode]{t.Fatal("episode ID failed after restart")}
 w=call(f.b,"GET","/Items?ParentId="+seasons.Items[0].Id+"&IncludeItemTypes=Episode","","",fresh.AccessToken)
 if w.Code!=200||!strings.Contains(w.Body.String(),e1.Id){t.Fatal("season resolution after restart")}
 req:=httptest.NewRequest("GET","/Items/"+e1.Id,nil);req.Header.Set("X-Emby-Token",fresh.AccessToken)
 ss,e:=f.b.lookup(req);if e!=nil{t.Fatal(e)};x,e:=f.b.playable(req,ss,e1.Id);if e!=nil||x.key!="80"||x.kind!="Episode"{t.Fatal("episode playback lookup")}
 f.b=old
 if call(f.b,"POST","/UserPlayedItems/"+e1.Id,"","",""+a.AccessToken).Code!=200{t.Fatal("mark episode played")}
 w=call(f.b,"GET","/Shows/NextUp","","",a.AccessToken);var next list
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&next)!=nil||next.TotalRecordCount!=1||next.Items[0].Name!="Second episode"{t.Fatal("next episode from real history")}
 if call(f.b,"GET","/Items/"+e1.Id,"","",b.AccessToken).Code!=404{t.Fatal("foreign episode accessible")}
 path:="/Items/"+movie.Id+"/Images/Primary"
 if call(f.b,"GET",path,"","", "").Code!=401{t.Fatal("anonymous artwork")}
 w=call(f.b,"GET",path+"?tag="+movie.ImageTags["Primary"],"","","")
 if w.Code!=200||w.Header().Get("Content-Type")!="image/png"{t.Fatal("signed artwork")}
 if call(f.b,"GET",path+"?tag="+series.ImageTags["Primary"],"","","").Code!=401{t.Fatal("art tag replay on another item")}
 if call(f.b,"POST","/Sessions/Logout","","",a.AccessToken).Code!=204||call(f.b,"GET",path+"?tag="+movie.ImageTags["Primary"],"","","").Code!=401{t.Fatal("revoked artwork tag")}
 if sqlMode{t.Log("POSTGRESQL_NATIVE_DETAILS_EPISODES_SEARCH_RESTART_ISOLATION=PASS")}
}
