"""Measure the Jellyfin toolbar and Back after starting and resuming.
Only the disposable test driver is instrumented, no production data or secrets.
"""
import hashlib
from pathlib import Path
import sys
import shutil
import measure

PROBES = r'''
def press_arrow():
 # UIAutomator dumps wait for idleness, often past the player's hide delay.
 # The existing self-targeted helper can tap a visible control immediately.
 x1,y1,x2,y2=VIDEO_BOUNDS
 raw=adb('shell','am','instrument','-w','-r','-e','select','arrow','-e','x',(x1+x2)//2,
   '-e','y',int(y1+(y2-y1)*.62),'org.example.vivoapkscreenproof/.ScreenAction',timeout=24,check=False)
 m=re.search(rb'INSTRUMENTATION_RESULT: result=([a-z0-9-]+)',raw)
 result=m[1].decode() if m else 'missing'
 print('EXIT_TOOLBAR_TAP',result,flush=True)
 assert re.fullmatch(r'nav-(node|toolbar|controls)-[0-9]+-[0-9]+',result),result

def fitted_frame(im):
 r=film_rect(im)
 if not r or im.height>=im.width:return False
 scale=min(im.width/480,im.height/270)
 x,y=(im.width-480*scale)/2,(im.height-270*scale)/2
 return all(abs(v-e)<32 for v,e in zip(r,(x,y,im.width-x,im.height-y)))

def check_video(route):
 global VIDEO_BOUNDS,PLAYER_BOUNDS
 node=find(byid('player_view'),25,'official ExoPlayer')
 PLAYER_BOUNDS=bbox(node)
 start=time.monotonic()
 good=0
 while time.monotonic()-start<27:
  im=screenshot()
  good=good+1 if fitted_frame(im) else 0
  if good==3:
   VIDEO_BOUNDS=film_rect(im)
   print('ROUTE_PICTURE',route,im.size,VIDEO_BOUNDS,'fitted=3',flush=True)
   return
  time.sleep(.3)
 raise AssertionError('missing three fitted frames for '+route)

def single_exit(route,button,to):
 global exit_control,initial,final
 check_video(route)
 if initial!=final:
  # On a fresh play and each resume, change the gravity vector, never
  # force orientation. Test both sides without restarting the application.
  if route!='START':initial,final=final,initial
  verify_sensor(initial)
  assert rotation()==initial,'unexpected player orientation before turning'
  tilt(initial,final)
  check_video(route+'_AFTER_TURN')
  assert rotation()==final,'player did not follow the half turn'
  print('ROUTE_HALF_TURN',route,initial,final,flush=True)
 verify_sensor(final)
 before=rotation()
 assert before in (90,270)
 exit_control=button
 print('ROUTE_BEFORE',route,'exit='+button,'angle='+str(before),flush=True)
 watch_back(route)
 end=rotation()
 assert end==before and end in (90,270)
 deadline=time.monotonic()+15
 while time.monotonic()<deadline:
  ns=tree()
  if dismiss_immersive_notice(ns):continue
  if 'jellyfin' not in screen_package(ns) or choose(ns,byid('player_view')) is not None:continue
  detail=choose(ns,square(is_play)) is not None
  library=choose(ns,square(lambda s:'continuar a ver' in s)) is not None
  if detail or library:break
  time.sleep(.3)
 else:raise AssertionError('no menu after the first exit '+str(sig(ns)))
 back='details' if detail else 'library'
 frames=[screenshot() for _ in range(3)]
 assert all(im.width>im.height and not film_rect(im) for im in frames)
 print('ROUTE_RETURN',route,'target='+back,'angle='+str(end),flush=True)
 assert back==to,(back,to)
 if library and not detail:
  selected=any('continuar a ver' in norm(label(n)) and
    (n.get('checked')=='true' or n.get('selected')=='true' or '1–' in label(n)) for n in ns)
  print('ROUTE_FILTER',route,'resume_selected='+str(selected),flush=True)
 if detail:
  exit_control='system'
  watch_back('LIBRARY_'+route)
  find(square(lambda s:'continuar a ver' in s),14,'library after details')
  confirm_landscape('LIBRARY_'+route)

def resume_item():
 # A tap on the real library filter and its card. Never seed a position.
 click(square(lambda s:s=='continuar a ver'),15,'Continuar a ver')
 deadline=time.monotonic()+14
 while time.monotonic()<deadline:
  if any(e==b'resume-card' for e,t in web_lifecycle()):break
  time.sleep(.3)
 else:raise AssertionError('no saved card with progress')
 target=find(square(lambda s:s.startswith(num+' ')),14,'saved title')
 print('ROUTE_RESUME_FROM_LIBRARY saved_card=true',flush=True)
 tap(target)

assert secure_native and scenario in ('native-mkv','native-mp4')
assert variant in ('original','sensor')
assert initial==final or (variant=='sensor' and {initial,final}=={90,270})
hosted_menu()
auth()
confirm_landscape('HOME')
setup_turn()
print('LOGIN_STOCK_OK',flush=True)
mkv=scenario=='native-mkv'
num='03' if mkv else '01'
tag='mkv' if mkv else 'ordered'
open_library(False)
keys=('window_animation_scale','transition_animation_scale','animator_duration_scale')
original=[sh('settings','get','global',k).decode().strip() for k in keys]
try:
 for key in keys:sh('settings','put','global',key,'1')
 assert all(float(sh('settings','get','global',k))==1 for k in keys)
 print('ROUTE_NEW_FROM_LIBRARY',tag,'animations=1x',flush=True)
 open_item(tag)
 time.sleep(3)
 mode=os.environ['TEST_CAPTIONS']
 assert mode in ('portuguese','native-default')
 if mode=='portuguese':
  track(tag,'pt')
  if mkv:assert observe_mkv('pt'),'missing Portuguese text on the decoded MKV'
  else:verify_visible('pt')
  print('ROUTE_PT_VISIBLE',tag,flush=True)
 else:
  # Independent rotation control with Jellyfin's default selection.
  # Allow the player to reach an actual resumable position with no seek.
  time.sleep(8)
  print('ROUTE_CAPTIONS_UNTOUCHED',flush=True)
 single_exit('START','arrow','details')
 resume_item()
 single_exit('RESUME','arrow','library')
 resume_item()
 single_exit('RESUME_CONTROL','system','library')
 exit_control='system'
 watch_back('HOME_FINAL')
 confirm_landscape('HOME_FINAL')
 find(square(lambda s:s.startswith(('my media','o meu conteudo','a minha biblioteca'))),15,'home')
 raw=adb('shell',"logcat -d -b main -s WebView:I | grep -F 'RESUME_AGE '",check=False)
 ages=[int(a) for a in re.findall(rb'RESUME_AGE (-?[0-9]+)',raw)]
 print('PROBE_AGE_ON_RESUME_MS',ages,flush=True)
 # The system can pass through portrait even when the final menu is correct.
 assert len(back_results)==5
 for result in back_results:
  stage=result['stage']
  assert result['readings']>=2 and result['page'][-1][0]=='pageat'+str(result['start']),('incorrect final menu',stage)
  assert result['end']==result['start']
  if stage in ('LIBRARY_START','HOME_FINAL'):
   assert not result['events'],('movement between menus',stage)
  elif result['events']:
   print('::warning::Temporary Android window movement on '+stage,flush=True)
  print('ROUTE_MENU_OK',stage,'end='+str(result['end']),flush=True)
 print('ROUTES_COMPLETE',scenario,turn_case,variant,flush=True)
finally:
 for key,val in zip(keys,original):sh('settings','put','global',key,val)
'''

