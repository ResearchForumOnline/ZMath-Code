"""Separate diagnostic. Compare two compiler versions on one Apple silicon runner.
The result cannot change any comparison with the external references.
Run in a full checkout with the same Zig, Go and Python environment as host.py.
"""
import json, os, platform, random, statistics, subprocess as sp, tempfile, time, zipfile
from pathlib import Path
import ziglang

root = Path(__file__).resolve().parents[1]
out = root / 'build' / 'mac-versions'
out.mkdir(parents=True, exist_ok=True)
zig = Path(ziglang.__file__).parent / 'zig'
versions = {'0.1.1':'760709ab92828a4fd4c90cd852bda4cd22b9eb37', '0.1.2':'f195afaea742c3ca511f92559efaec180e138367'}
versions = {v:sp.check_output(['git','rev-parse',sha],cwd=root,text=True).strip() for v,sha in versions.items()}
assert platform.system() == 'Darwin' and platform.machine() == 'arm64'
meta = dict(os=platform.platform(), cpu=sp.check_output(['sysctl','-n','machdep.cpu.brand_string'],text=True).strip(),
            versions=versions, zig=sp.check_output([zig,'version'],text=True).strip())
print(meta, flush=True)
(out/'meta.json').write_text(json.dumps(meta,indent=2)+'\n')
old = root/'bench/results/hosted/raw/17397499798.zip'
commands = {}
with tempfile.TemporaryDirectory() as td:
    for v,rev in versions.items():
        source = Path(td)/v
        source.mkdir()
        pack = source/'source.zip'
        sp.run(['git','archive','--format=zip','-o',pack,rev],cwd=root,check=True)
        with zipfile.ZipFile(pack) as f:
            f.extractall(source)
        for name in ('task.zm','batch.py','match.py','host.py'):
            assert (source/'bench'/name).read_bytes() == (root/'bench'/name).read_bytes()
        cli = source/'zmath'
        sp.run(['go','build','-trimpath','-buildvcs=false','-ldflags=-s -w','-o',cli,'.'],cwd=source,check=True)
        assert v in sp.check_output([cli,'version'],text=True)
        sp.run([cli,'fast','bench/task.zm','-o','single'],cwd=source,check=True,
               env=dict(os.environ,ZMATH_CC=str(zig)))
        sp.run([cli,'emit-c','bench/task.zm','-o','code.c'],cwd=source,check=True)
        # Reuse the exact adapter from the primary benchmark.
        driver = (source/'bench/batch.py').read_text()
        adapter = driver.split('main=r"""',1)[1].split('"""',1)[0]
        adapter = adapter.replace('INIT','for(int i=0;i<32;i++)rev[W[i]]=i+1;').replace(
            'RESET','used=allocations=written=0;budget=50000000;').replace('FUNCTION','f0')
        (source/'batch.c').write_text((source/'code.c').read_text().split('int main(')[0]+adapter)
        sp.run([zig,'cc','-O3','-std=c17','batch.c','-o','batch'],cwd=source,check=True)
        commands[v] = {'latency':source/'single','batch':source/'batch'}
    for mode in ('batch','latency'):
        with zipfile.ZipFile(old) as z:
            schedule = json.loads(z.read('host-'+mode+'.json'))
        rng = random.Random(927141 if mode=='batch' else 927149)
        data = []
        # Warm each task once for batches and twice for single launches.
        warm = 5 if mode=='batch' else 10
        for index,row in enumerate(schedule[:warm]+schedule):
            argv = [str(row[k]) for k in ('task','n','seed')]
            if mode=='batch':
                argv.append(str(row['per_process']))
            expected = row['results'] if mode=='batch' else [row['result']]
            order = list(versions)
            rng.shuffle(order)
            times = {}
            for v in order:
                cmd = [str(commands[v][mode]),*argv]
                start = time.perf_counter_ns()
                result = sp.check_output(cmd,timeout=45)
                elapsed = time.perf_counter_ns()-start
                assert list(map(int,result.splitlines()))==expected
                times[v] = elapsed/1e6/len(expected)
            if index>=warm:
                data.append(dict(task=row['task'],n=row['n'],seed=row['seed'],order=order,ms=times))
        (out/(mode+'.json')).write_text(json.dumps(data,indent=1)+'\n')
        for t in range(1,6):
            group = [x['ms'] for x in data if x['task']==t]
            ratios = [x['0.1.1']/x['0.1.2'] for x in group]
            print(mode,t,len(group),*[statistics.median(x[v] for x in group) for v in versions],
                  statistics.median(ratios),sum(k>1 for k in ratios),flush=True)
