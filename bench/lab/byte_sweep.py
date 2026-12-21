"""Fresh-window checks for alternate vector reductions, separate from official runs."""
from unix_variants import permute_sad,split_sad

def distance(src,ways,step):
    # Keep the peeled prefix, then consume the same number of full lines
    # per iteration regardless of the number of accumulator registers.
    if step==64:
        a=src.index('        __m512i sums[4]={0};')
        b=src.index('    for(;i+64<=n;',a)
        return src[:a]+f'''        __m512i sums[{ways}]={{0}};
#pragma clang loop unroll(disable)
        for(;i+512<=n;i+=512){{
            for(int j=0;j<8;j++){{
                __m512i x=_mm512_load_si512(left+i+64*j);
                __m512i y=_mm512_loadu_si512(right+i+64*j);
                sums[j%{ways}]=_mm512_add_epi64(sums[j%{ways}],_mm512_sad_epu8(x,y));
            }}
        }}
        for(int j=0;j<{ways};j++)s=_mm512_add_epi64(s,sums[j]);
    }}
'''+src[b:]
    a=src.index('    for(;i+128<=n;i+=128){',src.index('    __m256i lanes[4]'))
    b=src.index('    ZM_CLEANUP',a)
    return src[:a].replace('__m256i lanes[4]',f'__m256i lanes[{ways}]')+f'''#pragma clang loop unroll(disable)
    for(;i+256<=n;i+=256){{
        for(int j=0;j<8;j++){{
            __m256i x=_mm256_loadu_si256((const __m256i*)(left+i+32*j));
            __m256i y=_mm256_loadu_si256((const __m256i*)(right+i+32*j));
            lanes[j%{ways}]=_mm256_add_epi64(lanes[j%{ways}],_mm256_sad_epu8(x,y));
        }}
    }}
    __m256i s=lanes[0];
    for(int j=1;j<{ways};j++)s=_mm256_add_epi64(s,lanes[j]);
'''+src[b:]

def prefetch(src,step,offset,which):
    if step==64:
        a=src.index('        for(;i+256<=n;i+=256){',src.index('    __m512i sums[4]'))
        note=256
    else:
        a=src.index('    for(;i+128<=n;i+=128){',src.index('    __m256i lanes[4]'))
        note=128
    b=src.index('\n',a)
    both=''.join(f'__builtin_prefetch({symbol}+i+{offset},0,3);' for symbol in which)
    return src[:b]+f'\n        if(i+{offset}<n){{{both}}}'+src[b:]

def lanes(src,n):
    a=src.index('    uint32x4_t lanes[16]={0};')
    b=src.index('#else',a)
    # Each byte contributes at most eight. Four vcnt vectors can be
    # combined losslessly prior to a single dot-product accumulation.
    return src[:a]+f'''    uint32x4_t four[4]={{0}};
#pragma clang loop unroll(disable)
    for(;i+{64*n}<=n;i+={64*n}){{
        for(int j=0;j<4;j++){{
            uint8x16_t u=vdupq_n_u8(0);
            for(int k=0;k<{n};k++)u=vaddq_u8(u,vcntq_u8(vld1q_u8(input+i+(j+4*k)*16)));
            four[j]=vdotq_u32(four[j],u,vdupq_n_u8(1));
        }}
    }}
    for(int j=0;j<4;j++)sum=vaddq_u32(sum,four[j]);
'''+src[b:]

def stencil(src,mode):
    i=src.index('    uint32x4_t sum=vdupq_n_u32(0);',src.index('#define ZM_FILTER 16'))
    j=src.index('    /* At most 65536',i)
    s=src[i:j].replace('uint32x4_t sum=vdupq_n_u32(0);','uint32x4_t sums[4]={0};')
    if mode=='wide':
        s=s.replace('sum=vpadalq_u16(sum,vabaq_u16(vabdq_u16(x,l),y,h));','sums[j%4]=vpadalq_u16(sums[j%4],vabaq_u16(vabdq_u16(x,l),y,h));')
    else:
        s=s.replace('sum=vpadalq_u16(sum,vabaq_u16(vabdq_u16(x,l),y,h));','''sums[0]=vpadalq_u16(sums[0],vabdq_u16(x,l));
        sums[1]=vpadalq_u16(sums[1],vabdq_u16(y,h));''')
    return src[:i]+s+'''    uint32x4_t sum=vaddq_u32(vaddq_u32(sums[0],sums[1]),vaddq_u32(sums[2],sums[3]));
'''+src[j:]

def macgrid(src,n):
    i=src.index('    if(cols%4==0){',src.index('static inline U zm_energy(V'))
    j=src.index('#elif defined(__AVX2__)',i)
    s=src[i:j].replace('uint64x2_t low=vdupq_n_u64(0),high=low;',f'uint64x2_t low[{n}]={{0}},high[{n}]={{0}};')
    s=s.replace('low=vmlal_u32(low,',f'low[r%{n}]=vmlal_u32(low[r%{n}],')
    s=s.replace('high=vmlal_high_u32(high,',f'high[r%{n}]=vmlal_high_u32(high[r%{n}],')
    s=s.replace('total=vaddvq_u64(vaddq_u64(low,high));',f'''uint64x2_t combined=vdupq_n_u64(0);
        for(int j=0;j<{n};j++)combined=vaddq_u64(combined,vaddq_u64(low[j],high[j]));
        total=vaddvq_u64(combined);''')
    return src[:i]+s+src[j:]

def plans(base,flags):
    tests={'base':(base,[1,2,3,4,5])}
    def add(k,c,t):
        assert c not in [x[0] for x in tests.values()]
        tests[k]=c,[t]
    if '__ARM_FEATURE_DOTPROD ' in flags:
        for n in [2,3,4]:add('bit'+str(n),lanes(base,n),3)
        for n in [2,4]:add('tile'+str(n),macgrid(base,n),1)
        for mode in ['wide','split']:add(mode,stencil(base,mode),4)
    if '__AVX2__ ' in flags:
        step=64 if '__AVX512BW__ ' in flags else 32
        for n in [1,2,4,8]:add('distance'+str(n),distance(base,n,step),2)
        for offset in (256,512,1024,2048,4096):
            for i,which in enumerate([['right'],['left','right']]):
                add(f'ahead{offset}_{i}',prefetch(base,step,offset,which),2)
        if step==64 and '__AVX512VBMI__ ' in flags:
            for n in (2,4,8):
                add('permutation'+str(n),permute_sad(base,n),2)
                add('half'+str(n),split_sad(base,n),2)
    return tests
FULL=set()
