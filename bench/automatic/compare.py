"""Unscored local simulator comparison. Use Python 3.11+, Git and Go.
    python bench/automatic/compare.py build/automatic
"""
from pathlib import Path
import hashlib,io,json,os,platform,random,statistics as st,subprocess as sp,sys,tempfile,zipfile
BASE='0f0a03fbb81e2696b6b915bf890c8ccde1c51946'
ROOT=Path(__file__).resolve().parents[2]
probe=Path(__file__).with_name('probe.go.txt')
EXTRA=['go.mod','go.sum','studio.html','AGENTS.md']
def digest(data):
    return hashlib.sha256(data).hexdigest()
def build(root,new):
    root.mkdir()
    root=root.resolve()
    if new:
        for pattern in ['*.go','runtime/*.h','examples/*.zm','models/*',*EXTRA]:
            for p in ROOT.glob(pattern):
                out=root/p.relative_to(ROOT)
                out.parent.mkdir(parents=True,exist_ok=True)
                out.write_bytes(p.read_bytes())
    else:
        data=sp.check_output(['git','archive','--format=zip',BASE,'--','*.go','runtime','examples',*EXTRA],cwd=ROOT)
        with zipfile.ZipFile(io.BytesIO(data)) as z:
            assert all((root/name).resolve().is_relative_to(root) for name in z.namelist())
            z.extractall(root)
    (root/'engine_probe_test.go').write_bytes(probe.read_bytes())
    binary=root/('probe.exe' if os.name=='nt' else 'probe')
    sp.run(['go','test','-c','-trimpath','-buildvcs=false','-o',binary,'.'],cwd=root,timeout=240,check=True)
    return binary
def run(output,reps=31):
    assert reps>=3
    output.mkdir(exist_ok=False,parents=True)
    info=dict(platform=platform.platform(),machine=platform.machine(),toolchain=sp.check_output(['go','version'],text=True).strip(),
              base=BASE,head=sp.check_output(['git','rev-parse','HEAD'],text=True,cwd=ROOT).strip(),
              probe=digest(probe.read_bytes()),reps=reps)
    rng=random.Random(21791)
    raw=[]
    with tempfile.TemporaryDirectory(prefix='zauto-') as tmp:
        paths={k:build(Path(tmp)/k,k=='candidate') for k in ('old','candidate')}
        for k,p in paths.items():
            info[k]={f:digest((p.parent/f).read_bytes()) for f in ['machine.go','project.go','vm.go','codebook.go','examples/rank.zm']}
        for rep in range(-2,reps):
            row={}
            for key in rng.sample(list(paths),2):
                cmd=[paths[key],'-test.run','^TestAutomaticProbe$','-test.count=1','-test.v']
                p=sp.run(cmd,cwd=paths[key].parent,env={**os.environ,'PROBE_INDEX':str(rep)},capture_output=True,text=True,timeout=90)
                if p.returncode:
                    raise RuntimeError(p.stdout[-900:]+p.stderr[-900:])
                row[key]=json.loads(next(line[9:] for line in p.stdout.splitlines() if line.startswith('ZMEASURE ')))
            assert len(row['old'])==6 and row['old'].keys()==row['candidate'].keys()
            for name in row['old']:
                a,b=row['old'][name],row['candidate'][name]
                assert a[1:]==b[1:] and min(a[0],b[0])>0,(rep,name,a,b)
            if rep>=0:raw.append(row)
    report={}
    rng=random.Random(226)
    for name in raw[0]['old']:
        a,b=[[r[k][name][0]/r[k][name][1] for r in raw] for k in ('old','candidate')]
        ratio=[x/y for x,y in zip(a,b)]
        boot=sorted(st.median(rng.choices(ratio,k=reps)) for _ in range(5000))
        report[name]=dict(old_ns=st.median(a),candidate_ns=st.median(b),ratio=st.median(ratio),low=boot[124],high=boot[4874],wins=sum(x>1 for x in ratio))
        print(name,round(report[name]['ratio'],4),'times',report[name]['wins'],'/',reps,flush=True)
    (output/'host.json').write_text(json.dumps(info,indent=2))
    (output/'host-pairs.json').write_text(json.dumps(raw))
    (output/'host-comparison.json').write_text(json.dumps(report,indent=1))
if __name__=='__main__':
    run(Path(sys.argv[1]).resolve(),*map(int,sys.argv[2:]))
