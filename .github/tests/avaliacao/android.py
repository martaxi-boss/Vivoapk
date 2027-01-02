from pathlib import Path
import os

assert os.environ['RUNNER_ENVIRONMENT'] == 'github-hosted'
mode = os.environ['MODE']
assert mode in ('auto-pending','auto-index','175k-pending','175k-index')
root = Path('.github/tests/stock')
stage = root / 'stage_test.go'
src = stage.read_text()
def once(s, key, value):
    assert s.count(key) == 1, key
    return s.replace(key, value)
if mode.endswith('-index'):
    line, = [l for l in src.splitlines() if 'generate_series(2,33)' in l]
    src = once(src, line, '')
src = once(src, 'Index int;Type,Codec,DeliveryMethod string', 'Index int;Type,Codec,DeliveryMethod,Language string')
label = 'for _,st:=range m.MediaStreams {'
src = once(src, label, label + '''
      if st.Index==25 || st.Index==26 {t.Logf("PROJECTED index=%d lang=%s method=%s",st.Index,st.Language,st.DeliveryMethod)}
      ''')
label = ' if originPeak.Load()!=1 {t.Errorf('
src = once(src, label, ''' var found,pending int
 if e:=s.pool.QueryRow(ctx,"SELECT COALESCE(sum(cardinality(located)),0)::int,COALESCE(sum(cardinality(awaiting)),0)::int FROM media_subtitle_index").Scan(&found,&pending);e!=nil{t.Fatal(e)}
 t.Logf("INDEX_END found=%d pending=%d",found,pending)
''' + label)
stage.write_text(src)
ui = root / 'ui.py'
src = ui.read_text()
src = once(src, 'if quality:\n track("mkv","off")', 'if quality:\n observe_mkv("initial")\n track("mkv","off")')
src = once(src, "if repeats>=3 and (label!='none' or code=='off'):break", "if repeats>=3 and (label!='none' or code=='off' or (code=='initial' and repeats>=6)):break")
ui.write_text(src)
