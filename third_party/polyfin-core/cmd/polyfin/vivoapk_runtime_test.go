package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"

	"github.com/moodiness/polyfin/internal/config"
	"github.com/moodiness/polyfin/internal/database"
	"github.com/moodiness/polyfin/internal/testdb"
)

func TestVivoAPKRuntimeRefusesUnsafeConfig(t *testing.T) {
	env := map[string]string{"MEGA_OTT_API_BASE":"https://megaott.net/api", "MEGA_OTT_API_TOKEN":"test-fixture"}
	getenv := func(name string) string { return env[name] }
	cfg := config.Config{DatabaseURL:"postgresql://test@localhost/test?search_path=vivoapk_native", Listen:"127.0.0.1:8096", SecretKey:make([]byte,32)}
	if _,err := loadVivoAPK(cfg,getenv); err != nil { t.Fatal(err) }
	for _, change := range []func(*config.Config){
		func(c *config.Config){c.Embedded=true},
		func(c *config.Config){c.SecretKey=nil},
		func(c *config.Config){c.Listen=":8096"},
		func(c *config.Config){c.DatabaseURL="postgresql://test@localhost/test"},
		func(c *config.Config){c.DatabaseURL="postgresql://test@localhost/test?search_path=vivoapk_catalog"},
		func(c *config.Config){c.DatabaseURL="postgresql://test@localhost/test?search_path=vivoapk_native,public"},
	} {
		bad := cfg
		change(&bad)
		if _,err := loadVivoAPK(bad,getenv); err == nil { t.Fatal("unsafe config accepted") }
	}
	delete(env,"MEGA_OTT_API_TOKEN")
	if _,err := loadVivoAPK(cfg,getenv); err == nil { t.Fatal("missing credential accepted") }
}

func TestVivoAPKChildEnvironmentAndCustomerRoutes(t *testing.T) {
	for _,name := range []string{"MEGA_OTT_API_TOKEN","MEGA_OTT_SECOND_TOKEN","VIVOAPK_ID_KEY_HEX"} {
		t.Setenv(name,"fixture-only")
	}
	forgetVivoAPKCredentials(os.Environ())
	for _,name := range []string{"MEGA_OTT_API_TOKEN","MEGA_OTT_SECOND_TOKEN","VIVOAPK_ID_KEY_HEX"} {
		if _,ok := os.LookupEnv(name); ok { t.Fatal("commercial credential inherited") }
	}
	handler := customerSurface(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.WriteHeader(http.StatusNoContent)}))
	for _,p := range []string{"/admin","/admin/api/settings","/ADMIN/API","/jellyfin/admin","/web/../admin","/api/v2/login","/share/a","/dlna/","/metrics","/activate","/Users/AuthenticateWithQuickConnect","/Jellyfin/QuickConnect/Initiate","/%61dmin/api/"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w,httptest.NewRequest(http.MethodGet,p,nil))
		if w.Code!=http.StatusNotFound { t.Fatalf("forbidden path reached handler: %s (%d)",p,w.Code) }
	}
	for _,p := range []string{"/System/Info/Public","/Users/AuthenticateByName","/jellyfin/Items","/socket","/Videos/id/master.m3u8","/web/index.html","/QuickConnect/Enabled","/healthz"} {
		w:=httptest.NewRecorder()
		handler.ServeHTTP(w,httptest.NewRequest(http.MethodGet,p,nil))
		if w.Code!=http.StatusNoContent {t.Fatalf("native path blocked: %s",p)}
	}
}

func TestVivoAPKNativeSchemaIsolation(t *testing.T) {
	ctx := t.Context()
	old := testdb.Empty(t)
	if err := verifyNativeSchema(ctx,old); err == nil {t.Fatal("public schema accepted")}
	for _,q := range []string{
		"CREATE SCHEMA vivoapk_native",
		"CREATE SCHEMA vivoapk_catalog",
		"CREATE TABLE public.vivoapk_guard (id integer primary key)",
		"INSERT INTO public.vivoapk_guard VALUES(42)",
		"CREATE TABLE vivoapk_catalog.vivoapk_guard (id integer primary key)",
		"INSERT INTO vivoapk_catalog.vivoapk_guard VALUES(43)",
	} { if _,err:=old.Exec(ctx,q);err!=nil {t.Fatal(err)} }
	address,err:=url.Parse(testdb.CopyURL(t,old))
	if err!=nil {t.Fatal(err)}
	q:=address.Query()
	q.Set("search_path",nativeSchema)
	address.RawQuery=q.Encode()
	logger:=slog.New(slog.NewTextHandler(io.Discard,nil))
	pool,err:=database.Connect(ctx,address.String(),logger)
	if err!=nil {t.Fatal(err)}
	defer pool.Close()
	if err:=verifyNativeSchema(ctx,pool);err!=nil {t.Fatal(err)}
	if err:=database.Migrate(ctx,pool,logger);err!=nil {t.Fatal(err)}
	if id,err:=database.ServerID(ctx,pool);err!=nil||len(id)!=32 {t.Fatalf("native identity missing: %v",err)}
	for schema,want:=range map[string]int{"public":42,"vivoapk_catalog":43} {
		var got int
		if err:=old.QueryRow(ctx,"SELECT id FROM "+schema+".vivoapk_guard").Scan(&got);err!=nil||got!=want {t.Fatal("legacy sentinel changed")}
		var count int
		if err:=old.QueryRow(ctx,"SELECT count(*) FROM pg_tables WHERE schemaname=$1",schema).Scan(&count);err!=nil||count!=1 {t.Fatalf("unexpected legacy tables in %s: %d",schema,count)}
	}
	if err:=verifyNativeSchema(ctx,pool);err!=nil {t.Fatal(err)}
	if err:=database.Migrate(ctx,pool,logger);err!=nil{t.Fatal(err)}
	// Six original migrations plus the two append-only migrations for
	// commercial snapshot maintenance and native personal-state projection.
	// Keep an exact expected version, not a lower bound or a skipped check.
	const expectedCommercialVersion = 8
	var commercial, first, last, malformed int
	err = pool.QueryRow(ctx, `SELECT count(*), coalesce(min(version),0), coalesce(max(version),0),
		count(*) FILTER (WHERE length(checksum) <> 64 OR translate(checksum, '0123456789abcdef', '') <> '')
		FROM vivoapk_schema_migrations`).Scan(&commercial,&first,&last,&malformed)
	if err!=nil || commercial!=expectedCommercialVersion || first!=1 || last!=expectedCommercialVersion || malformed!=0 {
		t.Fatalf("commercial migration ledger mismatch: count=%d first=%d last=%d malformed=%d err=%v",
			commercial,first,last,malformed,err)
	}
	// Migrate's second invocation above also validates every stored checksum.
	for _, relation := range []string{"vivoapk_personal_aliases","vivoapk_user_data"} {
		var exists bool
		if err:=pool.QueryRow(ctx,`SELECT EXISTS (SELECT 1 FROM pg_views
			WHERE schemaname=current_schema() AND viewname=$1)`,relation).Scan(&exists);err!=nil||!exists {
			t.Fatalf("commercial migration view %s missing: %v",relation,err)
		}
	}
}
