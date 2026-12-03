package polyfiniptv

import (
 "context"
 "errors"
 "os"
 "testing"
 "time"
 "github.com/jackc/pgx/v5/pgtype"
 "github.com/jackc/pgx/v5/pgxpool"
)
func TestOriginalBackoffAndDue(t *testing.T){
 for i,want:=range []time.Duration{5*time.Minute,15*time.Minute,time.Hour,time.Hour}{
  if got:=Backoff(i+1,RefreshInterval,0);got!=want{t.Fatalf("backoff %v",got)}
 }
 if Backoff(1,RefreshInterval,2*time.Hour)!=2*time.Hour{t.Fatal("Retry-After ignored")}
 now:=time.Now();later:=now.Add(time.Hour)
 if Due(&now,&later,RefreshInterval,now)||!Due(&now,&later,RefreshInterval,later){t.Fatal("due retry")}
 if Due(&now,nil,RefreshInterval,now.Add(11*time.Hour))||!Due(&now,nil,RefreshInterval,now.Add(12*time.Hour)){t.Fatal("12 hour interval")}
}
func TestPostgreSQLVOD(t *testing.T){
 dsn:=os.Getenv("VIVOAPK_TEST_DATABASE_URL")
 if dsn==""{if os.Getenv("CI")!=""{t.Fatal("CI database is required")};t.Skip("requires disposable PostgreSQL 16")}
 ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second);defer cancel()
 cfg,e:=pgxpool.ParseConfig(dsn);if e!=nil{t.Fatal("invalid CI DSN")}
 if cfg.ConnConfig.Database!="vivoapk_ci"||cfg.ConnConfig.User!="vivoapk_ci"||cfg.ConnConfig.Host!="127.0.0.1"{t.Fatal("refusing non-test database")}
 cfg.ConnConfig.RuntimeParams["search_path"]="vivoapk_catalog,pg_catalog"
 pool,e:=pgxpool.NewWithConfig(ctx,cfg);if e!=nil{t.Fatal(e)}
 defer pool.Close()
 if _,e=pool.Exec(ctx,"CREATE SCHEMA IF NOT EXISTS vivoapk_catalog");e!=nil{t.Fatal(e)}
 s:=NewStore(pool);if e=s.Init(ctx);e!=nil{t.Fatal(e)}
 if e=s.Init(ctx);e!=nil{t.Fatal("idempotent init",e)}
 var a,b pgtype.UUID
 if e=a.Scan("2a31b768-8a8b-43f9-8db4-000000000001");e!=nil{t.Fatal(e)}
 if e=b.Scan("2a31b768-8a8b-43f9-8db4-000000000002");e!=nil{t.Fatal(e)}
 // Only synthetic fixture scopes in this disposable database.
 if _,e=pool.Exec(ctx,"DELETE FROM iptv_sources WHERE addon_id IN ($1,$2)",a,b);e!=nil{t.Fatal(e)}
 at:=time.Now().UTC().Truncate(time.Microsecond)
 earlier:=at.Add(-time.Hour)
 movies:=[]Title{{Key:"1",Name:"Ação",Category:"Drama",Added:&at},{Key:"2",Name:"Cinema 100%",Category:"Drama",Added:&earlier},{Key:"1",Name:"duplicate ignored"},{Key:"3",Name:"Cinema 100X",Category:"Other"}}
 series:=[]Title{{Key:"10",Name:"Series"}}
 if e=s.ReplaceSnapshot(ctx,a,at,movies,series,[]Entry{});e!=nil{t.Fatal(e)}
 if e=s.ReplaceSnapshot(ctx,b,at,[]Title{{Key:"1",Name:"Other account"}},[]Title{},[]Entry{});e!=nil{t.Fatal(e)}
 check:=func(source pgtype.UUID,cat,search string,start,count,total int,key string){
  t.Helper();list,n,e:=s.CatalogWindow(ctx,source,typeMovie,cat,"",search,start,count)
  if e!=nil||n!=total||len(list)!=1||list[0].Key!=key{t.Fatalf("window total=%d items=%v err=%v",n,list,e)}
 }
 check(a,"movies","",0,1,3,"1")
 check(a,"movies","",1,1,3,"2")
 check(a,"movies","acao",0,1,1,"1")
 check(a,"movies","100%",0,1,1,"2")
 check(a,categoryCatalogID(typeMovie,"Drama"),"",0,1,2,"1")
 check(b,"movies","",0,1,1,"1")
 if _,e=pool.Exec(ctx,"INSERT INTO iptv_details(addon_id,type,key,fetched_at,details) VALUES($1,'movie','1',$2,'{}')",a,at);e!=nil{t.Fatal(e)}
 // A SQL constraint failure in the series list must roll back the movies.
 if e=s.ReplaceSnapshot(ctx,a,at.Add(time.Second),[]Title{{Key:"99",Name:"New"}},[]Title{{Key:"bad",Name:"Bad",Year:1}},[]Entry{});e==nil{t.Fatal("constraint accepted")}
 check(a,"movies","",0,1,3,"1")
 for i,wait:=range []time.Duration{5*time.Minute,15*time.Minute,time.Hour}{
  failed:=at.Add(time.Duration(i+2)*time.Second)
  if e=s.RecordFailure(ctx,a,failed,0);e!=nil{t.Fatal(e)}
  if yes,e:=s.Due(ctx,a,failed.Add(wait-time.Second));e!=nil||yes{t.Fatal("premature retry",e)}
  if yes,e:=s.Due(ctx,a,failed.Add(wait));e!=nil||!yes{t.Fatal("missing retry",e)}
  check(a,"movies","",0,1,3,"1")
 }
 later:=at.Add(time.Hour)
 if e=s.ReplaceSnapshot(ctx,a,later,[]Title{{Key:"99",Name:"New"}},[]Title{},[]Entry{});e!=nil{t.Fatal(e)}
 if e=s.ReplaceSnapshot(ctx,a,at,movies,series,[]Entry{});!errors.Is(e,ErrStaleRefresh){t.Fatal("stale refresh",e)}
 check(a,"movies","",0,1,1,"99")
 var oldDetails int
 if e=pool.QueryRow(ctx,"SELECT count(*) FROM iptv_details WHERE addon_id=$1",a).Scan(&oldDetails);e!=nil||oldDetails!=0{t.Fatal("stale details retained",e)}
 if yes,e:=s.Due(ctx,a,later.Add(11*time.Hour));e!=nil||yes{t.Fatal("wrong 12h schedule",e)}
 // Close the original pool and reopen: no in-memory catalog is required.
 pool.Close()
 reopened,e:=pgxpool.NewWithConfig(ctx,cfg);if e!=nil{t.Fatal(e)};defer reopened.Close()
 s=NewStore(reopened)
 check(a,"movies","",0,1,1,"99")
 check(b,"movies","",0,1,1,"1")
 t.Log("POSTGRESQL_VOD_COPYFROM_TRANSACTION_PAGING_RESTART_ISOLATION=PASS")
}
