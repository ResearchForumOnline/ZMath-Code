"""Unscored comparison of R22 and the development compiler on the same host.
Random order and two labels for one baseline executable. No official scores."""
import os,sys,time,subprocess as sp,platform,zipfile,io,hashlib,random,json
from pathlib import Path as P
project=P(__file__).resolve().parents[2]
root=project/'development-compiler'
sys.path.insert(0,str(root/'bench/general'))
from build import HERE,OUT,EXT,ZIG,prepare
from oracle import Answers
def digest(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def run(*args,**kw):sp.run(args,check=True,timeout=170,**kw)
base='0f0a03fbb81e2696b6b915bf890c8ccde1c51946'
head=sp.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
lab=sp.check_output(['git','rev-parse','HEAD'],cwd=project,text=True).strip()
assert head=="bcb48e9fe1ae0b4019dfdeadcf0dbd6df1c4538e"
hosts=dict(os=platform.system(),arch=platform.machine(),commit=lab,head=head,baseline=base)
dest=root/'build'/'automatic'
dest.mkdir(exist_ok=False,parents=True)
prepare()
old=OUT/'baseline'
old.mkdir()
data=sp.check_output(['git','archive','--format=zip',base,'--','*.go','go.mod','go.sum','studio.html','runtime','AGENTS.md','examples'],cwd=root)
with zipfile.ZipFile(io.BytesIO(data)) as f:
    assert all((old/path).resolve().is_relative_to(old.resolve()) for path in f.namelist())
    f.extractall(old)
cc=[ZIG,'cc','-O3']
os.chdir(OUT)
for name,path in [('driver','driver.c'),('kernel','kernel_clock.c')]:
    flags=['-D_POSIX_C_SOURCE=200809L'] if name=='kernel' and not EXT else []
    run(*cc,*flags,'-std=c17','-c',HERE/path,'-o',name+'.o')
meta={}
binaries={}
for label,folder in [('base',old),('candidate',root)]:
    binary=OUT/(label+'-compiler'+EXT)
    run('go','build','-trimpath','-buildvcs=false','-ldflags=-s -w','-o',binary,'.',cwd=folder)
    src=OUT/(label+'.c')
    run(binary,'emit-bytes',HERE/'task.zm','-o',src)
    if label=='base':assert digest(src)=='5251c6c1ec45bb9baf38bf51ec1c860d71af7b9f6dbda0c3bb8a949d4aafd6b2'
    meta[label]=dict(source=digest(src),bytes=src.stat().st_size)
    run(*cc,'-std=c17','-c',src,'-o',label+'.o')
    for target in ('driver','kernel'):
        path=OUT/(label+'-'+target+EXT)
        run(*cc,*([] if EXT else ['-pthread']),target+'.o',label+'.o','-o',path)
        meta[label][target]=digest(path)
        meta[label][target+"_bytes"]=path.stat().st_size
        binaries[label,target]=path
hosts.update(builds=meta,emitted=meta['candidate']['source'])
(dest/'host.json').write_text(json.dumps(hosts))
rng=random.Random(9769531)
order=random.Random(4522344)
oracle=Answers()
prev='2a4cc583cdd3b8834bf34dadd6b386927515b7bf'
prior=OUT/'prev'
prior.mkdir()
data=sp.check_output(['git','archive','--format=zip',prev,'--','*.go','go.mod','go.sum','studio.html','runtime','AGENTS.md','examples','models'],cwd=root)
with zipfile.ZipFile(io.BytesIO(data)) as f:
    assert all((prior/path).resolve().is_relative_to(prior.resolve()) for path in f.namelist())
    f.extractall(prior)
run('go','build','-trimpath','-buildvcs=false','-ldflags=-s -w','-o',OUT/('prev-compiler'+EXT),'.',cwd=prior)
live=OUT/('candidate-compiler'+EXT)
model=(root/'models/optdigits.v14').read_bytes()
sizes={}
for i,flags in enumerate([[],['--reset'],['--fold'],['--fast','--fold'],['--wire-v14'],['--wire-v14','--fast','--fold']]):
    enc=sp.check_output([live,'funnel','flow','-','-o','-','--v14',*flags],input=model,timeout=30)
    chk=sp.check_output([live,'funnel','unflow','-','-o','-'],input=enc,timeout=30)
    assert chk==model
    sizes[str(i)]=dict(size=len(enc),flags=flags,sha=hashlib.sha256(enc).hexdigest())
(dest/'host-wire.json').write_text(json.dumps(sizes))
from flux_files import matched_files
matched_files(OUT,dest,EXT)
for tag,windows in [('kernel',31),('batch',17),('launch',69)]:
    rows=[]
    reps=32 if tag=='batch' else 1
    driver='kernel' if tag=='kernel' else 'driver'
    for j in range(-2,windows):
        for task in rng.sample(range(1,6),5):
            n=rng.randrange(361000,550001)
            seed=rng.randrange(1,2000000000)
            expect=[oracle.answer(task,n,seed+137*k) for k in range(reps)]
            us={}
            for key in order.sample(['base','twin','candidate'],3):
                path=binaries['base' if key=='twin' else key,driver]
                cmd=[path,str(task),str(n),str(seed)]
                if tag!='kernel':cmd.append(str(reps))
                start=time.perf_counter_ns()
                result=sp.check_output(cmd,timeout=60)
                elapsed=time.perf_counter_ns()-start
                if tag=='kernel':
                    vals=result.split()
                    outputs=[int(vals[0])]
                    duration=1000*float(vals[1])
                else:
                    outputs=list(map(int,result.split()))
                    duration=elapsed/(1000*reps)
                assert outputs==expect and duration>0
                us[key]=duration
            if j>=0:rows.append(dict(task=task,n=n,seed=seed,us=us))
    (dest/('host-'+tag+'.json')).write_text(json.dumps(rows))
    print(tag,len(rows),flush=True)

from rank_runs import check
check(root,dest,OUT,EXT,ZIG,live,model)