def change(s, before, after):
    assert s.count(before)==1, before
    return s.replace(before,after)

def generate(root, dest):
    measure.build(root,dest)
    # Stage a fresh local CA only on the exact CI emulator and SDK selected
    # by the test. Android 13 and 15 expose different Settings entry points.
    tls=dest/'https_fixture.py'
    cfg=change(tls.read_text(),"assert shell('getprop', 'ro.build.version.sdk') == '35'", """sdk=os.environ['TEST_SDK']
assert sdk in ('33','35') and shell('getprop', 'ro.build.version.sdk') == sdk""")
    cfg=change(cfg,"shell('am', 'start', '-W', '-a', 'com.android.settings.MORE_SECURITY_PRIVACY_SETTINGS')", """if sdk=='33':
            shell('am', 'start', '-W', '-a', 'android.settings.SECURITY_SETTINGS')
            try:
                choose('more security', {'more security settings','more security & privacy','advanced','more security and privacy'},True)
            except RuntimeError:
                # AOSP API 33 may already expose Encryption & credentials.
                if not any('credentials' in label(n) for n in screen()):raise
        else:
            shell('am', 'start', '-W', '-a', 'com.android.settings.MORE_SECURITY_PRIVACY_SETTINGS')""")
    compile(cfg,'https_fixture.py','exec')
    tls.write_text(cfg)
    # Extend only the test instrument. Same APK guard, synthetic player
    # bounds, native touch and original subtitle selector as the stock test.
    java=(root/'ScreenAction.java').read_bytes()
    assert hashlib.sha256(java).hexdigest()=='1fe80b7fee4037e8ac893f69c361a6d16a96d89e77b975e3e14ecdbffe8dda1f'
    java=change(java.decode(),'if(!("pt".equals(wanted)', 'if(!("arrow".equals(wanted)||"pt".equals(wanted)')
    java=change(java,'  click(button);sleep(280);',"""  if("arrow".equals(wanted)){
   // The toolbar has exactly one navigation icon, at start in the LTR AVD.
   // Android may omit this unlabeled ImageButton from its accessibility tree.
   sleep(180);ns=nodes();
   if(id(ns,"subtitles_button")==null || id(ns,"player_view")==null)return "player-hidden";
   Rect bar=new Rect();AccessibilityNodeInfo tb=id(ns,"toolbar");
   if(tb!=null)tb.getBoundsInScreen(bar);
   for(AccessibilityNodeInfo node:ns){
    Rect b=new Rect();node.getBoundsInScreen(b);
    if(!node.isEnabled() || !node.isClickable() || b.isEmpty() || !bounds.contains(b))continue;
    if(b.right>bounds.width()*.22 || b.bottom>bounds.height()*.32)continue;
    if(!bar.isEmpty() && !bar.contains(b.centerX(),b.centerY()))continue;
    if(!"android.widget.ImageButton".contentEquals(node.getClassName()) && bar.isEmpty())continue;
    gesture(b.centerX(),b.centerY());
    return "nav-node-"+b.centerX()+"-"+b.centerY();
   }
   int inset=Math.round(getContext().getResources().getDisplayMetrics().density*28);
   int cx=bar.isEmpty()?bounds.left+inset:bar.left+bar.height()/2;
   int cy=bar.isEmpty()?bounds.top+inset:bar.centerY();
   if(!bounds.contains(cx,cy)||cx>bounds.width()*.15||cy>bounds.height()*.27)return "bad-toolbar";
   gesture(cx,cy);
   return "nav-"+(bar.isEmpty()?"controls":"toolbar")+"-"+cx+"-"+cy;
  }
  click(button);sleep(280);""")
    # On a software renderer loading a 30-track popup can outlive
    # a short timer. Only scroll the app's own language list, leave
    # time to settle, and match the actual label and the decoded text.
    java=change(java,'click(button);sleep(280);long end=now()+10500;',"""click(button);sleep(550);
  long end=now()+34000,recheck=now()+3800;boolean reopened=false;""")
    java=change(java,'if(list!=null && scrolls<6 && (en||pt||off)){',"""if(!reopened && !off && !pt && !en && list==null && now()>recheck && id(ns,"player_view")!=null) {
    // Re-open only if no popup has ever been seen and the button is present.
    AccessibilityNodeInfo visible=id(ns,"subtitles_button");
    if(visible!=null && visible.isEnabled()){
     reopened=true;click(visible);sleep(800);continue;
    }
   }
   if(list!=null && scrolls<12 && (en||pt||off)){""")
    java=change(java,'scrolls++;sleep(520);','scrolls++;sleep(1250);')
    java=change(java,'sleep(180);ns=nodes();',"""sleep(180);ns=nodes();
   long toolbarEnd=now()+1900;
   while(id(ns,"subtitles_button")==null && now()<toolbarEnd){sleep(100);ns=nodes();}""")
    (dest/'ScreenAction.java').write_text(java)
    shutil.copyfile(root/'install-ui-helper.sh',dest/'install-ui-helper.sh')
    ui=(dest/'ui.py').read_text()
    ui=change(ui,'timeout=25,check=False','timeout=55,check=False')
    ui=change(ui, "  sh('input','keyevent','KEYCODE_BACK')\n  time.sleep(3.2)",
              "  if exit_control=='arrow':press_arrow()\n  else:sh('input','keyevent','KEYCODE_BACK')\n  time.sleep(5.5)")
    # Require two fresh final WebView samples. The event log and all
    # captures since before pressing Back remain part of the measurement.
    ui=change(ui," if outcome['opposite'] or (final and angle!=final):",""" assert len(samples)>=2 and samples[-2][0]==samples[-1][0]=='pageat'+str(angle),('menu did not settle',where,changes)
 print('SETTLED_PAGE',where,angle,'span_ms='+str(samples[-1][1]-samples[-2][1]),flush=True)
 if outcome['opposite'] or (final and angle!=final):""")
    ui=change(ui,"|unfitted)","|unfitted|resume-card)")
    ui=change(ui," 'upright': (0,0,1),"," 'locked-upright': (0,0,0),\n 'upright': (0,0,1),")
    # Keep the existing login, library, markers, UI controls and observers.
    ui=ui[:ui.index('def turn_in_player(')]+ui[ui.index('def observe_turn('):]
    ui=ui[:ui.index('def verify_return(')]+ui[ui.index('def open_library('):]
    ui=ui[:ui.index('\nhosted_menu()')+1]+ui[ui.index('def observe_mkv('):ui.index('open_item("mkv")')]+PROBES
    compile(ui,'ui.py','exec')
    (dest/'ui.py').write_text(ui)
    layout=dest/'check_layout.js'
    js=change(layout.read_text(),'    var w = innerWidth, h = innerHeight',"""
    if (!window.__seenResume && document.querySelector('.vivoapkGroupCard[data-action="resume"][data-positionticks]')) {
      window.__seenResume=true
      signal('resume-card')
    }
    var w = innerWidth, h = innerHeight""")
    # Sample the timing age in this synthetic page. Neither URL nor body
    # nor stack/credentials is stored. Emit a bounded integer per tap.
    js+="""
;(function () {
  if (location.hostname!=='127.0.0.1') return
  addEventListener('click',function(e) {
    var card=e.target.closest && e.target.closest('.vivoapkGroupCard[data-action="resume"]')
    if (!card) return
    var probes=performance.getEntriesByType('resource').filter(function(r) {
      return r.initiatorType==='xmlhttprequest' && r.name.indexOf('/Playback/BitrateTest?')>0
    })
    var age=probes.length?Math.round(performance.now()-probes[probes.length-1].responseEnd):-1
    console.info('RESUME_AGE '+age)
  },true)
})()
"""
    layout.write_text(js)
    # Only numbers and fixed labels from the disposable loopback account.
    stage=(root/'stage_test.go').read_bytes()
    assert hashlib.sha256(stage).hexdigest()=='fcac186c3f6945ad9bec1acdd8b636db5eb8d15469674ba250df28f09ec94a65'
    stage=change(stage.decode(),'var state struct{ PlayMethod string;', 'var state struct{ PositionTicks int64; PlayMethod string;')
    stage=change(stage,'"duration_secs": 70','"duration_secs": 150')
    stage=change(stage,'    if event == "stop" {', '''    t.Logf("ROUTE_CLOCK event=%s ms=%d",event,state.PositionTicks/10000)
    if event == "stop" {''')
    (dest/'stage_test.go').write_text(stage)
    shutil.copyfile(root/'run.sh',dest/'run.sh')
    (dest.parent/'apple').mkdir()
    shutil.copyfile(root.parent/'apple/export_test.go',dest.parent/'apple/export_test.go')

def check(log):
    import re
    events=re.findall(r'ROUTE_CLOCK event=(start|progress|stop) ms=(\d+)',log)
    sessions=[]
    current=[]
    for event,n in events:
        if event=='progress' and not current:
            print('ROUTE_PRESTART',n)
            continue
        if event=='start':
            assert not current,'playback overlapped'
        else:
            assert current,'report without a start'
        current.append(int(n))
        if event=='stop':
            sessions.append(current)
            current=[]
    assert not current and len(sessions)==3,sessions
    prev=0
    for route,clock in zip(('START','RESUME','RESUME_CONTROL'),sessions):
        print('ROUTE_TIMES',route,clock)
        assert len(clock)>=3 and clock[-1]>clock[0] and clock[-1]>prev
        assert abs(clock[0]-prev)<2400,('unexpected starting position',prev,clock[0])
        assert clock[-1]<145000,'exit too close to end of fixture'
        prev=clock[-1]

if __name__=='__main__':
    if sys.argv[1]=='--check':
        check(Path(sys.argv[2]).read_text())
    else:
        generate(Path(sys.argv[1]),Path(sys.argv[2]))
