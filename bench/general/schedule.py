import json, random, zipfile
from pathlib import Path
from fixtures import HERE

def schedule(mode):
    batch=mode=='batch'
    rng=random.Random(561197 if batch else 580433)
    for rep in range(-1 if batch else -2,31 if batch else 101):
        order=list(range(1,6))
        rng.shuffle(order)
        for t in order:
            n=rng.randrange(450000,550001)
            seed=rng.randrange(1,2000000000 if batch else 2147483647)
            names=['C','C++','Rust','ZMath']
            rng.shuffle(names)
            yield dict(task=t,n=n,seed=seed,rep=rep,order=names)

def check_schedule(mode):
    path=HERE.parent/'results'/'hosted'/'raw'/'17397499798.zip'
    with zipfile.ZipFile(path) as z:
        old=json.loads(z.read('host-'+mode+'.json'))
    actual=[r for r in schedule(mode) if r['rep']>=0]
    expected=[{k:r[k] for k in actual[0]} for r in old]
    assert actual==expected, 'schedule mismatch'

if __name__=='__main__':
    for mode in ['batch','latency']:
        check_schedule(mode)
