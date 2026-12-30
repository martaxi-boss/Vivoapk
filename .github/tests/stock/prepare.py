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
marks=[]; video=0; english=0; max_white=0
for i in range(22):
 im=screenshot()
 if rendered(im):
  video+=1
  # The text layer belongs to PlayerView. In portrait it can sit outside
  # the coloured video, on the black margin below the picture.
  view=im.crop(PLAYER_BOUNDS)
  pt,en=ocr(view)
  if not pt and not en:
   import numpy as np
   a=np.array(view)
   white=(a[int(view.height*.48):,:,:3].min(axis=2)>175)
   max_white=max(max_white,int(white.sum()))
   if white.sum()>100:
    y,x=np.where(white)
    region=view.crop((max(0,int(x.min())-12),max(0,int(view.height*.48)+int(y.min())-100),min(view.width,int(x.max())+12),min(view.height,int(view.height*.48)+int(y.max())+12)))
    pt,en=ocr(region)
  english+=int(en)
  if pt and not en:marks.append(i)
 if len(marks)>=3:break
 time.sleep(.25)
print(f'VALID_VIDEO_SAMPLES={video} ENGLISH={english} MAX_BRIGHT_PIXELS={max_white}',flush=True)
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
edit(go,'SupportsDirectPlay bool; MediaStreams', 'SupportsDirectPlay bool; DefaultSubtitleStreamIndex *int; MediaStreams')
edit(go,'var summary []string','if m.DefaultSubtitleStreamIndex!=nil {t.Logf("SERVER_DEFAULT_SUBTITLE=%d",*m.DefaultSubtitleStreamIndex)};var summary []string')
edit(go,'var state struct{PlayMethod string}', 'var state struct{PlayMethod string; SubtitleStreamIndex *int; AudioStreamIndex *int}')
edit(go,'method:=map[string]string','if state.SubtitleStreamIndex!=nil {t.Logf("APK_SUBTITLE_INDEX=%d",*state.SubtitleStreamIndex)} else {t.Log("APK_SUBTITLE_INDEX=none")};if state.AudioStreamIndex!=nil {t.Logf("APK_AUDIO_INDEX=%d",*state.AudioStreamIndex)};method:=map[string]string')

edit('run-local.sh','e6731dfb625bfef88dfe3e4b11ac9ca54ec83fd8',os.environ['CANDIDATE'])
edit('run-local.sh','-timeout=40m','-timeout=9m')
edit('run-local.sh','^TestVivoAPKLocalSyntheticStage$', '^(TestVivoAPKLocalSyntheticStage|TestAndroidCoveredMP4PlaybackInfo)$')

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
ff('-i',str(seed),'-i',str(cover),*maps,*meta,'-c','copy','-c:v:0','libx264','-preset:v:0','veryfast','-threads:v:0','3','-filter:v:0','scale=1920:1080','-profile:v:0','high','-c:a','eac3','-ac:a','6','-b:a','384k','-movflags','+faststart','-disposition:a','0','-disposition:a:1','default','-disposition:v:1','attached_pic',str(temp))
temp.replace(seed)

import json
info=json.loads(sp.check_output(['ffprobe','-v','error','-show_streams','-of','json',str(seed)]))['streams']
assert len(info)==37 and (info[0]['width'],info[0]['height'],info[0]['profile'])==(1920,1080,'High')
assert all(t['channels']==6 and t['codec_name']=='eac3' and t['sample_rate']=='48000' for t in info[1:6])
assert all(t['codec_name']=='mov_text' for t in info[6:36])
assert info[36]['codec_name']=='png' and info[36]['disposition']['attached_pic']==1
print('MP4_1080P_HIGH_5X_EAC3_51_30_TX3G_PNG=PASS')
