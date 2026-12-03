package bridge

import (
 "bufio"
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "runtime"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)

func TestSharedCatalogLifetime(t *testing.T){
 f:=setup(t)
 now:=time.Now();f.b.now=func()time.Time{return now}
 a:=signIn(t,f,"alice","d1");b:=signIn(t,f,"alice","d2")
 path:="/Items?IncludeItemTypes=Movie&Limit=1"
 if call(f.b,"GET",path,"","",a.AccessToken).Code!=200||call(f.b,"GET",path,"","",b.AccessToken).Code!=200||f.listed.Load()!=1{t.Fatal("same validated subscription refetched")}
 now=now.Add(3*time.Minute)
 if call(f.b,"GET",path,"","",b.AccessToken).Code!=200||f.listed.Load()!=1{t.Fatal("catalog not retained beyond old 2-minute TTL")}
 if call(f.b,"POST","/Sessions/Logout","","",a.AccessToken).Code!=204||call(f.b,"GET",path,"","",b.AccessToken).Code!=200||f.listed.Load()!=1{t.Fatal("one device logout invalidated other device's catalog")}
 c:=signIn(t,f,"alice","d3")
 f.revoked.Store(true);now=now.Add(61*time.Second)
 if call(f.b,"GET","/Users/Me","","",b.AccessToken).Code!=401||call(f.b,"GET","/Users/Me","","",c.AccessToken).Code!=401{t.Fatal("provider revocation did not invalidate all devices")}
 f.b.catalogMu.Lock();defer f.b.catalogMu.Unlock()
 if len(f.b.catalog)!=0{t.Fatal("revoked catalog retained")}
}
func TestCatalogLeaseAndCategoryFilters(t *testing.T){
 f:=setup(t);a:=signIn(t,f,"alice","d1")
 r:=httptest.NewRequest("GET","/Items",nil);r.Header.Set("X-Emby-Token",a.AccessToken)
 s,e:=f.b.lookup(r);if e!=nil{t.Fatal(e)}
 p,release,e:=f.b.catalogPart(r,s,"Movie");if e!=nil{t.Fatal(e)}
 if p.refs!=1{t.Fatal("lease absent")}
 w:=call(f.b,"GET","/Items/Filters2?IncludeItemTypes=Movie","","",a.AccessToken)
 var result struct{Genres []struct{Id,Name string}}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&result)!=nil||len(result.Genres)!=1||result.Genres[0].Name!="Category"{t.Fatal("category list")}
 w=call(f.b,"GET","/Items?IncludeItemTypes=Movie&GenreIds="+result.Genres[0].Id,"","",a.AccessToken)
 var page struct{TotalRecordCount int}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&page)!=nil||page.TotalRecordCount!=2{t.Fatal("genre ID filter")}
 w=call(f.b,"GET","/Items?IncludeItemTypes=Movie&GenreIds=00000000000000000000000000000000","","",a.AccessToken)
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&page)!=nil||page.TotalRecordCount!=0{t.Fatal("unknown genre should match nothing")}
 f.b.deleteSession(s)
 f.b.catalogMu.Lock()
 if f.b.catalog[cacheKey{s.scope,"Movie"}]!=p||!p.invalid{f.b.catalogMu.Unlock();t.Fatal("active invalidated lease not accounted")}
 f.b.catalogMu.Unlock()
 release()
 f.b.catalogMu.Lock();defer f.b.catalogMu.Unlock()
 if len(f.b.catalog)!=0{t.Fatal("released invalid lease leaked")}
}
func TestCompactSnapshotIntegrity(t *testing.T){
 b:=newPartBuilder("Movie",fullCacheBudget)
 if e:=b.addCategory("1","Filmes");e!=nil{t.Fatal(e)}
 if e:=b.addCategory("2","Categoria vazia");e!=nil{t.Fatal(e)}
 key:=[]byte(strings.Repeat("x",32))
 for i,name:=range []string{"Zebra","Alpha","alpha","Beta"}{
  k:=fmt.Sprint(i)
  if e:=b.add(stableID(key,"item",k),k,name,"1","","","mp4","","",int64(i+1),2020+i);e!=nil{t.Fatal(e)}
 }
 p,e:=b.finish();if e!=nil{t.Fatal(e)}
 if len(p.categories)!=3||len(p.records)!=4{t.Fatal("incomplete snapshot")}
 for _,order:=range []string{"","name","added"}{for _,desc:=range []bool{false,true}{
  all,n:=catalogWindow([]*part{p},catalogFilter{},order,desc,0,4)
  one,n1:=catalogWindow([]*part{p},catalogFilter{},order,desc,0,2)
  two,n2:=catalogWindow([]*part{p},catalogFilter{},order,desc,2,2)
  if n!=4||n1!=4||n2!=4{t.Fatal("incorrect total")}
  for i,v:=range append(one,two...){if v.id!=all[i].id{t.Fatal("unstable page")}}
  for _,v:=range all{if x,ok:=p.find(v.id);!ok||x.key!=v.key{t.Fatal("ID index")}}
 }}
 if e=b.add(stableID(key,"item","0"),"0","different","1","","","mp4","","",0,0);e!=nil{t.Fatal(e)}
 if _,e=b.finish();e!=ErrOrigin{t.Fatal("duplicate ID silently accepted")}
}

