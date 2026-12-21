"""Experiments on the compiler output from round 22. All arithmetic stays exact."""
from unix_variants import permute_sad
def sad(x,ways,lanes,rev=0):
    # A signed lane can represent 32 input groups of eight maximal byte differences.
    a=x.index('        __m512i sums[4]={0};')
    b=x.index('    for(;i+64<=n;',a)
    idx='i+64*j' if not rev else '(j%2==0?i+64*(j/2):end-64*(1+j/2))'
    pre='I end=n;' if rev else ''
    tail='n=end;' if rev else ''
    end='end' if rev else 'n'
    inc=f'i+={32*ways},end-={32*ways}' if rev else f'i+={64*ways}'
    return x[:a]+f'''        {pre}
        __m512i banks[{lanes}]={{0}};
#pragma clang loop unroll(disable)
        for(;i+{64*ways}<={end};{inc}){{
#pragma clang loop unroll(full)
            for(int j=0;j<{ways};j++){{
                I p={idx};
                __m512i a=_mm512_loadu_si512(left+p);
                __m512i b=_mm512_loadu_si512(right+p);
                banks[j%{lanes}]=_mm512_add_epi32(banks[j%{lanes}],_mm512_sad_epu8(a,b));
            }}
        }}
        for(int j=0;j<{lanes};j++)s=_mm512_add_epi64(s,banks[j]);
        {tail}
    }}
'''+x[b:]
def narrow(x,ways,lanes,rev=0):
    a=x.index('    __m256i lanes[4]={0};',x.index('static ZM_WALK I zm_sad8_walk'))
    b=x.index('    ZM_CLEANUP',a)
    head=x[x.index('    if(n>=128){',a):x.index('    for(;i+128<=n;',a)].replace('lanes[0]','banks[0]')
    idx='i+32*j' if not rev else '(j%2==0?i+32*(j/2):end-32*(1+j/2))'
    pre='I end=n;' if rev else ''
    tail='n=end;' if rev else ''
    end='end' if rev else 'n'
    inc=f'i+={16*ways},end-={16*ways}' if rev else f'i+={32*ways}'
    return x[:a]+f'''    __m256i banks[{lanes}]={{0}};
{head}    {pre}
#pragma clang loop unroll(disable)
    for(;i+{32*ways}<={end};{inc}){{
#pragma clang loop unroll(full)
        for(int j=0;j<{ways};j++){{
            I p={idx};
            __m256i a=_mm256_loadu_si256((const __m256i*)(left+p));
            __m256i b=_mm256_loadu_si256((const __m256i*)(right+p));
            banks[j%{lanes}]=_mm256_add_epi32(banks[j%{lanes}],_mm256_sad_epu8(a,b));
        }}
    }}
    {tail}
    __m256i s=banks[0];
    for(int j=1;j<{lanes};j++)s=_mm256_add_epi64(s,banks[j]);
'''+x[b:]
def stream(x,ways,mode):
    x=permute_sad(x,ways)
    if mode=='word':
        x=x.replace('_mm512_add_epi64(sums[j],','_mm512_add_epi32(sums[j],')
    if mode=='zero':
        x=x.replace('I peel=(I)((uintptr_t)(right+i)&63);','I peel=(I)((uintptr_t)(right+i)&63);')
        pos=x.index('        if(peel>i){')
        stop=x.index('        const __m512i index=',pos)
        x=x[:pos]+'''        if(!peel){
            for(;i+64<=n;i+=64)
                s=_mm512_add_epi64(s,_mm512_sad_epu8(_mm512_load_si512(left+i),_mm512_load_si512(right+i)));
        }else{
'''+x[pos:]
        pos=x.index('    for(;i+64<=n;i+=64) {',stop)
        x=x[:pos]+'    }\n'+x[pos:]
    return x
