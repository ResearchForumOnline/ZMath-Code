"""Verify the archived GitHub measurements and independently reconstruct each answer.
Run python bench/replay.py from the repository. Uses Zig cc, or set ZIG.
"""
import sys,os,subprocess as sp,csv,json,hashlib,zipfile,statistics as st
from pathlib import Path
root=Path(__file__).resolve().parents[1]
bench=root/'bench'
archive=bench/'results'/'hosted'/'raw'
out=root/'build'/'replay'
out.mkdir(parents=True,exist_ok=True)
with (root/'data/vocabulary.csv').open(encoding='utf8') as f:
    words=[int(row['V14'],2) for row in csv.DictReader(f)]
program=out/('oracle.exe' if os.name=='nt' else 'oracle')
sp.run([os.getenv('ZIG','zig'),'cc','-O3','-std=c17',bench/'oracle.c','-o',program],check=True)
records=json.loads((archive/'artifacts.json').read_text(encoding='utf-8-sig'))
assert len(records)==12 and len(set(r['id']for r in records))==12
schedules={}
inputs={}
trials=requests=0
for entry in records:
    p=archive/(str(entry['id'])+'.zip')
    assert 'sha256:'+hashlib.sha256(p.read_bytes()).hexdigest()==entry['digest']
    with zipfile.ZipFile(p) as z:
        assert not z.testzip()
        host=json.loads(z.read('host.json'))
        for kind in ['batch','latency']:
            rows=json.loads(z.read('host-'+kind+'.json'))
            if entry['run_id'] in (50706164929,50710426883):
                assert len(rows)==5*(31 if kind=='batch' else 101)
                key=entry['run_id'],host['os'],kind
                assert key not in schedules
                schedules[key]=[{k:v for k,v in row.items() if k!='ms'} for row in rows]
            for r in rows:
                trials+=1
                assert sorted(r['order'])==sorted(r['ms'])==['C','C++','Rust','ZMath']
                assert all(t>0 for t in r['ms'].values())
                answers=r['results'] if kind=='batch' else [r['result']]
                assert len(answers)==r.get('per_process',1)
                for i,answer in enumerate(answers):
                    k=(r['task'],r['n'],r['seed']+i*137)
                    assert inputs.setdefault(k,answer)==answer
                    requests+=1
for osname in ('Darwin','Linux','Windows'):
    for mode in ('batch','latency'):
        assert schedules[50706164929,osname,mode]==schedules[50710426883,osname,mode]
print('Same tasks, lengths, seeds, order and answers on all three hosts for 0.1.1 and 0.1.2.')
print('Verified',len(records),'artifacts,',trials,'timed trials,',requests,'requests including cross-host repeats.',flush=True)
text=' '.join(map(str,words))+'\n'+''.join('%d %d %d\n'%k for k in inputs)
results=sp.check_output([program],input=text.encode(),timeout=360)
got=list(map(int,results.splitlines()))
assert len(got)==len(inputs)
for (args,want),value in zip(inputs.items(),got):assert want==value,(args,want,value)
print('Matched',len(got),'unique triples covering',sum(k[1] for k in inputs),'generated values.')
