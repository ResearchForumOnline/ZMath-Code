"""Check generality on different kernels and carries. No benchmarking."""
from check import compile_test,trial,HARNESS
from build import OUT
from pathlib import Path
from itertools import accumulate
from random import Random
import os,struct

SAMPLE="""fn main(a: vec, mode: i64) -> i64:
    let sum = 0
    if mode==0:
        for i in range(2,len(a)-3):
            let v = 3*a[i-2]-2*a[i+3]
            sum += min(800,max(-50,v))
        return sum
    if mode==1:
        let high = -99999999
        for j in range(0,len(a)-1,2):
            sum += u16le(a,j)-30000
            high = max(high,sum)
        return high
    if mode==2:
        for k in range(len(a)):
            sum += a[k]*a[k]
        return sum
    if mode==3:
        for l in range(1,len(a),3):
            sum += (a[l]==17)-(a[l-1]==18)
        return sum
    if mode==4:
        let last = 0
        for m in range(len(a)):
            let x = last
            last = a[m]
            sum += x+last
        return sum
    if mode==5:
        let n = min(64,len(a)/2)
        return diffmask(a,0,n,n)
    if mode==6:
        return eqmask(a,0,255,min(len(a),64))
    if mode==7:
        return u64le(a,0)
    return popcount(mode)+ctz(mode)
"""
def signed(v):
    return v-(1<<64) if v>>63 else v

def cases():
    rng=Random(614123)
    for n in [*range(161),191,1024,1025,8191,8192,9007,32768,91000]:
        b=rng.randbytes(n)
        yield b,0,sum(min(800,max(-50,3*b[i-2]-2*b[i+3])) for i in range(2,n-3))
        arr=struct.unpack('<'+'H'*(n//2),b[:2*(n//2)])
        yield b,1,max(accumulate(x-30000 for x in arr),default=-99999999)
        yield b,2,sum(x*x for x in b)
        yield b,3,sum((b[i]==17)-(b[i-1]==18) for i in range(1,n,3))
        yield b,4,sum(b)+sum(b[:-1])
        h=min(64,n//2)
        yield b,5,signed(sum((b[i]!=b[i+h])<<i for i in range(h)))
        yield b,6,signed(sum((x==255)<<i for i,x in enumerate(b[:64])))
        if n>=8:yield b,7,int.from_bytes(b[:8],'little',signed=True)
    # Exceed both carry guards without signed wrap. Last lanes and tails
    # must resume the scalar version exactly at a group boundary.
    yield b'\xff'*200000,1,3553500000
    yield bytes(200000),1,-30000
    yield b'\xff'*64,6,-1
    for i in range(8,120):
        yield b'',i,i.bit_count()+(i&-i).bit_length()-1
if __name__=='__main__':
    os.chdir(OUT)
    Path('probe.c').write_text(HARNESS)
    Path('vectors.zm').write_text(SAMPLE)
    items=list(cases())
    for scalar in (False,True):
        exe=compile_test('vectors.zm','vec'+str(int(scalar)),scalar)
        text=Path('vec'+str(int(scalar))+'.c').read_text()
        assert ('zm_sum local' in text)==(not scalar)
        assert ('zm_int carry' in text)==(not scalar)
        trial(exe,items)
    print(len(items),'additional cases in each of two compiler modes passed')
