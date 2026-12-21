"""Amortized native timings. Each process handles 32 fresh requests; verify every output."""
from compare import *
import argparse
ap=argparse.ArgumentParser()
ap.add_argument('--label',default='batch')
ap.add_argument('--reps',type=int,default=15)
ap.add_argument('--per-process',type=int,default=32)
ap.add_argument('--seed',type=int,default=68726)
ap.add_argument('--fresh',action='store_true')
args=ap.parse_args()
code=sp.check_output([zmath,'version'])
print(code.decode().strip())
zsrc=OUT/'batch-gen.c'
if zsrc.exists():zsrc.unlink()
build([zmath,'emit-c','task.zm','-o',str(zsrc)])
src=zsrc.read_text().split('int main(')[0]
c=Path('wide.c').read_text().split('int main(')[0]
rs=Path('wide.rs').read_text().split('fn main()')[0]
main=r"""
int main(int argc,char** argv){
    if(argc!=5)return 2;
    int t=atoi(argv[1]),n=atoi(argv[2]),reps=atoi(argv[4]);
    I seed=atoll(argv[3]);
    if(n<1||n>1048576||seed<1||seed>=2100000000||reps<1||reps>1024)return 2;
    INIT
    for(int i=0;i<reps;i++){
        RESET
        I v=FUNCTION(t,n,seed+i*137);
        printf("%lld\n",(long long)v);
    }
    return 0;
}
"""
# All five workloads overwrite each active element before reading it. Both C and
# generated C reuse an arena. No general-purpose uninitialised allocation is exposed.
Path('batch-z.c').write_text(src+main.replace('INIT','for(int i=0;i<32;i++)rev[W[i]]=i+1;').replace('RESET','used=allocations=written=0;budget=50000000;').replace('FUNCTION','f0'))
Path('batch-c.c').write_text(c+main.replace('INIT','').replace('RESET','').replace('FUNCTION','run'))
Path('batch-rs.rs').write_text(rs+r"""
fn main(){
    let v:Vec<usize>=std::env::args().skip(1).map(|s|s.parse().unwrap()).collect();
    for i in 0..v[3]{println!("{}",run(v[0],v[1],v[2]+i*137));}
}
""")
build([zig,'cc','-O3','-std=c17','batch-z.c','-o','batch-z'+ext])
build([zig,'cc','-O3','-std=c17','batch-c.c','-o','batch-c'+ext])
build([zig,'cc','-O3','-x','c++','-std=c++17','-nostdlib++','batch-c.c','-o','batch-cpp'+ext])
build([rust,'--edition=2021','-C','opt-level=3','-C','target-cpu=native','batch-rs.rs','-o','batch-rs'+ext])
targets={'C':'c','C++':'cpp','Rust':'rs','ZMath':'z'}
data=[]
rng=random.Random(args.seed)
for rep in range(-1,args.reps):
    order=list(range(1,6))
    rng.shuffle(order)
    for t in order:
        n=500000 if not args.fresh else rng.randrange(450000,550001)
        seed=rng.randrange(1,2000000000)
        times={}; expected=None
        names=list(targets)
        rng.shuffle(names)
        for name in names:
            cmd=[str(OUT/('batch-'+targets[name]+ext)),str(t),str(n),str(seed),str(args.per_process)]
            start=time.perf_counter_ns()
            result=sp.check_output(cmd,timeout=45)
            times[name]=round((time.perf_counter_ns()-start)/1e6/args.per_process,6)
            parsed=list(map(int,result.splitlines()))
            if expected is None:expected=parsed
            if parsed!=expected or len(parsed)!=args.per_process:raise ValueError((t,n,seed,name))
        if rep>=0:data.append(dict(task=t,n=n,seed=seed,rep=rep,per_process=args.per_process,order=names,ms=times,results=expected))
    if rep in (2,args.reps-1):
        for t in range(1,6):
            rows=[r['ms'] for r in data if r['task']==t]
            print(t,*(f'{k} {statistics.median(r[k] for r in rows):.3f}' for k in targets),flush=True)
Path(args.label+'.json').write_text(json.dumps(data,indent=1)+'\n')
