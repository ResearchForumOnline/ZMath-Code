"""Separate compile-time schedule experiments. No official scores."""
import hashlib,json,subprocess as sp,sys,platform,os,random,statistics as st
from pathlib import Path as P
from bank29 import plans
workspace=P(__file__).resolve().parents[2]
root=workspace/'development-compiler'
sys.path.insert(0,str(root/'bench/general'))
from build import HERE,OUT,EXT,ZIG,prepare
from oracle import Answers
def run(*args,cwd=OUT):
    sp.run(args,cwd=cwd,timeout=180,check=True)
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def main():
    target=root/'build'/'automatic'
    target.mkdir(parents=True,exist_ok=False)
    prepare()
    cli=OUT/('zmath'+EXT)
    run('go','build','-trimpath','-buildvcs=false','-ldflags=-s -w','-o',cli,'.',cwd=root)
    source=OUT/'entry.c'
    run(cli,'emit-bytes',HERE/'task.zm','-o',source)
    assert sha(source)=='b80b86812fbe67454369994a85779e9e0a5beae198d07ff13fed4a1e7601f3f9'
    head=sp.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
    lab=sp.check_output(['git','rev-parse','HEAD'],cwd=workspace,text=True).strip()
    cc=[ZIG,'cc','-O3','-std=c17']
    apple=platform.machine().lower() in ['arm64','aarch64']
    if not apple:cc.append('-mcpu=x86_64_v3')
    flags=sp.check_output(cc+['-E','-dM',HERE/'driver.c'],text=True)
    options=plans(source.read_text(),flags)
    info=dict(os=platform.system(),arch=platform.machine(),commit=lab,head=head,emitted=sha(source),builds={},features=[line for line in flags.splitlines() if '__AVX' in line or '__ARM_FEATURE' in line])
    run(*cc,*([] if EXT else ['-D_POSIX_C_SOURCE=200809L']),'-c',HERE/'kernel_clock.c','-o','clock.o')
    for tag,(src,tasks) in options.items():
        p=OUT/(tag+'.c')
        p.write_bytes(src.encode())
        run(*cc,'-c',p,'-o',tag+'.o')
        run(ZIG,'cc','-O3',*([ ] if apple else ['-mcpu=x86_64_v3']),*([] if EXT else ['-pthread']),'clock.o',tag+'.o','-o',tag+EXT)
        info['builds'][tag]=dict(tasks=tasks,sha=sha(p),binary=sha(OUT/(tag+EXT)))
    (target/'host.json').write_text(json.dumps(info,indent=2))
    oracle=Answers()
    rng=random.Random(3121)
    order=random.Random(13899)
    cases=[]
    for k in range(-1,51):
        for t in rng.sample([1] if apple else [1,2,5],1 if apple else 3):
            n=rng.randrange(340000,550001)
            seed=rng.randrange(1,2000000000)
            expected=oracle.answer(t,n,seed)
            group=[key for key,(_,tasks) in options.items() if t in tasks]
            us={}
            for key in order.sample(group,len(group)):
                raw=sp.check_output([OUT/(key+EXT),str(t),str(n),str(seed)],cwd=OUT,timeout=30).split()
                assert int(raw[0])==expected,(key,t,n,seed)
                us[key]=float(raw[1])*1000
                assert us[key]>0
            if k>=0:cases.append(dict(task=t,n=n,seed=seed,answer=expected,us=us))
    (target/'host-kernel.json').write_text(json.dumps(cases))
    for key in options:
        ratios=[r['us']['entry']/r['us'][key] for r in cases if key in r['us']]
        print(key,round(st.median(ratios),4),sum(r>1 for r in ratios),flush=True)
if __name__=='__main__':main()
