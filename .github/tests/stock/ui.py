#!/usr/bin/env python3
"""Operate ONLY the fresh local Android emulator, using the official app UI.
No UI dumps, credentials, device logs or screenshots are uploaded.
"""
import atexit, io, os, re, threading, subprocess as sp, sys, time, unicodedata, xml.etree.ElementTree as ET
from pathlib import Path
from urllib.parse import urlsplit
from http.client import HTTPConnection
from PIL import Image,ImageOps
BASE,USER=sys.argv[1:3]
PW=sys.stdin.readline().rstrip('\n')
addr=urlsplit(BASE)
assert addr.hostname=='127.0.0.1' and addr.scheme=='http' and len(PW)>=20
secure_tls=os.environ.get('VIVOAPK_WEB_TLS_TEST')=='1'
scenario=os.environ.get('VIVOAPK_WEB_CASE','')
secure_web=secure_tls and os.environ.get('VIVOAPK_TEST_ANDROID_WEB')=='1'
secure_native=secure_tls and not secure_web
web_mp4=secure_web and os.environ.get('VIVOAPK_WEB_CASE')=='mp4'
web_index='21' if web_mp4 else '25' if secure_web else '22'
player_addr=urlsplit(os.environ['VIVOAPK_WEB_TLS_ORIGIN']) if secure_tls else addr
assert player_addr.hostname=='127.0.0.1' and player_addr.port and player_addr.scheme==('https' if secure_tls else 'http')
serial=os.environ['ANDROID_SERIAL'];assert re.fullmatch(r'emulator-\d+',serial)
def adb(*args,timeout=12,check=True):
 try:
  r=sp.run(['adb','-s',serial,*map(str,args)],capture_output=True,timeout=timeout)
 except sp.TimeoutExpired:raise RuntimeError("adb operation timed out") from None
 if check and r.returncode:raise RuntimeError('adb command failed: '+str(args[0]))
 return r.stdout
def sh(*args):return adb('shell',*args)
def norm(s):return ''.join(c for c in unicodedata.normalize('NFKD',s or '') if not unicodedata.combining(c)).casefold().strip()
def tree():
 # Dump on the disposable emulator only; never export a page with typed fields.
 for _ in range(3):
  r=adb('exec-out','uiautomator','dump','--compressed','/dev/tty',timeout=18,check=False)
  i=r.find(b'<?xml');j=r.rfind(b'</hierarchy>')
  if 0<=i<=j:
   try:return list(ET.fromstring(r[i:j+len(b'</hierarchy>')]).iter('node'))
   except ET.ParseError:pass
  time.sleep(.25)
 return []
def label(n):return (n.get('text','')+' '+n.get('content-desc','')).strip()
def bbox(n):
 x=list(map(int,re.findall(r'\d+',n.get('bounds',''))))
 if len(x)!=4:return None
 return x
def choose(nodes,where):
 viable=[(n,bbox(n)) for n in nodes if where(n)]
 viable=[(n,b) for n,b in viable if b and b[2]>b[0]+2 and b[3]>b[1]+2]
 return min(viable,key=lambda row:(row[1][2]-row[1][0])*(row[1][3]-row[1][1]))[0] if viable else None
