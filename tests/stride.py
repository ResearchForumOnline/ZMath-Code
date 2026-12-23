"""Test signed word loops and scaled offsets against scalar code with exact fuel."""
import os
from pathlib import Path
import subprocess as sp
import tempfile
import ziglang

EXT='.exe' if os.name=='nt' else ''
ZIG=Path(ziglang.__file__).parent/('zig'+EXT)
CLI=Path(os.environ['ZMATH']).resolve(strict=True)
DRIVER=r'''#include "native.c"
static uint8_t bytes[1048576];
int main(int argc,char **argv){
    if(argc!=5)return 2;
    int n=atoi(argv[1]),bad=atoi(argv[4]);
    I end=strtoll(argv[2],NULL,10),fuel=strtoll(argv[3],NULL,10);
    if(n<0 || n>1048576 || bad>=n)return 2;
    for(int i=0;i<n;i++)bytes[i]=(uint8_t)((i*37+i/3+5)&31);
    if(bad>=0)bytes[bad]=255;
    V v={n?bytes:NULL,n};
    I result=f0(&fuel,v,end);
    printf("%" PRId64 " %" PRId64 "\n",result,fuel);
    return 0;
}
'''


def replay(folder,expr,step,width):
    source=folder/'test.zm'
    source.write_text(f"""fn main(a: vec, n: i64) -> i64:
    let result = -91
    for i in range(0,n,{step}):
        result += {expr}
    return result
""",encoding='utf8')
    programs=[]
    for mode in ('0','1'):
        sub=folder/mode
        sub.mkdir()
        c=sub/'native.c'
        sp.run([CLI,'emit-bytes',source,'-o',c],check=True,env=dict(os.environ,ZMATH_SCALAR=mode))
        assert ('delta*' in c.read_text(encoding='utf8'))==(mode=='0')
        driver=sub/'main.c'
        driver.write_text(DRIVER,encoding='utf8')
        exe=sub/('stride'+EXT)
        sp.run([ZIG,'cc','-std=c17','-O3',driver,'-o',exe],check=True)
        programs.append(exe)
    def check(n,end,fuel=50000000,bad=-1):
        runs=[sp.run([p,str(n),str(end),str(fuel),str(bad)],capture_output=True,timeout=15)
              for p in programs]
        results=[(r.returncode,r.stdout,r.stderr) for r in runs]
        assert results[0]==results[1],(expr,n,end,fuel,bad,results)
        rc,out,err=results[0]
        assert (rc==0 and out and not err) or (rc==1 and err and not out)
        return rc,out,err
    for n in (0,1,2,3,7,31,128,1025,1048576):
        for end in (-1,n//width,n//width+1,(1<<63)-1):
            rc,out,_=check(n,end)
            if rc==0:
                value,left=map(int,out.split())
                cost=50000000-left
                assert check(n,end,cost)[1].split()==[str(value).encode(),b'0']
                assert b'budget exceeded' in check(n,end,cost-1)[2]
    if 'z5' in expr:
        for bad in [0,1,15,62,63]:
            assert b'z5 out of range' in check(64,32,bad=bad)[2]
            for fuel in (10,50,450):
                check(64,32,fuel,bad)
        assert b'z5 out of range' in check(63,32,bad=62)[2]
        assert check(63,32)[0]==1


for expr,step,width in [
    ('zinner(z5(a[2*i]),z5(a[i*2+1]))',1,2),
    ('u16le(a,3*i+1) + a[3*i]',2,3),
    ('a[64*(i+1)-64] + a[64*i+63] + a[i]',1,64),
]:
    with tempfile.TemporaryDirectory(prefix='zmath strides ') as td:
        replay(Path(td),expr,step,width)
print('Checked record strides, invalid words, tails, exact budget and error order.')
