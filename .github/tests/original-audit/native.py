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
 keys=['info','details','my list','season 1','episode','upcoming','home','my media','latest','movies','shows','series','live tv','example','lantern','orbit','channel','programs','guide','season','episodes','1. ','episode 1','s1:e1','up next','next up','continue watching','resume','play','more','error','unsupported','failed','retry','record','favorites','genres','collections','trailers','suggestions']
 print('UI',tag,angle(),[t for t in keys if any(t in s for s in labels)],'native=',choose(ns,byid('player_view')) is not None,flush=True)
 if tag.startswith(('my-media','channel-','start-','back-','tv-menu','failed-','home','tvshows','series-detail','season','resume-list','movie-detail','channel-list','livetv','movies')):
  print('NAV',tag,[(next(k for k in keys if k in norm(label(n))),bbox(n),n.get('clickable')=='true') for n in ns if n.get('class')!='android.widget.EditText' and any(k in norm(label(n)) for k in keys)][:14])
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

def art(ns,key,tag,min_y=0):
 # The OS power hint covers the bottom of the WebView, including text
 # labels. Use an upper point on the visible poster, outside its buttons.
 for k in range(4):
  cards=[]
  for n in ns:
   if key not in norm(label(n)) or not bbox(n):continue
   x,y,r,b=bbox(n)
   if x>=0 and y>=max(min_y,205) and r-x>64 and b-y>98 and y<1510 and b-y<1100:
    cards.append((y,x,r,b))
  if cards:
   y,x,r,b=min(cards)
   print('BTN poster',tag,(x,y,r,b))
   sh('input','tap',int(x+(r-x)*.25),int(y+min(200,(b-y)*.26)))
   return
  if key=='live tv':
   sh('input','swipe','965','610','94','610','310')
  elif k==1 and key=='orbit':
   sh('input','swipe','708','1221','710','669','460')
  else:
   if k>=1:break
   sh('input','swipe','746','1322','746','858','420')
   min_y=0
  ns=screen('my-media-adjusted-'+tag)
 raise RuntimeError('no visible poster')

