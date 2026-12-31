"""Start official Jellyfin Media Player in a disposable runner account."""
import hashlib
import os
from pathlib import Path
import shutil
import signal
import subprocess as sp
import sys
import time

assert os.environ.get('RUNNER_ENVIRONMENT')=='github-hosted'
tmp=Path(os.environ['RUNNER_TEMP']).resolve()
fixture=(tmp/'signals').resolve()
here=Path(__file__).resolve().parent
os.chdir(tmp)
kind=sys.platform
win=kind=='win32'
mac=kind=='darwin'
name, size = {
    'linux':('jellyfin-media-player_1.12.0-noble.deb',476208),
    'darwin':('JellyfinMediaPlayer-1.12.0-AppleSilicon.dmg',186166526),
    'win32':('JellyfinMediaPlayer-1.12.0-windows-x64.exe',156347542)
}[kind]
def run(*cmd):
    sp.run(cmd,check=True,timeout=300)
url='https://github.com/jellyfin/jellyfin-desktop/releases/download/v1.12.0/'+name
run('curl','-fsSL','--proto','=https','--proto-redir','=https','--retry','2','-o',name,url)
assert Path(name).stat().st_size==size
digest=hashlib.sha256(Path(name).read_bytes()).hexdigest()
pins={'darwin':'272412af869f5278b93c16cda2657de3cda50e595a68a1c062b8dff5e40980bc',
      'linux':'2851e97a41494c1b4d890a6d7a5aeb50b31ea9e2523995b589547fd8ad07db42',
      'win32':'ad1e39a997bcaca481e54f026f04bca324aecf7a84d00da1e7c43d1eb5ee7014'}
if digest!=pins[kind]: raise RuntimeError('Unexpected Jellyfin release digest for '+kind)
print('JMP_DOWNLOAD',name,digest,flush=True)
if mac:
    mount=tmp/'JMP'
    run('hdiutil','attach',name,'-nobrowse','-readonly','-mountpoint',mount)
    try:
        app=next(mount.glob('Jellyfin*.app'))
        copy=Path('/Applications')/app.name
        assert not copy.exists()
        run('ditto',app,copy)
    finally:
        run('hdiutil','detach',mount)
    exe=next((copy/'Contents/MacOS').glob('Jellyfin*'))
    profile=Path.home()/'Library/Application Support/Jellyfin Media Player'
elif win:
    setup=sp.run([str(tmp/name),'/install','/quiet','/norestart'],timeout=200)
    if setup.returncode not in (0,3010): raise RuntimeError(f'JMP installer {setup.returncode}')
    files=[f for key in ('ProgramFiles','ProgramFiles(x86)') for f in Path(os.environ[key]).glob('Jellyfin*/**/JellyfinMediaPlayer.exe')]
    if not files: files=list(Path(os.environ['ProgramFiles']).glob('*/JellyfinMediaPlayer.exe'))
    print('JMP executable count',len(files))
    exe=files[0]
    profile=Path(os.environ['LOCALAPPDATA'])/'JellyfinMediaPlayer'
else:
    run('sudo','apt-get','-qq','update')
    run('sudo','apt-get','-qq','install','-y','xvfb','xauth','./'+name)
    exe=Path('/usr/bin/jellyfinmediaplayer')
    profile=tmp/'xdg'/'jellyfinmediaplayer'
    os.environ['XDG_DATA_HOME']=str(tmp/'xdg')
    os.environ['LIBGL_ALWAYS_SOFTWARE']='1'
assert exe.is_file()
assert not profile.exists(), 'Refusing to edit a pre-existing profile'
profile.mkdir(parents=True)
# Only for this ephemeral process. No changes to any real installation.
(profile/'mpv.conf').write_text('ao=null\nhwdec=no\nscript="'+(here/'session.lua').as_posix()+'"\n',encoding='utf8')
os.environ['VIVO_FIXTURE_DIR']=fixture.as_posix()
os.environ['QTWEBENGINE_CHROMIUM_FLAGS']='--disable-gpu'
cmd=[str(exe)] if (win or mac) else ['xvfb-run','-a','-s','-screen 0 1280x720x24',str(exe)]
web=open('stream.log','w')
logs=open('player.log','w')
server=sp.Popen([sys.executable,'-u',here.parent/'live.py',fixture],stdout=web,stderr=web)
player=None
report=fixture/'result.txt'
try:
    player=sp.Popen(cmd,stdout=logs,stderr=logs,start_new_session=not win)
    for count in range(160):
        if player.poll() is not None: break
        if report.exists() and ('FAIL' in report.read_text() or 'JELLYFIN_NATIVE_PASS' in report.read_text()): break
        time.sleep(1)
    result=report.read_text() if report.exists() else ''
    print(result,flush=True)
    if 'JELLYFIN_NATIVE_PASS' not in result:
        print('JMP_EXIT',player.poll())
        for path in [tmp/'player.log',*profile.glob('logs/*.log'),*(Path.home()/'Library/Logs/Jellyfin Media Player').glob('*.log')]:
            lines=path.read_text(errors='replace').splitlines()
            for line in [x for x in lines if any(k in x.lower() for k in ('error','failed','fatal','lua','config','mpv.conf','exception','opengl','could not','cannot')) and '://' not in x][-14:]:
                print(line[:220])
        raise RuntimeError('Missing native playback proof')
    assert result.count('STOP ')==3 and result.count('OFF ')==2 and result.count('SECOND ')==2
    assert len(set(x for x in Path('stream.log').read_text().splitlines() if x.startswith('LIVE_SEQUENCE ')))>1
finally:
    if player is not None and player.poll() is None:
        if win: sp.run(['taskkill','/T','/F','/PID',str(player.pid)],check=False)
        else: os.killpg(player.pid,signal.SIGTERM)
        player.wait(timeout=15)
    server.terminate()
    server.wait(timeout=15)
    logs.close()
    web.close()
    for attempt in range(10):
        time.sleep(0.5)
        try:
            if profile.exists(): shutil.rmtree(profile)
        except OSError:
            if attempt==9: raise
        if not profile.exists(): break
