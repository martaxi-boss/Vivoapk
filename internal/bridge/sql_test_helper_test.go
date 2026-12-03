package bridge

import (
 "context"
 "os"
 "testing"
 "time"

 "github.com/jackc/pgx/v5/pgxpool"
)

// Integration tests never connect to the VPS or a real subscription.
func attachTestSQL(t *testing.T,b *Bridge){
 t.Helper()
 dsn:=os.Getenv("VIVOAPK_TEST_DATABASE_URL")
 if dsn==""{if os.Getenv("CI")!=""{t.Fatal("CI database is required")};t.Skip("requires disposable PostgreSQL 16")}
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 cfg,e:=pgxpool.ParseConfig(dsn);if e!=nil{t.Fatal("invalid CI DSN")}
 if cfg.ConnConfig.Database!="vivoapk_ci"||cfg.ConnConfig.User!="vivoapk_ci"||cfg.ConnConfig.Host!="127.0.0.1"{t.Fatal("refusing non-test database")}
 cfg.ConnConfig.RuntimeParams["search_path"]="vivoapk_catalog,pg_catalog"
 pool,e:=pgxpool.NewWithConfig(ctx,cfg);if e!=nil{t.Fatal(e)}
 b.sqlCatalog=newSQLCatalog(pool);t.Cleanup(b.ClosePostgres)
 if _,e=pool.Exec(ctx,"CREATE SCHEMA IF NOT EXISTS vivoapk_catalog");e!=nil{t.Fatal(e)}
 if e=b.sqlCatalog.store.Init(ctx);e!=nil{t.Fatal(e)}
}
