"""Native, paired single-process trials. No compilers in the timed region."""
import argparse,statistics as st
from compare import *
args=argparse.ArgumentParser()
args.add_argument('--exe',default='fast'+ext)
args.add_argument('--reps',type=int,default=31)
args.add_argument('--label',default='paired')
args.add_argument('--fresh',action='store_true')
args.add_argument('--seed',type=int)
args.add_argument('--matched',action='store_true')
opts=args.parse_args()
targets={'C':'c'+ext,'C++':'cpp'+ext,'Rust':'rs'+ext,'ZMath':opts.exe}
if opts.matched:
    targets={k:'wide-'+v if k!='ZMath' else v for k,v in targets.items()}
def measure(name,task,n,seed):
    start=time.perf_counter_ns()
    value=int(sp.check_output([str(OUT/targets[name]),str(task),str(n),str(seed)],timeout=30))
    return value, (time.perf_counter_ns()-start)/1e6
data=[]
rng=random.Random(opts.seed if opts.seed is not None else (33217 if opts.fresh else 14309))
for rep in range(-2,opts.reps):
    tasks=list(range(1,6))
    rng.shuffle(tasks)
    for task in tasks:
        n=500000 if not opts.fresh else rng.randrange(450000,550001)
        seed=1729 if not opts.fresh else rng.randrange(1,2147483647)
        order=list(targets);rng.shuffle(order)
        pairs={k:measure(k,task,n,seed) for k in order}
        if len(set(v[0] for v in pairs.values()))!=1:raise Exception((task,n,seed,pairs))
        if rep>=0:data.append(dict(task=task,n=n,seed=seed,rep=rep,order=order,result=pairs['ZMath'][0],ms={k:round(x[1],6) for k,x in pairs.items()}))
    if rep in (4,12,opts.reps-1):
        print(rep+1,flush=True)
        for t in range(1,6):
            rows=[r['ms'] for r in data if r['task']==t]
            print(t,*(f'{k} {st.median(r[k] for r in rows):.3f}' for k in targets),flush=True)
(OUT/(opts.label+'.json')).write_text(json.dumps(data,indent=1)+'\n')
