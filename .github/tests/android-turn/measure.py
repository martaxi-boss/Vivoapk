"""Instrument a disposable copy of the stock Android driver. Never change app sources."""
import hashlib
import pathlib
import sys
import shutil

# This code runs in the same scope as the stock UI driver, on the runner only.
PROBE = r'''
import json
import math
turn_case = os.environ['TURN_TEST']
# Device angle refers to an Android display on a portrait-natural handset.
# A negative x gravity vector is the SECOND landscape side, not a portrait.
cases = {
 'upright': (0,0,1),
 'side': (90,90,1),
 'reverse': (270,270,1),
 'half-to-270': (90,270,1),
 'half-to-90': (270,90,1),
 'locked-to-270': (90,270,0),
 'locked-to-90': (270,90,0),
 'locked-reverse': (270,270,0),
 'reverse-to-upright': (270,0,0),
}
initial, final, auto = cases[turn_case]
back_results=[]

def rotation():
 data=sh('dumpsys','window','displays').decode(errors='ignore')
 m=re.search(r'\bmRotation=ROTATION_(0|90|180|270)\b',data)
 assert m,'missing display rotation'
 return int(m[1])

def millis(stamp):
 h,m,s,ms=map(int,re.split('[:.]',stamp))
 return ((h*60+m)*60+s)*1000+ms

def transitions(before):
 after=rotation_history()
 assert before and after and before[-1] in after,'incomplete rotation history'
 rows=[(millis(s),int(a),int(b)) for s,a,b in after if (s,a,b) not in before]
 if not rows:return []
 return [[(t-rows[0][0])%86400000,a,b] for t,a,b in rows]

def tilt(a,b):
 # Simulate turning the handset in its own plane, passing through
 # upright on the way to the other side. Never set display orientation.
 assert a!=b
 for i in range(1,13):
  phase=math.pi*i/12
  if a and b:
   x=(1 if a==90 else -1)*9.78*math.cos(phase)
   y=9.78*math.sin(phase)
   z=.4
  else:
   v=phase/2 if b else (math.pi-phase)/2
   x=(1 if (a or b)==90 else -1)*9.78*math.sin(v)
   y=9.78*math.cos(v)
   z=.4
  reply=adb('emu','sensor','set','acceleration',f'{x:.2f}:{y:.2f}:{z:.2f}')
  assert b'KO' not in reply and b'error' not in reply.lower()
  time.sleep(.095)
 verify_sensor(b)
 time.sleep(1.7)

def verify_sensor(angle):
 readback=adb('emu','sensor','get','acceleration')
 # The emulator prints exact zero as "0", not necessarily "0.0".
 assert b'KO' not in readback and b'error' not in readback.lower()
 vec=[float(x) for x in re.findall(rb'[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?',readback)]
 assert len(vec)==3, ('unexpected acceleration field count',len(vec))
 target={0:(0,9.78),90:(9.78,0),270:(-9.78,0)}[angle]
 assert all(abs(g-want)<.85 for g,want in zip(vec,target)),('unexpected sensor',angle)
 print('TURN_SENSOR',angle,'xyz',tuple(round(v,2) for v in vec),flush=True)

def setup_turn():
 assert secure_native and os.environ.get('GITHUB_ACTIONS')=='true' and serial=='emulator-5554'
 assert adb('emu','avd','name').splitlines()[0]==b'vivo'
 assert sh('getprop','ro.kernel.qemu').strip()==b'1'
 prior=sh('settings','get','system','accelerometer_rotation').strip()
 assert prior in (b'0',b'1')
 def restore():
  try:adb('emu','sensor','set','acceleration','0.5:9.78:0.4')
  finally:sh('settings','put','system','accelerometer_rotation',prior.decode())
 atexit.register(restore)
 sh('settings','put','system','accelerometer_rotation',str(auto))
 assert int(sh('settings','get','system','accelerometer_rotation').strip())==auto
 assert b'KO' not in adb('emu','sensor','set','acceleration','0.50:9.78:0.4')
 time.sleep(.65)
 verify_sensor(0)
 if initial:tilt(0,initial)
 print('TURN_HOME',turn_case,'auto',auto,'angle',rotation(),flush=True)
 assert rotation() in (90,270)

def turn_in_player(tag):
 start=rotation()
 hist=rotation_history()
 base=screenshot()
 base_rect=film_rect(base)
 assert base.width>base.height and base_rect is not None
 def full_picture(img,rect):
  return img.size==base.size and rect is not None and all(abs(x-y)<=28 for x,y in zip(rect,(0,0,img.width,img.height)))
 assert full_picture(base,base_rect),('initial video not full',base_rect)
 if initial!=final:tilt(initial,final)
 verify_sensor(final)
 # A display event can arrive before the surface redraws at its new size.
 # Keep only numeric dimensions and track three consecutive fitted frames.
 begin=time.monotonic()
 consecutive=0
 frames=[]
 for i in range(14):
  image=screenshot()
  film=film_rect(image)
  consecutive=consecutive+1 if full_picture(image,film) else 0
  frames.append([int((time.monotonic()-begin)*1000),image.size,film])
  if consecutive==3:break
  time.sleep(.28)
 print('TURN_FRAMES',json.dumps(dict(base=base_rect,frames=frames,full=consecutive==3)),flush=True)
 measured=rotation()
 print('TURN_FILM',json.dumps(dict(case=turn_case,format=tag,auto=auto,first=start,
   end=measured,gravity=final,events=transitions(hist),picture=film is not None)),flush=True)
 assert film is not None,'synthetic video missing before Back'
 # The asymmetric colour bars must remain at top left in display coordinates.
 print('TURN_BARS',film,flush=True)
 if consecutive!=3:
  print('::warning::Video size did not settle to three full frames after turning')
 assert measured in (90,270) and start in (90,270),'movie not in landscape'
 if initial and start!=initial:
  print('::warning::The native movie started on the opposite landscape side')
 if final and final!=measured:
  print('::warning::Device was turned but the native video did not follow its side')

def observe_turn(where,history,signals):
 rows=transitions(history)
 angle=rotation()
 labels=[(e.decode(),int(t)) for e,t in web_lifecycle() if (e,t) not in signals]
 first=next((t for e,t in labels if e=='turned'),None)
 wide=next((t for e,t in labels if e=='wide' and first is not None and t>=first),None)
 fitted=[e for e,t in labels if e in ('css90','css270','cssOther')]
 # Measure every upright interval strictly between recorded display events.
 initial_angle=rows[0][1] if rows else angle
 assert all(rows[i][2]==rows[i+1][1] for i in range(len(rows)-1))
 assert not rows or rows[-1][2]==angle
 elapsed=sum(t2-t for (t,a,b),(t2,a2,b2) in zip(rows,rows[1:]) if b in (0,180))
 assert all(0<=row[0]<15000 for row in rows) and angle in (90,270)
 outcome=dict(stage=where,case=turn_case,start=initial_angle,end=angle,ms=elapsed,
  opposite=abs(initial_angle-angle)==180,events=rows,
  css=fitted,web_span_ms=(wide-first if wide is not None else None))
 back_results.append(outcome)
 print('TURN_BACK '+json.dumps(outcome,separators=(',',':')),flush=True)
 if outcome['opposite'] or (final and angle!=final):
  print('::warning::The final landscape angle did not match the previous screen or the device')
'''