def library(ns,key):
 # The same library may be first, middle or last. Swipe only within the
 # My Media shelf. Never fall through to a Recently Added heading.
 for side in ('left','left','right','right','done'):
  choices=[]
  for n in ns:
   if key not in norm(label(n)) or not bbox(n):continue
   x,y,r,b=bbox(n)
   if 220<y<660 and 225<b-y<550 and r-x>90:
    choices.append((x,y,r,b))
  if choices:
   x,y,r,b=choices[0]
   print('BTN shelf',x,y,r,b)
   sh('input','tap',(x+r)//2,(y+b)//2)
   return
  if side=='done':break
  a,b=(945,125) if side=='left' else (125,945)
  sh('input','swipe',a,550,b,550,360);time.sleep(.95);ns=tree()
 raise RuntimeError('library outside visible shelf')

def home():
 for _ in range(6):
  ns=tree()
  if 'jellyfin' not in screen_package(ns):
   sh('am','start','-W','-n','org.jellyfin.mobile.debug/org.jellyfin.mobile.MainActivity');time.sleep(2);continue
  if choose(ns,square(lambda s:'my media' in s)) is not None:return ns
  if any('my media' in norm(label(n)) for n in ns):
   sh('input','swipe',700,470,700,1530,275);time.sleep(1);continue
  h=choose(ns,lambda n:n.get('clickable')=='true' and norm(label(n))=='home')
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
 tracks=os.environ.get('FORMAT','standard')!='standard'
 for kind in (('movies',) if tracks else ('movies','tvshows','livetv','resume')):
  step='home'
  try:
   ns=home()
   if kind!='resume':
    lib=next(v for v in views if v.get('CollectionType')==kind)
    key='live tv' if kind=='livetv' else norm(lib['Name'])
    step='library'
    if kind=='livetv' or choose(ns,square(lambda s:s==key)) is None:
     library(ns,key)
    else:
     move(ns,[lambda s:s==key],1)
    ns=screen(kind)
   step='card'
   if kind=='resume':
    saved=items('/UserItems/Resume',MediaTypes='Video')
    print('RESUME saved',[(v.get('Type'),round(v.get('UserData',{}).get('PlaybackPositionTicks',0)/1e7,2)) for v in saved])
    savedpos=next(v['UserData']['PlaybackPositionTicks']/1e7 for v in saved if v.get('Type')=='Movie')
    assert savedpos>=39
    ns=screen('resume-list')
    step='resume-card'
    heading=choose(ns,square(lambda s:'continue watching' in s))
    assert heading is not None
    y=bbox(heading)[1]
    art(ns,'lantern','resume',y)
    ns=screen('resume-click')
   elif kind=='movies':
    art(ns,'lantern','movie')
    ns=screen('movie-detail')
   elif kind=='tvshows':
    art(ns,'orbit','series')
    ns=screen('series-detail')
    step='first episode'
    # Test the normal series Play shortcut. The web job covers the longer
    # season, Info, individual episode and two Back route.
    print('NAV episode via Play on series')
   else:
    step='channels'
    if choose(ns,square(lambda s:s.startswith('channels'))) is None:
     move(ns,[lambda s:s=='programs',lambda s:'programs' in s,lambda s:'programmes' in s],1)
     ns=screen('tv-menu')
    move(ns,[lambda s:s=='channels',lambda s:s.startswith('channels')],1)
    ns=screen('channel-list')
    step='tune'
    if choose(ns,square(lambda s:'example channel' in s)) is not None:
     move(ns,[lambda s:'example channel' in s],1)
    else:move(ns,[lambda s:s=='1',lambda s:s=='play'],1)
    ns=screen('channel-click')
   step='play'
   for i in range(4):
    if choose(ns,byid('player_view')) is not None:break
    if kind=='resume':
     # A saved title has separate Resume and Play (from zero) actions.
     # The smaller of those controls on the Polyfin page is Play.
     ctrl=choose(ns,square(lambda s:s.startswith('resume')))
    else:
     ctrl=choose(ns,square(is_play))
     if ctrl is None:ctrl=choose(ns,square(lambda s:s.startswith('play ') and 'all' not in s))
    if ctrl is not None and bbox(ctrl)[1]<1580:
     print('BTN play',kind,bbox(ctrl),'resume' if 'resume' in norm(label(ctrl)) else 'play')
     tap(ctrl);time.sleep(1.75)
     ns=screen('start-'+kind)
    else:
     sh('input','swipe',702,1370,704,805,470);ns=screen('start-scroll-'+kind)
   if choose(ns,byid('player_view')) is None:raise RuntimeError('no native view')
   if tracks:
    step='subtitles'
    from subtitles import observe
    observe(call)
    return
   start=time.monotonic();last=None;moving=0
   while time.monotonic()-start<27:
    size,img,colour=frame()
    if colour>.40 and last and ImageChops.difference(img,last).convert('L').point(lambda x:255 if x>15 else 0).histogram()[-1]>72:moving+=1
    last=img
    if moving>=2:break
    time.sleep(.65)
   step='motion'
   method='unreported';playing_type='none'
   sessions=call('/Sessions',quiet=True)
   if isinstance(sessions,list):
    for x in sessions:
     if x.get('NowPlayingItem'):
      method=x.get('PlayState',{}).get('PlayMethod','unknown')
      playing_type=x['NowPlayingItem'].get('Type')
   print('PLAY',kind,'moving=',moving,'size=',size,'angle=',angle(),'color=',round(colour,2),'method=',method,'type=',playing_type)
   if moving<2:raise RuntimeError('no frames')
   if playing_type not in {'movies':['Movie'],'tvshows':['Episode'],'livetv':['TvChannel','Program'],'resume':['Movie']}[kind]:
    fails.append(kind+'-session')
   if kind=='movies':
    before_click=rotation_history()
    raw=adb('shell','am','instrument','-w','-r','-e','select','fullscreen','-e','x',size[0]//2,'-e','y',size[1]//2,'org.example.vivoapkscreenproof/.ScreenAction',timeout=18,check=False)
    m=re.search(rb'INSTRUMENTATION_RESULT: result=([a-z0-9-]+)',raw)
    result=m[1].decode() if m else 'missing'
    ns=screen('fullscreen')
    print('BTN fullscreen',result,'screen=',screenshot().size,'rotation=',[r[1:] for r in rotation_history() if r not in before_click])
    if result!='pressed-switch' or angle() not in (90,270):fails.append('fullscreen')
    # Wait beyond the default 5% threshold of a 780-second fixture.
    time.sleep(41)
   if kind=='resume':
    for k in range(10):
     current=call('/Sessions',quiet=True)
     secs=[round((q.get('PlayState',{}).get('PositionTicks') or 0)/1e7,1) for q in current if isinstance(q,dict) and (q.get('NowPlayingItem') or {}).get('Type')=='Movie']
     if secs and max(secs)>=savedpos-1:break
     time.sleep(1)
    print('RESUME observed-seconds',secs)
    if not secs or not savedpos-1<=max(secs)<=savedpos+32:fails.append('play position')
    # From upright turn to landscape and then flip to its other side.
    initial=angle()
    history=rotation_history()
    for x in ('9.78:0.20:0.4','-9.78:0.20:0.4'):
     adb('emu','sensor','set','acceleration',x);time.sleep(2.4)
     print('SENSOR',x,angle(),screenshot().size)
    print('TURN',initial,angle(),[r[1:] for r in rotation_history() if r not in history])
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
