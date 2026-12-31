"""MP4 renditions for AVPlayer. Copy AAC and AVC. Convert SubRip to timed text."""
from pathlib import Path
import subprocess as sp
import sys
root=Path(sys.argv[1])
for path in [root/'movie.mkv', root/'episode.mp4']:
    for n in (0,1):
        output=root/(path.stem+str(n)+'.mp4')
        sp.run(['ffmpeg','-nostdin','-v','error','-y','-i',path,'-map','0:v:0','-map',f'0:a:{n}',
                '-map','0:s:0','-map','0:s:1','-c','copy','-c:s','mov_text',
                '-disposition:a:0','default','-disposition:s','0',
                '-metadata:s:s:0','language=por','-metadata:s:s:1','language=por',
                '-movflags','+faststart',output],check=True)
        for t in (0,1):
            cues=sp.check_output(['ffmpeg','-nostdin','-v','error','-i',output,'-map',f'0:s:{t}',
                                  '-c:s','srt','-f','srt','-']).decode()
            assert path.stem+'-'+'AB'[t]+'-18' in cues
