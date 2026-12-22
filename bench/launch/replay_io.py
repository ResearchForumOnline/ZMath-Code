"""Check file and warm comparisons without running any of the old binaries."""
from pathlib import Path
import csv
import hashlib
import io
import json
from statistics import median
import zipfile

root = Path(__file__).resolve().parent
native = root.parent/'general'/'results'
hosts = {'Windows':'Windows', 'Linux':'Linux', 'Darwin':'macOS'}
jobs = {'windows-2025':'Windows', 'ubuntu-24.04':'Linux', 'macos-15':'macOS'}
tasks = ['Matrix product','Memory difference','Two-thread bitmap','Fourth difference','CSV separators']


def archives(path):
    meta = json.loads((path/'artifacts.json').read_bytes())
    assert len(meta)==3 and len({m['run_id'] for m in meta})==1
    for item in meta:
        data = (path/(str(item['id'])+'.zip')).read_bytes()
        assert len(data)==item['size']
        assert 'sha256:'+hashlib.sha256(data).hexdigest()==item['digest']
        with zipfile.ZipFile(io.BytesIO(data)) as z:
            assert z.testzip() is None
            yield item,z


def table(path):
    with path.open(encoding='utf-8',newline='') as f:
        return list(csv.DictReader(f))


def one(rows,**keys):
    result, = [r for r in rows if all(r[k]==str(v) for k,v in keys.items())]
    return result


commands = table(root/'commands.csv')
assert len(commands)==60
for n in range(46,50):
    seen = set()
    for item,z in archives(root/str(n)):
        host = jobs[item['name'].removeprefix('cli-io-')]
        seen.add(host)
        data = list(csv.DictReader(io.StringIO(z.read('io-results.csv').decode('ascii'))))
        assert len(data)==155
        for task in ['source','source520k','print','pack','unpack']:
            rows = [r for r in data if r['task']==task]
            assert sorted(int(r['rep']) for r in rows)==list(range(31))
            assert all(min(int(x['prev']),int(x['next']))>0 for x in rows)
            old,new = (median(int(r[k]) for r in rows)/1e6 for k in ('prev','next'))
            x = one(commands,round=n,host=host,task=task,run=item['run_id'],pairs=31)
            assert (float(x['release_ms']),float(x['candidate_ms']))==(old,new)
            assert round(100*(1-new/old),3)==float(x['percent_lower'])
            assert sum(int(r['prev'])>int(r['next']) for r in rows)==int(x['paired_wins'])
    assert seen==set(hosts.values())
print('Verified 1,860 paired file measurements.')

scored = table(native/'comparisons.csv')
warm = table(root/'in-memory.csv')
totals = table(root/'rounds.csv')
assert len(warm)==315 and len(totals)==28
for n in range(43,50):
    seen = set()
    for item,z in archives(native/str(n)):
        meta = json.loads(z.read('host.json'))
        host = hosts[meta['os']]
        seen.add(host)
        trials = json.loads(z.read('host-diagnostic.json'))
        assert len(trials)==55
        for i,task in enumerate(tasks,1):
            rows = [r for r in trials if r['task']==i]
            assert sorted(r['rep'] for r in rows)==list(range(11))
            zm = median(r['ms']['ZMath'] for r in rows)
            for ref in ('C','C++','Rust'):
                other = median(r['ms'][ref] for r in rows)
                x = one(warm,round=n,host=host,task=task,control=ref,mode='memory',
                        run=item['run_id'],commit=meta['commit'],trials=11)
                assert (float(x['zmath_ms']),float(x['control_ms']))==(zm,other)
                assert int(x['win'])==int(zm<other)
    assert seen==set(hosts.values())
    for host in ('All',*hosts.values()):
        summary = one(totals,round=n,host=host)
        for mode,key in [('latency','single'),('batch','batch'),('memory','in_memory')]:
            rows = [r for r in scored+warm if r['round']==str(n) and r['mode']==mode and
                    (host=='All' or r['host']==host)]
            assert len(rows)==(45 if host=='All' else 15)
            assert all(r['run']==summary['run'] and r['commit']==summary['commit'] for r in rows)
            assert sum(int(r['win']) for r in rows)==int(summary[key])
            if mode!='memory':
                assert sum(float(r['low'])>1 for r in rows)==int(summary[key+'_interval_above_one'])
print('Verified 315 memory comparisons and 28 summaries against the native audit.')
