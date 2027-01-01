"""Measure language markers in the official Android app. Generated content only."""
import ast,os,time
from pathlib import Path
from PIL import ImageOps
import native as n

def observe(call):
 assert os.environ.get('PROJECT')=='polyfin' and os.environ.get('CLIENT')=='android'
 fmt=os.environ['FORMAT']
 assert fmt in ('mp4','mkv')
 src=(Path(__file__).parent.parent/'stock'/'ui.py').read_text()
 tree=ast.parse(src)
 keep=('ocr','track','pixel_stats','film_rect')
 tree.body=[x for x in tree.body if isinstance(x,ast.FunctionDef) and x.name in keep]
 assert len(tree.body)==len(keep)
 n.ImageOps=ImageOps
 exec(compile(tree,'stock/ui.py','exec'),n.__dict__)
 n.adb('emu','sensor','set','acceleration','9.78:0.2:0.4')
 time.sleep(2.4)
 n.screen('test-picture')
 def playing():
  sessions=call('/Sessions',quiet=True)
  for s in sessions or []:
   if not s.get('NowPlayingItem'):continue
   p=s.get('PlayState') or {}
   print('SESSION',fmt,p.get('PlayMethod'),p.get('SubtitleStreamIndex'),round((p.get('PositionTicks') or 0)/1e7,1),flush=True)
   return
  print('SESSION',fmt,'not-reported',flush=True)
 end=time.monotonic()+22
 while True:
  im=n.screenshot()
  rect=n.film_rect(im)
  if im.width>im.height and rect:break
  if time.monotonic()>end:
   playing()
   print('PICTURE',im.size,n.pixel_stats(im))
   raise RuntimeError('unconfirmed picture')
  time.sleep(.5)
 n.VIDEO_BOUNDS=rect
 n.PLAYER_BOUNDS=n.bbox(n.find(n.byid('player_view'),7,'native'))
 print('PICTURE',im.size,rect,n.PLAYER_BOUNDS)
 playing()
 codes=('pt','pt2','en','off') if fmt=='mp4' else ('pt','ro','pl','off')
 measured=0
 for code in codes:
  try:n.track(fmt,code)
  except RuntimeError:
   print('OBS',fmt,code,'selection-unconfirmed')
   playing()
   break
  values=[];light=[]
  for i in range(8):
   im=n.screenshot()
   if min(n.pixel_stats(im))>40:
    crop=im.crop(n.PLAYER_BOUNDS)
    if fmt=='mkv':value=n.ocr(crop,mkv=True)
    else:value=','.join(k for k,v in zip(('pt2','pt','en'),n.ocr(crop)) if v) or 'none'
    field=crop.crop((crop.width//8,crop.height//2,crop.width*7//8,crop.height))
    light.append(sum(field.convert('L').histogram()[180:]))
    values.append(value)
    if len(values)>=3 and len(set(values[-3:]))==1 and (value!='none' or code=='off' or i>=5):break
   time.sleep(.22)
  playing()
  final=values[-1] if len(values)>=3 and len(set(values[-3:]))==1 else 'inconclusive'
  print('OBS',fmt,code,'samples',values,'observed',final,'light-pixels',light,flush=True)
  if final!='inconclusive':measured+=1
 print('SUMMARY',fmt,'stable observations',measured,'of',len(codes),flush=True)
 if measured!=len(codes):raise RuntimeError('incomplete measurements')
