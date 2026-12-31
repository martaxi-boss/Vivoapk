"""Remux the two test signals without re-encoding. Keep subtitle start/end timestamps."""
from pathlib import Path
import sys, subprocess, json

root = Path(sys.argv[1])
def ff(*args):
    subprocess.run(['ffmpeg','-nostdin','-v','error','-y',*args],check=True)
for path in [root/'movie.mkv', root/'episode.mp4']:
    for n in range(2):
        stem = path.stem + str(n)
        ff('-i',path,'-map','0:v:0','-map',f'0:a:{n}','-c','copy','-movflags','+faststart',root/(stem+'.mp4'))
        out = root/(stem+'.srt')
        ff('-i',path,'-map',f'0:s:{n}','-c:s','srt',out)
        def ticks(time):
            h,m,s=time.replace(',','.').split(':')
            return round((float(h)*3600 + float(m)*60 + float(s))*1e7)
        events=[]
        for block in out.read_text(encoding='utf-8-sig').strip().split('\n\n'):
            _, interval, title=block.splitlines()
            start, end = interval.split(' --> ')
            events.append(dict(StartPositionTicks=ticks(start),EndPositionTicks=ticks(end),Text=title))
        assert len(events)==24 and events[9]['Text']==path.stem+'-'+'AB'[n]+'-18'
        (root/(stem+'.json')).write_text(json.dumps(events),encoding='utf8')
        out.unlink()
# Fragmented MP4 for a paced MediaSource feed. The native HLS test uses TS.
ff('-i',root/'episode0.mp4','-map','0:v:0','-map','0:a:0','-c','copy',
   '-f','hls','-hls_time','2','-hls_list_size','0','-hls_segment_type','fmp4',
   '-hls_segment_filename',root/'segment%d.m4s',root/'video.m3u8')
assert (root/'init.mp4').is_file() and (root/'segment7.m4s').is_file()
