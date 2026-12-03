package megaott

import (
 "testing"
 "time"

 "github.com/moodiness/polyfin/internal/testdb/migrated"
)

func TestVivoAPKRetrySurvivesRestart(t *testing.T){
 ctx:=t.Context()
 pool:=migrated.New(t)
 r,e:=NewResolver(megaAPIBase,"fixture",false,"","","");if e!=nil{t.Fatal(e)}
 if e=r.BindRetryState(ctx,pool);e!=nil{t.Fatal(e)}
 now:=time.Now()
 r.meta.backoff(now,"3600")
 r2,e:=NewResolver(megaAPIBase,"fixture",false,"","","");if e!=nil{t.Fatal(e)}
 if e=r2.BindRetryState(ctx,pool);e!=nil{t.Fatal(e)}
 if r2.meta.requestDue(now.Add(59*time.Minute)){t.Fatal("restart bypassed Retry-After")}
 if !r2.meta.requestDue(now.Add(61*time.Minute)){t.Fatal("retry never allowed")}
}
