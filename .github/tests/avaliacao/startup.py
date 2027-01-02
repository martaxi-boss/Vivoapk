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
# The installed source stays untouched. The comparison uses a compiler overlay.
import tempfile
with out.open('x') as f:f.write(source)
hashfile = Path('internal/playback/videohash.go').resolve()
original = hashfile.read_text()
needle = 'if _, failed := s.unhashed.Get(version.ID); !failed && version.Torrent == nil {'
assert original.count(needle) == 1
trial = original.replace(needle, 'if commercialSource(version) { return hints }\n\t'+needle)
tmp = tempfile.TemporaryDirectory(dir=os.environ['RUNNER_TEMP'])
alternate = Path(tmp.name)/'videohash.go'
alternate.write_text(trial)
overlay = Path(tmp.name)/'variant.json'
overlay.write_text(json.dumps({'Replace': {str(hashfile): str(alternate)}}))
overlay_arg = '-overlay=' + str(overlay)
sp.run(['git','grep','-nE', r'SubtitleHints|\.SubtitlesFor\(', '--', 'internal/**/*.go', ':!*_test.go'],check=True)
sp.run(['go','test','-count=1','-mod=readonly',overlay_arg,'-run','^Test(SubtitleHints|TheVideoHash|AndroidMKVOrder|AndroidCoveredMP4PlaybackInfo|SubscriptionConnections)','./internal/playback','./internal/jellyfin'],check=True)
summary = []
try:
 for label,layout in [('standard','tail'), ('cached','tail'), ('cached','front'), ('standard','front'), ('cached','tail'), ('standard','tail')]:
  args = [overlay_arg] if label == 'cached' else []
  print('SERIES',label,layout,flush=True)
  p=sp.run(['go','test','-count=1','-mod=readonly',*args,'-v','-timeout=7m','-run','^TestVivoSyntheticMovieLayout$','./internal/jellyfin'],capture_output=True,text=True,env={**os.environ,'INDEX_LAYOUT':layout})
  n=0
  for line in (p.stdout+p.stderr).splitlines():
   if 'STREAMING_AUDIT_RESULT {' in line:
    data=json.loads(line.split('STREAMING_AUDIT_RESULT ',1)[1])
    safe={k:data[k] for k in ['kind','phase','direct','playback_info_ms','origin_bytes_before_info','origin_calls_before_info','video_first_byte_ms','seek_first_byte_ms','origin_peak_after_seek','video_exact','seek_exact']}
    print('MEASURE',layout,json.dumps(safe),flush=True)
    assert safe['direct'] and safe['video_exact'] and safe['seek_exact'] and safe['origin_peak_after_seek']==1
    summary.append([label,layout,safe['kind'],safe['phase'],safe['playback_info_ms'],safe['origin_calls_before_info'],safe['origin_bytes_before_info']])
    n+=1
   elif 'REQUESTS kind=' in line:print(layout,line[:950],flush=True)
   elif 'COVERAGE kind=' in line or line.startswith(('--- FAIL','--- PASS','--- SKIP','ok ','FAIL','internal/jellyfin/')):print(layout,line[:150],flush=True)
  if p.returncode or n!=6:raise SystemExit('incomplete measurements')
finally:
 out.unlink()
 tmp.cleanup()
assert hashfile.read_text()==original and len(summary)==36
with open(os.environ['GITHUB_STEP_SUMMARY'],'a') as report:
 print('| Variante | Índice | Vídeo | Passagem | ms | Pedidos | Bytes |\n|---|---|---|---|---:|---:|---:|',file=report)
 for row in summary:
  print('| '+' | '.join(map(str,row))+' |',file=report)
