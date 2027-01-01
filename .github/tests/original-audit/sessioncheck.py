"""Integration observations using each pinned server's synthetic catalogue and test database."""
import subprocess as sp,os
from pathlib import Path
assert os.environ.get('GITHUB_ACTIONS')=='true'
assert os.environ['POLYFIN_TEST_DATABASE_URL'].startswith('postgresql://polyfin@127.0.0.1:')
assert Path.cwd().is_relative_to(Path(os.environ['GITHUB_WORKSPACE']))
go=Path('internal/jellyfin/vivo_temporal_comparison_test.go')
code=r'''package jellyfin
import ("testing";"slices")
func TestVivoTemporalComparison(t *testing.T) {
 for _,mode:=range []string{"restart","out-of-order","empty-stop","last-seconds","rewind"} {
  t.Run(mode,func(t *testing.T){
   tr:=newTracking(t)
   for _,kind:=range []string{"movie","episode"} {
    id:=tr.movie
    if kind=="episode" {id=tr.episodes[0]}
    report:=func(path string, millis int64) {
     body:=map[string]any{"ItemId":id}
     if millis>=0 {body["PositionTicks"]=millis*10_000}
     tr.report(t,"/Sessions/Playing"+path,body)
    }
    report("",0); report("/Progress",1200000);report("/Stopped",1200000)
    if tr.userData(t,id).PlaybackPositionTicks!=12000000000 {t.Fatal("baseline not established")}
    switch mode {
    case "restart": report("",0);report("/Progress",0);report("/Stopped",2300)
    case "out-of-order": report("/Progress",600000)
    case "empty-stop": report("/Stopped",-1)
    case "last-seconds": report("",1200000);report("/Progress",1300000);report("/Stopped",-1)
    case "rewind": report("",1200000);report("/Progress",600000);report("/Stopped",600000)
    }
    data:=tr.userData(t,id)
    row:=slices.Contains(tr.list(t,"/UserItems/Resume?mediaTypes=Video"),id)
    t.Logf("FLOW %s %s before=1200 seconds=%.1f row=%t complete=%t",kind,mode,float64(data.PlaybackPositionTicks)/1e7,row,data.Played)
   }
  })
 }
}
'''
with go.open('x') as out:out.write(code)
try:
 args=['go','test','-count=1','-mod=readonly','-timeout=5m','-v','-run','^(TestVivoTemporalComparison|TestEarlyReportsKeepAnExistingResumePoint|TestPlaybackReportsMoveTheResumePoint)$','./internal/jellyfin']
 r=sp.run(args,capture_output=True,text=True)
 for line in (r.stdout+r.stderr).splitlines():
  if 'FLOW ' in line or line.startswith(('--- PASS','--- FAIL','--- SKIP','ok ','FAIL','internal/jellyfin/')) or 'baseline not established' in line:print(line[:190],flush=True)
 if r.returncode or r.stdout.count('FLOW ')!=10:raise SystemExit('not all scenarios ran')
finally:go.unlink()
