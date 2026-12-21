"""Differential tests outside timing. Run after build.py or host.py."""
from build import BIN, OUT, EXT, ZIG, HERE
from pathlib import Path
import os, subprocess as sp, random, struct

HARNESS=r'''
#include <stdint.h>
#include <stdio.h>
#ifdef _WIN32
#include <fcntl.h>
#include <io.h>
#endif
extern int64_t zmath_bytes(const uint8_t *, size_t, int64_t);
int main(void){
    static uint8_t buf[1048576];
    uint32_t n, t;
#ifdef _WIN32
    _setmode(_fileno(stdin),_O_BINARY);
#endif
    while(fread(&n,4,1,stdin)){
        if(!fread(&t,4,1,stdin))return 3;
        if(n>1048576){zmath_bytes(buf,n,t);return 4;}
        if(fread(buf,1,n,stdin)!=n)return 5;
        printf("%lld\n",(long long)zmath_bytes(buf,n,t));
    }
    return 0;
}
'''
def compile_test(source,stem,scalar=False):
    c=OUT/(stem+'.c')
    dest=OUT/(stem+EXT)
    c.unlink(missing_ok=True)
    sp.run([BIN,'emit-bytes',source,'-o',c],check=True,env=dict(os.environ,ZMATH_SCALAR=str(int(scalar))))
    sp.run([ZIG,'cc','-std=c17','-O3','probe.c',c,'-o',dest],check=True)
    return str(dest)

def trial(executable,items):
    inp=b''.join(struct.pack('<II',len(b),t)+b for b,t,_ in items)
    vals=sp.check_output([executable],input=inp,timeout=35).splitlines()
    assert len(vals)==len(items)
    for i, (s, (data,t,expect)) in enumerate(zip(vals,items)):
        if int(s)!=expect: raise RuntimeError((i,len(data),t,int(s),expect))

def cases():
    gen=random.Random(172609)
    # Validate every combination of 1..6 digits, including leading zeros,
    # empty later columns, row boundaries at each position and incomplete tails.
    for shift in range(64):
        records=[]
        total=0
        for w in range(1,7):
            for v in range(1,7):
                x,y=gen.randrange(10**w),gen.randrange(10**v)
                records.append(f'{x:0{w}d},{y:0{v}d},,0,\n'.encode())
                total+=x*y
        yield b'x'*shift+b'\n'+b''.join(records)+b'24,29,',2,total
    for n in [*range(0,132),255,256,257,1023,4095,16000]:
        buf=bytearray(gen.randbytes(n))
        for _ in range(n//17):
            p=gen.randrange(n-5)
            buf[p:p+6]=b'href="'
        yield bytes(buf),1,buf.count(b'href="')
        rows=[(gen.randint(0,9999),gen.randint(1,9999)) for _ in range(n%21)]
        s=b'skip\n'+b''.join(f'{a},{b},other fields\n'.encode() for a,b in rows)+b'33,2,tail'
        yield s,2,sum(a*b for a,b in rows)
        d=gen.choices((0,0,0,1),k=n)
        yield bytes(n)+bytes(d)+bytes(n%2),4,sum(d)+bytes(d).count(b'\x00\x01')*8+sum(d[:1])*8
        p=[gen.choice((65535,0,gen.randrange(65535),65534,255)) for _ in range(n)]
        peak=max((sum(p[i:i+15]) for i in range(n-14) if 65535 not in p[i:i+15]),default=-1)
        yield struct.pack('<'+'H'*n,*p)+bytes(n%2),5,peak
    for n in (0,1199,1200,3599,3600,3601,4800,47999,120000):
        b=gen.randbytes(n)
        s=0
        for y in range(1,n//1200-1):
            for x in range(1,1199):
                i=y*1200+x
                gx=sum(w*(b[i+off+1]-b[i+off-1]) for off,w in ((-1200,1),(0,2),(1200,1)))
                gy=sum(w*(b[i+off+1200]-b[i+off-1200]) for off,w in ((-1,1),(0,2),(1,1)))
                s+=abs(gx)+abs(gy)
        yield b,3,s

def run():
    os.chdir(OUT)
    Path('probe.c').write_text(HARNESS)
    items=list(cases())
    for mode in (False,True):
        trial(compile_test(HERE/'task.zm','probe'+str(int(mode)),mode),items)
    Path('span.zm').write_text("""fn main(a: vec,t: i64) -> i64:
    let s = 0
    if t==1:
        return diffmask(a,0,1,64)
    if t==2:
        return eqmask(a,0,0,65)
    if t==3:
        for j in range(10000000):
            s += a[j&1]
        return s
    if t==4:
        for k in range(-1, len(a)-1):
            s += a[k+1]
        return s
    for i in range(len(a)):
        s += a[i+t]
    return s
""")
    exe=compile_test('span.zm','edge')
    trial(exe,[(bytes(range(64)),4,2016),(bytes(range(64)),0,2016)])
    for n,t,msg in [(64,1,'invalid comparison span'),(64,2,'invalid comparison span'),
                    (64,3,'execution budget exceeded'),(64,5,'index out of bounds'),
                    (1048577,0,'invalid byte input')]:
        p=sp.run([exe],input=struct.pack('<II',n,t)+bytes(n if n<=1048576 else 0),capture_output=True,timeout=5)
        assert p.returncode==1 and msg.encode() in p.stderr,(t,p)
    print(len(items),'independent cases in each of two compiler modes, 2 span checks, 5 expected traps passed')
if __name__=='__main__':
    run()
