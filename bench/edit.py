"""Independent, exploratory edit-to-result study. Each edited source gets a fresh multiplier."""
from compare import *
def sample(name,cmd,src,trial,task):
    kind={'C':'c','C++':'c','Rust':'rs','Python':'py','PHP':'php','ZMath VM':'zm','JS':'js','TS':'ts'}[name]
    dest=Path("edit."+kind)
    assert src.count('48271')==1
    dest.write_text(src.replace('48271',str(49003+trial*31+task)))
    out='edit-'+name.replace('+','p')+ext
    if Path(out).exists():Path(out).unlink()
    params=[str(task),'8192','1729']
    start=time.perf_counter_ns()
    if name=='Rust':
        build([rust,'--edition=2021','-C','opt-level=0',str(dest),'-o',out])
        cmd=['./'+out]
    elif name in ('C','C++'):
        args=['-x','c++','-std=c++17','-nostdlib++'] if name=='C++' else ['-std=c17']
        build([zig,'cc','-O0',*args,str(dest),'-o',out])
        cmd=['./'+out]
    else:
        cmd=cmd[:-1]+[str(dest)]
    value=int(sp.check_output(cmd+params,timeout=30))
    ms=(time.perf_counter_ns()-start)/1e6
    return value,round(ms,4)
files={'C':'task.c','C++':'task.c','Rust':'task.rs','Python':'task.py','TS':'task.ts','JS':'plain.js','PHP':'task.php','ZMath VM':'task.zm'}
data=[]
for task in range(1,6):
    rng=random.Random(2026+task)
    rows={k:[] for k in files}
    vals=[]
    for rep in range(6):
        entries=list(files)
        rng.shuffle(entries)
        expected=None
        for name in entries:
            value,ms=sample(name,commands[name],Path(files[name]).read_text(),rep,task)
            if expected is None:expected=value
            assert value==expected,(name,task,value,expected)
            if rep:rows[name].append(ms)
        if rep:vals.append(expected)
    print(task,{k:round(statistics.median(x),2) for k,x in rows.items()},flush=True)
    data.append({'task':task,'n':8192,'results':vals,'ms':rows})
Path('edit.json').write_text(json.dumps(data,indent=2)+'\n')
