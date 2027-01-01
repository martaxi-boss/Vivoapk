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
variant = os.environ['TURN_VARIANT']
assert variant in ('original','sensor')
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
 if initial:assert rotation()==initial,'wrong starting side at Home'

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
 assert not initial or start==initial,'wrong initial player side'
 assert not final or final==measured,'wrong player side after turning'
 return measured

def observe_turn(where,history,signals):
 rows=transitions(history)
 angle=rotation()
 labels=[(e.decode(),int(t)) for e,t in web_lifecycle() if (e,t) not in signals]
 first=next((t for e,t in labels if e=='turned'),None)
 wide=next((t for e,t in labels if e=='wide' and first is not None and t>=first),None)
 fitted=[e for e,t in labels if e in ('css90','css270','cssOther')]
 # Independent readings: WebView screen angle plus the computed transform
 # of the actual page. Include changes between the regular measurements.
 samples=[(e,t) for e,t in labels if e.startswith(('pageat','flipped','unfitted'))]
 changes=[(e,t-samples[0][1]) for i,(e,t) in enumerate(samples) if not i or samples[i-1][0]!=e]
 # Measure every upright interval strictly between recorded display events.
 initial_angle=rows[0][1] if rows else angle
 assert all(rows[i][2]==rows[i+1][1] for i in range(len(rows)-1))
 assert not rows or rows[-1][2]==angle
 elapsed=sum(t2-t for (t,a,b),(t2,a2,b2) in zip(rows,rows[1:]) if b in (0,180))
 wrong_ms=sum(t2-t for (t,a,b),(t2,a2,b2) in zip(rows,rows[1:]) if final and abs(b-final)==180)
 assert all(0<=row[0]<15000 for row in rows) and angle in (90,270)
 verify_sensor(final)
 assert int(sh('settings','get','system','accelerometer_rotation').strip())==auto
 outcome=dict(stage=where,case=turn_case,start=initial_angle,end=angle,ms=elapsed,
  page=changes,readings=len(samples),
  opposite_ms=wrong_ms if angle==final else None,
  opposite=abs(initial_angle-angle)==180,events=rows,
  css=fitted,web_span_ms=(wide-first if wide is not None else None))
 back_results.append(outcome)
 print('TURN_BACK '+json.dumps(outcome,separators=(',',':')),flush=True)
 if outcome['opposite'] or (final and angle!=final):
  print('::warning::The final landscape angle did not match the previous screen or the device')

