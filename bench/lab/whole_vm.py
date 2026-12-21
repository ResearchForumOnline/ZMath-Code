"""Same .zm source and fresh byte windows. VM times have no native scores."""
import json,os,subprocess as sp,random,sys
from pathlib import Path as P
script=P(__file__).resolve()
project=script.parents[2]
root=project/'development-compiler'
sys.path.insert(0,str(root/'bench/general'))
from build import HERE,OUT,EXT
from oracle import Answers
def run_study(old,dest):
    paths={}
    for tag,p in [('base',old),('candidate',root)]:
        probe=p/'internal_comparison_test.go'
        assert not probe.exists()
        probe.write_bytes(script.with_name('windows_clock.go.txt' if os.name=='nt' else 'workloads.go.txt').read_bytes())
        binary=OUT/(tag+'-vm'+EXT)
        sp.run(['go','test','-c','-trimpath','-buildvcs=false','-o',binary,'.'],cwd=p,check=True,timeout=210)
        paths[tag]=binary
    rng=random.Random(681824)
    order=random.Random(87533)
    oracle=Answers()
    samples=(OUT/'samples.bin').read_bytes()
    csv=(OUT/'quoted.csv').read_bytes()
    rows=[]
    for rep in range(-2,31):
        record={}
        for t in range(1,6):
            n=rng.randrange(98000,145001)
            seed=rng.randrange(1,2000000000)
            stride=256 if t==5 else 1
            data=csv if t==5 else samples
            off=seed*104729%((len(data)-n)//stride+1)*stride
            (OUT/f'case{t}.bin').write_bytes(data[off:off+n])
            record[t]=dict(task=t,n=n,seed=seed,answer=oracle.answer(t,n,seed),ns={},fuel={})
        for tag in order.sample(list(paths),2):
            env={**os.environ,'LAB_CASES':str(OUT),'LAB_REP':str(rep),'LAB_ZM':str(HERE/'task.zm')}
            s=sp.run([paths[tag],'-test.count=1','-test.v','-test.run','^TestSameWindows$'],env=env,cwd=OUT,timeout=45,capture_output=True,text=True)
            if s.returncode:raise RuntimeError(s.stdout[-900:]+s.stderr[-900:])
            answers=json.loads(next(x[6:] for x in s.stdout.splitlines() if x.startswith('ZWORK ')))
            for t,v in record.items():
                actual,ns,fuel,*extra=answers[str(t)]
                assert actual==v['answer'],(tag,rep,t,'answer',actual,v['answer'])
                assert ns>0,(tag,rep,t,'clock',ns)
                assert fuel>0,(tag,rep,t,'fuel',fuel)
                if extra:v.setdefault('go_clock_ns',{})[tag]=extra[0]
                v['ns'][tag]=ns
                v['fuel'][tag]=fuel
        for v in record.values():
            assert v['fuel']['candidate']==v['fuel']['base']
            if rep>=0:rows.append(v)
    (dest/'host-whole.json').write_text(json.dumps(rows))
    print('Checked VM output and cost for',len(rows),'measured pairs.',flush=True)
