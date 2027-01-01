"""Ephemeral browser tests of the shipped servers. No production data."""
import os,sys,pathlib,time,secrets,subprocess as sp,threading,requests,re,contextlib,json
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
from urllib.parse import urlparse
from pathlib import Path
assert os.environ.get('GITHUB_ACTIONS')=='true' and Path.cwd()==Path(os.environ['RUNNER_TEMP'])
server=os.environ['PROJECT']
assert server in ('polyfin','jellyfin')
poly=server=='polyfin'
base='http://172.30.92.12:8096'
source='http://172.30.92.1:18642'
film=Path('fixture/Movies/Example Lantern (2023).mp4')
fmt=os.environ.get('FORMAT','standard')
assert fmt in ('standard','mkv','mp4')
filmuri='/movie/film.'+('mkv' if fmt=='mkv' else 'mp4')
probe={'mp4':Path('probes/01-MP4-video-audio-texto.mp4'),'mkv':Path('probes/03-MKV-SUBRIP-controlo.mkv')}.get(fmt,film)
assert probe.is_file()
channel=Path('fixture/channel.ts')
live=('#EXTM3U\n#EXTINF:-1 tvg-id="one" tvg-chno="1" group-title="Demo",Example Channel\n'+source+'/channel.ts\n')
allmedia=live+'#EXTINF:-1 group-title="Demo Movies",Example Lantern (2023)\n'+source+filmuri+'\n'
for i in [1,2]:allmedia+='#EXTINF:-1 group-title="Demo Series",Example Orbit S01E0%d\n'%i+source+'/series/episode%d.mp4\n'%i
class Fixture(BaseHTTPRequestHandler):
 def log_message(self,*a):pass
 def do_HEAD(self):self.do_GET(True)
 def do_GET(self,head=False):
  if self.client_address[0] not in ('172.30.92.12','172.30.92.1'):return self.send_error(403)
  p=urlparse(self.path).path
  if p in ('/live.m3u','/all.m3u'):
   data=(live if p=='/live.m3u' else allmedia).encode()
   self.send_response(200);self.send_header('Content-Type','audio/x-mpegurl');self.send_header('Content-Length',str(len(data)));self.end_headers()
   if not head:self.wfile.write(data)
   return
  islive=p=='/channel.ts'
  if not islive and p not in (filmuri,'/series/episode1.mp4','/series/episode2.mp4'):return self.send_error(404)
  f=channel if islive else probe if p==filmuri else film
  n=f.stat().st_size
  r=re.fullmatch(r'bytes=(\d+)-(\d*)',self.headers.get('Range','')) if not islive else None
  a,b=(int(r[1]),min(n-1,int(r[2] or n-1))) if r else (0,n-1)
  if a>b:return self.send_error(416)
  self.send_response(206 if r else 200)
  self.send_header('Content-Type','video/mp2t' if islive else 'video/x-matroska' if f.suffix=='.mkv' else 'video/mp4')
  if not islive:
   self.send_header('Accept-Ranges','bytes')
   if r:self.send_header('Content-Range','bytes %d-%d/%d'%(a,b,n))
   self.send_header('Content-Length',str(b-a+1))
  self.end_headers()
  if head:return
  try:
   with f.open('rb') as stream:
    stream.seek(a)
    left=b-a+1
    while left:
     data=stream.read(min(left,188*80 if islive else 131072))
     if not data:break
     self.wfile.write(data);left-=len(data)
     if islive:time.sleep(.195)
  except (OSError,BrokenPipeError):pass
media=ThreadingHTTPServer(('172.30.92.1',18642),Fixture)
threading.Thread(target=media.serve_forever,daemon=True).start()
pw=secrets.token_hex(14)+'K5a'
username='Viewer'
def docker(*args,env=None):
 p=sp.run(['docker',*args],capture_output=True,env=env)
 if p.returncode:raise RuntimeError('container operation '+args[0])
 return (p.stdout+p.stderr).decode(errors='ignore')
def start(name,image,ip,env,extra):
 opts=['run','-d','--name',name,'--network','originals','--ip',ip]
 for k in env:opts.extend(['-e',k])
 docker(*opts,*extra,image,env={**os.environ,**env})
cfg={};opts=[]
if poly:
 password=secrets.token_hex(18)
 start('pg',os.environ['PGIMAGE'],'172.30.92.11',{'POSTGRES_USER':'polyfin','POSTGRES_PASSWORD':password,'POSTGRES_DB':'polyfin'},[])
 for i in range(35):
  try:
   if 'accepting connections' in docker('exec','pg','pg_isready','-U','polyfin','-h','127.0.0.1'):break
  except RuntimeError:pass
  time.sleep(1)
 cfg['POLYFIN_DATABASE_URL']='postgresql://polyfin:'+password+'@pg:5432/polyfin'
else:opts=['-v',str(Path('fixture').resolve())+':/fixture:ro']
start('demo',os.environ['SERVERIMAGE'],'172.30.92.12',cfg,opts)
client=requests.Session();client.trust_env=False
auth='MediaBrowser Client="Originals test", Device="Ephemeral", DeviceId="local-audit", Version="1.0"'
client.headers.update({'Authorization':auth})
def call(path,method='GET',body=None,params=None,quiet=False):
 assert path.startswith('/') and '://' not in path
 try:r=client.request(method,base+path,json=body,params=params,timeout=12,allow_redirects=False)
 except requests.RequestException:
  if quiet:return {}
  raise RuntimeError('private request failed') from None
 if not r.ok:
  if quiet:return {}
  try:problem=r.json().get('error','')
  except ValueError:problem=''
  if not isinstance(problem,str) or not re.fullmatch('[a-z_]{1,60}',problem):problem='unknown'
  raise RuntimeError('HTTP '+str(r.status_code)+' '+method+' '+path.split('/')[1]+' '+problem)
 if not r.content:return {}
 try:return r.json()
 except ValueError:return {}