def verify_return(player_angle):
 assert len(back_results)==3
 expected=final or player_angle
 sides=[r['end'] for r in back_results]
 correct=sides==[expected]*3
 stable=all(not r['events'] for r in back_results)
 print('TURN_RESULT',variant,json.dumps(dict(case=turn_case,expected=expected,
   actual=sides,side_ok=correct,continuous=stable)),flush=True)
 if variant=='sensor':
  assert correct,'a menu settled on the wrong side'
  for r in back_results:
   assert r['readings']>=2 and r['page'][-1][0]=='pageat'+str(expected),'wrong or missing final page orientation'
   if any(label not in ('pageat'+str(expected),'flipped'+str(expected)) for label,t in r['page']):
    print('::warning::An intermediate WebView sample did not match the final side')
  if final and back_results[0]['opposite_ms']:
   assert any(e=='flipped'+str(expected) for e,t in back_results[0]['page']),'no page compensation during the inversion'
  assert not any(r['events'] for r in back_results[1:]),'rotation between menus'
  if final:assert not any(b in (0,180) for r in back_results for _,a,b in r['events'])
  if not stable:print('::warning::An Android window rotation was still recorded on Back')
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
        ('  check_returns(tag)\n', '  player_angle=turn_in_player(tag)\n  check_returns(tag)\n  verify_return(player_angle)\n'),
        (' changed=navigation_evidence(where,history,signals)', ' observe_turn(where,history,signals)\n changed=navigation_evidence(where,history,signals)'),
        ('|web-inclined)', '|web-inclined|css90|css270|cssOther|pos90|neg90|pos270|neg270|neutral|pageat90|pageat270|flipped90|flipped270|unfitted)'),
    ]:
        assert ui.count(marker)==1,marker
        ui=ui.replace(marker,repl)
    compile(ui,'ui.py','exec')
    (dest/'ui.py').write_text(ui)
    js=layout.read_text()
    # Measure geometry independently of the CSS selector, sensor logic and
    # Android display history. Record transitions and periodic confirmations.
    anchor='    if (state === previous && now - last < 240) return'
    assert js.count(anchor)==1
    js=js.replace('  function measure(now) {', '  var lastSide, reported=-Infinity\n  function measure(now) {')
    js=js.replace(anchor,"""    var tx=getComputedStyle(document.body).transform
    var mat=tx==='none'?new DOMMatrixReadOnly():new DOMMatrixReadOnly(tx)
    var css=Math.round(Math.atan2(mat.b,mat.a)*180/Math.PI)
    var net=(screen.orientation.angle+css+360)%360
    var side=fits && wide && (net===90 || net===270)
      ? (Math.abs(css)===180?'flipped':'pageat')+net : 'unfitted'
    if (side!==lastSide || now-reported>250) {
      signal(side)
      lastSide=side
      reported=now
    }
"""+anchor)
    # Independent observation of the signed axis and WebView angle. No
    # bridge calls, raw sensor data, display changes or screen contents.
    js+="""
;(function () {
  if (location.hostname !== '127.0.0.1') return
  var previous
  addEventListener('devicemotion', function (e) {
    var g=e.accelerationIncludingGravity, a=screen.orientation.angle
    var current=g && Math.abs(g.x)>=7 && Math.abs(g.y)<=.35*Math.abs(g.x) && (a===90 || a===270)
      ? (g.x>0?'pos':'neg') + a : 'neutral'
    if (previous!==current) console.info('LAYOUT_PROBE '+current+' '+Date.now())
    previous=current
  })
})()
"""
    marker='    if(state !== previous) signal(state)'
    assert js.count(marker)==1
    js=js.replace(marker,marker+"""
    if(state === 'turned' && state !== previous) {
      var m=new DOMMatrixReadOnly(getComputedStyle(document.body).transform)
      signal(m.b > .99 ? 'css90' : m.b < -.99 ? 'css270' : 'cssOther')
    }""")
    (dest/'check_layout.js').write_text(js)
    # Stay in the standard Settings UI in the fresh AVD. After cold boot
    # the first tap can be lost and Documents may open an empty Recent list.
    # Retry only navigation, before any certificate has been selected.
    setup=root/'https_fixture.py'
    assert hashlib.sha256(setup.read_bytes()).hexdigest()=='9b1074b53f3263236e4b4e4923444417d2e19549212e54c5f80039b7147824d6'
    tls=setup.read_text()
    start=tls.index("shell('am', 'start', '-W'")
    end=tls.index("choose('ca',",start)
    settings=tls[start:end]
    tls=tls[:start]+"""time.sleep(2)
for attempt in range(2):
    try:
"""+''.join('        '+line for line in settings.splitlines(True))+"""        break
    except RuntimeError as err:
        if attempt or str(err)!='missing loopback certificate step install':
            raise
        shell('input','keyevent','KEYCODE_HOME')
        time.sleep(2)
"""+tls[end:]
    tls=tls.replace('        nodes = screen()\n','''        nodes = screen()
        if step=='fixture' and attempt==4 and any(n.get('resource-id','').endswith('/empty') for n in nodes):
            choose('roots', {'show roots', 'show navigation drawer'})
            choose('downloads', {'downloads'})
            continue
''')
    compile(tls,'https_fixture.py','exec')
    (dest/'https_fixture.py').write_text(tls)
    for name in ('web_audio.js','network_fixture.js'):
        shutil.copyfile(root/name,dest/name)

if __name__=='__main__':
    build(pathlib.Path(sys.argv[1]),pathlib.Path(sys.argv[2]))