def armsad(x,ways,lanes):
    a=x.index('    uint32x4_t partial[16]={0};')
    b=x.index('#endif\n    for(;i+16<=n;',a)
    return x[:a]+f'''    uint32x4_t banks[{lanes}]={{0}};
#pragma clang loop unroll(disable)
    for(;i+{ways*16}<=n;i+={ways*16}){{
#pragma clang loop unroll(full)
        for(int j=0;j<{ways};j++){{
            uint8x16_t d=vabdq_u8(vld1q_u8(left+i+16*j),vld1q_u8(right+i+16*j));
            banks[j%{lanes}]=vdotq_u32(banks[j%{lanes}],d,vdupq_n_u8(1));
        }}
    }}
    for(int j=0;j<{lanes};j++)s=vaddq_u32(s,banks[j]);
'''+x[b:]
def armfilter(x,ways,ext,shift):
    a=x.index('    uint8x8_t center=vdup_n_u8((uint8_t)m);')
    b=x.index('    /* At most 65536',a)
    mid='''        uint8x16_t b=vextq_u8(a,e,1),c=vextq_u8(a,e,2),d=vextq_u8(a,e,3);'''
    # vext uses the following 16 bytes starting at s+16, not at s+4.
    pre='''        uint8x16_t a=vld1q_u8(s),end=vld1q_u8(s+16);
        uint8x16_t b=vextq_u8(a,end,1),c=vextq_u8(a,end,2),d=vextq_u8(a,end,3),e=vextq_u8(a,end,4);'''
    five='''        uint8x16_t a=vld1q_u8(s),b=vld1q_u8(s+1),c=vld1q_u8(s+2),d=vld1q_u8(s+3),e=vld1q_u8(s+4);'''
    body=x[x.index('        uint16x8_t x=vaddl_u8',a):x.index('    }\n    /* At most 65536',a)]
    if shift:
        body=body.replace('sum=vpadalq_u16(sum,vabaq_u16(vabdq_u16(x,l),y,h));','sum=vpadalq_u16(sum,vaddq_u16(vabdq_u16(x,l),vabdq_u16(y,h)));')
    extra=1 if ext else 0
    return x[:a]+f'''    uint8x8_t center=vdup_n_u8((uint8_t)m);
    I j=0;
#pragma clang loop unroll_count({ways})
    for(;j+{extra}<blocks;j++){{
        const uint8_t *s=p+16*j;
{pre if ext else five}
{body}    }}
''' + (f'''    if(j<blocks){{
        const uint8_t *s=p+16*j;
{five}
{body}    }}
''' if ext else '')+x[b:]
def scan(x,count):
    pos=x.index('/* Grouped mask spans. Complete mask blocks. */')
    tail=x[pos:].replace('#pragma clang loop unroll_count(3)',f'#pragma clang loop unroll_count({count})',1).replace('#pragma clang loop unroll_count(4)',f'#pragma clang loop unroll_count({count})',1)
    return x[:pos]+tail
def stencil(x,width):
    return x.replace('#pragma clang loop unroll_count(8)\n#endif\n    for(I j=0;j<blocks;j++){',f'#pragma clang loop unroll_count({width})\n#endif\n    for(I j=0;j<blocks;j++){{')
def plans(x,flags):
    out={'entry':(x,[1,2,3,4,5])}
    def add(k,s,t):
        assert x!=s,k
        out[k]=(s,[t])
    if '__ARM_FEATURE_DOTPROD ' in flags:
        for n,m in [(8,4),(12,4),(16,4),(16,8),(24,8)]:
            add(f'banks{n}_{m}',armsad(x,n,m),2)
        for n in [2,4,8]:
            for e in [0,1]:
                for s in [0,1]:
                    if (n,e,s)!=(4,0,0):
                        add(f'filter{n}_{e}_{s}',armfilter(x,n,e,s),4)
    else:
        wide='__AVX512BW__ ' in flags
        for n,m in [(2,2),(4,2),(4,4),(8,4),(12,4),(16,4),(16,8)]:
            add(f'banks{n}_{m}',(sad if wide else narrow)(x,n,m),2)
        for n in [4,8]:
            add(f'reverse{n}',(sad if wide else narrow)(x,n,4,1),2)
        if wide and '__AVX512VBMI__ ' in flags:
            for n in (2,4,8):
                add(f'slide{n}',stream(x,n,'word'),2)
        for n in (1,2,3,4,6,12):
            add(f'filter{n}',stencil(x,n),4)
    for n in (1,2,5,6,8):
        add(f'scan{n}',scan(x,n),5)
    return out
