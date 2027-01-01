#!/usr/bin/env python3
"""Make three synthetic subtitle selection fixtures; no network or other data."""
import argparse
import json
from pathlib import Path
import subprocess as sp
import tempfile

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('output', type=Path, help='new directory for generated files')
p.add_argument('--ffmpeg', default='ffmpeg')
p.add_argument('--ffprobe', default='ffprobe')
a = p.parse_args()
a.output.mkdir(parents=True, exist_ok=False)

def call(program, args):
    return sp.run([program, *args], check=True, stdout=sp.PIPE).stdout

def ff(args):
    return call(a.ffmpeg, ['-nostdin', '-hide_banner', '-loglevel', 'error', *args])

cues = [('por', 'TESTE PORTUGUES PT-01', '00:00:02,000', '00:01:07,000'),
        ('eng', 'TEST ENGLISH EN-02', '00:00:02,000', '00:01:07,000')]
with tempfile.TemporaryDirectory() as work:
    work = Path(work)
    media = work / 'image-and-audio.mp4'
    ff(['-f', 'lavfi', '-i', 'color=c=0x18334e:s=480x270:r=24:d=70',
        '-f', 'lavfi', '-i', 'sine=frequency=440:sample_rate=48000:duration=70',
        '-vf', 'drawbox=x=12:y=12:w=120:h=40:color=0xec3981:t=fill,drawbox=x=150:y=12:w=120:h=40:color=0x18b472:t=fill', '-c:v', 'libx264', '-preset', 'fast', '-pix_fmt', 'yuv420p', '-c:a', 'aac', str(media)])
    for lang, line, start, end in cues:
        (work / f'{lang}.srt').write_text(f'1\n{start} --> {end}\n{line}\n\n', encoding='utf-8')
    result = {}
    for filename, order, codec, expected in (
        ('01-MP4-video-audio-texto.mp4', ['0:v:0', '0:a:0', '1:s:0', '2:s:0'], 'mov_text', ['video','audio','subtitle','subtitle']),
        ('02-MP4-video-texto-audio.mp4', ['0:v:0', '1:s:0', '0:a:0', '2:s:0'], 'mov_text', ['video','subtitle','audio','subtitle']),
        ('03-MKV-SUBRIP-controlo.mkv', ['0:v:0', '0:a:0', '1:s:0', '2:s:0'], 'srt', ['video','audio','subtitle','subtitle']),
    ):
        path = a.output / filename
        mapped = [arg for stream in order for arg in ('-map', stream)]
        ff(['-i', str(media), '-i', str(work/'por.srt'), '-i', str(work/'eng.srt'),
            *mapped, '-c', 'copy', '-c:s', codec, '-metadata:s:s:0', 'language=por',
            '-metadata:s:s:1', 'language=eng', '-disposition:s:0', '0', '-disposition:s:1', '0', str(path)])
        streams = json.loads(call(a.ffprobe, ['-v', 'error', '-show_streams', '-of', 'json', str(path)]))['streams']
        assert [x['codec_type'] for x in streams] == expected, filename
        text = [x for x in streams if x['codec_type'] == 'subtitle']
        for stream, (lang, expected_cue, _, _) in zip(text, cues, strict=True):
            assert stream['codec_name'] == ('subrip' if codec == 'srt' else 'mov_text'), stream
            assert stream['tags']['language'] == lang, stream
            if codec == 'mov_text':
                assert stream['codec_tag_string'] == 'tx3g', stream
            clip = ff(['-i', str(path), '-map', f"0:{stream['index']}", '-c:s', 'srt', '-f', 'srt', '-']).decode()
            assert expected_cue in clip, clip
        result[filename] = [{'index': x['index'], 'type': x['codec_type'], 'codec': x['codec_name'],
                             'tag':x['codec_tag_string'], 'language': x.get('tags', {}).get('language')} for x in streams]

fixtures=a.output
seed=fixtures/'01-MP4-video-audio-texto.mp4'
cover=fixtures/'cover.png'
def ff(*args):
    sp.run(['ffmpeg','-hide_banner','-nostdin','-v','error','-y',*args],check=True)
ff('-f','lavfi','-i','color=blue:s=64x64','-frames:v','1','-threads','1',str(cover))
second=fixtures/'second.srt'
second.write_text("1\n00:00:02,000 --> 00:01:07,000\nSEGUNDA LEGENDA BRASIL PT02\n",encoding='utf-8')
maps=['-map','0:v:0']+['-map','0:a:0']*5
meta=[]
for i in range(30):
    pt=i in (15,16,28)
    maps+=['-map','2:s:0' if i==16 else '0:s:0' if pt else '0:s:1']
    meta += [f'-disposition:s:{i}','0']
maps += ['-map','1:v:0']
temp=fixtures/'stock.mp4'
ff('-i',str(seed),'-i',str(cover),'-i',str(second),*maps,*meta,'-c','copy','-c:s:16','mov_text','-metadata:s:s:16','language=por','-c:v:0','libx264','-preset:v:0','veryfast','-threads:v:0','3','-filter:v:0','scale=1920:1080','-profile:v:0','high','-c:a','eac3','-ac:a','6','-b:a','384k','-movflags','+faststart','-disposition:a','0','-disposition:a:1','default','-disposition:v:1','attached_pic',str(temp))
temp.replace(seed)

