"""Unscored comparison of the first ZMath Q implementation and the current one.
Both binaries stay open. Time the same JSON request through the entire bridge.
"""
from pathlib import Path
import subprocess as sp,os,sys,statistics as st,time,platform,random,json,hashlib
def compare(before,after,directory,reps=31):
    dest=Path(directory)
    dest.mkdir(parents=True,exist_ok=True)
    binaries=dict(old=Path(before).resolve(strict=True),candidate=Path(after).resolve(strict=True))
    info=dict(os=platform.system(),machine=platform.machine(),digests={k:hashlib.sha256(p.read_bytes()).hexdigest() for k,p in binaries.items()},reps=reps)
    p={k:sp.Popen([exe,'bridge'],stdin=sp.PIPE,stdout=sp.PIPE) for k,exe in binaries.items()}
    try:
        rng=random.Random(91841)
        tasks={'Bell pair':'bell','14-qubit GHZ':'ghz 14','Offset pair':'qubits 12; x 7; ry 4 pi/3; cx 4 9',
               'Dense control':';'.join(f'h {j}' for j in range(10))}
        rows=[]
        for j in range(-2,reps):
            for label in rng.sample(list(tasks),len(tasks)):
                seed=rng.randint(1,2000000000)
                shots=250000
                source=f'{tasks[label]}; shots {shots}; seed {seed}'
                lang='zq'
                if label=='Dense control':
                    source='fn main():\n    qinit(10)\n    for k in range(10):\n        h(k)\n'+f'    let v = qsample({shots},{seed})\n    for k in range(1024):\n        print(v[k])\n'
                    lang='zm'
                blob=(json.dumps(dict(action='run',language=lang,source=source))+'\n').encode()
                results={};elapsed={}
                for key in rng.sample(list(p),2):
                    proc=p[key]
                    start=time.perf_counter_ns()
                    proc.stdin.write(blob)
                    proc.stdin.flush()
                    data=proc.stdout.readline()
                    elapsed[key]=(time.perf_counter_ns()-start)/1e6
                    answer=json.loads(data)
                    assert answer['ok'] and elapsed[key]>0,(key,answer)
                    results[key]=answer['output']
                assert len(set(results.values()))==1,(label,seed)
                if lang=='zm':
                    totals=list(map(int,results['old'].split()))
                    assert len(totals)==1024 and sum(totals)==shots
                else:
                    totals=[int(x.split()[1]) for x in results['old'].splitlines()[2:]]
                    assert len(totals)==2 and sum(totals)==shots
                if j>=0:rows.append(dict(name=label,shots=shots,seed=seed,ms=elapsed,output=results['old']))
    finally:
        for proc in p.values():proc.stdin.close()
        for proc in p.values():assert proc.wait(timeout=15)==0
    summary={}
    for name in tasks:
        obs=[r['ms'] for r in rows if r['name']==name]
        ratios=[o['old']/o['candidate'] for o in obs]
        ci=sorted(st.median(rng.choices(ratios,k=len(ratios))) for _ in range(5000))
        summary[name]=dict(old=st.median(o['old'] for o in obs),candidate=st.median(o['candidate'] for o in obs),ratio=st.median(ratios),low=ci[124],high=ci[4874],wins=sum(x>1 for x in ratios))
        print(info['os'],name,round(summary[name]['ratio'],3),'x',summary[name]['wins'],'/',reps,flush=True)
    (dest/'host-readout.json').write_text(json.dumps(dict(info=info,summary=summary,rows=rows)))
if __name__=='__main__':compare(*sys.argv[1:4],int(sys.argv[4]) if len(sys.argv)>4 else 31)