def post(path,body=None,params=None):return call(path,'POST',body,params)
for i in range(100):
 if call('/admin/api/status' if poly else '/System/Info/Public',quiet=True):break
 time.sleep(1)
else:
 print('BOOT',docker('inspect','--format','{{.State.Status}}','demo').strip())
 raise SystemExit('server did not start')
print('READY',server)
if poly:
 code=re.search(r'setup_code[^a-zA-Z0-9]+([A-Z0-9]{4}-[A-Z0-9]{4})',docker('logs','demo'))
 assert code,'no setup code on new instance'
 post('/admin/api/setup',{'name':username,'password':pw,'setupCode':code[1],'language':'en'})
 print('SETUP admin')
 post('/admin/api/scopes/shared/iptv',{'name':'Example','kind':'m3u','url':source+'/all.m3u','options':{'liveTv':True,'movies':True,'series':True,'enrichment':False}})
else:
 for _ in range(60):
  try:
   if client.get(base+'/Startup/User',timeout=6,allow_redirects=False).status_code==200:break
  except requests.RequestException:pass
  time.sleep(1)
 else:raise RuntimeError('wizard not ready')
 post('/Startup/Configuration',{'ServerName':'Example','UICulture':'en-US','MetadataCountryCode':'US','PreferredMetadataLanguage':'en'})
 post('/Startup/User',{'Name':username,'Password':pw})
 post('/Startup/Complete')
print('SETUP ready')
a=post('/Users/AuthenticateByName',{'Username':username,'Pw':pw})
uid=a['User']['Id']
client.headers['Authorization']=auth+', Token="'+a['AccessToken']+'"'
if not poly:
 for title,typ in [('Movies','movies'),('Shows','tvshows')]:
  post('/Library/VirtualFolders',{'LibraryOptions':{'EnableRealtimeMonitor':False,'EnableInternetProviders':False,'EnableChapterImageExtraction':False,'PathInfos':[{'Path':'/fixture/'+title}]}},{'name':title,'collectionType':typ,'refreshLibrary':'false'})
 post('/LiveTv/TunerHosts',{'Type':'m3u','Url':source+'/live.m3u','FriendlyName':'Example','TunerCount':1,'AllowHWTranscoding':False,'ImportFavoritesOnly':False})
 post('/Library/Refresh')
 for t in call('/ScheduledTasks',quiet=True):
  if t.get('Key')=='RefreshGuide' and t['State']=='Idle':call('/ScheduledTasks/Running/'+t['Id'],'POST',quiet=True)
def items(path,**params):return call(path,params={'UserId':uid,**params},quiet=True).get('Items',[])
def titles(kind):
 typ={'Movie':'movies','Series':'tvshows'}[kind]
 v=next((v for v in views if v.get('CollectionType')==typ),None)
 if v:
  for opt in [dict(Recursive='true',IncludeItemTypes=kind),{}]:
   found=[x for x in items('/Items',ParentId=v['Id'],**opt) if x.get('Type')==kind]
   if found:return found
 return items('/Items',Recursive='true',IncludeItemTypes=kind)
for i in range(45):
 views=items('/UserViews') or items('/Users/'+uid+'/Views')
 movies=titles('Movie');shows=titles('Series');channels=items('/LiveTv/Channels')
 if movies and shows and channels:
  if poly or (call('/Items/'+movies[0]['Id'],params={'UserId':uid},quiet=True).get('RunTimeTicks') or 0)>0:break
 time.sleep(2)
views=items('/UserViews') or items('/Users/'+uid+'/Views')
print('VIEWS',[(v.get('CollectionType'),v.get('Type')) for v in views])
print('WEB',client.get(base+'/web/index.html',timeout=6).status_code)
print('CATALOG',len(movies),len(shows),len(channels))
episodes=[];seasons=[]
if shows:
 series=shows[0]['Id']
 seasons=items('/Shows/'+series+'/Seasons')
 episodes=items('/Shows/'+series+'/Episodes')
 print('SEASONS',len(seasons),'EPISODES',len(episodes),[e.get('IndexNumber') for e in episodes])
for t,rows in [('film',movies),('episode',episodes[:1]),('channel',channels)]:
 if not rows:continue
 id=rows[0]['Id']
 detail=call('/Items/'+id,params={'UserId':uid},quiet=True) or call('/Users/'+uid+'/Items/'+id,quiet=True)
 print('DETAIL',t,detail.get('Type'),(detail.get('RunTimeTicks') or 0)//10_000_000,detail.get('UserData',{}).get('PlaybackPositionTicks'))
print('HOME_NEXT',len(items('/Shows/NextUp')),'HOME_RESUME',len(items('/UserItems/Resume')))
if os.environ["CLIENT"]=="android":from native import run
else:from views import run
run(base,username,pw,views,movies,shows,seasons,episodes,channels,items,call,uid)
assert movies and shows and channels and episodes,'missing route'
