"""Read-only inventory of three pinned commits. No deployed files or accounts."""
from pathlib import Path
import subprocess as sp,collections,os,re
assert os.environ.get('GITHUB_ACTIONS')=='true'
roots=[Path('original'),Path('installed/third_party/polyfin-core'),Path('upstream')]
def listing(root):
 out=sp.check_output(['git','-C',str(root),'ls-tree','-r','--full-tree','-z','HEAD'])
 files={}
 for raw in out.split(b'\0'):
  if not raw:continue
  info,filename=raw.decode().split('\t',1)
  if root==roots[1]:
   if not filename.startswith('third_party/polyfin-core/'):continue
   filename=filename.removeprefix('third_party/polyfin-core/')
  files[filename]=info.split()[-1]
 return files
base,active,new=map(listing,roots)
def differences(x,y):
 return {p for p in set(x)&set(y) if x[p]!=y[p]}
for tag,x,y in [('base-installed',base,active),('installed-upstream',active,new),('base-upstream',base,new)]:
 print('TREE',tag,'source',len(x),'destination',len(y),'same',len(set(x)&set(y))-len(differences(x,y)),'changed',len(differences(x,y)),'added',len(set(y)-set(x)),'removed',len(set(x)-set(y)))
def area(p):
 return '/'.join(p.split('/')[:2]) if p.startswith(('internal/','cmd/')) else p.split('/')[0]
our=differences(base,active)|(set(active)^set(base))
their=differences(base,new)|(set(new)^set(base))
both={p for p in our&their if active.get(p)!=new.get(p)}
needs=set()
for p in sorted(both):
 if not (p in base and p in active and p in new):
  needs.add(p);continue
 files=[str(roots[i]/p) for i in (1,0,2)]
 r=sp.run(['git','merge-file','-p',*files],stdout=sp.DEVNULL,stderr=sp.DEVNULL)
 if r.returncode:needs.add(p)
print('OVERLAP local',len(our),'both-differ',len(both),'merge-file-not-clean',len(needs),'tests',sum(p.endswith('_test.go') for p in our),'tests-not-clean',sum(p.endswith('_test.go') for p in needs))
for name in sorted({area(p) for p in our}|{'internal/media','internal/hls','internal/database','internal/userdata','internal/playback','internal/iptv','internal/jellyfin','internal/server'}):
 group={x for x in our if area(x)==name}
 print('AREA',name,'ours',len(group),'ours-tests',sum(p.endswith('_test.go') for p in group),'both',len(both&group),'not-clean',len(needs&group),'upstream-delta',sum(area(p)==name for p in their))
for p in sorted(our):
 if p.endswith('_test.go'):continue
 print('PATH',p,'+' if p not in base else 'modified',('conflict' if p in needs else 'overlap' if p in both else 'isolated'))
for label,tree in zip(['base','live-source','upstream'],[base,active,new]):
 sql={p for p in tree if p.startswith('internal/database/migrations/') and p.endswith('.sql')}
 print('MIGRATIONS',label,len(sql),max(sql or {'none'}))
for name in ['internal/media','internal/hls','internal/playback','internal/iptv','internal/server','internal/jellyfin','internal/accounts','internal/userdata']:
 group={x for x in base if area(x)==name}
 print('ORIGINAL',name,'files',len(group),'identical',sum(base[x]==active.get(x) for x in group),'extra',sum(area(x)==name for x in set(active)-set(base)))
