"""CLI only. Fixed arguments in randomized matched quartets. No official scores."""
from pathlib import Path as P
import random,hashlib,time,subprocess as sp,json
def digest(x):return hashlib.sha256(x).hexdigest()
def prepare_cli(where,binary):
    rng=random.Random(1183)
    src=[];answer=0
    for i in range(90):
        ns=[rng.randrange(100000,900000) for j in range(132)]
        answer+=sum(ns)
        src.append(f'fn tile{i}() -> i64:\n    let v = 0\n'+''.join(f'    v += {j}\n' for j in ns)+'    return v\n')
    src.append('fn main():\n    let total = 0\n'+''.join(f'    total += tile{i}()\n' for i in range(90))+'    print(total)\n')
    files={'small':'fn main():\n    print(8173)\n','bulk':'\n'.join(src),'comments':'# dots\n'+('#'+'.'*1018+'\n')*960+'fn main():\n    print(23)\n'}
    def call(*cmd):return sp.check_output(cmd,cwd=where,timeout=35)
    stats={}
    for name,body in files.items():
        s=where/(name+'.zm')
        s.write_bytes(body.encode())
        stats[s.name]=dict(sha256=digest(s.read_bytes()),length=s.stat().st_size)
        if name=='comments':continue
        z=s.with_suffix('.zmb')
        call(binary,'build',s,'-o',z)
        stats[z.name]=dict(sha256=digest(z.read_bytes()),length=z.stat().st_size)
    expected={'small.zm':8173,'small.zmb':8173,'comments.zm':23,'bulk.zm':answer,'bulk.zmb':answer}
    for name,num in expected.items():
        assert int(call(binary,'run',name))==num
    return stats,expected
def matched_files(where,dest,ext,count=41):
    binaries={name:where/(name+'-compiler'+ext) for name in ['base','candidate','prev']}
    stats,expected=prepare_cli(where,binaries['base'])
    for name in ['small','bulk']:
        p=where/(name+'2.zmb')
        sp.run([binaries['candidate'],'build',name+'.zm','-o',p],cwd=where,timeout=35,check=True)
        assert p.read_bytes()==(where/(name+'.zmb')).read_bytes()
    rng=random.Random(185910)
    rows=[]
    for j in range(-2,count):
        for name in rng.sample([*expected,'version'],len(expected)+1):
            args=['version'] if name=='version' else ['run',name]
            us={}
            for key in rng.sample(['base','twin','candidate','prev'],4):
                b=binaries['base' if key=='twin' else key]
                start=time.perf_counter_ns()
                output=sp.check_output([b,*args],cwd=where,timeout=35)
                elapsed=time.perf_counter_ns()-start
                assert (int(output)==expected[name] if name in expected else output.strip())
                us[key]=elapsed/1e3
            if j>=0:rows.append(dict(case=name,block=j,us=us))
    data=dict(files=stats,values=expected,rows=rows,tools={k:digest(p.read_bytes()) for k,p in binaries.items()})
    (dest/'host-files.json').write_text(json.dumps(data))
    print('CLI checks',len(rows)*4,flush=True)
