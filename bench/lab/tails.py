"""Variants for a bounded cleanup, a short body and a widened count."""
def shorten(x,arm,split):
    a=x.index('#define ZM_FILTER 16' if arm else '#define ZM_FILTER 64')
    b=x.index('#pragma clang loop unroll_count(',a)
    x=x[:b]+'#pragma clang loop '+('unroll(disable)' if split==1 else f'unroll_count({split})')+x[x.index('\n',b):]
    m=x.index('/* Grouped mask spans. Complete')
    x=x[:m]+x[m:].replace('unroll_count(4)','unroll(disable)' if split==1 else 'unroll_count(2)',1)
    return x
def trim(x):
    x=x.replace('defined(__clang__) && defined(__AVX2__)\n#define ZM_CLEANUP','defined(__clang__)\n#define ZM_CLEANUP')
    x=x.replace('    for(;i+16<=n;i+=16) {\n        uint8x16_t x=vld1q_u8(left','    ZM_CLEANUP\n    for(;i+16<=n;i+=16) {\n        uint8x16_t x=vld1q_u8(left')
    x=x.replace('    for(;i+16<=n;i+=16)\n        sum=vpadalq','    ZM_CLEANUP\n    for(;i+16<=n;i+=16)\n        sum=vpadalq')
    return x
def many(x,n,bits):
    a=x.index('    for(;i+256<=n;i+=256){',x.index('    __m512i sums[4]={0};',x.index('static ZM_WALK I zm_bits8_walk')))
    b=x.index('    __m512i count=',a)
    loop=f'''#pragma clang loop unroll(disable)
    for(;i+{64*n}<=n;i+={64*n}){{
#pragma clang loop unroll(full)
        for(int j=0;j<{n};j++){{
            __m512i w=_mm512_loadu_si512(input+i+64*j);
            sums[j%4]=_mm512_add_epi{bits}(sums[j%4],_mm512_popcnt_epi64(w));
        }}
    }}
'''
    return x[:a]+loop+x[b:].replace('    for(;i+64<=n;i+=64)','    ZM_CLEANUP\n    for(;i+64<=n;i+=64)',1)

def tight(x,n,mode):
    a=x.index('        __m512i bank[4]={0};')
    b=x.index('    for(;i+64<=n;i+=64)',a)
    body=x[a:b].replace('768',str(n*64)).replace('k<12','k<'+str(n))
    if mode=='align':body=body.replace('_mm512_loadu_si512(left+j)','_mm512_load_si512(left+j)')
    if mode=='half':
        body=body.replace('bank[4]','bank[2]').replace('k%4','k%2').replace('k<4;k++)s','k<2;k++)s')
    if mode=='pair':
        body=body.replace('bank[k%4]=_mm512_add_epi32(bank[k%4],_mm512_sad_epu8(a,b));','''__m512i d=_mm512_sad_epu8(a,b);
                if(k%2==0)bank[2]=d;
                else bank[(k/2)%2]=_mm512_add_epi32(bank[(k/2)%2],_mm512_add_epi32(bank[2],d));''').replace('k<4;k++)s','k<2;k++)s')
    return x[:a]+body+'    ZM_CLEANUP\n'+x[b:]

def plans(x,flags):
    arm='__ARM_FEATURE_DOTPROD ' in flags
    wide='__AVX512BW__ ' in flags and '__AVX512VPOPCNTDQ__ ' in flags
    y=trim(x)
    t=[2,3,4,5]
    q=dict(entry=(x,t))
    if arm:
        q['bounded']=y,[2,3]
        for j in [6,8,10,12]:
            a=y.index('    uint32x4_t partial[16]')
            b=y.index('    ZM_CLEANUP',a)
            s=y[:a]+y[a:b].replace('[16]',f'[{j}]').replace('j<16','j<'+str(j)).replace('256',str(16*j))+y[b:]
            q[f'arm{j}']=s,[2]
    if wide:
        for n in [4,8,12,16]:
            for bits in [32,64]:
                q[f'count{n}_{bits}']=many(x,n,bits),[3]
        for mode in ['half','align','pair']:
            for n in [4,8,12]:
                q[f'abs{mode}{n}']=tight(x,n,mode),[2]
    for k in [1,2,3,4]:
        q[f'compact{k}']=shorten(y,arm,k),[4,5]
    return q
