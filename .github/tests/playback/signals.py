"""Generate 2 independent VOD titles and a channel locally. No external input."""
from pathlib import Path
import subprocess as sp
import sys
import json
import tempfile
import os

out = Path(sys.argv[1]).absolute()
out.mkdir(parents=True, exist_ok=False)

def ff(*args):
    sp.run(['ffmpeg', '-nostdin', '-v', 'error', '-y', *args], check=True)

with tempfile.TemporaryDirectory() as work:
    for kind, container, subcodec, image in (
        ('movie', 'mkv', 'srt', 'testsrc2'),
        ('episode', 'mp4', 'mov_text', 'testsrc'),
    ):
        src = out / (kind + '.' + container)
        args = ['-f','lavfi','-i',image+'=size=320x180:rate=24:duration=48']
        for hz in (440, 880):
            args += ['-f','lavfi','-i',f'sine=f={hz}:sample_rate=48000:duration=48']
        for letter in 'AB':
            path = Path(work) / (letter+'.srt')
            path.write_text(''.join(f'{n//2+1}\n00:00:{n:02d},000 --> 00:00:{n+1:02d},980\n'
                                    f'{kind}-{letter}-{n:02d}\n\n' for n in range(0,48,2)),encoding='utf8')
            args += ['-i',str(path)]
        ff(*args,'-map','0:v','-map','1:a','-map','2:a','-map','3:s','-map','4:s',
           '-vf',"drawbox=0:0:48:48:white:fill:enable='lt(mod(t,2),1)',drawbox=0:0:48:48:black:fill:enable='gte(mod(t,2),1)'",
           '-c:v','libx264','-threads','2','-preset','veryfast','-pix_fmt','yuv420p',
           '-g','48','-keyint_min','48','-sc_threshold','0','-bf','0','-crf','25',
           '-c:a','aac','-b:a','96k','-ac','2','-c:s',subcodec,
           '-metadata:s:a:0','language=por','-metadata:s:a:1','language=eng',
           '-metadata:s:s:0','language=por','-metadata:s:s:1','language=por',
           '-disposition:s','0','-disposition:a:0','default','-disposition:a:1','0',src)
        streams = json.loads(sp.check_output(['ffprobe','-v','error','-show_streams','-of','json',src]))['streams']
        assert [x['codec_name'] for x in streams]==['h264','aac','aac']+['subrip' if container=='mkv' else 'mov_text']*2
        print('FIXTURE',kind,container,subcodec,'two AAC signals 440Hz 880Hz')
    # Real TS segments. live.py exposes a rolling window with no ENDLIST.
    ff('-i',out/'episode.mp4','-map','0:v:0','-map','0:a:0','-c','copy',
       '-f','hls','-hls_time','2','-hls_list_size','0','-hls_segment_filename',out/'part%d.ts',out/'source.m3u8')
    assert all((out/f'part{i}.ts').stat().st_size>10000 for i in range(23))

# Separate TV preselection case. Same physical positions as the reported
# layout. Keep the two existing dual-audio controls untouched.
if os.getenv('VIVOAPK_TEST_TV'):
    with tempfile.TemporaryDirectory() as work:
        languages = 'eng ara chi hrv por dan dut fil fin fre ger gre hun ind ita jpn kor may nob pol rum rus spa swe tha'.split()
        args = ['-f','lavfi','-i','color=blue:s=1904x944:r=24:d=66',
                '-f','lavfi','-i','sine=f=440:sample_rate=48000:duration=66']
        for lang,text in [('eng','TEST ENGLISH'),('por','TESTE PORTUGUES')]:
            path = Path(work) / (lang + '.srt')
            path.write_text(f'1\n00:00:01,000 --> 00:00:18,000\n{text} INICIO\n\n'
                            f'2\n00:00:26,000 --> 00:00:49,000\n{text} DEPOIS\n\n',encoding='utf8')
            args += ['-i',str(path)]
        maps=['-map','0:v','-map','1:a']
        meta=['-metadata:s:a:0','language=eng','-disposition:a:0','default']
        for i,lang in enumerate(languages):
            maps += ['-map', '3:s:0' if lang == 'por' else '2:s:0']
            meta += [f'-metadata:s:s:{i}','language='+lang, f'-disposition:s:{i}','0']
        src=out/'04-tv-subrip.mkv'
        ff(*args,*maps,*meta,'-c:v','libx264','-threads','2','-preset','veryfast','-g','48',
           '-bf','0','-pix_fmt','yuv420p','-c:a','aac','-ac','6','-b:a','192k','-c:s','srt',src)
        streams=json.loads(sp.check_output(['ffprobe','-v','error','-show_streams','-of','json',src]))['streams']
        assert len(streams)==27 and streams[1]['channels']==6
        assert streams[6]['codec_name']=='subrip' and streams[6]['tags']['language']=='por'
        assert streams[1]['tags']['language']==streams[2]['tags']['language']=='eng'
        print('TV_SUBRIP_FIXTURE_OK streams=27 audio=eng/5.1 en=2 pt=6')
