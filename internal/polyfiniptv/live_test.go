package polyfiniptv

import (
 "context"
 "os"
 "testing"
 "time"
 "github.com/jackc/pgx/v5/pgtype"
 "github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgreSQLCompleteSnapshot(t *testing.T){
 dsn:=os.Getenv("VIVOAPK_TEST_DATABASE_URL")
 if dsn==""{if os.Getenv("CI")!=""{t.Fatal("CI database is required")};t.Skip("requires disposable PostgreSQL 16")}
 ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second);defer cancel()
 cfg,e:=pgxpool.ParseConfig(dsn);if e!=nil{t.Fatal("invalid CI DSN")}
 if cfg.ConnConfig.Database!="vivoapk_ci"||cfg.ConnConfig.User!="vivoapk_ci"||cfg.ConnConfig.Host!="127.0.0.1"{t.Fatal("refusing non-test database")}
 cfg.ConnConfig.RuntimeParams["search_path"]="vivoapk_catalog,pg_catalog"
 pool,e:=pgxpool.NewWithConfig(ctx,cfg);if e!=nil{t.Fatal(e)};defer pool.Close()
 if _,e=pool.Exec(ctx,"CREATE SCHEMA IF NOT EXISTS vivoapk_catalog");e!=nil{t.Fatal(e)}
 s:=NewStore(pool);if e=s.Init(ctx);e!=nil{t.Fatal(e)}
 var a,b pgtype.UUID
 if e=a.Scan("2a31b768-8a8b-43f9-8db4-000000000003");e!=nil{t.Fatal(e)}
 if e=b.Scan("2a31b768-8a8b-43f9-8db4-000000000004");e!=nil{t.Fatal(e)}
 if _,e=pool.Exec(ctx,"DELETE FROM iptv_sources WHERE addon_id IN ($1,$2)",a,b);e!=nil{t.Fatal(e)}
 at:=time.Now().UTC().Truncate(time.Microsecond)
 movies:=[]Title{{Key:"1",Name:"Film"}}
 series:=[]Title{{Key:"2",Name:"Series"}}
 channels:=[]Entry{{ID:"101",Name:"PT - Channel FHD",Group:"Portugal",GuideID:"channel.pt",Number:1},{ID:"102",Name:"Other HD",Group:"News",Number:2}}
 if e=s.ReplaceSnapshot(ctx,a,at,movies,series,channels);e!=nil{t.Fatal(e)}
 if e=s.ReplaceSnapshot(ctx,b,at,[]Title{},[]Title{},[]Entry{{ID:"101",Name:"Account B",Group:"Private"}});e!=nil{t.Fatal(e)}
 list,e:=s.Channels(ctx,a);if e!=nil||len(list)!=2||list[0].ID!="101"||list[0].GuideID!="channel.pt"||list[0].Category!="Portugal"||list[0].Number!=1{t.Fatalf("initial lineup %+v %v",list,e)}
 cats,e:=s.Categories(ctx,a,"");if e!=nil||len(cats)!=2||cats[0].Name!="Portugal"||cats[0].Channels!=1{t.Fatalf("initial categories %+v %v",cats,e)}
 private,e:=s.Channels(ctx,b);if e!=nil||len(private)!=1||private[0].Name!="Account B"{t.Fatalf("scope leak %+v %v",private,e)}
 var itemID pgtype.UUID
 if e=pool.QueryRow(ctx,"SELECT item_id FROM iptv_lineup WHERE addon_id=$1 AND id='101'",a).Scan(&itemID);e!=nil{t.Fatal(e)}
 // Fail during live CopyFrom after VOD was staged: no new titles or
 // partial lineup may commit. Embedded NUL in text is rejected by PG.
 bad:=[]Entry{{ID:"103",Name:"bad\x00name",Group:"Broken"}}
 if e=s.ReplaceSnapshot(ctx,a,at.Add(time.Second),[]Title{{Key:"9",Name:"New film"}},[]Title{},bad);e==nil{t.Fatal("invalid live list committed")}
 old,n,e:=s.CatalogWindow(ctx,a,typeMovie,"movies","","",0,10)
 if e!=nil||n!=1||old[0].Key!="1"{t.Fatalf("VOD rollback %+v %v",old,e)}
 list,e=s.Channels(ctx,a);if e!=nil||len(list)!=2{t.Fatal("lineup rollback",e)}
 if e=s.ReplaceSnapshot(ctx,a,at.Add(2*time.Second),[]Title{{Key:"9",Name:"New film"}},[]Title{},[]Entry{{ID:"101",Name:"Channel renamed",Group:"Updated",GuideID:"channel.pt",Number:8}});e!=nil{t.Fatal(e)}
 var newID pgtype.UUID
 if e=pool.QueryRow(ctx,"SELECT item_id FROM iptv_lineup WHERE addon_id=$1 AND id='101'",a).Scan(&newID);e!=nil||newID!=itemID{t.Fatal("unstable item identity",e)}
 list,e=s.Channels(ctx,a);if e!=nil||len(list)!=1||list[0].Category!="Updated"||list[0].Name!="Channel renamed"||list[0].Number!=8{t.Fatalf("reconciled lineup %+v %v",list,e)}
 cats,e=s.Categories(ctx,a,"");if e!=nil||len(cats)!=1||cats[0].Name!="Updated"{t.Fatalf("obsolete categories %+v %v",cats,e)}
 var streams,credentialRows int
 if e=pool.QueryRow(ctx,"SELECT count(*) FROM iptv_streams WHERE addon_id=$1",a).Scan(&streams);e!=nil||streams!=1{t.Fatal("obsolete streams",e)}
 if e=pool.QueryRow(ctx,"SELECT count(*) FROM iptv_entries WHERE addon_id=$1 AND (url<>'' OR headers<>'{}'::jsonb OR catchup_source<>'')",a).Scan(&credentialRows);e!=nil||credentialRows!=0{t.Fatal("credentials stored",e)}
 if e=s.RecordFailure(ctx,a,at.Add(3*time.Second),0);e!=nil{t.Fatal(e)}
 list,e=s.Channels(ctx,a);if e!=nil||len(list)!=1||list[0].ID!="101"{t.Fatal("last valid snapshot lost",e)}
 private,e=s.Channels(ctx,b);if e!=nil||len(private)!=1||private[0].Name!="Account B"{t.Fatal("scope changed",e)}
 t.Log("POSTGRESQL_COMPLETE_SNAPSHOT_LINEUP_CATEGORIES_ROLLBACK_STABLE_IDS_ISOLATION=PASS")
}
