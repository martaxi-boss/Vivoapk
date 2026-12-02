package bridge

import(
 "encoding/json"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestNavigationCountsAndAuxiliaryContracts(t *testing.T){
 f:=setup(t)
 a:=signIn(t,f,"alice","d1")
 other:=signIn(t,f,"bob","d2")
 get:=func(path,token string)string{
  t.Helper()
  w:=call(f.b,"GET",path,"","",token)
  if w.Code!=200{t.Fatalf("%s status=%d body=%s",path,w.Code,w.Body.String())}
  return w.Body.String()
 }
 counts:=func(filter,token string)navigationCounts{
  t.Helper()
  var c navigationCounts
  if json.Unmarshal([]byte(get("/Items/Counts"+filter,token)),&c)!=nil{t.Fatal("counts")}
  return c
 }
 if c:=counts("",a.AccessToken);c.ItemCount!=0||f.listed.Load()!=0{t.Fatal("cold counts fetched content")}
 var movies struct{Items []struct{Id,Name,ParentId string}}
 if json.Unmarshal([]byte(get("/Items?IncludeItemTypes=Movie",a.AccessToken)),&movies)!=nil||len(movies.Items)!=3{t.Fatal("movies")}
 get("/Items?IncludeItemTypes=Series",a.AccessToken)
 get("/LiveTv/Channels",a.AccessToken)
 c:=counts("",a.AccessToken)
 if c.MovieCount!=3||c.SeriesCount!=1||c.EpisodeCount!=0||c.ItemCount!=5||f.listed.Load()!=1{t.Fatal("known counts",c)}
 if c:=counts("",other.AccessToken);c.ItemCount!=0{t.Fatal("foreign counts",c)}
 id:=movies.Items[0].Id
 if call(f.b,"POST","/UserFavoriteItems/"+id,"","",a.AccessToken).Code!=200{t.Fatal("favorite")}
 if c:=counts("?isFavorite=true",a.AccessToken);c.MovieCount!=1||c.ItemCount!=1{t.Fatal("favorites count",c)}
 if c:=counts("?isFavorite=false",a.AccessToken);c.MovieCount!=2||c.ItemCount!=4{t.Fatal("nonfavorite count",c)}
 if c:=counts("?isFavorite=true",other.AccessToken);c.ItemCount!=0{t.Fatal("foreign favorites",c)}
 if call(f.b,"GET","/Items/Counts?isFavorite=maybe","","",a.AccessToken).Code!=400{t.Fatal("invalid flag")}
 var parents []struct{Id,Type string}
 if json.Unmarshal([]byte(get("/Items/"+id+"/Ancestors",a.AccessToken)),&parents)!=nil||len(parents)!=2||parents[0].Id!=movies.Items[0].ParentId||parents[1].Type!="UserRootFolder"{t.Fatal("movie ancestors",parents)}
 var users []struct{Id string}
 if json.Unmarshal([]byte(get("/Users",a.AccessToken)),&users)!=nil||len(users)!=1||users[0].Id!=a.User.Id{t.Fatal("private user list")}
 if get("/Users?isHidden=false",a.AccessToken)!="[]\n"||get("/Users?isDisabled=true",a.AccessToken)!="[]\n"{t.Fatal("user filters")}
 for _,path:=range []string{"/Items/"+id+"/Intros","/Items/"+id+"/Collections","/Movies/"+id+"/Similar","/LiveTv/Recordings","/LiveTv/Recordings/Folders","/LiveTv/Timers","/LiveTv/SeriesTimers"}{
  var page struct{Items []json.RawMessage;TotalRecordCount int}
  if json.Unmarshal([]byte(get(path,a.AccessToken)),&page)!=nil||page.Items==nil||len(page.Items)!=0||page.TotalRecordCount!=0{t.Fatal("disabled feature contract",path)}
  if call(f.b,"GET",path,"","","").Code!=401{t.Fatal("anonymous feature",path)}
 }
 for _,action:=range []string{"Ancestors","Intros","Collections","Similar"}{
  if call(f.b,"GET","/Items/"+id+"/"+action,"","",other.AccessToken).Code!=404{t.Fatal("foreign item",action)}
 }
 if call(f.b,"POST","/LiveTv/Timers","{}","",a.AccessToken).Code!=501{t.Fatal("recording creation advertised")}
}
func TestGuideHyphenatedIDs(t *testing.T){
 compact:=strings.Repeat("a",32)
 dashed:=compact[:8]+"-"+compact[8:12]+"-"+compact[12:16]+"-"+compact[16:20]+"-"+compact[20:]
 for _,r:=range []*struct{method,path,body string}{
  {"GET","/LiveTv/Programs?UserId="+dashed+"&ChannelIds="+dashed,""},
  {"POST","/LiveTv/Programs","{\"UserId\":\""+dashed+"\",\"ChannelIds\":[\""+dashed+"\"]}"},
 }{
  req:=httptest.NewRequest(r.method,r.path,strings.NewReader(r.body))
  q,e:=readGuideQuery(httptest.NewRecorder(),req)
  if e!=nil||q.UserId!=compact||len(q.ChannelIds)!=1||q.ChannelIds[0]!=compact{t.Fatal("guide GUID",q,e)}
 }
}

func TestSearchHintsCatalogPagingAndIsolation(t *testing.T){
 f:=setup(t);a:=signIn(t,f,"alice","d1");other:=signIn(t,f,"bob","d2")
 type reply struct{SearchHints []struct{Id,ItemId,Name,Type,MediaType,MatchedTerm,PrimaryImageTag string};TotalRecordCount int}
 get:=func(path,token string)reply{
  t.Helper();w:=call(f.b,"GET",path,"","",token)
  var v reply
  if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&v)!=nil||v.SearchHints==nil{t.Fatal("search hints",w.Code,w.Body.String())}
  if strings.Contains(w.Body.String(),"secret.invalid")||strings.Contains(w.Body.String(),"correct-password"){t.Fatal("origin exposed")}
  return v
 }
 base:="/Search/Hints?SearchTerm="
 if v:=get(base+"alice",a.AccessToken);v.TotalRecordCount!=1||len(v.SearchHints)!=1||v.SearchHints[0].Name!="alice movie"||v.SearchHints[0].Id!=v.SearchHints[0].ItemId||v.SearchHints[0].Type!="Movie"||v.SearchHints[0].MediaType!="Video"||v.SearchHints[0].PrimaryImageTag!=""{t.Fatal("movie hint",v)}
 if v:=get(base+"alice",other.AccessToken);v.TotalRecordCount!=0{t.Fatal("foreign hint",v)}
 if v:=get("/jellyfin"+base+"e&IncludeItemTypes=Movie&Limit=1&StartIndex=1",a.AccessToken);v.TotalRecordCount!=2||len(v.SearchHints)!=1||v.SearchHints[0].Name!="Second"{t.Fatal("paging",v)}
 if v:=get(base+"Series&IncludeItemTypes=Series,Person",a.AccessToken);v.TotalRecordCount!=1||v.SearchHints[0].Type!="Series"{t.Fatal("series hint",v)}
 for _,q:=range []string{"Channel","alice&ExcludeItemTypes=Movie","alice&IncludeItemTypes=Person","alice&includeMedia=false","alice&MediaTypes=Audio","alice&ParentId="+f.b.viewID(fixtureSession(t,f.b,other),"Movie")}{
  if v:=get(base+q,a.AccessToken);v.TotalRecordCount!=0{t.Fatal("filter",q,v)}
 }
 if f.listed.Load()!=2{t.Fatal("search built/refetched another movie catalogue")}
 if call(f.b,"GET",base+"alice","","","").Code!=401||call(f.b,"GET",base+"alice&UserId="+other.User.Id,"","",a.AccessToken).Code!=403||call(f.b,"GET",base,"","",a.AccessToken).Code!=400{t.Fatal("search authorization or validation")}
}

func TestSearchHintRanking(t *testing.T){
 for _,tc:=range []struct{name string;rank int}{{"film",1},{"film two",2},{"a film",3},{"other",0}}{if hintRank(tc.name,"film")!=tc.rank{t.Fatal("incorrect search rank",tc.name)}}
}
