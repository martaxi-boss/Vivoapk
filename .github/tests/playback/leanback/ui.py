#!/usr/bin/env python3
"""Operate ONLY the fresh local Android emulator, using the official app UI.
No UI dumps, credentials, device logs or screenshots are uploaded.
"""
import io, os, re, subprocess as sp, sys, time, unicodedata, xml.etree.ElementTree as ET
from pathlib import Path
from urllib.parse import urlsplit
from PIL import Image,ImageOps
BASE,USER=sys.argv[1:3]
PW=sys.stdin.readline().rstrip('\n')
addr=urlsplit(BASE)
assert addr.hostname=='127.0.0.1' and addr.scheme=='http' and len(PW)>=20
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
def input_text(n,value):
 assert re.fullmatch(r'[A-Za-z0-9:/.-]+',value)
 tap(n);sh('input','keyevent','KEYCODE_MOVE_END');sh('input','text',value)
def keyboard_showing():
 raw=adb('shell','dumpsys','input_method',check=False).decode(errors='ignore')
 return bool(re.search(r'(?:mInputShown|mIsInputViewShown)=true\b',raw))
def screenshot():
 return Image.open(io.BytesIO(adb('exec-out','screencap','-p'))).convert('RGB')
def pixel_stats(im):
 import numpy as np
 arr=np.array(im.resize((300,180))).astype(int)
 def count(color):return int(((abs(arr-color).max(axis=2)<25)).sum())
 return count([236,57,129]),count([24,180,114])
def rendered(im):return min(pixel_stats(im))>40
def ocr(im, mkv=False):
 # Full output is intentionally never logged, only presence/absence of fixed cues.
 small=im.crop((0,int(im.height*.26),im.width,im.height))
 x=ImageOps.grayscale(small);x=x.point(lambda p:255 if p>132 else 0)
 zz=io.BytesIO();x.save(zz,'PNG')
 out=sp.run(['tesseract','stdin','stdout','--psm','11'],input=zz.getvalue(),capture_output=True,timeout=7).stdout.decode(errors='replace').upper()
 simple=re.sub('[^A-Z0-9]','',out)
 if mkv:
  markers={'pl':('POLSKI','PL03'),'pt':('PORTUGUES','PT01'),'ro':('ROMANA','RO04'),'other':('CONTROL',)}
  return ','.join(k for k,words in markers.items() if any(word in simple for word in words)) or 'none'
 return ('SEGUNDA' in simple or ('LEGENDA' in simple and 'BRASIL' in simple), 'PORTUGUES' in simple or ('TESTE' in simple and 'PT01' in simple),'ENGLISH' in simple or ('TEST' in simple and 'EN02' in simple))

pkg="org.jellyfin.androidtv"
def key(name):
 sh('input','keyevent','KEYCODE_'+name)
def ident(node):
 return node.get('resource-id','').split('/')[-1]
def controls():
 return [x for x in tree() if x.get('package')==pkg]
def has(ns,id):
 return choose(ns,byid(id))
def activate(n):
 if n.get('focused')=='true' and not n.get('class','').endswith('EditText'):
  key('DPAD_CENTER')
 else:
  tap(n)
def note(ns):
 names=sorted({ident(n) for n in ns if re.fullmatch('[a-zA-Z0-9_]{2,45}',ident(n))})
 # Only whitelist literal fixture labels. Never print an entire UI or form.
 words=sorted({w for w in ('connect','add server','select server','enter manually','help','sign in','user','select','add user','login','invalid','outdated','connection','error','username','password','unable','cannot','failed','unsupported','version','update','music','movies','filmes','series','shows','03 mkv','home','next','ok','play','resume','retry','skip','subtitles','options','library','settings','audio','empty') if any(w in norm(label(n)) for n in ns if not n.get('class','').endswith('EditText') and n.get('password')!='true')})
 return '/'.join(names[:35])+' '+' '.join(words)
def fill(n,value):
 assert n.get('class','').endswith('EditText') and re.fullmatch(r'[A-Za-z0-9:/.-]+',value)
 tap(n)
 time.sleep(.45)
 key('MOVE_END')
 sh('input','keycombination','KEYCODE_CTRL_LEFT','KEYCODE_A')
 sh('input','text',value)
 time.sleep(.4)
 if keyboard_showing(): key('BACK')
 time.sleep(.4)
def wait_id(name):
 for _ in range(5):
  n=has(controls(),name)
  if n is not None:return n
 raise RuntimeError('Missing field '+name)
