"""Separate compiler development lab. No scores, releases or official inputs.

Only the original generated code and development prototypes are compared
here. Per-task calls use new randomized windows checked against the oracle.
No prototype becomes a candidate until it has been implemented in the
compiler and passed the full cross-platform protocol independently.
"""
import hashlib,json,os,platform,random,statistics,subprocess as sp,sys,time
from pathlib import Path
from variants import plans
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'general'))
from build import HERE,ROOT,OUT,ZIG,EXT,BIN,prepare
from oracle import Answers

def digest(data):
    return hashlib.sha256(data).hexdigest()

def run(args):
    sp.run(args,timeout=120,check=True)

def main():
    rnd=random.Random(84452887)
    source=OUT/'lab.c'
    prepare()
    run(['go','build','-trimpath','-buildvcs=false','-ldflags=-s -w','-o',BIN,'.'])
    os.chdir(OUT)
    if not source.exists():
        run([BIN,'emit-bytes',HERE/'task.zm','-o',source])
    base=source.read_text()
    emitted=digest(base.encode())
    assert emitted=='a6d6b65c86e487556c2be11773cfd931e8d54eeb0eaa5fb4aebab80f6df2ffdb'
    cc=[ZIG,'cc','-O3']
    c17=cc+['-std=c17','-c']
    link=cc+([] if EXT else ['-pthread'])
    run(c17+['-D_POSIX_C_SOURCE=200809L',HERE/'kernel_clock.c','-o','kernel.o'])
    run(c17+[HERE/'driver.c','-o','full.o'])
    flags=sp.check_output(cc+['-dM','-E',HERE/'driver.c'],text=True)
    info=dict(os=platform.system(),arch=platform.machine(),emitted=emitted,
              commit=sp.check_output(['git','rev-parse','HEAD'],text=True).strip(),
              features=[s for s in flags.splitlines() if any(x in s for x in
                ['__AVX512BW__','__AVX512VPOPCNTDQ__','__AVX2__','__ARM_FEATURE_DOTPROD','__ARM_NEON '])])
    print(info,flush=True)
    suite=plans(base,flags)
    oracle=Answers()
    builds={}
    for name,(src,tasks) in suite.items():
        p=Path(name+'.c')
        p.write_bytes(src.encode())
        obj=name+'.o'
        run(c17+[p,'-o',obj])
        opts=['kernel','full'] if name in FULL else ['kernel']
        builds[name]=dict(tasks=tasks,sha=digest(src.encode()),bytes={})
        for opt in opts:
            target=name+'-'+opt+EXT
            run(link+[opt+'.o',obj,'-o',target])
            builds[name]['bytes'][opt]=Path(target).stat().st_size
    info.update(builds=builds)
    Path('host.json').write_text(json.dumps(info,indent=2))
    print('Built',len(builds),'different source candidates.',flush=True)
    for kind,windows in [('kernel',35),('full',25)]:
        samples=[]
        order_rng=random.Random(347332)
        for i in range(windows):
            for t in rnd.sample(range(1,6),5):
                n=rnd.randrange(362000,550001)
                seed=rnd.randrange(1,2000000000)
                answer=oracle.answer(t,n,seed)
                group=[k for k,b in builds.items() if t in b['tasks'] and kind in b['bytes']]
                if len(group)<2:continue
                us={}
                for key in order_rng.sample(group,len(group)):
                    cmd=[OUT/(key+'-'+kind+EXT),str(t),str(n),str(seed)]
                    if kind=='full':cmd.append('1')
                    start=time.perf_counter_ns()
                    result=sp.check_output(cmd,timeout=60).split()
                    elapsed=(time.perf_counter_ns()-start)*.001
                    assert int(result[0])==answer,(key,kind,t,n,seed)
                    us[key]=float(result[1])*1000 if kind=='kernel' else elapsed
                samples.append(dict(task=t,n=n,seed=seed,answer=answer,us=us))
        Path('host-'+kind+'.json').write_text(json.dumps(samples))
        for t in range(1,6):
            for key in builds:
                ratios=[r['us']['base']/r['us'][key] for r in samples if r['task']==t and key in r['us']]
                if ratios:print(kind,t,key,len(ratios),round(statistics.median(ratios),4))
        print('Unscored',kind,'finished.',flush=True)
FULL={'base','inline','small','narrow','light','hotset'}
if __name__=='__main__':main()
