package bridge

import (
 "context"
 "encoding/json"
 "os"
 "strings"
 "testing"
 "time"

 "github.com/jackc/pgx/v5/pgxpool"
)

func TestNativeCatalogPostgreSQL(t *testing.T){
 dsn:=os.Getenv("VIVOAPK_TEST_DATABASE_URL")
 if dsn==""{if os.Getenv("CI")!=""{t.Fatal("CI database is required")};t.Skip("requires disposable PostgreSQL 16")}
 ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second);defer cancel()
 cfg,e:=pgxpool.ParseConfig(dsn);if e!=nil{t.Fatal("invalid CI DSN")}
 if cfg.ConnConfig.Database!="vivoapk_ci"||cfg.ConnConfig.User!="vivoapk_ci"||cfg.ConnConfig.Host!="127.0.0.1"{t.Fatal("refusing non-test database")}
 cfg.ConnConfig.RuntimeParams["search_path"]="vivoapk_catalog,pg_catalog"
 pool,e:=pgxpool.NewWithConfig(ctx,cfg);if e!=nil{t.Fatal(e)}
 f:=setup(t);f.b.sqlCatalog=newSQLCatalog(pool);defer f.b.ClosePostgres()
 // The old implementation failed production by charging the full import
 // to this unrelated retained media budget. Even a small test list must
 // import with this tiny budget (no playback is performed here).
 f.b.budget.limit=256
 if _,e=pool.Exec(ctx,"CREATE SCHEMA IF NOT EXISTS vivoapk_catalog");e!=nil{t.Fatal(e)}
 if e=f.b.sqlCatalog.store.Init(ctx);e!=nil{t.Fatal(e)}
 a:=signIn(t,f,"alice","d1");b:=signIn(t,f,"bob","d2")
 path:="/Items?IncludeItemTypes=Movie&Limit=1&StartIndex=1"
 w:=call(f.b,"GET",path,"","",a.AccessToken)
 var page struct{Items []struct{Id,Name string};TotalRecordCount,StartIndex int}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&page)!=nil||page.TotalRecordCount!=3||page.StartIndex!=1||len(page.Items)!=1||page.Items[0].Name!="Second"{t.Fatalf("SQL page status %d: %s",w.Code,w.Body.String())}
 id:=page.Items[0].Id
 expected:=stableID(f.b.key,"item",a.User.Id,"Movie","2")
 if id!=expected{t.Fatal("existing client ID changed")}
 for _,check:=range []struct{path,want string}{
  {"/Items?IncludeItemTypes=Movie&SearchTerm=alice","alice movie"},
  {"/Items?IncludeItemTypes=Movie&Genres=Category","Second"},
  {"/Items?IncludeItemTypes=Movie&Ids="+id,"Second"},
  {"/LiveTv/Channels","Channel"},
  {"/Genres?IncludeItemTypes=Movie","Category"},
  {"/Items/Latest?IncludeItemTypes=Movie","Second"},
  {"/Search/Hints?SearchTerm=Second&IncludeItemTypes=Movie","Second"},
  {"/Items/Counts","\"MovieCount\":3"},
 }{
  r:=call(f.b,"GET",check.path,"","",a.AccessToken)
  if r.Code!=200||!strings.Contains(r.Body.String(),check.want)||strings.Contains(r.Body.String(),"secret.invalid"){t.Fatalf("SQL route %s status %d body %s",check.path,r.Code,r.Body.String())}
 }
 other:=call(f.b,"GET","/Items?IncludeItemTypes=Movie","","",b.AccessToken)
 if other.Code!=200||strings.Contains(other.Body.String(),"alice movie")||!strings.Contains(other.Body.String(),"bob movie"){t.Fatal("scope isolation")}
 if w=call(f.b,"POST","/UserFavoriteItems/"+id,"","",a.AccessToken);w.Code!=200{t.Fatal("SQL item identity/favourite",w.Code)}
 if w=call(f.b,"GET","/Items?IncludeItemTypes=Movie&IsFavorite=true","","",a.AccessToken);w.Code!=200||!strings.Contains(w.Body.String(),id){t.Fatal("SQL favourite",w.Code)}
 if w=call(f.b,"GET","/Items?IncludeItemTypes=Movie&IsFavorite=false","","",a.AccessToken);w.Code!=200||strings.Contains(w.Body.String(),id){t.Fatal("SQL excluded favourite",w.Code)}
 if w=call(f.b,"POST","/UserFavoriteItems/"+id,"","",b.AccessToken);w.Code!=404{t.Fatal("foreign ID accepted",w.Code)}
 f.b.catalogMu.Lock();retained:=len(f.b.catalog);f.b.catalogMu.Unlock()
 if retained!=0||f.listed.Load()!=2{t.Fatalf("retained RAM=%d origin list calls=%d",retained,f.listed.Load())}
 if w=call(f.b,"POST","/Sessions/Logout","","",a.AccessToken);w.Code!=204{t.Fatal("logout",w.Code)}
 if w=call(f.b,"GET",path,"","",a.AccessToken);w.Code!=401{t.Fatal("logout token accepted",w.Code)}
 t.Log("NATIVE_JELLYFIN_HTTP_SQL_CATALOG_PAGING_MARKS_SCOPE_NO_RAM=PASS")
}
func TestProviderRetryAfter(t *testing.T){
 now:=time.Now().UTC().Truncate(time.Second)
 if providerRetryAfter("120",now)!=120*time.Second||providerRetryAfter(now.Add(3*time.Minute).Format("Mon, 02 Jan 2006 15:04:05 GMT"),now)!=3*time.Minute||providerRetryAfter("bad",now)!=0{t.Fatal("Retry-After parser")}
}
