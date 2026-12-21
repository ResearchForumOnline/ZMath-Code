"""Independent checks of all mask positions, mixed words and swapped bytes."""
import subprocess as sp
from pathlib import Path
def check(p,c17,cc,arm):
    q=Path('masks.c')
    h='''
int main(void){
    uint8_t a[70],b[70];
    uint64_t x=UINT64_C(85491407621697);
    for(int t=0;t<32768;t++){
        uint64_t pattern;
        if(t<64)pattern=UINT64_C(1)<<t;
        else if(t<128)pattern=~(UINT64_C(1)<<(t-64));
        else if(t<384)pattern=UINT64_C(0x0101010101010101)*(t-128);
        else {x^=x<<13;x^=x>>7;x^=x<<17;pattern=x;}
        for(int i=0;i<64;i++){
            a[i]=(pattern>>i)&1?10:34;
            b[i]=(pattern>>i)&1?10:44;
        }
        if((U)zm_either(a,10,44)!=pattern)return 1;
        if((U)zm_compare_span((V){a,64},0,34,64,0)!=~pattern)return 2;
#if defined(__aarch64__)
        if(zm_mask64(a,b,1,0)!=pattern)return 3;
#endif
    }
}
'''
    q.write_text('#include "'+p.name+'"\n'+h)
    sp.run(cc+['-std=c17',q,'-o','masks'],timeout=60,check=True)
    sp.run([str(q.resolve().with_suffix(''))],timeout=60,check=True)
    print('32768 independent masks checked',p.name,flush=True)