info=json.loads(sp.check_output(['ffprobe','-v','error','-show_streams','-of','json',str(seed)]))['streams']
assert len(info)==37 and (info[0]['width'],info[0]['height'],info[0]['profile'])==(1920,1080,'High')
assert all(t['channels']==6 and t['codec_name']=='eac3' and t['sample_rate']=='48000' for t in info[1:6])
assert all(t['codec_name']=='mov_text' for t in info[6:36])
assert all(info[i]['tags']['language']=='por' for i in [21,22,34])
assert info[36]['codec_name']=='png' and info[36]['disposition']['attached_pic']==1
print('MP4_1080P_HIGH_5X_EAC3_51_30_TX3G_PNG=PASS')

# A second video (V_MS/VFW/FOURCC), distinct from the MP4 attached picture.
langs = 'eng ara chi hrv cze dan dut fil fin fre ger gre hun ind ita jpn kor may nob pol por rum rus spa swe tha tur ukr vie'.split()
mkv = fixtures / '03-MKV-SUBRIP-controlo.mkv'
with tempfile.TemporaryDirectory() as scratch:
    args = ['-i', str(seed), '-i', str(cover)]
    maps = ['-map', '0:v:0', '-map', '0:a:1']
    labels = {'pol': 'POLSKI POLSKI PL03', 'por': 'TESTE PORTUGUES PT01', 'rum': 'ROMANA ROMANA RO04'}
    for i, lang in enumerate(langs):
        path = Path(scratch) / f'{lang}.srt'
        marker = labels.get(lang, f'CONTROL {lang.upper()} {i}')
        path.write_text(f'1\n00:00:02,000 --> 00:01:07,000\n{marker}\n', encoding='utf-8')
        args.extend(['-i', str(path)])
        maps.extend(['-map', f'{i+2}:s:0', f'-metadata:s:s:{i}', f'language={lang}', f'-disposition:s:{i}', 'default'])
    ff(*args, *maps, '-map', '1:v:0', '-c', 'copy', '-disposition:v:1', '0', '-metadata:s:a:0', 'language=eng', str(mkv))
rows = json.loads(call(a.ffprobe, ['-v', 'error', '-show_streams', '-of', 'json', str(mkv)]))['streams']
assert [r['codec_name'] for r in rows] == ['h264','eac3'] + ['subrip']*29 + ['png']
assert [r['tags']['language'] for r in rows[2:-1]] == langs
assert all(r['disposition']['default'] for r in rows[2:-1])
assert not rows[-1]['disposition']['attached_pic']
print('MKV_SUBRIP_29_SECOND_VIDEO=PASS tag=' + rows[-1]['codec_tag_string'])

# Separate Android conversion case. Keep the 29-track direct-play control.
if __name__ == '__main__' and __import__('os').environ.get('VIVOAPK_QUALITY_FIXTURE') == '1':
    langs = 'eng ara eus cat zho hrv ces dan nld fil fin fra glg deu ell hun ind ita jpn kor msa nob pol por ron rus spa swe tha tur ukr vie'.split()
    target = fixtures / '05-MKV-32.mkv'
    with tempfile.TemporaryDirectory() as scratch:
        args = ['-i', str(seed), '-i', str(cover)]
        maps = ['-map', '0:v:0', '-map', '0:a:1']
        labels = {'pol': 'POLSKI POLSKI PL03', 'por': 'TESTE PORTUGUES PT01', 'ron': 'ROMANA ROMANA RO04'}
        for i, lang in enumerate(langs):
            path = Path(scratch) / f'{lang}.srt'
            marker = labels.get(lang, f'CONTROL {lang.upper()} {i}')
            path.write_text(''.join(f'{j+1}\n00:{j*3//60:02}:{j*3%60:02},010 --> 00:{(j+1)*3//60:02}:{(j+1)*3%60:02},000\n{marker}\n\n' for j in range(23)),encoding='utf-8')
            args.extend(['-i',str(path)])
            maps.extend(['-map',f'{i+2}:s:0',f'-metadata:s:s:{i}',f'language={lang}',f'-disposition:s:{i}','default' if i==0 else '0'])
        ff(*args, *maps, '-map','1:v:0','-c','copy','-c:v:0','libx264','-preset:v:0','veryfast','-threads:v:0','2',
           '-filter:v:0','scale=1280:720','-profile:v:0','high','-g:v:0','48','-b:v:0','794k','-minrate:v:0','794k','-maxrate:v:0','794k',
           '-bufsize:v:0','1588k','-x264-params:v:0','nal-hrd=cbr','-c:a','eac3','-ac:a','6','-b:a','640k',
           '-disposition:v:1','0','-metadata:s:a:0','language=eng',str(target))
    result=json.loads(call(a.ffprobe,['-v','error','-show_streams','-show_format','-of','json',str(target)]))
    rows=result['streams']
    assert [r['codec_name'] for r in rows]==['h264','eac3']+['subrip']*32+['png']
    assert rows[-1]['codec_tag_string']=='MPNG' and not rows[-1]['disposition']['attached_pic']
    assert rows[25]['tags']['language']=='por' and rows[1]['channels']==6
    assert (rows[0]['width'],rows[0]['height'])==(1280,720)
    assert 1350000 < int(result['format']['bit_rate']) < 1600000
    print('ANDROID_32_MKV_PROBE=PASS bps='+result['format']['bit_rate'])
