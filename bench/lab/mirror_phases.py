"""Unscored phase accounting for native byte programs.

Probe a COPY of the host only in the ignored build directory. Don't use
this script for scoring. The extra clock reads and side-channel reporting
are overhead, and the parent timer includes scheduling and pipe costs.
"""
import hashlib,json,os,platform,random,statistics,subprocess as sp,sys,time
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parents[2]/'development-compiler'/'bench'/'general'))
from build import HERE,ROOT,OUT,ZIG,EXT,NAMES,build
from oracle import Answers

def instrument():
    driver=(HERE/'driver.c').read_text()
    clock=(HERE/'kernel_clock.c').read_text().split('#undef main',1)[1].split('int main(',1)[0]
    def sub(a,b):
        nonlocal driver
        assert driver.count(a)==1
        driver=driver.replace(a,b)
    sub('int main(int argc,char **argv){',clock+'''
int main(int argc,char **argv){
    double first=now(),reading=0,workTime=0,printing=0;''')
    sub('    if(t==3)start();','''    double opened=now();
    if(t==3)start();
    double ready=now();''')
    sub('        long off=', '''        double a=now();
        long off=''')
    sub('        printf("%lld\\n",(long long)work(data,n,t));','''        double b=now();
        long long value=(long long)work(data,n,t);
        double c=now();
        printf("%lld\\n",value);
        double d=now();
        reading+=b-a; workTime+=c-b; printing+=d-c;''')
    sub('    if(t==3)finish();\n    fclose(f);','''    double done=now();
    if(t==3)finish();
    fclose(f);
    double end=now();
    fprintf(stderr,"%.10f %.10f %.10f %.10f %.10f %.10f %.10f\\n",
        opened-first,ready-opened,reading,workTime,printing,end-done,end-first);''')
    (OUT/'instrumented.c').write_bytes(driver.encode())

def main():
    build()
    os.chdir(OUT)
    assert hashlib.sha256(Path('kernel.c').read_bytes()).hexdigest()=='a69c43c9de0519eaf8966eb8e50f97689414ed2156319d7af5b834b6b8eef36b'
    oracle=Answers()
    target=ROOT/'build'/'automatic'
    target.mkdir(exist_ok=False,parents=True)
    info=json.loads(Path('host.json').read_text())
    info.update(head=info['commit'],commit=sp.check_output(['git','rev-parse','HEAD'],cwd=ROOT.parent,text=True).strip(),
                baseline=sp.check_output(['git','rev-parse','HEAD'],cwd=ROOT.parent/'baseline-compiler',text=True).strip())
    instrument()
    info['instrumented']=hashlib.sha256(Path('instrumented.c').read_bytes()).hexdigest()
    info['traced']={}

    cc=[ZIG,'cc','-O3']
    link=cc+([] if EXT else ['-pthread'])
    sp.run(cc+['-std=c17','-D_POSIX_C_SOURCE=200809L','-c','instrumented.c','-o','instrumented.o'],check=True)
    original=ROOT.parent/'baseline-compiler'
    binary=OUT/('ancestor'+EXT)
    sp.run(['go','build','-trimpath','-buildvcs=false','-o',binary,'.'],cwd=original,check=True)
    sp.run([binary,'emit-bytes',HERE/'task.zm','-o','ancestor.c'],check=True)
    assert hashlib.sha256(Path('ancestor.c').read_bytes()).hexdigest()=='5251c6c1ec45bb9baf38bf51ec1c860d71af7b9f6dbda0c3bb8a949d4aafd6b2'
    sp.run(cc+['-std=c17','-c','ancestor.c','-o','ancestor.o'],check=True)
    programs={**NAMES,'R22':'ancestor'}
    for obj in programs.values():
        sp.run(link+['instrumented.o',obj+'.o','-o','trace-'+obj+EXT],check=True)
    # Another label for the IDENTICAL baseline executable, to estimate
    # repeatability in the presence of ordinary file and startup noise.
    programs['Repeat']='zm'
    for key,obj in programs.items():
        info['traced'][key]=hashlib.sha256(Path('trace-'+obj+EXT).read_bytes()).hexdigest()
    (target/'host.json').write_text(json.dumps(info,indent=2))
    windows=random.Random(322591)
    order=random.Random(892882)
    for reps,rounds in [(1,43),(32,15)]:
        samples=[]
        for i in range(rounds):
            for t in windows.sample(range(1,6),5):
                n,seed=windows.randrange(364000,550001),windows.randrange(2,2000000000)
                expected=[oracle.answer(t,n,seed+j*137) for j in range(reps)]
                for key in order.sample(list(programs),len(programs)):
                    exe=OUT/('trace-'+programs[key]+EXT)
                    argv=[exe,str(t),str(n),str(seed),str(reps)]
                    tick=time.perf_counter_ns()
                    job=sp.run(argv,timeout=35,capture_output=True,check=True)
                    elapsed=(time.perf_counter_ns()-tick)*.001
                    assert list(map(int,job.stdout.split()))==expected
                    times=list(map(float,job.stderr.split()))
                    assert len(times)==7
                    fields=['open','start','read','work','print','close','inside']
                    obs={name:sec*1e6/reps for name,sec in zip(fields,times)}
                    obs.update(elapsed=elapsed/reps,outside=elapsed/reps-obs['inside'])
                    samples.append(dict(t=t,n=n,seed=seed,trial=i,program=key,us=obs))
        (target/('host-trace-'+str(reps)+'.json')).write_text(json.dumps(samples))
        print('Unscored',reps,'checked',len(samples)*reps,'answers.',flush=True)
if __name__=='__main__':main()
