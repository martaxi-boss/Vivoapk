"""Measure the same synthetic long movie with a front and a tail MP4 index."""
from pathlib import Path
import subprocess as sp,os,json
assert os.environ.get('GITHUB_ACTIONS')=='true' and os.environ.get('RUNNER_ENVIRONMENT')=='github-hosted'
root=Path(os.environ['GITHUB_WORKSPACE'])/'source'
assert Path.cwd()==root/'third_party/polyfin-core' and os.environ['POLYFIN_TEST_DATABASE_URL'].startswith('postgresql://polyfin@127.0.0.1:')
assert sp.check_output(['git','rev-parse','HEAD:third_party/polyfin-core'],text=True).strip()=='242ac6e93cb01701c41d71f33e679ff5d7c37d16'
orig=(root/'.github/tests/vod_startup_regression_test.go').read_text()
source=orig.replace('TestVivoAPKStreamingStartupRegression','TestVivoSyntheticMovieLayout')
out=Path('internal/jellyfin/vivo_layout_diagnostic_test.go')
before='startupAuditFFmpeg(t,ffmpeg,append(args,file)...)'
assert source.count(before)==1
source=source.replace(before,'''if f.ext=="mp4" && os.Getenv("INDEX_LAYOUT")=="front" {args=append(args,"-movflags","+faststart")}
        '''+before)
mark='count.calls.Add(1)'
assert source.count(mark)==1
source=source.replace(mark,mark+'''
            if n:=count.calls.Load();n<=12 {
                var off int64
                if _,err:=fmt.Sscanf(r.Header.Get("Range"),"bytes=%d-",&off);err==nil {
                    t.Logf("RANGE %s %d offset=%d",filepath.Ext(path),n,off)
                } else { t.Logf("RANGE %s %d unparsed",filepath.Ext(path),n) }
            }''')
with out.open('x') as f:f.write(source)
try:
 for layout in ['tail','front']:
  p=sp.run(['go','test','-count=1','-mod=readonly','-v','-timeout=5m','-run','^TestVivoSyntheticMovieLayout$','./internal/jellyfin'],capture_output=True,text=True,env={**os.environ,'INDEX_LAYOUT':layout})
  n=0
  for line in (p.stdout+p.stderr).splitlines():
   if 'STREAMING_AUDIT_RESULT {' in line:
    data=json.loads(line.split('STREAMING_AUDIT_RESULT ',1)[1])
    safe={k:data[k] for k in ['kind','phase','direct','playback_info_ms','origin_bytes_before_info','origin_calls_before_info','video_first_byte_ms','seek_first_byte_ms','origin_peak_after_seek','video_exact','seek_exact']}
    print('MEASURE',layout,json.dumps(safe),flush=True)
    n+=1
   elif 'RANGE .' in line or 'STREAMING_AUDIT_FIXTURE kind=' in line or line.startswith(('--- FAIL','--- PASS','--- SKIP','ok ','FAIL','internal/jellyfin/')):print(layout,line[:150],flush=True)
  if p.returncode or n!=6:raise SystemExit('incomplete measurements')
finally:out.unlink()
