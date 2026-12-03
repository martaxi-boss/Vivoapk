package iptv

import (
 "os"
 "testing"
 "time"

 "github.com/moodiness/polyfin/internal/addons"
)

// Same list cardinality as the last measured bridge catalog. Synthetic
// entries and an actual disposable PostgreSQL, never provider content.
func TestVivoAPKRealScaleCatalog(t *testing.T){
 if os.Getenv("VIVOAPK_SCALE_TEST")!="1"{t.Skip("explicit scale gate")}
 e:=newEnv(t)
 ctx:=t.Context()
 data:=newSynthetic(7611,58).withVOD(163466,65713)
 server:=newSyntheticServer(data,nil);server.Start();t.Cleanup(server.Close)
 start:=time.Now()
 a,err:=e.service.Add(ctx,addons.Shared(),NewSource{Name:"Fixture scale",Account:Account{Kind:addons.KindXtream,Server:server.URL,Username:"user",Password:"secret"},Options:&OptionsPatch{LiveTv:new(true),Movies:new(true),Series:new(true)}},false)
 if err!=nil{t.Fatal(err)}
 var movies,series,live int
 if err=e.service.db.QueryRow(ctx,"SELECT count(*) FILTER(WHERE type='movie'),count(*) FILTER(WHERE type='series') FROM iptv_titles WHERE addon_id=$1",a.ID).Scan(&movies,&series);err!=nil{t.Fatal(err)}
 if err=e.service.db.QueryRow(ctx,"SELECT count(*) FROM iptv_entries WHERE addon_id=$1",a.ID).Scan(&live);err!=nil{t.Fatal(err)}
 if movies!=163466||series!=65713||live!=len(data.streams){t.Fatalf("catalog count mismatch: %d %d %d",movies,series,live)}
 var bytes int64
 if err=e.service.db.QueryRow(ctx,"SELECT pg_database_size(current_database())").Scan(&bytes);err!=nil{t.Fatal(err)}
 t.Logf("SCALE_CATALOG movies=%d series=%d live_entries=%d database_bytes=%d elapsed=%s",movies,series,live,bytes,time.Since(start))
}
