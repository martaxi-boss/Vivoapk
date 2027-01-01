"""Generate frequent fixed cues in a disposable copy of the test media builder."""
import ast,os
from pathlib import Path
assert os.environ.get('GITHUB_ACTIONS')=='true' and Path.cwd()==Path(os.environ['RUNNER_TEMP'])
s=Path('short.py').read_text()
assert s.count('=70')==2
s=s.replace('=70','=180')
s=s.replace('cues = [',r'''def repeat_line(text):
    cue=''
    for i in range(59):
        start=i*3+1
        end=start+3
        cue+=f"{i+1}\n00:{start//60:02}:{start%60:02},010 --> 00:{end//60:02}:{end%60:02},000\n{text}\n\n"
    return cue

cues = [''')
for fragment,variable in [('(work / f\'{lang}.srt\').write_text(', 'line'),('second.write_text(',"'SEGUNDA LEGENDA BRASIL PT02'"),('path.write_text(f\'1', 'marker')]:
    assert s.count(fragment)==1
    i=s.index(fragment)
    a=s.index('write_text(',i)+len('write_text(')
    b=s.rindex(',',a,s.index('encoding=',a))
    assert '\n' not in s[a:b]
    s=s[:a]+'repeat_line('+variable+')'+s[b:]
assert s.count('repeat_line(')==4
ast.parse(s)
with Path('long.py').open('x') as out:out.write(s)
