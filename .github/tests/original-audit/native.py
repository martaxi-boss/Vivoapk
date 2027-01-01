"""Exercise an untouched Jellyfin mobile install on a throwaway AVD."""
import ast,io,os,re,subprocess as sp,time,unicodedata,xml.etree.ElementTree as ET
from pathlib import Path
from urllib.parse import urlsplit
from PIL import Image,ImageChops

def driver():
 # Use the repository's existing native UI helpers with no VivoAPK fixtures.
 # The landscape login expectation belongs to the custom client only.
 source=(Path(__file__).parent.parent/'stock'/'ui.py').read_text()
 methods=('adb sh norm tree label bbox choose tap square byid screen_package dismiss_immersive_notice activity_summary sig find click input_text keyboard_showing signin_button screenshot auth is_play rotation_history').split()
 source=source.replace("   assert before.width>before.height,'expected a landscape sign-in form'","").replace('ANDROID_LOGIN_LANDSCAPE=','LOGIN viewport=')
 tree=ast.parse(source)
 tree.body=[node for node in tree.body if isinstance(node,ast.FunctionDef) and node.name in methods]
 assert len(tree.body)==len(methods)
 exec(compile(tree,'stock/ui.py','exec'),globals())

def angle():
 d=sh('dumpsys','window','displays').decode(errors='ignore')
 m=re.search(r'\bmRotation=ROTATION_(0|90|180|270)\b',d)
 return int(m[1]) if m else -1

def screen(tag):
 time.sleep(1.25)
 ns=tree()
 if dismiss_immersive_notice(ns):ns=tree()
 labels=[norm(label(n)) for n in ns if n.get('class')!='android.widget.EditText']
 keys=['home','my media','latest','movies','shows','series','live tv','example','lantern','orbit','channel','programs','guide','season','episodes','1. ','episode 1','s1:e1','up next','next up','continue watching','resume','play','more','error','unsupported','failed','retry','record','favorites','genres','collections','trailers','suggestions']
 print('UI',tag,angle(),[t for t in keys if any(t in s for s in labels)],'native=',choose(ns,byid('player_view')) is not None,flush=True)
 return ns

def move(ns,predicate,tries=3):
 for _ in range(tries):
  for f in predicate:
   item=choose(ns,square(f))
   if item is not None:
    tap(item);return
  if tries==1:break
  w,h=screenshot().size
  sh('input','swipe',w//2,int(h*.78),w//2,int(h*.31),380);time.sleep(.8);ns=tree()
 raise RuntimeError('missing control')

def home():
 for _ in range(6):
  ns=tree()
  if choose(ns,square(lambda s:'my media' in s)) is not None:return ns
  h=choose(ns,square(lambda s:s=='home'))
  if h is not None:tap(h)
  else:sh('input','keyevent','KEYCODE_BACK')
  time.sleep(1)
 raise RuntimeError('home missing')

def frame():
 im=screenshot()
 w,h=im.size
 a=im.crop((int(w*.24),int(h*.32),int(w*.76),int(h*.68))).resize((180,78))
 colorful=sum(1 for r,g,b in a.getdata() if max(r,g,b)-min(r,g,b)>90)/14040
 return im.size,a,colorful

def run(base,user,pw,views,movies,shows,seasons,episodes,channels,items,call,uid):
 global USER,PW,player_addr,serial
 assert os.environ.get('GITHUB_ACTIONS')=='true' and os.environ['ANDROID_SERIAL']=='emulator-5554'
 serial='emulator-5554'
 player_addr=urlsplit('http://127.0.0.1:28096')
 USER,PW=user,pw
 driver()
 assert sh('getprop','ro.kernel.qemu').strip()==b'1'
 sh('settings','put','system','accelerometer_rotation','1')
 adb('emu','sensor','set','acceleration','0.50:9.78:0.4')
 auth();screen('home')
 fails=[]
 for kind in ('movies','tvshows','livetv'):
  step='home'
  try:
   ns=home()
   lib=next(v for v in views if v.get('CollectionType')==kind)
   key=norm(lib['Name'])
   step='library'
   move(ns,[lambda s:s==key,lambda s:s.startswith(key),lambda s:key in s and 'latest' not in s])
   ns=screen(kind)
   step='card'
   if kind=='movies':
    move(ns,[lambda s:'lantern' in s])
    ns=screen('movie-detail')
   elif kind=='tvshows':
    move(ns,[lambda s:'orbit' in s])
    ns=screen('series-detail')
    step='season'
    move(ns,[lambda s:s=='season 1',lambda s:'season 1' in s])
    ns=screen('season')
    step='episode'
    move(ns,[lambda s:'episode 1' in s or 's1:e1' in s or 's01e01' in s or s.startswith('1. '),lambda s:s=='1'])
    ns=screen('episode-detail')
   else:
    step='channels'
    move(ns,[lambda s:s=='channels',lambda s:s.startswith('channels')],1)
    ns=screen('channel-list')
    step='tune'
    move(ns,[lambda s:'example channel' in s,lambda s:s=='1'])
    ns=screen('channel-click')
   step='play'
   if choose(ns,byid('player_view')) is None:
    ctrl=choose(ns,square(is_play))
    if ctrl is not None:tap(ctrl)
   time.sleep(1.6)
   ns=screen('start-'+kind)
   start=time.monotonic();last=None;moving=0
   while time.monotonic()-start<27:
    size,img,colour=frame()
    if colour>.40 and last and ImageChops.difference(img,last).convert('L').point(lambda x:255 if x>15 else 0).histogram()[-1]>72:moving+=1
    last=img
    if moving>=2:break
    time.sleep(.65)
   step='motion'
   method='unreported'
   sessions=call('/Sessions',quiet=True)
   if isinstance(sessions,list):
    for x in sessions:
     if x.get('NowPlayingItem'):method=x.get('PlayState',{}).get('PlayMethod','unknown')
   print('PLAY',kind,'moving=',moving,'size=',size,'angle=',angle(),'color=',round(colour,2),'method=',method)
   if moving<2:raise RuntimeError('no frames')
   step='return'
   before=rotation_history()
   sh('input','keyevent','KEYCODE_BACK')
   time.sleep(1.2)
   ns=screen('back-'+kind)
   print('BACK',kind,'rotations=',[x[1:] for x in rotation_history() if x not in before],'screen=',screenshot().size)
   assert choose(ns,byid('player_view')) is None and 'jellyfin' in screen_package(ns)
  except Exception as e:
   fails.append(kind)
   print('RESULT',kind,'failed',step,type(e).__name__)
   screen('failed-'+kind)
 print('SUMMARY',len(fails),'routes missing',fails)
 if fails:raise SystemExit(6)
