"""Measure the Jellyfin toolbar and Back after starting and resuming.
Only the disposable test driver is instrumented, no production data or secrets.
"""
import hashlib
from pathlib import Path
import sys
import shutil
import measure

PROBES = r'''
def arrow_target():
 # The v2.7.3 Toolbar's navigation ImageButton has no resource-id.
 # Accept a unique enabled top-left image button inside the native player.
 w,h=screenshot().size
 assert w>h
 for attempt in range(3):
  nodes=tree()
  assert choose(nodes,byid('player_view')) is not None
  choices=[]
  for n in nodes:
   b=bbox(n)
   if (n.get('package')=='org.jellyfin.mobile.debug' and
       n.get('class')=='android.widget.ImageButton' and
       n.get('clickable')=='true' and n.get('enabled')=='true' and b and
       b[0]<b[2]<w*.22 and b[1]<b[3]<h*.36):
    choices.append(n)
  if len(choices)==1:
   print('EXIT_TOOLBAR_BOUNDS',bbox(choices[0]),flush=True)
   return choices[0]
  assert not choices,'ambiguous player navigation icon'
  sh('input','tap',int(w*.48),int(h*.61))
  time.sleep(.32)
 raise AssertionError('missing navigation icon in Jellyfin')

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
 global exit_control
 check_video(route)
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
assert variant in ('original','sensor') and initial==final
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
 track(tag,'pt')
 if mkv:assert observe_mkv('pt'),'missing Portuguese text on the decoded MKV'
 else:verify_visible('pt')
 print('ROUTE_PT_VISIBLE',tag,flush=True)
 single_exit('START','arrow','details')
 resume_item()
 single_exit('RESUME','arrow','library')
 resume_item()
 single_exit('RESUME_CONTROL','system','library')
 exit_control='system'
 watch_back('HOME_FINAL')
 confirm_landscape('HOME_FINAL')
 find(square(lambda s:s.startswith(('my media','o meu conteudo','a minha biblioteca'))),15,'home')
 print('ROUTES_COMPLETE',scenario,turn_case,variant,flush=True)
finally:
 for key,val in zip(keys,original):sh('settings','put','global',key,val)
'''

def change(s, before, after):
    assert s.count(before)==1, before
    return s.replace(before,after)

def generate(root, dest):
    measure.build(root,dest)
    ui=(dest/'ui.py').read_text()
    ui=change(ui, "  sh('input','keyevent','KEYCODE_BACK')\n  time.sleep(3.2)",
              "  if button is None:sh('input','keyevent','KEYCODE_BACK')\n  else:tap(button)\n  time.sleep(3.2)")
    ui=change(ui, ' observer.start()\n', " button=arrow_target() if exit_control=='arrow' else None\n observer.start()\n")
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
    layout.write_text(js)
    # Only numbers and fixed labels from the disposable loopback account.
    stage=(root/'stage_test.go').read_bytes()
    assert hashlib.sha256(stage).hexdigest()=='fcac186c3f6945ad9bec1acdd8b636db5eb8d15469674ba250df28f09ec94a65'
    stage=change(stage.decode(),'var state struct{ PlayMethod string;', 'var state struct{ PositionTicks int64; PlayMethod string;')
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
        prev=clock[-1]

if __name__=='__main__':
    if sys.argv[1]=='--check':
        check(Path(sys.argv[2]).read_text())
    else:
        generate(Path(sys.argv[1]),Path(sys.argv[2]))
