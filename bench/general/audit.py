"""Recalculate all results from the checksummed archives. No live timings."""
import csv, hashlib, json, random, statistics, zipfile, sys, math
from fixtures import HERE, prepare
from schedule import check_schedule, schedule
from oracle import Answers
from statistics import median

DEST=HERE/'results'
HOSTS=('Windows','Linux','macOS')
OS={'Windows':'Windows','Linux':'Linux','Darwin':'macOS'}
REFS=('C','C++','Rust')
TASKS=('Matrix product','Memory difference','Two-thread bitmap','Fourth difference','CSV separators')
MODES=('batch','latency')

def verify_answers():
    oracle=Answers()
    for mode in MODES:
        check_schedule(mode)
        for r in schedule(mode):
            if r['rep']<0: continue
            if mode=='batch':
                r['per_process']=32
                r['results']=[oracle.answer(r['task'],r['n'],r['seed']+i*137) for i in range(32)]
            else:
                r['result']=oracle.answer(r['task'],r['n'],r['seed'])
            yield mode,r

def audit():
    inputs=prepare()
    answers={k:[] for k in MODES}
    for mode,r in verify_answers():
        answers[mode].append(r)
    out=[]
    for folder in sorted(p.parent for p in DEST.glob('*/artifacts.json')):
        runs=json.loads((folder/'artifacts.json').read_text())
        assert len(runs)==3 and len(set(x['run_id'] for x in runs))==1
        seen=set()
        emitted=set()
        commits=set()
        for item in sorted(runs,key=lambda r:r['name']):
            path=folder/(str(item['id'])+'.zip')
            assert path.stat().st_size==item['size']
            assert item['digest']=='sha256:'+hashlib.sha256(path.read_bytes()).hexdigest()
            with zipfile.ZipFile(path) as z:
                meta=json.loads(z.read('host.json'))
                host=OS[meta['os']]
                assert host not in seen and meta['inputs']==inputs
                assert meta['arch'].lower() in (('arm64','aarch64') if host=='macOS' else ('amd64','x86_64'))
                seen.add(host)
                commits.add(meta['commit'])
                emitted.add(meta['emitted'])
                diagnostic=json.loads(z.read('host-diagnostic.json'))
                assert len(diagnostic)==55
                for trial,want in zip(diagnostic,answers['batch'][:55]):
                    trial=dict(trial)
                    times=trial.pop('ms')
                    result=trial.pop('result')
                    assert result==want['results'][0]
                    assert list(times)==want['order'] and all(math.isfinite(v) and v>0 for v in times.values())
                    assert trial=={k:v for k,v in want.items() if k not in ['results','per_process']}
                for mode in MODES:
                    rows=json.loads(z.read('host-'+mode+'.json'))
                    assert len(rows)==len(answers[mode])
                    times=[]
                    for row,want in zip(rows,answers[mode]):
                        m=row.pop('ms')
                        assert row==want,(folder,host,mode,row['task'],row['rep'])
                        assert list(m)==row['order'] and all(math.isfinite(v) and v>0 for v in m.values())
                        times.append((row['task'],m))
                    for t,label in enumerate(TASKS,1):
                        a=[m for task,m in times if task==t]
                        zmed=median(m['ZMath'] for m in a)
                        for ref in REFS:
                            rmed=median(m[ref] for m in a)
                            ratios=[m[ref]/m['ZMath'] for m in a]
                            rng=random.Random(2108+t)
                            n=len(a)
                            boot=sorted(median(rng.choices(ratios,k=n)) for _ in range(5000))
                            out.append(dict(round=folder.name,host=host,mode=mode,task=label,
                                 control=ref,zmath_ms=zmed,control_ms=rmed,win=int(zmed<rmed),
                                 median_ratio=round(rmed/zmed,8),paired_ratio=round(median(ratios),8),
                                 low=round(boot[124],8),high=round(boot[4874],8),
                                 paired_wins=sum(r>1 for r in ratios),trials=n,
                                 run=item['run_id'],commit=meta['commit']))
        assert len(commits)==1 and seen==set(HOSTS) and len(emitted)==1
        print('Verified',folder.name,*commits,flush=True)
    with (DEST/'comparisons.csv').open('w',newline='') as f:
        writer=csv.DictWriter(f,fieldnames=out[0].keys(),lineterminator='\n')
        writer.writeheader()
        writer.writerows(out)
    return out

def scores(rows):
    for label in sorted(set(r['round'] for r in rows)):
        for mode in MODES:
            subset=[r for r in rows if r['round']==label and r['mode']==mode]
            assert len(subset)==45
            print(label,mode,'wins',sum(r['win'] for r in subset),'intervals above 1',sum(r['low']>1 for r in subset))
            for host in HOSTS:
                print(host,[sum(r['win'] for r in subset if r['host']==host and r['task']==t) for t in TASKS])
if __name__=='__main__':
    scores(audit())