// Generated workload, not an actual Mega OTT catalog or media test.
// Larger than the previously reported movie count and 64 MiB JSON ceiling.
func TestCatalogScale(t *testing.T){
 if os.Getenv("VIVOAPK_SCALE_TEST")!="1"{t.Skip("run separately with resource measurement")}
 counts:=map[string]int{"get_vod_streams":180000,"get_series":45000,"get_live_streams":10000}
 var wireBytes,requests atomic.Int64
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  action:=r.URL.Query().Get("action")
  switch action{
  case "get_vod_categories","get_series_categories","get_live_categories":
   fmt.Fprint(w,"[");for i:=0;i<200;i++{if i>0{fmt.Fprint(w,",")};fmt.Fprintf(w,"{\"category_id\":%d,\"category_name\":\"Category %03d\"}",i+1,i+1)};fmt.Fprint(w,"]");return
  }
  n:=counts[action];if n==0{w.WriteHeader(400);return}
  requests.Add(1)
  bw:=bufio.NewWriterSize(w,64<<10);var bytes int64
  emit:=func(s string){m,_:=bw.WriteString(s);bytes+=int64(m)}
  emit("[")
  idKey:="stream_id";if action=="get_series"{idKey="series_id"}
  // Include realistic unused fields in the provider JSON, but do not
  // retain them in the listing snapshot.
  padding:=strings.Repeat("metadata text ",40)
  for i:=0;i<n;i++{
   if i>0{emit(",")}
   emit(fmt.Sprintf("{\"%s\":%d,\"name\":\"Title %06d - original FHD quality\",\"category_id\":%d,\"stream_icon\":\"https://art.invalid/long/provider/poster/%06d/cover.jpg\",\"container_extension\":\"mp4\",\"added\":\"%d\",\"year\":2024,\"num\":%d,\"unused\":%q}",idKey,i+1,i,i%200+1,i,1700000000+i,i+1,padding))
  }
  emit("]");_ = bw.Flush();wireBytes.Add(bytes)
 }))
 defer srv.Close()
 provider,e:=NewProvider(srv.URL,true);if e!=nil{t.Fatal(e)}
 runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before)
 key:=[]byte(strings.Repeat("x",32));var parts []*part
 started:=time.Now()
 for _,kind:=range kinds{
  p,e:=provider.load(context.Background(),account{"fixture","fixture"},kind,func(t,k string)string{return stableID(key,t,k)},fullCacheBudget)
  if e!=nil{t.Fatalf("%s load: %v",kind,e)}
  want:=map[string]int{"Movie":180000,"Series":45000,"TvChannel":10000}[kind]
  if len(p.records)!=want||len(p.categories)!=201||p.unknownCategories!=0{t.Fatalf("%s incomplete",kind)}
  t.Logf("SCALE_PART kind=%s records=%d retained_capacity_bytes=%d",kind,len(p.records),p.cost)
  parts=append(parts,p)
 }
 loadMS:=time.Since(started).Milliseconds()
 var cost int64;for _,p:=range parts{cost+=p.cost}
 if cost>fullCacheBudget||wireBytes.Load()<=64<<20{t.Fatal("scale fixture did not fit cache or exceed former wire cap")}
 runtime.GC();runtime.ReadMemStats(&after)
 heapDelta:=int64(after.HeapAlloc)-int64(before.HeapAlloc)
 // The retained capacity estimate is measurable, not a 512 B guess.
 t.Logf("SCALE_MEASURE records=235000 json_bytes=%d retained_capacity_bytes=%d heap_delta_bytes=%d record_bytes=%d load_ms=%d provider_list_requests=%d",wireBytes.Load(),cost,heapDelta,catalogRecordBytes,loadMS,requests.Load())
 p:=parts[0]
 if n:=p.count(catalogFilter{});n!=180000{t.Fatal("wrong total")}
 last,total:=catalogWindow([]*part{p},catalogFilter{},"name",false,179999,20)
 if total!=180000||len(last)!=1||last[0].name!="Title 179999 - original FHD quality"{t.Fatal("last page missing")}
 // Every page covers the entire sorted snapshot without duplicate IDs.
 visited:=map[string]bool{}
 for start:=0;start<180000;start+=1000{
  page,n:=catalogWindow([]*part{p},catalogFilter{},"name",false,start,1000)
  if n!=180000||len(page)!=1000{t.Fatal("page truncated")}
  for _,x:=range page{if visited[x.id]{t.Fatal("duplicate page entry")};visited[x.id]=true}
 }
 if len(visited)!=180000{t.Fatal("incomplete traversal")}
 visited=nil
 search:=catalogFilter{term:"title 179",genres:map[string]bool{"category 001":true}}
 start:=time.Now()
 for i:=0;i<20;i++{
  page,n:=catalogWindow([]*part{p},search,"name",false,0,20)
  if n!=5||len(page)!=5{t.Fatal("incorrect filtered search")}
 }
 searchUS:=time.Since(start).Microseconds()/20
 start=time.Now()
 for i:=0;i<1000;i++{page,n:=catalogWindow([]*part{p},catalogFilter{},"name",false,150000,100);if len(page)!=100||n!=180000{t.Fatal("page")}}
 pageUS:=time.Since(start).Microseconds()/1000
 a,n:=catalogWindow(parts,catalogFilter{},"name",false,0,25)
 if n!=235000||len(a)!=25{t.Fatal("combined catalog")}
 if requests.Load()!=3{t.Fatal("page or search refetched provider")}
 t.Logf("SCALE_QUERY avg_page_100_us=%d avg_search_us=%d complete_movie_traversal=PASS combined_total=%d",pageUS,searchUS,n)
 runtime.KeepAlive(parts)
}


