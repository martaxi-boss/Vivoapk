from pathlib import Path
import subprocess as sp,os,json
assert os.environ.get('GITHUB_ACTIONS')=='true' and os.environ.get('RUNNER_ENVIRONMENT')=='github-hosted'
root=Path(os.environ['GITHUB_WORKSPACE'])
assert Path.cwd()==root/'third_party/polyfin-core' and os.environ['POLYFIN_TEST_DATABASE_URL'].startswith('postgresql://polyfin:polyfin@127.0.0.1:')
orig=(root/'.github/tests/vod_startup_regression_test.go').read_text()
source=orig.replace('TestVivoAPKStreamingStartupRegression','TestVivoSyntheticMovieLayout')
out=Path('internal/jellyfin/vivo_layout_diagnostic_test.go')
before='startupAuditFFmpeg(t,ffmpeg,append(args,file)...)'
assert source.count(before)==1
source=source.replace(before,'''if f.ext=="mp4" && os.Getenv("INDEX_LAYOUT")=="front" {args=append(args,"-movflags","+faststart")}
        '''+before)
source=source.replace('"sync/atomic"','"sync/atomic"; "sync"; "sort"')
source=source.replace('type startupAuditCounters struct {','''type startupAuditCounters struct {
    mu sync.Mutex
    requests []string
    ranges [][2]int64''')
source=source.replace('count.calls.Add(1)','count.calls.Add(1);count.mu.Lock();count.requests=append(count.requests,r.Header.Get("Range"));count.mu.Unlock()')
source=source.replace('n,e:=r.file.Read(p);','''start,err:=r.file.Seek(0,io.SeekCurrent);if err!=nil{return 0,err}
    n,e:=r.file.Read(p)
    if n>0 {r.count.mu.Lock();r.count.ranges=append(r.count.ranges,[2]int64{start,start+int64(n)});r.count.mu.Unlock()}
    ''')
source=source.replace('beforeCalls,beforeBytes,beforeMulti:=','''count.mu.Lock(); count.ranges=nil; count.requests=nil; count.mu.Unlock()
                beforeCalls,beforeBytes,beforeMulti:=''')
source=source.replace('data:=map[string]any{"kind":tc.kind','''count.mu.Lock()
                t.Logf("REQUESTS kind=%s phase=%s parts=%q",tc.kind,phase,count.requests)
                reads:=append([][2]int64(nil),count.ranges...)
                count.mu.Unlock()
                sort.Slice(reads,func(i,j int)bool{return reads[i][0]<reads[j][0]})
                var end,unique,all int64
                for _,b:=range reads{all+=b[1]-b[0];unique+=max(int64(0),b[1]-max(end,b[0]));end=max(end,b[1])}
                t.Logf("COVERAGE kind=%s phase=%s read=%d unique=%d overlap=%d",tc.kind,phase,all,unique,all-unique)
                data:=map[string]any{"kind":tc.kind''')
assert source.count("COVERAGE kind=")==1
with out.open('x') as f:f.write(source)
try:
 for layout in ['tail','front']:
  p=sp.run(['go','test','-count=1','-mod=readonly','-v','-timeout=7m','-run','^TestVivoSyntheticMovieLayout$','./internal/jellyfin'],capture_output=True,text=True,env={**os.environ,'INDEX_LAYOUT':layout})
  n=0
  for line in (p.stdout+p.stderr).splitlines():
   if 'STREAMING_AUDIT_RESULT {' in line:
    data=json.loads(line.split('STREAMING_AUDIT_RESULT ',1)[1])
    safe={k:data[k] for k in ['kind','phase','direct','playback_info_ms','origin_bytes_before_info','origin_calls_before_info','video_first_byte_ms','seek_first_byte_ms','origin_peak_after_seek','video_exact','seek_exact']}
    print('MEASURE',layout,json.dumps(safe),flush=True)
    n+=1
   elif 'REQUESTS kind=' in line:print(layout,line[:950],flush=True)
   elif 'COVERAGE kind=' in line or line.startswith(('--- FAIL','--- PASS','--- SKIP','ok ','FAIL','internal/jellyfin/')):print(layout,line[:150],flush=True)
  if p.returncode or n!=6:raise SystemExit('incomplete measurements')
finally:out.unlink()
