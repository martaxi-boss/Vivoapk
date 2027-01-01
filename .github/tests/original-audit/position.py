"""Measure /Sessions/Playing on the installed source in a disposable worktree only."""
from pathlib import Path
import os,subprocess
root=Path(os.environ['RUNNER_TEMP'])/'isolated'
assert os.environ.get('GITHUB_ACTIONS')=='true' and Path.cwd()==root/'third_party/polyfin-core'
target=Path('internal/jellyfin/userdata.go')
case=Path('internal/jellyfin/vivoapk_originals_audit_test.go')
code=r'''package jellyfin

import (
 "os"
 "testing"
 "slices"
 "net/http"
)

func TestVivoEphemeralReopen(t *testing.T) {
 tr:=newTracking(t)
 protected:=os.Getenv("EXPERIMENT")=="preserve"
 for kind,id:=range map[string]string{"movie":tr.movie,"episode":tr.episodes[0]} {
  var item BaseItemDto
  if code:=tr.get(t,"/Items/"+id,tr.token,&item);code!=http.StatusOK {t.Fatal("unavailable test item")}
  if item.RunTimeTicks==nil || *item.RunTimeTicks<=3000000000 {t.Logf("AUDIT kind=%s no known duration in fixture",kind);continue}
  length:=*item.RunTimeTicks
  initial:=length/2
  at:=func(pos int64)map[string]any{return map[string]any{"ItemId":id,"PositionTicks":pos}}
  start:=func(pos int64){tr.report(t,"/Sessions/Playing",at(pos))}
  progress:=func(pos int64){tr.report(t,"/Sessions/Playing/Progress",at(pos))}
  stop:=func(pos int64){tr.report(t,"/Sessions/Playing/Stopped",at(pos))}
  check:=func(stage string,want int64,finished bool){
   data:=tr.userData(t,id)
   row:=slices.Contains(tr.list(t,"/UserItems/Resume?mediaTypes=Video"),id)
   t.Logf("AUDIT mode=%s kind=%s stage=%s seconds=%.2f inResume=%t completed=%t",os.Getenv("EXPERIMENT"),kind,stage,float64(data.PlaybackPositionTicks)/10000000,row,data.Played)
   if data.PlaybackPositionTicks!=want || row!=(want>0) || finished!=data.Played { t.Fatalf("unexpected state in %s",stage) }
  }
  start(0);stop(23000000);check("brief-first-play",0,false)
  start(0);progress(initial);stop(initial);check("half",initial,false)
  start(0);progress(0);stop(23000000)
  var expected int64
  if protected {expected=initial}
  check("reopen-and-stop-at-2.3",expected,false)
  start(0);progress(length/4);stop(length/4);check("new-position",length/4,false)
  start(length/4);stop(length*95/100);check("near-end",0,true)
 }
 tr.user2(t)
}
'''
with case.open('x') as out:out.write(code)
# Keep all source edits in the runner's detached scratch copy. Only a
# temporary experiment, not an update to the user's application or server.
def run(which):
 print('CHECK',which,flush=True)
 tests='^TestVivoEphemeralReopen$'
 if which=='preserve':
  tests='^(TestVivoEphemeralReopen|TestPlaybackReportsMoveTheResumePoint|TestPlayedAndResumePercentsMoveTheThresholds|TestNextUpFollowsTheFurthestPlayedEpisode|TestPlaybackReportsAreRecordedWhenTheAppHangsUp)$'
 r=subprocess.run(['go','test','-count=1','-mod=readonly','-timeout=4m','-v','-run',tests,'./internal/jellyfin'],env={**os.environ,'EXPERIMENT':which},capture_output=True,text=True)
 for line in (r.stdout+r.stderr).splitlines():
  if 'AUDIT ' in line or line.startswith(('--- PASS','--- FAIL','--- SKIP','ok ','FAIL','internal/jellyfin/vivoapk_originals_audit_test.go:')):print(line[:190],flush=True)
 if r.returncode or 'kind=movie stage=near-end' not in r.stdout:raise SystemExit('integration check did not complete')
run('installed')
src=target.read_text()
needle='\t\tcase positionKnown:\n\t\t\td.Reached(d.ReachCredits(state.Position, runtime, credits, thresholds), now)'
assert src.count(needle)==1
# Do not change the stored value on very early samples of an existing
# video. New titles, deliberate removal, actual progress and completion
# continue using the existing handlers.
candidate="""\t\tcase positionKnown && d.Position > 0 && (item.Kind == library.KindMovie || item.Kind == library.KindEpisode):
\t\t\tknown := runtime
\t\t\tif known <= 0 { known = d.Runtime }
\t\t\tif state.Position <= 0 || (known > 0 && float64(state.Position) / float64(known) * 100 < float64(thresholds.Resume)) {
\t\t\t\treturn
\t\t\t}
\t\t\td.Reached(d.ReachCredits(state.Position, runtime, credits, thresholds), now)
"""
target.write_text(src.replace(needle,candidate+needle))
run('preserve')
print('SUMMARY isolated check completed')
