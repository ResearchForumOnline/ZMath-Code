"""Isolate VM dispatch from four-position scheduling. Never used for scoring."""
from pathlib import Path as P
import json,os,sys,zipfile,random,platform,hashlib,subprocess as sp
import numpy as np
lab=P(__file__).resolve().parent
src=lab.parents[1]/'development-compiler'
def digest(f):return hashlib.sha256(f.read_bytes()).hexdigest()
def run(*args,cwd=src):
    return sp.check_output(args,cwd=cwd,timeout=180,text=True).strip()
def main():
    root=src/'build'/'automatic'
    root.mkdir(parents=True,exist_ok=False)
    header=(lab/('windows_clock.go.txt' if os.name=='nt' else 'workloads.go.txt')).read_text()
    header=header[:header.index('func TestSameWindows')].replace('    "math/rand"\n','')
    if os.name=='nt':
        header=header.replace('    "time"\n','')
    probe=src/'internal_ablation_test.go'
    assert not probe.exists()
    probe.write_bytes((header+'''
func TestAblation(t *testing.T){
    dir:=os.Getenv("LAB_CASES")
    src,e:=os.ReadFile(filepath.Join(dir,"filter.zm"))
    if e!=nil{t.Fatal(e)}
    p:=mustProgram(t,string(src))
    entry:=p.find("main")
    rep,_:=strconv.Atoi(os.Getenv("LAB_REP"))
    if rep<0{t.Fatal("rep")}
    data,err:=os.ReadFile(filepath.Join(dir,"case.bin"))
    if err!=nil{t.Fatal(err)}
    v:=make([]int64,len(data))
    for i,x:=range data{v[i]=int64(x)}
'''+('''    frequency:=now(hz)
    _=now(stamp)
    begin:=now(stamp)
''' if os.name=='nt' else '''    begin:=time.Now()
''')+'''    m,got,e:=executeWithVectors(p,entry,[]int64{0,4},[][]int64{v},DefaultBudget)
'''+('''    ns:=(now(stamp)-begin)*1000000000/frequency
''' if os.name=='nt' else '''    ns:=time.Since(begin).Nanoseconds()
''')+'''    if e!=nil { t.Fatal(e) }
    raw,e:=json.Marshal([]int64{got,ns,DefaultBudget-m.fuel,m.auto.integers})
    if e!=nil { t.Fatal(e) }
    fmt.Println("ZWORK",string(raw))
}
''').encode())
    file=src/'window.go'
    orig=file.read_text()
    assert orig.endswith('}\n') and orig.count('func (e *vectorEngine) filter(')==1
    ungrouped=orig[:orig.index('func (e *vectorEngine) filter(')]+'''func (e *vectorEngine) filter(v []int64,k,center int64) int64 {
    var total int64
    for i:=0;i+4<len(v);i++{
        w:=v[i:i+5]
        total+=response(w[0],w[1],w[2],w[3],w[4],k,center)
    }
    e.retire(2*(len(v)-4),false)
    return total
}
'''
    scalar=orig[:orig.index('func (m *machine) window')]+'''func (m *machine) window(f *function, pc int, reg []int64) {}
'''
    bins={}
    meta=dict(os=platform.system(),arch=platform.machine(),head=run('git','rev-parse','HEAD'),commit=run('git','rev-parse','HEAD',cwd=lab),go=run('go','version'),variants={})
    for label,body in [('ordinary',scalar),('one',ungrouped),('four',orig)]:
        f=root/(label+'.go.txt')
        f.write_bytes(body.encode())
        overlay=root/(label+'.json')
        overlay.write_text(json.dumps({'Replace':{str(file):str(f)}}))
        exe=root/(label+('.exe' if os.name=='nt' else ''))
        run('go','test','-c','-trimpath','-buildvcs=false','-overlay='+str(overlay),'-o',exe,'.')
        bins[label]=exe
        meta['variants'][label]=dict(source=digest(f),binary=digest(exe))
    assert len({digest(f) for f in bins.values()})==3
    task=(src/'bench/general/task.zm').read_text()
    assert task.count('6*a[i]-4*')==1
    rng=random.Random(173265);order=random.Random(104982)
    cases=[]
    for rep in range(33):
        for k,c in rng.sample([(4,6),(3,2),(10,40)],3):
            (root/'filter.zm').write_bytes(task.replace('6*a[i]-4*',f'{c}*a[i]-{k}*').encode())
            n=rng.randrange(99000,143001)
            seed=rng.randrange(0,2**30)
            data=random.Random(seed).randbytes(n)
            (root/'case.bin').write_bytes(data)
            v=np.frombuffer(data,dtype=np.uint8).astype(np.int64)
            ans=int(np.abs(v[:-4]+v[4:]+c*v[2:-2]-k*(v[1:-3]+v[3:-1])).sum())
            ns={};fuel={};terms={}
            for tag in order.sample(list(bins),3):
                out=sp.check_output([bins[tag],'-test.run','^TestAblation$','-test.v','-test.count=1'],cwd=root,env={**os.environ,'LAB_CASES':str(root),'LAB_REP':str(rep)},timeout=35,text=True)
                got,ns[tag],fuel[tag],terms[tag]=json.loads(next(s[6:] for s in out.splitlines() if s.startswith('ZWORK ')))
                assert ans==got and ns[tag]>0 and terms[tag]==(0 if tag=='ordinary' else 2*((n-5)&~3)),(ans,got,ns,terms)
            assert len(set(fuel.values()))==1
            if rep>=2:cases.append(dict(seed=seed,n=n,k=k,c=c,answer=ans,ns=ns,fuel=fuel,terms=terms))
    (root/'host.json').write_text(json.dumps(meta))
    (root/'host-ablation.json').write_text(json.dumps(cases))
    print(len(cases),'matched VM triples')
if __name__=='__main__':main()
