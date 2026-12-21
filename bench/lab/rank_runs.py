"""Separate ZMath developer checks. Measure whole new processes on the same input."""
from pathlib import Path as P
import subprocess as sp, time, random, json, hashlib
def source(packed):
    encode='''        let send = zfold5(data,0,n,seed)
''' if packed else '''        let send = seed
        for i in range(n):
            let x = unv14(data[i])
            let d = ((x-send+16)&31)-16
            data[i] = v14((d<<1) ^ (d>>63))
            send = x
'''
    decode='''        let recv = zunfold5(data,0,n,seed)
''' if packed else '''        let recv = seed
        for i in range(n):
            let z = unv14(data[i])
            recv = (recv+((z>>1)^-(z&1)))&31
            data[i] = v14(recv)
'''
    return '''fn main(seed: i64) -> i64:
    let n = 32771
    let data = zeros(n)
    let answer = 0
    for i in range(n):
        data[i] = v14((3*i*i+seed*i+(i>>5))&31)
    for j in range(10):
'''+encode+'''        for i in range(n):
            answer += unv14(data[i])*(i+1)
'''+decode+'''        assert(send==recv)
    for i in range(n):
        assert(unv14(data[i])==((3*i*i+seed*i+(i>>5))&31))
    return answer
'''
def expected(seed):
    last=seed
    checksum=0
    for i in range(32771):
        x=(3*i*i+seed*i+(i>>5))&31
        d=((x-last+16)&31)-16
        checksum+=(2*d if d>=0 else -2*d-1)*(i+1)
        last=x
    return 10*checksum
def check(root,dest,out,ext,zig,live,model,count=19):
    rng=random.Random(400584)
    exe={}
    for name in ['scalar','packed']:
        code=out/('words-'+name+'.zm')
        code.write_bytes(source(name=='packed').encode())
        assert int(sp.check_output([live,'run',code,'31'],timeout=60))==expected(31)
        c=code.with_suffix('.c')
        sp.run([live,'emit-c',code,'-o',c],check=True,timeout=60)
        for engine in ['go','c']:
            file=out/(engine+'-'+name+ext)
            sp.run([live,'native',code,'-o',file] if engine=='go' else [zig,'cc','-std=c17','-O3',c,'-o',file],check=True,timeout=180)
            exe[engine+name]=file
    tests=[]
    for j in range(-2,count):
        seed=rng.randrange(32)
        chk=expected(seed)
        us={}
        for arm in rng.sample(list(exe),4):
            start=time.perf_counter_ns()
            val=sp.check_output([exe[arm],str(seed)],timeout=40)
            us[arm]=(time.perf_counter_ns()-start)/1000
            assert int(val)==chk,(arm,seed,chk)
        if j>=0:tests.append(dict(seed=seed,checksum=chk,us=us))
    (dest/'host-ranks.json').write_text(json.dumps(tests))
    prev=out/('prev-compiler'+ext)
    stream=model*400
    rows=[]
    for j in range(-1,count):
        times={}
        for key,binary in rng.sample([('candidate',live),('prev',prev)],2):
            start=time.perf_counter_ns()
            coded=sp.check_output([binary,'funnel','flow','-','-o','-','--fast','--fold','--v14'],input=stream,timeout=50)
            mid=time.perf_counter_ns()
            restored=sp.check_output([binary,'funnel','unflow','-','-o','-'],input=coded,timeout=50)
            end=time.perf_counter_ns()
            assert restored==stream
            if key=='candidate':new=coded
            else:old=coded
            times[key]=[(mid-start)/1000,(end-mid)/1000]
        assert new==old
        if j>=0:rows.append(times)
    (dest/'host-speed.json').write_text(json.dumps(dict(raw=len(stream),size=len(new),digest=hashlib.sha256(new).hexdigest(),us=rows)))
