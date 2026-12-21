"""Repeated fresh-process benchmarks. Run from the checkout. See docs/PERFORMANCE.md."""
import csv, json, os, random, shutil, statistics, subprocess as sp, sys, time
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
ROOT=Path(__file__).resolve().parents[1]
OUT=ROOT/'build'/'bench'
OUT.mkdir(parents=True,exist_ok=True)
os.chdir(OUT)
ext='.exe' if os.name=='nt' else ''
zig=os.environ.get('ZIG','zig')
rust=os.environ.get('RUSTC','rustc')
tsc=os.environ.get('TSC')
zmath=os.environ.get('ZMATH','zmath')
php=os.environ.get('PHP','php')
for suffix in ('c','rs','ts','php','py','zm'):
    shutil.copyfile(ROOT/'bench'/('task.'+suffix),'task.'+suffix)
with (ROOT/'data/vocabulary.csv').open('r',encoding='utf8') as f:
    words=[int(x['V14'],2) for x in csv.DictReader(f)]
for k,t in {'h':'static const int W[32]={@};','rs':'const W:[usize;32]=[@];','js':'module.exports=[@];','py':'W=[@]','php':'<?php $W=[@];'}.items():
    Path('v14.'+k).write_text(t.replace('@',','.join(map(str,words))))
Path('plain.js').write_text('\n'.join(x.replace(':number','') for x in Path('task.ts').read_text().splitlines() if not x.startswith('declare')))
def build(a):
    sp.run(a,check=True,timeout=200)
def compile_all():
    dest=Path('zm'+ext)
    if dest.is_file():dest.unlink()
    cfast=Path('fast'+ext)
    if cfast.is_file():cfast.unlink()
    os.environ['ZMATH_CC']=zig
    build([zmath,'fast','task.zm','-o',str(cfast)])
    targets=[[zmath,'native','task.zm','-o',str(dest)],
      [zig,'cc','-O3','-std=c17','task.c','-o','c'+ext],
      [zig,'cc','-x','c++','-std=c++17','-O3','-nostdlib++','task.c','-o','cpp'+ext],
      [rust,'--edition=2021','-O','task.rs','-o','rs'+ext],
      (['node',tsc] if tsc else ['tsc'])+['--target','es2022','--strict','--module','commonjs','task.ts']]
    with ThreadPoolExecutor(2) as pool:list(pool.map(build,targets))
commands={'C':['./c'+ext],'C++':['./cpp'+ext],'Rust':['./rs'+ext],'ZMath native':['./zm'+ext],
          'ZMath fast':['./fast'+ext],'Python':[sys.executable,'task.py'],
          'PHP':[php,'-n','task.php'],'JS':['node','plain.js'],'TS':['node','task.js'],'ZMath VM':[zmath,'run','task.zm']}
def run(t,n,seed,rounds,targets):
    vals={}
    rng=random.Random(8590+t)
    for r in range(rounds+1):
        items=list(targets.items())
        rng.shuffle(items)
        for name,cmd in items:
            start=time.perf_counter_ns()
            v=int(sp.check_output(cmd+[str(t if name!='C++ pairs' else 0),str(n),str(seed)],timeout=60))
            ms=(time.perf_counter_ns()-start)/1e6
            if not vals:expected=v
            if v!=expected:raise ValueError((t,n,seed,name,v,expected))
            row=vals.setdefault(name,[])
            if r:row.append(round(ms,4))
    print(t,n,expected,{k:round(statistics.median(v),3) for k,v in vals.items()},flush=True)
    return dict(task=t,n=n,seed=seed,result=expected,ms=vals)
if __name__=='__main__':
    if '--reuse' not in sys.argv:compile_all()
    if '--build' in sys.argv:sys.exit(0)
    tiny='--smoke' in sys.argv
    rows=[]
    for t in range(1,7):
        rows.append(run(t,1024 if tiny else (50000 if t==6 else 500000),1729,1 if tiny else 9,commands))
    rows.append(run(1,8000,17,1 if tiny else 9,{k:commands[k] for k in ('C++','ZMath native','ZMath VM','ZMath fast')}|{'C++ pairs':commands['C++']}))
    Path('smoke.json' if tiny else 'results.json').write_text(json.dumps(rows,indent=2)+'\n')
