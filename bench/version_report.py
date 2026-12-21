"""Check the separate one-Mac experiment and summarize paired observations."""
from pathlib import Path
from statistics import median
import csv, hashlib, json, random, zipfile

root = Path(__file__).resolve().parent/'results/hosted'
diagnostic = root/'versions'
info = json.loads((diagnostic/'source.json').read_text())
archive = diagnostic/(str(info['id'])+'.zip')
assert 'sha256:'+hashlib.sha256(archive.read_bytes()).hexdigest()==info['digest']
summary=[]
with zipfile.ZipFile(archive) as z,zipfile.ZipFile(root/'raw/17397499798.zip') as old:
    print(json.loads(z.read('meta.json')))
    for mode,count in [('batch',31),('latency',101)]:
        data=json.loads(z.read(mode+'.json'))
        baseline=json.loads(old.read('host-'+mode+'.json'))
        assert len(data)==len(baseline)==5*count
        for a,b in zip(data,baseline):
            assert all(a[k]==b[k] for k in ('task','n','seed'))
            assert sorted(a['ms'])==sorted(a['order'])==['0.1.1','0.1.2']
            assert min(a['ms'].values())>0
        for t,name in enumerate(('Distance','Mirrors','Center','Invalid','Dot'),1):
            group=[r['ms'] for r in data if r['task']==t]
            assert len(group)==count
            before,after=[median(d[v] for d in group) for v in ('0.1.1','0.1.2')]
            ratios=[d['0.1.1']/d['0.1.2'] for d in group]
            rng=random.Random(2108+t)
            boot=sorted(median(rng.choices(ratios,k=count)) for _ in range(5000))
            summary.append([mode,name,count,before,after,100*(1-after/before),median(ratios),
                            boot[124],boot[4874],sum(x>1 for x in ratios)])
            print(mode,name,*[round(v,4) for v in summary[-1][3:]])
with (diagnostic/'results.csv').open('w',newline='',encoding='utf8')as f:
    w=csv.writer(f,lineterminator='\n')
    w.writerow(['mode','task','pairs','old_ms','new_ms','saving_pct','paired_old_over_new','low','high','wins'])
    w.writerows(summary)
