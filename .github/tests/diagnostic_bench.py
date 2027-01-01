from pathlib import Path
import subprocess
root=Path.cwd()
assert root.name=='polyfin-core'
def new(p,s):
 with Path(p).open('x') as f:f.write(s)
old=subprocess.check_output(['git','show','7676d82361a947c5fa9cfbc345d517025199b1bc:third_party/polyfin-core/internal/iptv/vodserve.go'],text=True)
i=old.index('func (s *Service) readCatalogue(')
j=old.index('// title finds a title',i)
old=old[i:j].replace('readCatalogue(','previousPage(')
h="""package iptv
import("cmp";"context";"fmt";"slices";"strconv";"strings";"testing";"time"
"github.com/moodiness/polyfin/internal/accounts"
"github.com/moodiness/polyfin/internal/stremio")
"""
bench=r'''
func TestVivoCompareScale(t *testing.T) {
 ctx:=t.Context()
 e,data,a,user,_,start:=newPrivateCatalogueFixture(t,285048,114034,41732,58)
 s:=e.service
 if err:=s.RefreshPending(ctx);err!=nil{t.Fatal(err)}
 var movies,series,live int
 if err:=s.db.QueryRow(ctx,"SELECT count(*) FILTER(WHERE type='movie'),count(*) FILTER(WHERE type='series') FROM vivoapk_iptv_titles WHERE addon_id=$1",a.ID).Scan(&movies,&series);err!=nil{t.Fatal(err)}
 if err:=s.db.QueryRow(ctx,"SELECT count(*) FROM vivoapk_iptv_entries WHERE addon_id=$1 AND kind='live'",a.ID).Scan(&live);err!=nil{t.Fatal(err)}
 t.Logf("SIZE movies=%d series=%d live=%d import=%s",movies,series,live,time.Since(start))
 if movies!=285048||series!=114034||live!=41732{t.Fatal("scale mismatch")}
 limit,err:=s.Connections(ctx,a.ID)
 if err!=nil||limit.Connections!=1||limit.Subscription!=user.ID{t.Fatal("quota")}
 for _,typ:=range []string{"movie","series"} {
  for _,tc:=range []struct{name,q string;offset int}{{"page","",72},{"rare","needle",0},{"matches","cohort",72},{"empty","needle",72}} {
   var measures [2][]int64
   var want []string
   total:=-1
   for iteration:=0;iteration<21;iteration++ {
    for ab:=0;ab<2;ab++ {
     side:=(iteration+ab)%2
     query:=s.previousPage
     if side==1{query=s.readCatalogue}
     var got []string
     st:=time.Now()
     n,err:=query(ctx,a.ID,typ,typeCatalogID(typ),"",tc.q,tc.offset,36,true,false,nil,func(k string,m stremio.Meta)error{got=append(got,k+"|"+m.ID+"|"+m.Name);return nil})
     us:=time.Since(st).Microseconds()
     if err!=nil{t.Fatal(err)}
     if total<0{total=n;want=got}
     if n!=total||!slices.Equal(got,want){t.Fatalf("different results %s %s n=%d/%d returned=%d/%d",typ,tc.name,n,total,len(got),len(want))}
     if (tc.q=="needle"&&n!=1)||(tc.q=="cohort"&&n<108)||(tc.name=="page"&&len(got)!=36)||(tc.name=="empty"&&len(got)!=0){t.Fatalf("unexpected population %s %d",tc.name,n)}
     if iteration>0{measures[side]=append(measures[side],us)}
    }
   }
   for side,m:=range measures{slices.Sort(m);t.Logf("PAGE type=%s case=%s side=%d total=%d rows=%d samples=%d median_us=%d p95_us=%d",typ,tc.name,side,total,len(want),len(m),(m[9]+m[10])/2,m[18])}
  }
 }
 var durations []int64
 for i:=range 20{
  id:=titleID(a.ID,typeSeries,fmt.Sprint(data.series[i].ID))
  st:=time.Now()
  meta,err:=s.Meta(Opening(ctx),a.ID,id)
  durations=append(durations,time.Since(st).Microseconds())
  if err!=nil||len(meta.Videos)==0{t.Fatal("missing episodes",err)}
  again,err:=s.Meta(ctx,a.ID,id)
  if err!=nil||len(again.Videos)!=len(meta.Videos){t.Fatal("cached episodes missing",err)}
  for j,v:=range meta.Videos{if v.ID!=again.Videos[j].ID{t.Fatal("episode identity changed")}}
 }
 slices.Sort(durations)
 t.Logf("SERIES first_open=20 cached_ids=verified median_us=%d p95_us=%d",(durations[9]+durations[10])/2,durations[18])
}
'''
new('internal/iptv/vivo_comparison_test.go',h+old+bench)
file=Path('internal/iptv/vivoapk_scale_test.go')
s=file.read_text()
marker='data.movies[len(data.movies)-1].Name'
assert s.count(marker)==1
file.write_text(s.replace(marker,'''if movieCount==285048&&seriesCount==114034{
 for i:=0;i<len(data.movies)-1;i+=10 {data.movies[i].Name="Cohort "+data.movies[i].Name}
 for i:=0;i<len(data.series)-1;i+=10 {data.series[i].Name="Cohort "+data.series[i].Name}
}
'''+marker))
