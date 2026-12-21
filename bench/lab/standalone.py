"""Independent standalone measurements. All compilation precedes timing."""
import hashlib,random,os,time,json,subprocess as sp
import numpy as np
from pathlib import Path as P

EXTRACT = r'''package main
import("os";"testing";"path/filepath";"strconv")
func TestStandaloneExport(t *testing.T){
    name:=os.Getenv("SOURCE_LAB")
    src,err:=os.ReadFile(name)
    if err!=nil {t.Fatal(err)}
    p:=mustProgram(t,string(src))
    s,err:=nativeSource(p)
    if err!=nil{t.Fatal(err)}
    for n,d:=range map[string]string{"entry":strconv.Itoa(p.find("main")),"native.go":string(s),"codebook.go":wordsSource,"machine.go":runtimeSource}{
        if e:=os.WriteFile(filepath.Join(os.Getenv("OUT_LAB"),n),[]byte(d),0600);e!=nil{t.Fatal(e)}
    }
}
'''
# Reuse the entire immutable five-task .zm. Use the very same generated
# function body with a separate clock and typed-vector caller.
CALL = r'''package main
import("fmt";"os";"strconv";"time")
func arg(i int)int64{
    x,e:=strconv.ParseInt(os.Args[i],10,64)
    if e!=nil{panic(e)}
    return x
}
func init(){
    n,seed,reps:=arg(1),arg(2),arg(3)
    a:=make([]int64,n)
    for i:=range a{a[i]=(int64(i)*seed+(int64(i)>>4))&255}
    m:=&machine{ram:[][]int64{a}}
    var total,fuel int64
    start:=time.Now()
    for i:=int64(0);i<reps;i++{
        m.fuel=DefaultBudget
        total+=zfnENTRY(m,0,4)
        fuel+=DefaultBudget-m.fuel
    }
    elapsed:=time.Since(start).Nanoseconds()
    fmt.Println(total,fuel,elapsed)
    os.Exit(0)
}
'''
PROGRAMS={
'launch':'''fn main(n: i64) -> i64:
    return n+1
''',
'signal':'''fn main(n: i64, seed: i64) -> i64:
    let a = zeros(n)
    for i in range(n):
        a[i] = (i*seed+(i>>4)) & 255
    let total = 0
    for rep in range(3):
        for i in range(2,len(a)-2):
            let d = a[i-2]+a[i+2]+6*a[i]-4*(a[i-1]+a[i+1])
            total += max(d,-d)
    return total
''',
'mirror':'''fn main(n: i64, seed: i64) -> i64:
    let total = 0
    for i in range(n):
        total += value5(~z5((seed+i)&31))
    return total
'''}
def standalone(old,root,out,dest,ext,task):
    def sha(x):return hashlib.sha256(x.read_bytes()).hexdigest()
    def run(*cmd,**kw):sp.run(cmd,timeout=210,check=True,**kw)
    task=task.resolve()
    scripts={}
    for key,txt in PROGRAMS.items():
        p=out/(key+'.zm')
        p.write_bytes(txt.encode())
        scripts[key]=p
    info={'sources':{k:sha(v) for k,v in dict(scripts,body=task).items()}}
    bins={}
    for key,folder in [('base',old),('candidate',root)]:
        binary=out/(key+'-compiler'+ext)
        path=out/(key+'-standalone')
        path.mkdir()
        for name,p in scripts.items():
            exe=out/(key+'-'+name+ext)
            run(binary,'native',p,'-o',exe,cwd=folder)
            bins[key,name]=exe
        # Resolve the actual function index, then export compiler output.
        probe=folder/'export_lab_test.go'
        assert not probe.exists()
        code=EXTRACT
        probe.write_bytes(code.encode())
        run('go','test','-count=1','-run','^TestStandaloneExport$','.',cwd=folder,
            env=dict(os.environ,OUT_LAB=str(path),SOURCE_LAB=str(task)))
        src=(path/'native.go').read_text()
        assert ('m.filterSpan(' in src)==(key=='candidate')
        (path/'timer.go').write_bytes(CALL.replace('zfnENTRY','zfn'+(path/'entry').read_text()).encode())
        exe=out/(key+'-body'+ext)
        run('go','build','-trimpath','-buildvcs=false','-o',exe,'timer.go','native.go','machine.go','codebook.go',cwd=path)
        bins[key,'body']=exe
        info[key]={k:dict(bytes=v.stat().st_size,digest=sha(v)) for (g,k),v in bins.items() if g==key}
        info[key]['source']=sha(path/'native.go')
    print('standalone programs ready',flush=True)
    rng=random.Random(238781)
    order=random.Random(251839)
    rows=[]
    for i in range(-2,31):
        n=rng.randint(249000,353000)
        seed=rng.randint(1,2000000)
        x=np.arange(n,dtype=np.int64)
        variation=int(abs(np.diff((x*seed+(x>>4))&255,n=4)).sum())
        mirror=int((31-((x+seed)&31)).sum())
        reps=48
        tasks={'body':([n,seed,reps],reps*variation),'launch':([n],n+1),'signal':([n,seed],3*variation),'mirror':([n,seed],mirror)}
        for name in order.sample(list(tasks),4):
            args,want=tasks[name]
            elapsed={}
            fuel={}
            seq=order.sample(['candidate','base','twin'],3)
            for key in seq:
                exe=bins['base' if key=='twin' else key,name]
                cmd=[exe,*map(str,args)]
                t0=time.perf_counter_ns()
                result=sp.check_output(cmd,timeout=60)
                wall=time.perf_counter_ns()-t0
                parts=list(map(int,result.split()))
                assert parts[0]==want,(key,name,args,want,parts)
                if name=='body':
                    assert len(parts)==3 and parts[1]>0 and parts[2]>0
                    elapsed[key]=parts[2]/(1000*reps)
                    fuel[key]=parts[1]
                else:
                    assert len(parts)==1
                    elapsed[key]=wall/1000
            assert len(set(fuel.values()))<=1
            if i>=0:rows.append(dict(test=name,n=n,seed=seed,answer=want,fuel=fuel,order=seq,us=elapsed))
    (dest/'host-standalone.json').write_text(json.dumps(dict(meta=info,rows=rows)))
    print('standalone OK',len(rows),flush=True)
