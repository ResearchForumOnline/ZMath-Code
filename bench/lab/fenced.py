"""Run untimed native boundary checks. Readable pages have inaccessible neighbors."""
from pathlib import Path
import subprocess as sp
def boundaries(p,cc):
    source=Path('fence.c')
    source.write_text('#define _GNU_SOURCE\n#define _DARWIN_C_SOURCE\n#include "'+p.name+'"\n'+r'''
#include <unistd.h>
#include <sys/mman.h>
int main(void) {
    long page=sysconf(_SC_PAGESIZE);
    if(page<4096)return 8;
    uint8_t *q=mmap(0,(size_t)page*5,PROT_NONE,MAP_PRIVATE|MAP_ANON,-1,0);
    if(q==MAP_FAILED)return 9;
    uint8_t *a=q+page,*b=q+3*page;
    if(mprotect(a,page,PROT_READ|PROT_WRITE)||mprotect(b,page,PROT_READ|PROT_WRITE))return 10;
    for(int j=0;j<page;j++){
        a[j]=(uint8_t)(j*59+j/127);
        b[j]=(uint8_t)(j*111+j/97+71);
    }
    if(mprotect(a,page,PROT_READ)||mprotect(b,page,PROT_READ))return 11;
    int checks=0;
    for(int n=1;n<=page;n++){
        if(n>1344 && n<page-127 && n%512>64)continue;
        for(int shape=0;shape<5;shape++){
            uint8_t *x=a,*y=b;
            if(shape==1 || shape==2)x+=page-n;
            if(shape==2 || shape==3)y+=page-n;
            if(shape==4){
                int lead=(n*13+29)%64;
                x+=lead<page-n?lead:0;
                y+=page-n;
            }
            I want=0,bits=0;
            for(int j=0;j<n;j++){
                want+=abs(x[j]-y[j]);
                for(int k=0;k<8;k++)bits+=(x[j]>>k)&1;
            }
            if(zm_sad8_walk(x,y,n)!=want || zm_bits8_walk(x,n)!=bits)return 15;
            checks++;
        }
    }
    printf("%d\n",checks);
    return munmap(q,page*5)!=0;
}
''')
    sp.run(cc+['-std=c17',source,'-o','fence'],check=True,timeout=80)
    checks=int(sp.check_output([str(source.resolve().with_suffix(''))],timeout=70))
    print('Page checks',p.name,checks,flush=True)
    return checks
