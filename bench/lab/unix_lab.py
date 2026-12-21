"""Separate compiler development lab. No scores, releases or official inputs.

Only the original generated code and development prototypes are compared
here. Per-task calls use new randomized windows checked against the oracle.
No prototype becomes a candidate until it has been implemented in the
compiler and passed the full cross-platform protocol independently.
"""
import hashlib,json,os,platform,random,statistics,subprocess as sp,sys,time
from pathlib import Path
from independent import check
from fenced import boundaries
from columns import plans,FULL
import resource
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'general'))
from build import HERE,ROOT,OUT,ZIG,EXT,BIN,prepare
from oracle import Answers

def digest(data):
    return hashlib.sha256(data).hexdigest()

def run(args):
    sp.run(args,timeout=120,check=True)

def main():
    rnd=random.Random(61445526)
    source=OUT/'lab.c'
    prepare()
    os.chdir(ROOT/'development-compiler')
    run(['go','build','-trimpath','-buildvcs=false','-ldflags=-s -w','-o',BIN,'.'])
    os.chdir(OUT)
    if not source.exists():
        run([BIN,'emit-bytes',HERE/'task.zm','-o',source])
    base=source.read_text()
    emitted=digest(base.encode())
    assert emitted=='94c864cf2d0bf668fcfbbda1bd9d3da3f23afd32cf7c5017032118f16febd7c6'
    cc=[ZIG,'cc','-O3']
    native=sp.check_output(cc+['-dM','-E',HERE/'driver.c'],text=True)
    fence_checks={'native':boundaries(source,cc)}
    if sys.platform=='linux':
        assert '__AVX2__ ' in native
        cc.append('-mcpu=x86_64_v3')
        fence_checks['x86_64_v3']=boundaries(source,cc)
    c17=cc+['-std=c17','-c']
    link=cc+([] if EXT else ['-pthread'])
    run(c17+['-D_POSIX_C_SOURCE=200809L',HERE/'kernel_clock.c','-o','kernel.o'])
    run(c17+[HERE/'driver.c','-o','full.o'])
    flags=sp.check_output(cc+['-dM','-E',HERE/'driver.c'],text=True)
    info=dict(fence=fence_checks,native_vbmi="__AVX512VBMI__ " in native,linux_target="x86_64_v3" if sys.platform=="linux" else "",os=platform.system(),arch=platform.machine(),emitted=emitted,
              commit=sp.check_output(['git','rev-parse','HEAD'],text=True).strip(),
              features=[s for s in flags.splitlines() if any(x in s for x in
                ['__AVX512BW__','__AVX512VPOPCNTDQ__','__AVX2__','__ARM_FEATURE_MATMUL_INT8','__AVX512VBMI__','__ARM_FEATURE_DOTPROD','__ARM_NEON '])])
    print(info,flush=True)
    suite=plans(base,flags)
    oracle=Answers()
    builds={}
    for name,(src,tasks) in suite.items():
        p=Path(name+'.c')
        p.write_bytes(src.encode())
        if name=='base' or name.startswith(('interleave','dot','short')):
            check(p,c17,cc,sys.platform=='darwin')
        obj=name+'.o'
        run(c17+[p,'-o',obj])
        opts=['kernel','full'] if name in FULL else ['kernel']
        builds[name]=dict(tasks=tasks,sha=digest(src.encode()),bytes={})
        for opt in opts:
            target=name+'-'+opt+EXT
            run(link+[opt+'.o',obj,'-o',target])
            builds[name]['bytes'][opt]=Path(target).stat().st_size
            if opt=='full':
                formats=[['size','-m'],['nm','-u']] if sys.platform=='darwin' else [['size','-A'],['nm','-D','-u'],['readelf','-rW']]
                builds[name]['layout']=[sp.check_output(cmd+[target],text=True) for cmd in formats]
    info.update(builds=builds)
    Path('host.json').write_text(json.dumps(info,indent=2))
    print('Built',len(builds),'different source candidates.',flush=True)
    for kind,windows in [('kernel',69),]:
        samples=[]
        order_rng=random.Random(963432)
        for i in range(windows):
            for t in rnd.sample(range(1,6),5):
                n=rnd.randrange(362000,550001)
                seed=rnd.randrange(1,2000000000)
                answer=oracle.answer(t,n,seed)
                group=[k for k,b in builds.items() if t in b['tasks'] and kind in b['bytes']]
                if len(group)<2:continue
                us={}; extra={}
                for key in order_rng.sample(group,len(group)):
                    cmd=[OUT/(key+'-'+kind+EXT),str(t),str(n),str(seed)]
                    if kind=='full':cmd.append('1')
                    a=resource.getrusage(resource.RUSAGE_CHILDREN)
                    start=time.perf_counter_ns()
                    result=sp.check_output(cmd,timeout=60).split()
                    elapsed=(time.perf_counter_ns()-start)*.001
                    z=resource.getrusage(resource.RUSAGE_CHILDREN)
                    extra[key]=[round(1e6*(z.ru_utime-a.ru_utime),3),round(1e6*(z.ru_stime-a.ru_stime),3),z.ru_minflt-a.ru_minflt,z.ru_majflt-a.ru_majflt,z.ru_nivcsw-a.ru_nivcsw]
                    assert int(result[0])==answer,(key,kind,t,n,seed)
                    us[key]=float(result[1])*1000 if kind=='kernel' else elapsed
                samples.append(dict(task=t,n=n,seed=seed,answer=answer,us=us,counters=extra))
        Path('host-'+kind+'.json').write_text(json.dumps(samples))
        for t in range(1,6):
            for key in builds:
                ratios=[r['us']['base']/r['us'][key] for r in samples if r['task']==t and key in r['us']]
                if ratios:print(kind,t,key,len(ratios),round(statistics.median(ratios),4))
        print('Unscored',kind,'finished.',flush=True)
if __name__=='__main__':main()
