"""Unscored cross-platform I/O check. Run with two trusted executable paths in version order."""
from pathlib import Path as P
from tempfile import TemporaryDirectory
import sys,subprocess as sp,random,statistics as st,time,os,shutil,csv
old,new=(P(f).resolve(strict=True) for f in sys.argv[1:])
with TemporaryDirectory(prefix='ZMath IO ') as stage:
    d=P(stage)
    for key,src in [('prev',old),('next',new)]:
        shutil.copyfile(src,d/(key+'.exe'))
        if os.name != 'nt':
            (d/(key+'.exe')).chmod(0o755)
    env=dict(os.environ)
    env.pop('OPENAI_API_KEY',None)
    def call(key,cmd):
        t=time.perf_counter_ns()
        p=sp.run([d/(key+'.exe'),*cmd],cwd=d,capture_output=True,env=env,timeout=30)
        total=time.perf_counter_ns()-t
        if p.returncode:raise ValueError(p.stderr[:265])
        return total,p.stdout
    r=random.Random(41732)
    raw=r.randbytes(1024*1024)
    (d/'src.bin').write_bytes(raw)
    (d/'src.zm').write_bytes(b'fn main() -> i64:\n    return 42\n')
    (d/'full.zm').write_bytes(b'#z \n'*130000+(d/'src.zm').read_bytes())
    (d/'output.zm').write_bytes(b'fn main() -> i64:\n    print!("hello")\n    return 42\n')
    cmd=['funnel','flow','src.bin','-o','reference.zmf','--fast']
    call('prev',cmd)
    ref=(d/'reference.zmf').read_bytes()
    tasks={'source':(['run','src.zm'],b'42\n'),'source520k':(['run','full.zm'],b'42\n'),'print':(['run','output.zm'],b'hello42\n'),'pack':(['funnel','flow','src.bin','-o','temp','--fast'],ref),'unpack':(['funnel','unflow','reference.zmf','-o','temp'],raw)}
    rows=[]
    for i in range(-3,31):
        for k in r.sample(list(tasks),len(tasks)):
            argv,check=tasks[k];row=dict(task=k,rep=i)
            for key in r.sample(['prev','next'],2):
                dt,got=call(key,argv);row[key]=dt
                if k in ['pack','unpack']:
                    f=d/'temp'
                    assert f.read_bytes()==check
                    f.unlink()
                else:assert got.replace(b'\r\n',b'\n')==check,got[:100]
            if i>=0:rows.append(row)
with P('io-results.csv').open('x',newline='') as f:
    w=csv.DictWriter(f,fieldnames=list(rows[0]));w.writeheader();w.writerows(rows)
for name in tasks:
    a=[v for v in rows if v['task']==name]
    print(name,[round(st.median(v[t] for v in a)/1e6,3) for t in ['prev','next']],sum(v['next']<v['prev'] for v in a),'of 31')