def build(root, dest):
    src = root / 'ui.py'
    layout = root / 'check_layout.js'
    assert hashlib.sha256(src.read_bytes()).hexdigest() == 'b7848d5e1b7e6f6ca9a35358eb5daec09880444d8ac286524753269f0fe05475'
    assert hashlib.sha256(layout.read_bytes()).hexdigest() == 'cc5d93c2efc6d900481b24ca36cb44b188a0296f0d1af92c98c6508c4c3d530f'
    dest.mkdir(mode=0o700,parents=True,exist_ok=False)
    assert dest.name=='stock'
    ui=src.read_text()
    # Only replace the generic sensor sweep in this separate diagnostic.
    ui=ui[:ui.index('def exercise_auto_rotation():')]+PROBE+'\n'+ui[ui.index('def back_from_player(tag):'):]
    for marker, repl in [
        ('if secure_native:exercise_auto_rotation()', 'if secure_native:setup_turn()'),
        ('  check_returns(tag)\n', '  turn_in_player(tag)\n  check_returns(tag)\n  assert len(back_results)==3\n'),
        (' changed=navigation_evidence(where,history,signals)', ' observe_turn(where,history,signals)\n changed=navigation_evidence(where,history,signals)'),
        ('|web-inclined)', '|web-inclined|css90|css270|cssOther)'),
    ]:
        assert ui.count(marker)==1,marker
        ui=ui.replace(marker,repl)
    compile(ui,'ui.py','exec')
    (dest/'ui.py').write_text(ui)
    js=layout.read_text()
    marker='    if(state !== previous) signal(state)'
    assert js.count(marker)==1
    js=js.replace(marker,marker+"""
    if(state === 'turned' && state !== previous) {
      var m=new DOMMatrixReadOnly(getComputedStyle(document.body).transform)
      signal(m.b > .99 ? 'css90' : m.b < -.99 ? 'css270' : 'cssOther')
    }""")
    (dest/'check_layout.js').write_text(js)
    for name in ('web_audio.js','network_fixture.js'):
        shutil.copyfile(root/name,dest/name)

if __name__=='__main__':
    build(pathlib.Path(sys.argv[1]),pathlib.Path(sys.argv[2]))
