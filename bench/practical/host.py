"""Run once per candidate per host. Includes process start, file reads and exit."""
from build import build, exe, OUT, HERE
from schedule import schedule,check_schedule
from oracle import Answers
import json, sys, statistics, time, subprocess as sp, os

def measure(mode,oracle):
    check_schedule(mode)
    batch=mode=='batch'
    count=32 if batch else 1
    rows=[]
    for r in schedule(mode):
        t,n,seed=r['task'],r['n'],r['seed']
        expected=[oracle.answer(t,n,seed+i*137) for i in range(count)]
        times={}
        for k in r['order']:
            if batch:
                cmd=[exe(k),str(t),str(n),str(seed),'32']
                start=time.perf_counter_ns()
                out=sp.check_output(cmd,timeout=45)
                times[k]=round((time.perf_counter_ns()-start)/1e6/32,6)
                result=list(map(int,out.splitlines()))
            else:
                start=time.perf_counter_ns()
                value=int(sp.check_output([exe(k),str(t),str(n),str(seed),'1'],timeout=30))
                times[k]=round((time.perf_counter_ns()-start)/1e6,6)
                result=[value]
            if result!=expected: raise ValueError((r,k,expected,result))
        if r['rep']>=0:
            if batch: r.update(per_process=32,results=expected)
            else: r.update(result=expected[0])
            rows.append(dict(r,ms=times))
    (OUT/('host-'+mode+'.json')).write_text(json.dumps(rows,indent=1)+'\n')
    print(mode,len(rows)*count,'correct per language',flush=True)
    for t in range(1,6):
        print(t,{k:statistics.median(r['ms'][k] for r in rows if r['task']==t) for k in times},flush=True)

if __name__=='__main__':
    build()
    sp.run(['go','test','-count=1','-run','TestByteKernel','.'],cwd=HERE.parents[1],
           env=dict(os.environ,ZMATH_CHECK_FILES='1'),check=True)
    answers=Answers()
    for mode in ('batch','latency'):
        measure(mode,answers)
    sp.run([sys.executable,HERE.parent/'summary.py',OUT/'host-batch.json',OUT/'host-latency.json'],check=True)