// Original Polyfin import semantics: optional scalars, empty category
// lists, decorative headings, last category label and first title ID.
func TestPolyfinCatalogImportContract(t *testing.T){
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Query().Get("action"){
  case "get_vod_categories":fmt.Fprint(w,`[{"category_id":7,"category_name":"old"},{"category_id":"7","category_name":" Filmes "}]`)
  case "get_vod_streams":fmt.Fprint(w,`[{"name":"### MOVIES ###"},{"stream_id":1,"name":" Real movie ","category_id":7,"year":{}},{"stream_id":1,"name":"Duplicate"},{"stream_id":"2","name":"Second movie","num":false}]`)
  case "get_live_categories":fmt.Fprint(w,"null")
  case "get_live_streams":fmt.Fprint(w,`[{"stream_id":9,"name":"Channel A","num":1}]`)
  default:w.WriteHeader(400)
  }
 }))
 defer srv.Close()
 provider,e:=NewProvider(srv.URL,true);if e!=nil{t.Fatal(e)}
 id:=func(k,v string)string{return stableID([]byte("fixture"),k,v)}
 movies,e:=provider.load(context.Background(),account{"fixture","fixture"},"Movie",id,fullCacheBudget)
 if e!=nil||len(movies.records)!=2{t.Fatal("movie list rejected",e)}
 first,ok:=movies.find(id("Movie","1"));if !ok||first.name!="Real movie"||first.category!="Filmes"{t.Fatal("Polyfin identity and category rules")}
 live,e:=provider.load(context.Background(),account{"fixture","fixture"},"TvChannel",id,fullCacheBudget)
 if e!=nil||len(live.records)!=1{t.Fatal("null category list rejected",e)}
 var auth wireText
 if auth.UnmarshalJSON([]byte("{}"))==nil{t.Fatal("authentication scalar validation weakened")}
}
