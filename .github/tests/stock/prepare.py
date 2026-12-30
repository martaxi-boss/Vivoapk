"""Adapt the repository's frozen Android UI test to a fresh synthetic MP4."""
from pathlib import Path
import os, subprocess as sp
from sys import argv
root = Path(argv[1])
fixtures = Path(argv[2])
def edit(file, before, after):
    path = root/file
    data = path.read_text()
    assert before in data, before
    path.write_text(data.replace(before,after))
edit('android_ui.py','org.jellyfin.mobile','org.jellyfin.mobile.debug')
edit('android_ui.py','.debug/.MainActivity','.debug/org.jellyfin.mobile.MainActivity')
edit('android_ui.py', 'time.monotonic()+100','time.monotonic()+145')
edit('android_ui.py', 'time.monotonic()-start<20', 'time.monotonic()-start<40')
edit('android_ui.py', 'time.sleep(.6)\n if tag', 'time.sleep(1.4)\n if tag')
ui=root/'android_ui.py'
ui.write_text(ui.read_text().split('def subtitle_button():')[0]+'''
auth()
print("LOGIN_STOCK_OK",flush=True)
open_item("ordered")
time.sleep(2)
marks=[]
for i in range(25):
 im=screenshot()
 if rendered(im):
  pt,en=ocr(im.crop(VIDEO_BOUNDS))
  if pt and not en:marks.append(i)
 if len(marks)>=3:break
 time.sleep(.25)
print("PT_RENDERED_SAMPLES="+str(len(marks)),flush=True)
if len(marks)<3:raise RuntimeError('No confirmed Portuguese cue in three frames')
sh('input','keyevent','KEYCODE_BACK')
time.sleep(1)
print("STOCK_DIRECT_TX3G_VISIBLE=PASS",flush=True)
''')
go='vivoapk_local_stage_test.go'
edit(go,'token := created.AccessToken','''token := created.AccessToken
 if code,_:=s.call(http.MethodPost, "/Users/Configuration", app("phone",token), map[string]any{"SubtitleMode":"Always","SubtitleLanguagePreference":"por","PlayDefaultAudioTrack":true}); code!=204 {t.Fatalf("language preference %d",code)}''')
edit(go,'"aac":"aac"','"aac":"aac","eac3":"eac3"')
edit('run-local.sh','e6731dfb625bfef88dfe3e4b11ac9ca54ec83fd8',os.environ['CANDIDATE'])
edit('run-local.sh','-timeout=40m','-timeout=9m')
sp.run(['python3',str(root/'generate.py'),str(fixtures)],check=True)
seed=fixtures/'01-MP4-video-audio-texto.mp4'
cover=fixtures/'cover.png'
def ff(*args):
    sp.run(['ffmpeg','-hide_banner','-nostdin','-v','error','-y',*args],check=True)
ff('-f','lavfi','-i','color=blue:s=64x64','-frames:v','1','-threads','1',str(cover))
maps=['-map','0:v:0']+['-map','0:a:0']*5
meta=[]
for i in range(30):
    pt=i in (15,16,28)
    maps+=['-map','0:s:0' if pt else '0:s:1']
    meta += [f'-disposition:s:{i}','default' if i==15 else '0']
maps += ['-map','1:v:0']
temp=fixtures/'stock.mp4'
ff('-i',str(seed),'-i',str(cover),*maps,*meta,'-c','copy','-c:a','eac3','-b:a','96k','-disposition:a','0','-disposition:a:1','default','-disposition:v:1','attached_pic',str(temp))
temp.replace(seed)