def tap(n):
 b=bbox(n);sh('input','tap',(b[0]+b[2])//2,(b[1]+b[3])//2)
def square(f):return lambda n: bool(f(norm(label(n))))
def byid(name):return lambda n:n.get('resource-id','').split('/')[-1]==name
def screen_package(nodes):
 packages={n.get('package','') for n in nodes}
 names={'org.jellyfin.mobile.debug':'jellyfin','com.google.android.apps.nexuslauncher':'launcher','com.android.launcher3':'launcher','com.google.android.permissioncontroller':'permission','com.android.permissioncontroller':'permission','com.android.systemui':'system-ui','com.google.android.inputmethod.latin':'keyboard','com.android.settings':'settings','android':'android'}
 return sorted({names.get(k,'other') for k in packages})
def dismiss_immersive_notice(nodes):
 # API 35 exposes the first-use full-screen tutorial under "android".
 # Scope both the text and the action to the same system package.
 for package in ('android','com.android.systemui'):
  system=[n for n in nodes if n.get('package')==package]
  if not any('full screen' in norm(label(n)) for n in system):continue
  prompt=choose(system,square(lambda s:s=='got it'))
  if prompt is not None:
   tap(prompt);time.sleep(.4)
   print('ANDROID_IMMERSIVE_TUTORIAL_DISMISSED',flush=True)
   return True
 return False
def activity_summary():
 raw=adb('shell','dumpsys','activity','exit-info','org.jellyfin.mobile.debug',check=False).decode(errors='ignore')
 print('PROCESS_EXIT_REASON_CODES='+str(re.findall(r'reason=(\d+)\s*\(([A-Z_ -]{1,40})\)',raw)[:3]),flush=True)
def sig(ns):
 # All quantities in this report are fixed synthetic labels or generic UI controls; never log field contents.
 known=['connect','connect to server','sign in','server','username','password','select server','home','movies','shows','series','play','resume','playback error','search','manual login','allow','none','portuguese','english','season','episodes','start','next','ok','got it','select language','unsupported','unable to reach','connection failure','cannot connect','manual','downloads','sign into','sign in manually','jellyfin','server address','my media','latest movies','latest shows','play store','wallpaper','app info','keeps stopping','notifications','use your location','error','invalid','local network','keyboard','got it','next','skip','virtual keyboard','finish','close app','retry','choose server','no servers','open settings','webview','app keeps stopping','app drawer','google','full screen','swipe','dismiss','use without an account','select a server','battery optimizations','media playback while the screen is off','my media','please sign in','name','enter username','connect to server','continue watching','enter credentials','sign in with','login','log in','incorrect username','webview outdated']
 return {'titles':[k for k in ('01 mp4','02 caso','02 mp4','03 mkv','season 1','episode 1','s1:e1','s1 e1','play next','resume','play episode','play season','season','episodes') if any(k in norm(label(n)) for n in ns)],'actions':[s for s in ('play','resume','search') if any(s==norm(label(n)) for n in ns)],'package':screen_package(ns),'known':[k for k in known if any(k in norm(label(n)) for n in ns if n.get('class')!='android.widget.EditText')],
  'controls':sorted(set(n.get('resource-id','').split('/')[-1][:48] for n in ns if n.get('resource-id','').startswith('org.jellyfin.mobile.debug:id/')))[:38],
  'edit':sum(n.get('class')=='android.widget.EditText' for n in ns),'web':sum(n.get('class')=='android.webkit.WebView' for n in ns),'nodes':len(ns)}
def find(where,deadline=12,why='control'):
 until=time.monotonic()+deadline;last=[]
 while time.monotonic()<until:
  last=tree();n=choose(last,where)
  if n is not None:return n
  time.sleep(.2)
 raise RuntimeError(f'{why} not visible: {sig(last)}')
def click(where,deadline=12,why='control'):tap(find(where,deadline,why))
def input_text(n,value):
 assert re.fullmatch(r'[A-Za-z0-9:/.-]+',value)
 tap(n);sh('input','keyevent','KEYCODE_MOVE_END');sh('input','text',value)
def keyboard_showing():
 raw=adb('shell','dumpsys','input_method',check=False).decode(errors='ignore')
 return bool(re.search(r'(?:mInputShown|mIsInputViewShown)=true\b',raw))
def signin_button(ns):
 return choose(ns,lambda n: norm(label(n)) in ('sign in','iniciar sessao','log in') and (n.get('class')=='android.widget.Button' or n.get('clickable')=='true') and n.get('enabled','true')=='true')
def screenshot():
 return Image.open(io.BytesIO(adb('exec-out','screencap','-p'))).convert('RGB')
def pixel_stats(im):
 import numpy as np
 arr=np.array(im.resize((300,180))).astype(int)
 def count(color):return int(((abs(arr-color).max(axis=2)<25)).sum())
 return count([236,57,129]),count([24,180,114])
def web_fixture_rect(im):
 # The transcoder and Android surface can convert YUV twice. One exact
 # RGB cube loses the green marker. Check both rectangles at their actual
 # positions in the fitted 16:9 image, their edges, gap and blue background.
 if im.width<=im.height:return None
 import numpy as np
 scale=min(im.width/480,im.height/270)
 x=(im.width-480*scale)/2
 y=(im.height-270*scale)/2
 box=tuple(round(n) for n in (x,y,x+480*scale,y+270*scale))
 a=np.asarray(im.crop(box).resize((480,270)),dtype=np.int16)
 r,g,b=a.transpose(2,0,1)
 pink=(r>170)&(r>g+95)&(b>g+24)&(r>b+48)
 green=(g>115)&(g>r+84)&(g>b+23)&(b>r+28)
 blue=(b>g+9)&(g>r+6)&(b<126)
 for mask,left in ((pink,12),(green,150)):
  if mask[16:48,left+4:left+116].mean()<.90:return None
  if mask[2:7,left:left+120].mean()>.05 or mask[58:63,left:left+120].mean()>.05:return None
 if blue[16:48,137:145].mean()<.80 or blue[74:118,70:410].mean()<.85:return None
 return box
def rendered(im):
 if secure_web:return web_fixture_rect(im) is not None
 return min(pixel_stats(im))>40
def ocr(im, mkv=False, *, bottom=False):
 # Full output is intentionally never logged, only presence/absence of fixed cues.
 small=im.crop((0,int(im.height*.26),im.width,im.height))
 if bottom:
  # WebView scales the subtitle font down on a small transcoded picture.
  # Read the subtitle band at 2x and normalise its white-on-blue contrast.
  small=im.crop((im.width//8,im.height//2,im.width*7//8,im.height))
  small=small.resize((small.width*2,small.height*2))
 x=ImageOps.grayscale(small);x=x.point(lambda p:255 if p>132 else 0)
 if bottom:x=ImageOps.invert(x)
 zz=io.BytesIO();x.save(zz,'PNG')
 # Share the runner with the emulator. Keep the full crop and three
 # consecutive matches. An OCR failure must never count as captions off.
 out=sp.run(['tesseract','stdin','stdout','--psm','11'],input=zz.getvalue(),
            env={**os.environ,'OMP_THREAD_LIMIT':'1'},capture_output=True,
            check=True,timeout=18).stdout.decode(errors='replace').upper()
 simple=re.sub('[^A-Z0-9]','',out)
 if mkv:
  markers={'pl':('POLSKI','PL03'),'pt':('PORTUGUES','PT01'),'ro':('ROMANA','RO04'),'other':('CONTROL',)}
  return ','.join(k for k,words in markers.items() if any(word in simple for word in words)) or 'none'
 return ('SEGUNDA' in simple or ('LEGENDA' in simple and 'BRASIL' in simple), 'PORTUGUES' in simple or ('TESTE' in simple and 'PT01' in simple),'ENGLISH' in simple or ('TEST' in simple and 'EN02' in simple))
def auth():
 adb('reverse','tcp:28096','tcp:'+str(player_addr.port))
 sh('input','keyevent','KEYCODE_WAKEUP');sh('wm','dismiss-keyguard')
 sh('am','start','-W','-n','org.jellyfin.mobile.debug/org.jellyfin.mobile.MainActivity')
 raw=adb('shell','dumpsys','webviewupdate',check=False).decode(errors='ignore')
 wv=re.search(r'Current WebView package[^\n]*?([0-9]+\.[0-9]+\.[0-9]+\.[0-9]+)',raw)
 print('WEBVIEW_VERSION='+(wv.group(1) if wv else 'not reported'),flush=True)
 im=screenshot();print('INITIAL_VIEWPORT='+str(im.size),flush=True)
 until=time.monotonic()+105;did={'host':False,'pw':False};previous=None;relaunched=False
 last=[]
 while time.monotonic()<until:
  last=tree()
  current=sig(last)
  unique=(current['package'],current['known'],current['controls'],current['edit'],current['web'])
  if previous!=unique:
   print('OFFICIAL_AUTH_SCREEN='+str(current),flush=True);previous=unique
  pkgs=current['package']
  if pkgs and 'launcher' in pkgs and 'jellyfin' not in pkgs:
   activity_summary()
   if relaunched: raise RuntimeError('launcher returned twice; original app is not foreground')
   sh('am','start','-W','-n','org.jellyfin.mobile.debug/org.jellyfin.mobile.MainActivity');relaunched=True;time.sleep(2);continue
  # The Jellyfin foreground WebView has an optional, indefinite battery-optimisation
  # Snackbar. Its OK opens system Settings; do not activate it or change power policy.
  if 'permission' in pkgs and any('notification' in norm(label(n)) for n in last):
   prompt=choose(last,square(lambda s:s in ("don't allow",'deny','not now')))
   if prompt is not None:tap(prompt);time.sleep(.4);continue
  if dismiss_immersive_notice(last):continue
  if any(k in norm(label(n)) for n in last for k in ['my media','latest movies','latest shows','a minha biblioteca','filmes recentes','séries recentes','01 mp4','03 mkv','02 caso mp4']) or (any(norm(label(n))=='movies' for n in last) and not any(n.get('class')=='android.widget.EditText' for n in last)):return
  fields=[n for n in last if n.get('class')=='android.widget.EditText' and bbox(n)]
  pw=next((n for n in fields if n.get('password')=='true'),None)
  if pw is not None and not did['pw']:
   other=next((n for n in fields if n is not pw),None)
   if other is None:raise RuntimeError('username field missing')
   input_text(other,USER)
   # Android resizes the WebView when the IME opens. Never use the old
   # password bounds after typing in the user field.
   # The Android UI itself must report that the secure input has focus.
   # The keyboard's Next (Tab) works even if an on-screen bar overlays
   # the password field. Never read or print its text.
   sh('input','keyevent','KEYCODE_TAB');time.sleep(.35)
   def password_field(n):return n.get('class')=='android.widget.EditText' and n.get('password')=='true'
   def password_focused(n):return password_field(n) and n.get('focused')=='true'
   if choose(tree(),password_focused) is None:
    pw=find(password_field,why='current password field');box=bbox(pw)
    sh('input','tap',box[0]+max(4,(box[2]-box[0])//5),(box[1]+box[3])//2)
   find(password_focused,6,'focused secure password input')
   before=screenshot()
   assert before.width>before.height,'expected a landscape sign-in form'
   print('ANDROID_LOGIN_LANDSCAPE='+str(before.size),flush=True)
   print('PASSWORD_FIELD_FOCUS=confirmed',flush=True)
   sh('input','text',PW);time.sleep(.3)
   live=tree();user_filled=any(n.get('class')=='android.widget.EditText' and n.get('text')==USER for n in live if n.get('password')!='true')
   if not user_filled:raise RuntimeError('username changed during typing; form not submitted')
   print(f'FORM_FIELDS username_exact={user_filled} ime_open={keyboard_showing()}',flush=True)
   if keyboard_showing():sh('input','keyevent','KEYCODE_BACK');time.sleep(.45)
   live=tree();submit=signin_button(live)
   if submit is not None:
    print('FORM_SUBMIT=visible_button',flush=True);tap(submit)
   else:
    # IME Enter is a fallback only for this known disposable form.
    print('FORM_SUBMIT=ime_enter',flush=True);pw=find(lambda n:n.get('class')=='android.widget.EditText' and n.get('password')=='true',why='password field for submit');tap(pw);sh('input','keyevent','KEYCODE_ENTER')
   print('ENTERED_SYNTHETIC_LOGIN',flush=True);did['pw']=True;time.sleep(1);continue
  if did['pw']:
   if any('invalid' in norm(label(n)) for n in last): raise RuntimeError('disposable form rejected once; no retry')
   time.sleep(.5);continue
  submit=choose(last,square(lambda s:s in ('manual login','enter manually')))
  if submit is not None and not fields:tap(submit);time.sleep(.8);continue
  if fields and not did['host'] and pw is None:
   input_text(fields[0],player_addr.scheme+'://127.0.0.1:28096');sh('input','keyevent','KEYCODE_ENTER');print('ENTERED_LOOPBACK_ADDRESS',flush=True);did['host']=True;time.sleep(.9);continue
  connect=choose(last,square(lambda s:s in ('connect','add server','manual login','use a different server')))
  if connect is not None and pw is None:tap(connect);time.sleep(.8);continue
  time.sleep(.4)
 raise RuntimeError('official app login did not reach synthetic catalogue: '+str(sig(last)))
def back_home():
 for _ in range(6):
  ns=tree()
  if any(norm(label(n)).startswith('my media') for n in ns):return
  item=choose(ns,square(lambda s:s=='home'))
  if item is not None:tap(item)
  else:sh('input','keyevent','KEYCODE_BACK')
  time.sleep(.5)
PLAYER_BOUNDS=None
VIDEO_BOUNDS=None
def film_rect(im):
 # Derive the fitted picture rectangle from the two fixed diagnostic colour bars.
 import numpy as np
 a=np.asarray(im).astype(int);m=(abs(a-[236,57,129]).max(axis=2)<25);g=(abs(a-[24,180,114]).max(axis=2)<25)
 y,x=np.where(m);yg,xg=np.where(g)
 if len(x)<20 or len(xg)<20:return None
 xleft,xright=np.percentile(x,[.1,99.9]);ytop,ybottom=np.percentile(y,[.1,99.9]);scale=(xright-xleft)/119
 if scale<=0 or abs(((np.median(xg)-np.median(x))/scale)-138)>12 or abs((ybottom-ytop)/scale-39)>6:return None
 left=xleft-12*scale;top=ytop-12*scale
 return (max(0,int(left)),max(0,int(top)),min(im.width,int(left+480*scale)),min(im.height,int(top+270*scale)))
def is_play(s):
 return s in ('play','resume','play from beginning','play from start') or any(s.startswith(word) for word in ('play from ','play s1','play next','play episode','play season','resume s1'))
def open_item(tag,web=False):
 global PLAYER_BOUNDS,VIDEO_BOUNDS
 PLAYER_BOUNDS=None;VIDEO_BOUNDS=None
 # Search within the official web app. Use library cards as a fallback.
 num={'ordered':'01','interleaved':'02','mkv':'03'}[tag]
 ns=tree();target=choose(ns,square(lambda s:s.startswith(num+' ') and (tag!='interleaved' or 'caso' in s or 'texto' in s)))
 if tag=='interleaved' and target is None:
  finder=choose(ns,square(lambda s:s=='search'))
  if finder is not None:
   tap(finder);field=find(lambda n:n.get('class')=='android.widget.EditText',why='search field');input_text(field,'Caso')
   time.sleep(.6)
   if keyboard_showing():sh('input','keyevent','KEYCODE_BACK');time.sleep(.4)
   ns=tree();target=choose(ns,square(lambda s:'02 caso mp4' in s))
 if target is None:
  lib=choose(ns,square(lambda s:s in (('shows','tv shows','series') if tag=='interleaved' else ('movies','films'))))
  if lib is not None:
   tap(lib);time.sleep(.5);ns=tree();target=choose(ns,square(lambda s:s.startswith(num+' ')))
 if target is None:
  finder=choose(ns,square(lambda s:s=='search'))
  if finder is None:raise RuntimeError('cannot locate synthetic title or search '+str(sig(ns)))
  tap(finder);field=find(lambda n:n.get('class')=='android.widget.EditText',why='search field');input_text(field,num);sh('input','keyevent','KEYCODE_ENTER')
  target=find(square(lambda s:s.startswith(num+' ')),15,'search result '+num)
 tap(target);time.sleep(1.4)
 if tag=='interleaved':
  # If on the series page, "Play" is also a valid path to its only episode.
  ns=tree()
  print('EPISODE_NAV_STATE='+str(sig(ns)),flush=True)
  if choose(ns,square(is_play)) is None:
   season=choose(ns,square(lambda s:s.startswith('season 1')))
   if season is not None:tap(season);time.sleep(.4)
   ns=tree();ep=choose(ns,square(lambda s:('texto antes' in s or 'episode 1' in s) and 'caso' not in s))
   if ep is not None:tap(ep)
 if web:
  until=time.monotonic()+14
  while time.monotonic()<until:
   if any(event==b'web-pt' for event,_ in web_lifecycle()):break
   time.sleep(.3)
  else:raise RuntimeError('Web details picker did not select Portuguese')
  print('ANDROID_WEB_PT_SELECTED='+web_index,flush=True)
 play=find(square(is_play),15,'official Play')
 start=time.monotonic();tap(play)
 web_rects=0
 while time.monotonic()-start<40:
  im=screenshot()
  rect=web_fixture_rect(im) if secure_web else film_rect(im)
  if rect is not None:
   observed=int(1000*(time.monotonic()-start));VIDEO_BOUNDS=rect
   if web:
    assert tag==('ordered' if web_mp4 else 'mkv') and im.width>im.height
    assert choose(tree(),byid('player_view')) is None
    web_rects+=1
    if not any(event==b'web-video' for event,_ in web_lifecycle()):continue
    print('ANDROID_WEB_PLAYER_COLOUR_FRAME=PASS',flush=True)
    return
   node=find(byid('player_view'),7,'official native player view for frame');PLAYER_BOUNDS=bbox(node)
   print(f'PICTURE case={tag} video={tuple(VIDEO_BOUNDS)} native_view={tuple(PLAYER_BOUNDS)}',flush=True)
   assert im.width>im.height,'decoded picture is still in a portrait window'
   print(f'FIRST_COLOUR_FRAME case={tag} viewport={im.width}x{im.height} click_to_observed_frame_ms={observed} (sampling upper bound, digital emulator)',flush=True);return
  time.sleep(.13)
 if secure_web:
  labels=[event for event,_ in web_lifecycle()]
  print('WEB_PICTURE_CHECK',web_rects,pixel_stats(im),{k:labels.count(k) for k in (b'web-video',b'web-dom-pt',b'web-cue-pt',b'web-tone')},flush=True)
 raise RuntimeError('synthetic decoded picture missing '+str(sig(tree())))
def track(tag,code):
 if not VIDEO_BOUNDS:raise RuntimeError('missing checked picture bounds')
 rect=VIDEO_BOUNDS;x=int(rect[0]+(rect[2]-rect[0])*.42);y=int(rect[1]+(rect[3]-rect[1])*.63)
 raw=adb('shell','am','instrument','-w','-r','-e','select',code,'-e','x',x,'-e','y',y,'org.example.vivoapkscreenproof/.ScreenAction',timeout=25,check=False).decode(errors='ignore')
 m=re.search(r'INSTRUMENTATION_RESULT: result=([a-z0-9-]+)',raw)
 outcome=m.group(1) if m else 'no-test-result'
 print(f'NATIVE_MENU case={tag} selection={code} outcome={outcome}',flush=True)
 if outcome!='selected-'+code+'-via-native-popup':raise RuntimeError('selection not performed by original menu: '+outcome)

 time.sleep(.65)

def verify_visible(code):
 matches=0
 count=0
 expected={'pt':(False,True,False),'pt2':(True,False,False),'en':(False,False,True),'off':(False,False,False)}[code]
 for i in range(13):
  im=screenshot()
  if not rendered(im):continue
  seen=ocr(im.crop(PLAYER_BOUNDS))
  count+=1
  if seen==expected:matches+=1
  else:matches=0
  if matches==3:break
  time.sleep(.18)
 print(f'SCREEN_OBSERVATIONS selection={code} samples={count} consecutive_matches={matches}',flush=True)
 if matches<3:raise RuntimeError('No confirmed subtitle state for '+code)

# The fixture is a disposable copy of the official Web assets. Android
# loads the server index in its own WebView. Use the reviewed sources.
def hosted_menu():
 web=Path(os.environ['VIVOAPK_STAGE_WEB'])
 source=Path(os.environ['VIVOAPK_REPO'])/'third_party/polyfin-core/internal/server'
 mode=os.environ.get('VIVOAPK_QUALITY_CASE','')
 html=(web/'index.html').read_text()
 scripts='<script src="polyfin.js"></script>'
 for name,file in [('vivoapkChannelsOnly','vivoapk-channels-web.js'),('vivoapkWebText','vivoapk-text-web.js')]:
  scripts+='<script id="'+name+'">'+(source/file).read_text()+'</script>'
 probe=Path(__file__).with_name('check_layout.js').read_text()
 if mode:
  assert mode in ('auto','4m','175k')
  # The network hint and preferences only exist in the disposable emulator.
  prefs=Path(__file__).with_name('network_fixture.js').read_text().replace('MODE_TAG',mode)
  assert '</script' not in prefs.lower() and '<head>' in html
  html=html.replace('<head>','<head><script>'+prefs+'</script>',1)
 if secure_native or os.environ.get('VIVOAPK_TEST_ANDROID_WEB')=='1':
  probe+="\n;"+Path(__file__).with_name('web_audio.js').read_text().replace('FIXTURE_PT_INDEX','native' if secure_native else web_index)
 assert '</script' not in probe.lower()
 scripts+='<script id="test-only-layout">'+probe+'</script>'
 if 'vivoapkChannelsOnly' not in html:
  assert html.count('</head>')==1
  (web/'polyfin.js').write_bytes((source/'webclient.min.js').read_bytes())
  (web/'index.html').write_text(html.replace('</head>',scripts+'</head>'))
 else:
  assert html.count(scripts)==1
def confirm_landscape(where):
 # Observe real system orientation, never set it with adb. A first-use
 # Android immersive confirmation can cover the rotated WebView.
 deadline=time.monotonic()+14
 while time.monotonic()<deadline:
  ns=tree()
  if dismiss_immersive_notice(ns):continue
  im=screenshot()
  if im.width>im.height and 'jellyfin' in screen_package(ns):
   print(f'ANDROID_LANDSCAPE_{where}={im.width}x{im.height}',flush=True)
   return
  time.sleep(.28)
 raise RuntimeError('No automatic landscape after login in '+where)

def layout_counts():
 # Only talk to the same loopback fixture. No proxy or redirects.
 conn=HTTPConnection('127.0.0.1',addr.port,timeout=4)
 try:
  conn.request('GET','/__test_layout/counts')
  reply=conn.getresponse()
  data=reply.read(128).split()
  assert reply.status==200 and len(data)==4 and all(s.isdigit() for s in data)
  return [int(s) for s in data]
 finally:conn.close()

def rotation_history():
 # WindowManager retains the last eight changes, including changes between
 # screenshots. Keep only the timestamp and rotations, never the device dump.
 data=sh('dumpsys','window','displays').decode(errors='ignore')
 return re.findall(r'(\d\d:\d\d:\d\d\.\d+) ROTATION_(0|90|180|270) to ROTATION_(0|90|180|270)',data)

def web_lifecycle():
 # This debug build forwards console messages to the WebView tag. Read only
 # fixed event labels from the synthetic page, never URLs, fields or log lines.
 raw=adb('shell',"logcat -d -b main -v epoch -s WebView:I | grep -F 'LAYOUT_PROBE '",check=False)
 return re.findall(rb'LAYOUT_PROBE (boot|pop|hash|page-out|sub-out|page-in|show|hide|full|exit|portrait|landscape|wide|turned|narrow|clipped|web-video|web-pt|web-tone|web-dom-pt|web-cue-pt|web-side|web-upright|web-inclined) (\d{13})\b',raw)

def navigation_evidence(where,history,signals):
 after=rotation_history()
 changes=[row for row in after if row not in history]
 labels=[label.decode('ascii') for label,stamp in web_lifecycle() if (label,stamp) not in signals]
 steps=','.join(a+'>'+b for _,a,b in changes)
 print(f'ANDROID_WINDOW {where} history={len(history)}/{len(after)} rotations={steps or "-"} web={",".join(labels[:48]) or "-"}',flush=True)
 if not history or not after or history[-1] not in after:return None
 return any(b in ('0','180') for _,a,b in changes)

def watch_back(where):
 # Sample from *before* Back, including the transition. Keep only the
 # dimensions. A native OS rotation is distinct from a settled details UI.
 stop=threading.Event()
 sizes=[screenshot().size]
 assert sizes[0][0]>sizes[0][1],('not landscape before Back',where)
 errors=[]
 def sample():
  try:
   while not stop.is_set() and len(sizes)<80:
    sizes.append(screenshot().size)
    stop.wait(.035)
  except Exception:errors.append(True)
 observer=threading.Thread(target=sample,daemon=True)
 history=rotation_history()
 signals=web_lifecycle()
 before=layout_counts()
 observer.start()
 try:
  sh('input','keyevent','KEYCODE_BACK')
  time.sleep(3.2)
 finally:
  stop.set();observer.join(14)
 assert not observer.is_alive() and not errors and len(sizes)>=3,('screen sampling failed',where)
 portrait=sum(h>=w for w,h in sizes)
 print(f'ANDROID_BACK_TRANSITION {where} samples={len(sizes)} system_portrait={portrait}',flush=True)

 wide,turned,narrow,clipped=[b-a for a,b in zip(before,layout_counts())]
 print(f'ANDROID_PAGE_TRANSITION {where} wide={wide} turned={turned} narrow={narrow} clipped={clipped}',flush=True)
 changed=navigation_evidence(where,history,signals)
 result='FAIL' if portrait or changed or turned or narrow or clipped else 'UNKNOWN' if changed is None or not wide else 'PASS'
 print(f'ANDROID_UNINTERRUPTED_LANDSCAPE {where}={result}',flush=True)
 assert wide>=1 and narrow==clipped==0,('missing or incomplete landscape page',where)
 # App-owned and hosted transitions have separate results. A native exit
 # marked FAIL must never be reported as uninterrupted landscape.
 if where.startswith(('LIBRARY_', 'HOME_')):
  assert result=='PASS',('lost landscape on in-document navigation',where,result)

def exercise_auto_rotation():
 # On a disposable emulator only. Move the accelerometer into landscape
 # and back upright while auto-rotate is enabled. Never force display rotation.
 assert os.environ.get('GITHUB_ACTIONS')=='true' and serial=='emulator-5554'
 assert adb('emu','avd','name').splitlines()[0]==b'vivo'
 assert sh('getprop','ro.kernel.qemu').strip()==b'1'
 prior=sh('settings','get','system','accelerometer_rotation').strip()
 assert prior in (b'0',b'1')
 history=rotation_history()
 assert history
 def move(value):
  result=adb('emu','sensor','set','acceleration',value)
  assert b'KO' not in result and b'error' not in result.lower()
  readback=adb('emu','sensor','get','acceleration')
  actual=[float(v) for v in re.findall(rb'-?\d+\.\d+',readback)]
  assert len(actual)>=3 and abs(max(actual[:3])-9.78)<.2 and actual.index(max(actual[:3]))==(0 if value.startswith('9') else 1)
  time.sleep(1.6)
  im=screenshot()
  assert im.width>im.height,'portrait while moving the sensor'
 def restore():
  try:adb('emu','sensor','set','acceleration','0.5:9.78:0.4')
  finally:sh('settings','put','system','accelerometer_rotation',prior.decode())
 atexit.register(restore)
 try:
  sh('settings','put','system','accelerometer_rotation','1')
  assert sh('settings','get','system','accelerometer_rotation').strip()==b'1'
  def snapshot(stage):
   # Restrict the disposable emulator's WindowManager report to enums.
   raw=sh('dumpsys','window','displays').decode(errors='ignore')
   fields=re.findall(r'((?:mLastOrientation|mCurrentAppOrientation|mRotation|mLastSensorRotation|mLastOrientationSource|mUserRotationMode|mProposedRotation|mPredictedRotation|mCurrentOrientation)=(?:SCREEN_ORIENTATION_[A-Z_]+|USER_ROTATION_[A-Z_]+|ROTATION_\d+|-?\d+)\b)',raw)
   print('ANDROID_WINDOW_STATE',stage,fields[:12],flush=True)
  failed=[]
  # Send intermediate sensor values in BOTH directions. Jumping straight
  # to the side releases the native lock while the last OS proposal can
  # still be portrait. Preserve that independent edge case below.
  angles=('4.90:8.49:0.4','6.93:6.93:0.4','8.49:4.90:0.4')
  def sweep(mode,values):
   if mode=='step':return
   for angle in values:
    reply=adb('emu','sensor','set','acceleration',angle)
    assert b'KO' not in reply and b'error' not in reply.lower()
    time.sleep(.09)
    if mode=='measured':
     time.sleep(.42)
     snapshot(angle)
  for mode in ('measured','sweep','step'):
   signals=web_lifecycle()
   counts=layout_counts()
   if mode=='measured':snapshot('initial')
   sweep(mode,angles)
   move('9.78:0.5:0.4')
   if mode=='measured':snapshot('side')
   sweep(mode,reversed(angles))
   move('0.5:9.78:0.4')
   if mode=='measured':snapshot('upright')
   after=rotation_history()
   assert history[-1] in after
   rotations=[row[1:] for row in after if row not in history]
   history=after
   timeline=[(event.decode(),int(stamp)) for event,stamp in web_lifecycle() if (event,stamp) not in signals and event in (b'web-side',b'web-upright',b'web-inclined',b'portrait',b'landscape',b'turned',b'wide')]
   print('ANDROID_SENSOR_TRACE',mode,[(event,stamp-timeline[0][1]) for event,stamp in timeline[:20]],flush=True)
   seen=[event.encode() for event,_ in timeline if event in ('web-side','web-upright')]
   wide,turned,narrow,clipped=[b-a for a,b in zip(counts,layout_counts())]
   print('ANDROID_SENSOR_EVENTS',mode,rotations,flush=True)
   print('ANDROID_SENSOR_WEB',mode,seen,'wide',wide,'turned',turned,'narrow',narrow,'clipped',clipped,flush=True)
   assert b'web-side' in seen and b'web-upright' in seen[seen.index(b'web-side')+1:]
   if mode!='step':assert sum(event=='web-inclined' for event,stamp in timeline)>=2
   # Both cases require a full landscape document throughout, including
   # frames fitted to a portrait system window, and a landscape window at
   # both endpoints. Report any intermediate OS rotation separately.
   assert wide>=3 and narrow==clipped==0
   uninterrupted=not turned and not any(b in ('0','180') for _,b in rotations)
   print('ANDROID_SENSOR_SYSTEM_'+mode.upper()+'='+('PASS' if uninterrupted else 'FAIL'),flush=True)
   if mode!='step' and not uninterrupted:failed.append(mode)
   print('ANDROID_SENSOR_CONTENT_'+mode.upper()+'=PASS',flush=True)
  if scenario!='baseline-mkv':
   assert not failed,('OS rotated while turning through intermediate angles',failed)
  # On a fresh portrait-default AVD, test the system's rotation lock
  # separately from the physical tilt. Never set user_rotation or the
  # display angle. The registered cleanup restores the prior setting.
  if scenario=='locked-mkv':
   assert sh('settings','get','system','user_rotation').strip() in (b'0',b'null')
   sh('settings','put','system','accelerometer_rotation','0')
   assert sh('settings','get','system','accelerometer_rotation').strip()==b'0'
   time.sleep(.5)
   assert b'mUserRotationMode=USER_ROTATION_LOCKED' in sh('dumpsys','window','displays')
   print('ANDROID_PLAY_ROTATION=LOCKED_PORTRAIT',flush=True)
  else:
   assert sh('settings','get','system','accelerometer_rotation').strip()==b'1'
   print('ANDROID_PLAY_ROTATION=AUTO',flush=True)
  # Hold the handset sideways unless measuring an upright exit.
  if scenario!='upright-mkv':
   sweep('sweep',angles)
   move('9.78:0.5:0.4')
   snapshot('play-side')
   print('ANDROID_PLAY_POSITION=SIDE',flush=True)
  else:
   snapshot('play-upright')
   print('ANDROID_PLAY_POSITION=UPRIGHT',flush=True)
 except BaseException:
  atexit.unregister(restore)
  restore()
  raise

def back_from_player(tag):
 # The emulator boots with animation disabled for login and OCR.
 # Exercise both Back events at normal speed. Never change rotation.
 keys=('window_animation_scale','transition_animation_scale','animator_duration_scale')
 original=[sh('settings','get','global',k).decode().strip() for k in keys]
 assert all(v in ('0','0.0') for v in original)
 try:
  for key in keys:sh('settings','put','global',key,'1')
  assert all(float(sh('settings','get','global',k))==1 for k in keys)
  print('ANDROID_BACK_ANIMATIONS=1x',flush=True)
  check_returns(tag)
 finally:
  for key,val in zip(keys,original):sh('settings','put','global',key,val)

def check_returns(tag):
 # One real Back. Require the previous details UI, with the player gone,
 # before measuring. Do not navigate to Home to recover orientation.
 watch_back('DETAILS_'+tag)
 deadline=time.monotonic()+18
 last=[]
 while time.monotonic()<deadline:
  last=tree()
  if dismiss_immersive_notice(last):continue
  if ('jellyfin' in screen_package(last) and not any(byid('player_view')(n) for n in last)
      and choose(last,square(is_play)) is not None):
   frames=[screenshot()]
   for _ in range(2):
    time.sleep(.65)
    frames.append(screenshot())
   if all(im.width>im.height and (web_fixture_rect(im) if secure_web else film_rect(im)) is None for im in frames):
    print(f'ANDROID_LANDSCAPE_BACK_DETAILS_{tag}={frames[-1].width}x{frames[-1].height} samples=3',flush=True)
    break
  time.sleep(.25)
 else:raise RuntimeError('No landscape details after one Back '+tag+' '+str(sig(last)))
 watch_back('LIBRARY_'+tag)
 find(square(lambda s:'continuar a ver' in s),14,'library after second Back')
 confirm_landscape('BACK_LIBRARY_'+tag)
 watch_back('HOME_'+tag)
 confirm_landscape('BACK_HOME_'+tag)
 find(square(lambda s:s.startswith(('my media','o meu conteudo','a minha biblioteca'))),14,'home after third Back')

def open_library(series):
 names=('series','shows','tv shows') if series else ('filmes','movies','films')
 card=find(square(lambda s:any(s==k or s.startswith(k+' ') for k in names)),12,'library card')
 tap(card)
 find(square(lambda s:'continuar a ver' in s),14,'resume filter')
 nodes=tree()
 assert any('favoritos' in norm(label(n)) for n in nodes)
 assert not any(norm(label(n)) in ('collections','colecoes','tv networks','emissoras','suggestions','sugestoes') for n in nodes)
 confirm_landscape('SERIES' if series else 'MOVIES')
 print('ANDROID_APP_PANEL_OK '+('tvshows' if series else 'movies'),flush=True)
hosted_menu()
auth()
confirm_landscape("HOME")
if secure_native:exercise_auto_rotation()
print("LOGIN_STOCK_OK",flush=True)
if os.environ.get('VIVOAPK_STAGE_MKV')!='1':
 open_library(True)
 sh('input','keyevent','KEYCODE_BACK')
 time.sleep(.8)
open_library(False)
if os.environ.get('VIVOAPK_TEST_ANDROID_WEB')=='1':
 assert web_mp4 or os.environ.get('VIVOAPK_STAGE_MKV')=='1'
 open_item('ordered' if web_mp4 else 'mkv',web=True)
 # Decode the marker from the composited screen, independently of the DOM.
 until=time.monotonic()+20
 matches=0
 frames=0
 seen={}
 heard=False
 while time.monotonic()<until:
  im=screenshot()
  picture=rendered(im)
  frames+=int(picture)
  marker=ocr(im,mkv=True)
  if secure_web and picture and marker=='none':
   marker=ocr(im,mkv=True,bottom=True)
  seen[marker]=seen.get(marker,0)+1
  matches=matches+1 if picture and marker=='pt' else 0
  heard=heard or any(event==b'web-tone' for event,_ in web_lifecycle())
  if matches>=3 and heard:break
  time.sleep(.25)
 if secure_web:
  labels=[event for event,_ in web_lifecycle()]
  print('ANDROID_WEB_PROBE pictures',frames,'markers',seen,'dom',labels.count(b'web-dom-pt'),'active',labels.count(b'web-cue-pt'),flush=True)
 print(f'ANDROID_WEB_MEDIA tone440={heard} pt_frames={matches}',flush=True)
 back_from_player('WEB_MP4' if web_mp4 else 'WEB_32' if secure_web else 'WEB_MKV')
 if not heard or matches<3:raise RuntimeError('Web audio and visible PT not both confirmed')
 sys.exit(0)
if os.environ.get('VIVOAPK_STAGE_MKV')!='1':
 open_item("ordered")
 time.sleep(3)
 for code in ('pt','pt2','off','en'):
  track("ordered",code)
  verify_visible(code)
 back_from_player('MP4')
 print("STOCK_DIRECT_TX3G_VISIBLE=PASS",flush=True)
 sys.exit(0)

# Read the selected track on the decoded picture. A menu check alone missed
# an adjacent-group error. Report only fixed labels, even on failure.
def observe_mkv(code,expected=None):
 last=None
 repeats=0
 for _ in range(12):
  im=screenshot()
  if not rendered(im):continue
  label=ocr(im.crop(PLAYER_BOUNDS),mkv=True)
  repeats=repeats+1 if last==label else 1
  last=label
  if repeats>=3 and (label!='none' or code=='off'):break
  time.sleep(.2)
 print(f'MKV_SCREEN selection={code} marker={last} consecutive={repeats}',flush=True)
 return repeats>=3 and last==(expected or ('none' if code=='off' else code))

open_item("mkv")
time.sleep(3)
quality=os.environ.get("VIVOAPK_QUALITY_CASE")
if quality:
 # Check the displayed language before touching the native popup.
 # The legacy control measures orientation against the previous release.
 natural=os.environ.get('VIVOAPK_NATURAL_MKV_INDEX')=='1'
 if scenario!='baseline-mkv' and (quality in ('auto','4m') or natural):
  if not observe_mkv('initial','pt'):raise RuntimeError('wrong initial MKV subtitle')
 track("mkv","off")
 disabled=observe_mkv("off")
 track("mkv","pt")
 visible=observe_mkv("pt")
 print(f'ANDROID_QUALITY_SCREEN mode={quality} off={disabled} pt={visible}',flush=True)
 if not disabled or ((quality in ("4m","auto") or natural) and not visible):raise RuntimeError("quality test failed")
 if secure_native:
  back_from_player("MKV")
  sys.exit(0)
 sh('input','keyevent','KEYCODE_BACK')
 time.sleep(2)
 sys.exit(0)
checks=[]
for code in ('pt','ro','pl','off'):
 track("mkv",code)
 checks.append(observe_mkv(code))
if not all(checks):raise RuntimeError('MKV SubRip selection did not match the decoded picture')
back_from_player('MKV')
print('STOCK_MKV_SUBRIP_VISIBLE=PASS',flush=True)
