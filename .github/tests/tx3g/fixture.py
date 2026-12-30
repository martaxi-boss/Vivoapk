"""Generate new, local test media. Nothing is fetched from the provider."""
from pathlib import Path
import json
import subprocess as sp
import tempfile

output = Path('src/main/assets')
output.mkdir(exist_ok=True, parents=True)
def ff(*args):
    sp.run(['ffmpeg','-hide_banner','-nostdin','-v','error','-y',*args],check=True)
with tempfile.TemporaryDirectory() as temp:
    cover = Path(temp)/'cover.png'
    ff('-f','lavfi','-i','color=blue:s=64x64','-frames:v','1','-threads','1',str(cover))
    args = ['-f','lavfi','-i','testsrc2=s=320x180:r=15:d=32','-f','lavfi','-i','sine=frequency=310:sample_rate=48000:duration=32','-i',str(cover)]
    maps = ['-map','0:v'] + ['-map','1:a']*5
    meta = []
    for i in range(30):
        path = Path(temp)/f'{i}.srt'
        path.write_text(''.join(f'{n}\n00:00:{n:02d},000 --> 00:00:{n:02d},900\nTRACK-{i+6}-OK\n\n' for n in range(1,31)))
        args += ['-i',str(path)]
        maps += ['-map',f'{i+3}:s:0']
        meta += [f'-metadata:s:s:{i}','language='+('por' if i+6 in (21,22,34) else 'eng')]
    name=str(output/'episode.mp4')
    ff(*args,*maps,'-map','2:v',*meta,'-c:v:0','libx264','-preset','veryfast','-g','15','-c:a','eac3','-b:a','96k','-c:s','mov_text','-c:v:1','copy','-disposition:v:1','attached_pic','-disposition:a:0','0','-disposition:a:1','default',name)
    streams=json.loads(sp.check_output(['ffprobe','-v','error','-show_streams','-of','json',name]))['streams']
    assert [s['codec_name'] for s in streams]==['h264']+['eac3']*5+['mov_text']*30+['png']
    assert streams[36]['disposition']['attached_pic']==1
    for i in (21,22,34):
        assert streams[i]['tags']['language']=='por'
        srt=sp.check_output(['ffmpeg','-v','error','-i',name,'-map',f'0:{i}','-f','srt','-']).decode()
        assert srt.count(f'TRACK-{i}-OK')==30
    print('H264 + 5 EAC3 + 30 TX3G + trailing PNG, Portuguese tracks 21/22/34 confirmed')