def captions(language):
 # The official app opens a PopupMenu. Check each label after scrolling.
 # Some TV images do not handle KEYCODE_MOVE_END on an Android ListView.
 key("CAPTIONS")
 time.sleep(.65)
 def entry(n):
  v=norm(label(n))
  if language=="off":return v in ("none","off","no subtitles","nenhum","desligado")
  return 'portugu' in v or bool(re.search(r'\b(?:pt|por)\b',v))
 for i in range(10):
  ns=controls()
  found=choose(ns,entry)
  if found is not None:
   print("TV_MENU",language,"found",flush=True)
   tap(found)
   return
  rows=[n for n in ns if ident(n) in ("title","radio","content") or n.get("checkable")=="true"]
  if not rows:
   print("TV_MENU_STATE",note(ns),flush=True)
   if i==0:
    key("DPAD_UP")
    time.sleep(.6)
    key("CAPTIONS")
    time.sleep(.6)
    continue
   button=choose(ns,square(lambda v:v in ('subtitles','subtitle track','closed captions')))
   if button is not None:
    activate(button)
    time.sleep(.55)
    continue
   raise RuntimeError("Caption menu unavailable")
  titles=[norm(label(n)) for n in ns if ident(n)=="title" and label(n)]
  first=any(v in ("none","off","no subtitles","nenhum","desligado") for v in titles)
  # Only print known markers, never menu contents or input fields.
  known=[w for w in ("english","dutch","greek","japanese","polish","romanian","turkish","vietnamese","subrip") if any(w in v for v in titles)]
  print("TV_MENU_SCROLL",language,len(titles),first,known,flush=True)
  if language=="off":key("MOVE_HOME")
  else:
   # The controlled MKV has 29 tracks, with Portuguese at position 21.
   # Approach that region, then select only the matching visible label.
   if first and i<=1:
    sh('input','keyevent',*(['KEYCODE_DPAD_DOWN']*18))
   elif "vietnamese" in known or "turkish" in known or i>=6:
    sh('input','keyevent',*(['KEYCODE_DPAD_UP']*4))
   else:
    sh('input','keyevent',*(['KEYCODE_DPAD_DOWN']*4))
  time.sleep(.55)
 raise RuntimeError("No matching caption row "+language)
def check_picture(expected):
 time.sleep(2.4)
 consecutive=0
 seen=[]
 for i in range(12):
  im=screenshot()
  if rendered(im):
   code=ocr(im,True)
   seen.append(code)
   consecutive=consecutive+1 if code==expected else 0
   if consecutive>=3:break
  time.sleep(.3)
 print("TV_CAPTION_SAMPLES",expected,','.join(seen),flush=True)
 if consecutive<3:raise RuntimeError('No confirmed frames for '+expected)
def verify():
 assert 'android.software.leanback' in sh('pm','list','features').decode()
 adb('reverse','tcp:28096','tcp:'+str(addr.port))
 sh('am','start','-W','-n',pkg+'/.ui.startup.StartupActivity')
 sent=False
 nav=0
 last_action=0
 last=''
 until=time.monotonic()+145
 while time.monotonic()<until:
  if sent:
   im=screenshot()
   if rendered(im):
    print("TV_SCREEN_VIDEO=PASS",flush=True)
    check_picture("pt")
    captions("off")
    check_picture("none")
    captions("pt")
    check_picture("pt")
    print("TV_NATIVE_CAPTIONS_PASS",flush=True)
    key("DPAD_CENTER")
    time.sleep(.65)
    key("BACK")
    time.sleep(1)
    if rendered(screenshot()): key("BACK")
    time.sleep(1)
    if rendered(screenshot()): key("BACK")
    time.sleep(1)
    if rendered(screenshot()):raise RuntimeError('TV failed to exit playback')
    print("TV_OFFICIAL_PLAY_AND_EXIT=PASS",flush=True)
    return
  ns=controls()
  sig=note(ns)
  if last!=sig:
   print("TV_SCREEN",sig,flush=True)
   last=sig
  def one(id):return has(ns,id)
  def bytext(fn):return choose(ns,square(fn))
  if one('address') is not None:
   fill(one('address'),'http://127.0.0.1:28096')
   activate(wait_id('confirm'))
  elif one('enter_server_address') is not None:
   activate(one('enter_server_address'))
  elif one('username') is not None and one('password') is not None and not sent:
   fill(one('username'),USER)
   fill(wait_id('password'),PW)
   activate(wait_id('confirm'))
   sent=True
  elif one('use_credentials') is not None and not sent:
   activate(one('use_credentials'))
  elif one('add_user_button') is not None and not sent:
   activate(one('add_user_button'))
  elif sent and ns and time.monotonic()-last_action>4:
   # Televisions focus a Leanback row independently of touch. Use the same
   # DPAD and media buttons as the remote. The only movie is the local MKV.
   def focused_text(word):
    return any(n.get("focused")=="true" and any(word in norm(label(k)) for k in n.iter("node")) for n in ns)
   movie=bytext(lambda x:'03 mkv' in x)
   play=bytext(lambda x:x in ('play','play movie','resume','reproduzir','play from beginning','play from start'))
   home=bytext(lambda x:x in ('home','movies','filmes','tv shows')) is not None
   print("TV_FOCUS",nav,"home",home,"movie",movie is not None,"play",play is not None,
         "tile",focused_text('03 mkv'),"library",focused_text('movies'),
         "focus",[(ident(x),x.get("class","").split('.')[-1],bbox(x)) for x in ns if x.get("focused")=="true"][:3],flush=True)
   if play is not None and not home and nav<7:
    key("MEDIA_PLAY")
   elif movie is not None and nav<7:
    if nav==0 and home and not focused_text('03 mkv'):
     key("DPAD_DOWN")
     time.sleep(1.0)
     key("MEDIA_PLAY")
    elif nav in (1,4):
     key("DPAD_CENTER")
    elif nav==3:
     tap(movie)
     time.sleep(1)
     key("MEDIA_PLAY")
    else:key("MEDIA_PLAY")
   elif home and nav==0:
    key("DPAD_CENTER")
   elif bytext(lambda x:x=='skip') is not None:
    activate(bytext(lambda x:x=='skip'))
   else:
    time.sleep(.5)
    continue
   nav+=1
   last_action=time.monotonic()
  time.sleep(1.0)
 raise RuntimeError('TV controls timed out')
try:
 verify()
finally:
 adb('reverse','--remove','tcp:28096',check=False)
