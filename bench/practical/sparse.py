"""Different delimiters, layouts, densities and boundary cases. No timing."""
from check import compile_test, trial, HARNESS
from build import OUT
from pathlib import Path
from random import Random
import os

SRC = """fn term(v: vec, j: i64) -> i64:
    return 3*v[j]-7
fn main(v: vec, mode: i64) -> i64:
    if mode<256:
        return decimal_pair(u64le(v,0),mode)
    let result = 9
    for i in range(3,len(v)-2):
        if v[i]==17:
            result += term(v,i+2)
    return result
"""

def fields(b,sep):
    if 48<=sep<=57: return -1
    f=b.split(bytes([sep]),2)
    if len(f)<3 or not all(1<=len(x)<=3 and x.isdigit() for x in f[:2]): return -1
    return int(f[0])+(int(f[1])<<16)

def cases():
    rng=Random(728005)
    for sep in (0,1,9,10,32,44,48,57,58,59,124,255):
        for key in range(256):
            b=bytes(sep if key>>i&1 else rng.randrange(48,58) for i in range(8))
            yield b,sep,fields(b,sep)
        for _ in range(100):
            b=bytearray(b'12,345,z'.replace(b',',bytes([sep])))
            b[rng.randrange(8)]=rng.randrange(256)
            yield b,sep,fields(b,sep)
    for n in [0,1,2,5,67,68,69,127,128,129,2047,2048,2053,2054,4096,8193,100000]:
        for prob in (0,.001,.01,.1,.5,1):
            b=bytes(17 if rng.random()<prob else rng.randrange(256) for _ in range(n))
            yield b,256,9+sum(3*b[i+2]-7 for i in range(3,n-2) if b[i]==17)

if __name__=='__main__':
    os.chdir(OUT)
    Path('probe.c').write_text(HARNESS)
    Path('sparse.zm').write_text(SRC)
    items=list(cases())
    for scalar in [False,True]:
        stem='sparse'+str(int(scalar))
        exe=compile_test('sparse.zm',stem,scalar)
        emitted=Path(stem+'.c').read_text()
        assert ('Sparse read-only sum' in emitted)==(not scalar)
        assert ('#define ZM_PAIR_TABLE' in emitted)==(not scalar)
        trial(exe,items)
    print(len(items),'sparse and decimal cases per mode passed')
