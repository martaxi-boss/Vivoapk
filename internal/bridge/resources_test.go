package bridge
import (
 "net/http"
 "strings"
 "testing"
)
func TestAdaptiveSharedResourceBudget(t *testing.T){
 f:=setup(t)
 if e:=f.b.ConfigureMemoryShare(0.125);e!=nil{t.Fatal(e)}
 p:=f.b.budget
 if p.limit!=fullCacheBudget/8{t.Fatal("wrong budget share")}
 if !p.reserve(p.limit-1)||p.reserve(2){t.Fatal("shared bound not respected")}
 p.release(p.limit-1)
 if p.used!=0{t.Fatal("reservation leak")}
 a:=signIn(t,f,"alice","d1")
 if w:=call(f.b,"GET","/Items?IncludeItemTypes=Movie&Limit=1","","",a.AccessToken);w.Code!=200{t.Fatalf("catalog: %d",w.Code)}
 if p.used<=0{t.Fatal("catalog not charged")}
 if w:=call(f.b,"POST","/Sessions/Logout","","",a.AccessToken);w.Code!=204{t.Fatal("logout")}
 if p.used!=0{t.Fatalf("catalog reservation leak: %d",p.used)}
}
func TestRemuxAdmissionByMemoryNotTwoJobs(t *testing.T){
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){w.WriteHeader(404)})
 p:=f.b.budget
 // Four independent authorized users; exactly three rings fit.
 p.limit=3*remuxBudget
 var grants []*playGrant
 for i,name:=range []string{"alice","bob","carol","dave"}{
  a:=signIn(t,f,name,"device-"+name);s:=fixtureSession(t,f.b,a)
  u,e:=f.b.provider.mediaURL(s.account,"TvChannel","1","ts");if e!=nil{t.Fatal(e)}
  g,e:=f.b.media.issue(s,strings.Repeat("1",32),"ts",u,f.b.now(),playMeta{kind:"TvChannel",remux:&remuxPlan{}})
  if i<3{if e!=nil{t.Fatalf("ring %d: %v",i,e)};grants=append(grants,g)}else if e!=ErrLimit{t.Fatal("shared memory overcommit")}
 }
 f.b.media.mu.Lock()
 for _,g:=range grants{f.b.media.remove(g)}
 f.b.media.mu.Unlock()
 if p.used!=0{t.Fatalf("remux reservation leak: %d",p.used)}
}
