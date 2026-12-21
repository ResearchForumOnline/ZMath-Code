"""Supplementary warm-buffer diagnostics. Never mixed into scores."""
from build import OUT,HERE,ZIG,EXT,NAMES
from schedule import schedule
from oracle import Answers
import json,os,subprocess as sp
os.chdir(OUT)
cc=[ZIG,'cc','-O3']
sp.run(cc+['-std=c17','-D_POSIX_C_SOURCE=200809L','-c',HERE/'kernel_clock.c','-o','clock.o'],check=True)
for obj in NAMES.values():
    sp.run(cc+([] if EXT else ['-pthread'])+['clock.o',obj+'.o','-o','timed-'+obj+EXT],check=True)
a=Answers()
rows=[]
for r in schedule('batch'):
    if not 0<=r['rep']<11:continue
    args=[r[k] for k in ('task','n','seed')]
    expected=a.answer(*args)
    times={}
    for lang in r['order']:
        result,ms=sp.check_output([OUT/('timed-'+NAMES[lang]+EXT),*map(str,args)],timeout=30).split()
        assert int(result)==expected and float(ms)>0
        times[lang]=float(ms)
    rows.append(dict(r,ms=times,result=expected))
(OUT/'host-diagnostic.json').write_text(json.dumps(rows,indent=1)+'\n')
print('Checked 11 unscored warm windows per task and implementation.')
