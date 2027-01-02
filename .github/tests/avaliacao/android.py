from pathlib import Path
import os

assert os.environ['RUNNER_ENVIRONMENT'] == 'github-hosted'
mode = os.environ['MODE']
assert mode in ('auto-pending','auto-index','4m-pending','175k-index')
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
label = 'if androidUI && uiActive.Load() && strings.HasPrefix(r.URL.Path, "/__test_layout/") {'
src = once(src,label,'''if androidUI && uiActive.Load() && strings.HasPrefix(r.URL.Path, "/__test_order/input/") {
             bits:= strings.TrimPrefix(r.URL.Path, "/__test_order/input/")
             if len(bits)<85 && strings.Trim(bits,"0123456789-")=="" { t.Log("PLAYER_ORDER="+bits) }
             w.WriteHeader(http.StatusNoContent)
             return
         }
         '''+label)
stage.write_text(src)
ui = root / 'ui.py'
src = ui.read_text()
src = once(src, 'if quality:\n track("mkv","off")', 'if quality:\n observe_mkv("initial")\n track("mkv","off")')
src = once(src, "if repeats>=3 and (label!='none' or code=='off'):break", "if repeats>=3 and (label!='none' or code=='off' or (code=='initial' and repeats>=6)):break")
ui.write_text(src)

# Trial in a disposable worktree only, outside the installed source.
path = Path(os.environ['RUNNER_TEMP']) / 'candidate/third_party/polyfin-core/internal/server/vivoapk-channels-web.js'
text = path.read_text()
helper = '''  // A fresh device may have received physical MKV indices in the item
  // details before its first PlaybackInfo. Android 2.7.3's PlayOptions
  // takes precedence over the new source default. Translate that one
  // index into the order used by projectAndroidMKV, once, at handoff.
  function androidMKVStart(options,item) {
    var host=window.NativeShell && window.NativeShell.AppHost
    // Jellyfin Web sends a decimal string from the picker. PlayOptions
    // also accepts the numeric form. Keep disabled or missing values.
    var index=options.subtitleStreamIndex
    if (typeof index==='string' && /^[1-9][0-9]*$/.test(index)) index=Number(index)
    if (!host || typeof host.appVersion!=='function' || host.appVersion()!=='2.7.3' ||
        typeof host.appName!=='function' || host.appName()!=='Jellyfin for Android' ||
        options.playFromDownloads || options.items.length!==1 ||
        !Number.isInteger(index) || index<2 || !options.mediaSourceId ||
        !Array.isArray(item.MediaSources)) return
    var sources=item.MediaSources.filter(function (s) { return s && s.Id===options.mediaSourceId })
    if (sources.length!==1 || sources[0].Container!=='mkv') return
    var list=sources[0].MediaStreams
    if (!Array.isArray(list) || list.length<4 || index>=list.length-1) return
    for (var i=0;i<list.length;i++) {
      var stream=list[i]
      if (!stream || stream.Index!==i || stream.IsExternal) return
      if (i===0) {
        if (stream.Type!=='Video' || stream.Codec!=='h264') return
      } else if (i===1) {
        if (stream.Type!=='Audio' || stream.Codec!=='eac3') return
      } else if (i===list.length-1) {
        if (stream.Type!=='Video' || stream.Codec!=='png' || stream.CodecTag!=='MPNG') return
      } else if (stream.Type!=='Subtitle' || stream.Codec!=='subrip') return
    }
    return Object.assign({},options,{subtitleStreamIndex:index+1})
  }
'''
probe = '''
// In the synthetic test, report only booleans and numeric track positions.
function report(tag, data) {
  try {
    var numbers=data.map(function(x){return typeof x==='number' && isFinite(x) ? x : (x?1:0)})
    fetch('/__test_order/'+tag+'/'+numbers.join('-'), {method:'POST',keepalive:true})
  } catch (ignore) {}
}
var host=window.NativeShell && window.NativeShell.AppHost
var sources=item.MediaSources||[],first=sources[0]||{},raw=first.MediaStreams||[]
report('input',[host&&host.appName()==='Jellyfin for Android',host&&host.appVersion()==='2.7.3',options.items.length,sources.length,
  first.Id===options.mediaSourceId,first.Container==='mkv',raw.length,(item.MediaStreams||[]).length,Number(options.subtitleStreamIndex),typeof options.subtitleStreamIndex==='string',
  (raw[raw.length-1]||{}).CodecTag==='MPNG',(raw[raw.length-1]||{}).Codec==='png',(raw[25]||{}).Language==='por',(raw[2]||{}).Codec==='subrip'])
'''
key = '  var nativePlay=null'
text = once(text, key, helper+key)
key = '          limit=androidVideoRate(settings,item,Number(options.startPositionTicks)>0)'
text = once(text, key, key + '''
          try {''' + probe + '''} catch (ignore) {}
          var start=androidMKVStart(options,item)
          if (start) arguments[0]=start''')
path.write_text(text)
