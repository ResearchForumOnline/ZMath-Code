"""Temporary generated-code experiments only. All plans process ordinary
buffers and preserve bounds and budgets. Flag guards match the byte backend.
Use different names for genuinely different emitted sources only."""
def change(text,match,a,b):
    start=text.index(match)
    assert a in text[start:],(match,a)
    return text[:start]+text[start:].replace(a,b,1)

def streams(src,arm,ways,rate=1):
    if arm:
        p=src.index('    uint32x4_t partial[4]={0};')
        q=src.index('    for(;i+16<=n;',p)
        r=src.index('    uint32x4_t lanes[4]={0};',q)
        s=src.index('#else',r)
        distance=f'''    uint32x4_t partial[{ways}]={{0}};
#pragma clang loop unroll_count({rate})
    for(;i+{ways*16}<=n;i+={ways*16}){{
        for(int j=0;j<{ways};j++){{
            uint8x16_t x=vld1q_u8(left+i+16*j),y=vld1q_u8(right+i+16*j);
            partial[j]=vdotq_u32(partial[j],vabdq_u8(x,y),vdupq_n_u8(1));
        }}
    }}
    for(int j=0;j<{ways};j++)s=vaddq_u32(s,partial[j]);
#endif
'''
        pop=f'''    uint32x4_t lanes[{ways}]={{0}};
#pragma clang loop unroll_count({rate})
    for(;i+{ways*16}<=n;i+={ways*16}){{
        for(int j=0;j<{ways};j++){{
            uint8x16_t counts=vcntq_u8(vld1q_u8(input+i+16*j));
            lanes[j]=vdotq_u32(lanes[j],counts,vdupq_n_u8(1));
        }}
    }}
    for(int j=0;j<{ways};j++)sum=vaddq_u32(sum,lanes[j]);
'''
    else:
        p=src.index('        __m512i sums[4]={0};')
        q=src.index('    for(;i+64<=n;',p)
        r=src.index('    __m512i sums[4]={0};',q)
        s=src.index('    for(;i+64<=n;',r)
        distance=f'''        __m512i sums[{ways}]={{0}};
#pragma clang loop unroll_count({rate})
        for(;i+{ways*64}<=n;i+={ways*64}){{
            for(int j=0;j<{ways};j++){{
                __m512i a=_mm512_load_si512(left+i+64*j);
                __m512i b=_mm512_loadu_si512(right+i+64*j);
                sums[j]=_mm512_add_epi64(sums[j],_mm512_sad_epu8(a,b));
            }}
        }}
        for(int j=0;j<{ways};j++)s=_mm512_add_epi64(s,sums[j]);
    }}
'''
        pop=src[r:src.index('    for(;i+256<=n;',r)].replace('sums[4]',f'sums[{ways}]')+f'''#pragma clang loop unroll_count({rate})
    for(;i+{ways*64}<=n;i+={ways*64}){{
        for(int j=0;j<{ways};j++){{
            __m512i w=_mm512_loadu_si512(input+i+64*j);
            sums[j]=_mm512_add_epi64(sums[j],_mm512_popcnt_epi64(w));
        }}
    }}
    __m512i count=_mm512_setzero_si512();
    for(int j=0;j<{ways};j++)count=_mm512_add_epi64(count,sums[j]);
'''
    return src[:p]+distance+src[q:r]+pop+src[s:]

def scan(src,ways,arm):
    a=src.index('/* Grouped mask spans. Complete')
    b=src.index('    for(I k=0;k<chunks;',a)
    u=src[a:b].replace('unroll_count(4)',f'unroll_count({ways})')
    if arm:u=u.replace('defined(__AVX2__)','defined(__aarch64__)')
    return src[:a]+u+src[b:]

def shifts(src):
    i=src.index('    for(I j=0;j<blocks;j++){',src.index('#define ZM_FILTER 16'))
    j=src.index('        uint16x8_t x=',i)
    return src[:i]+'''    for(I j=0;j<blocks;j++){
        const uint8_t *s=p+j*16;
        uint8x16_t a=vld1q_u8(s),b,c,d,e;
        if(j+1<blocks){
            uint8x16_t z=vld1q_u8(s+16);
            b=vextq_u8(a,z,1); c=vextq_u8(a,z,2); d=vextq_u8(a,z,3); e=vextq_u8(a,z,4);
        }else{
            b=vld1q_u8(s+1);c=vld1q_u8(s+2);d=vld1q_u8(s+3);e=vld1q_u8(s+4);
        }
'''+src[j:]

def wide_lane(src):
    a=src.index('    for(I i=0;i<rows;i++){',src.index('static inline U zm_energy8'))
    b=src.index('        __m512i t=',a)
    return src[:a]+'''    for(I i=0;i<rows;i++){
        __m512i even=bias,odd=_mm512_setzero_si512();
        __m512i v=_mm512_xor_si512(_mm512_loadu_si512(x+64*i),_mm512_set1_epi8(-128));
        for(int k=0;k<8;k+=2){
            even=_mm512_dpbusd_epi32(even,b[k],_mm512_permutexvar_epi64(_mm512_set1_epi64(k),v));
            odd=_mm512_dpbusd_epi32(odd,b[k+1],_mm512_permutexvar_epi64(_mm512_set1_epi64(k+1),v));
        }
'''+src[b:]

def plans(base,flags):
    arm='__ARM_FEATURE_DOTPROD ' in flags
    wide='__AVX512BW__ ' in flags and '__AVX512VPOPCNTDQ__ ' in flags
    all_tasks=list(range(1,6))
    out={'base':(base,all_tasks)}
    def add(name,src,tasks):
        assert src not in [s for s,m in out.values()],name
        out[name]=src,tasks
    add('inline',base.replace('#define ZM_WALK ZM_OUTLINE','#define ZM_WALK ZM_SHORT'),all_tasks)
    add('light',base.replace('static ZM_OUTLINE I zm_end','static ZM_SHORT I zm_end'),all_tasks)
    add('small',base.replace('#define ZM_OUTLINE __attribute__((noinline))','#define ZM_OUTLINE __attribute__((noinline,minsize))'),all_tasks)
    add('hotset',base.replace(
        'static ZM_WALK I','static __attribute__((noinline,aligned(64))) I').replace(
        'static ZM_OUTLINE I zm_end','static __attribute__((noinline,aligned(64))) I zm_end'),all_tasks)
    root='#define ZM_FILTER 16' if arm else '#define ZM_FILTER 64'
    orig='unroll_count(4)' if arm else 'unroll_count(6)'
    def tune(src,n):
        return change(src,root,orig,f'unroll_count({n})')
    narrow=tune(scan(base,2,arm),2)
    if arm or wide:
        narrow=streams(narrow,arm,2)
        for width,repeats in [(2,1),(4,1),(4,2),(6,1),(8,1),(8,2),(12,1)]:
            add(f'stream{width}x{repeats}',streams(base,arm,width,repeats),[2,3])
    add('narrow',narrow,all_tasks)
    for count in (1,2,3,4,6,8):
        if count!=4 or arm:add(f'scan{count}',scan(base,count,arm),[5])
        if count!=(4 if arm else 6):add(f'taps{count}',tune(base,count),[4])
    if arm:
        add('shift',shifts(base),[4])
        target='                for(int k=0;k<64;k+=16){'
        for n in (1,2,4):
            add(f'dot{n}',change(base,'    if(cols%4==0){',target,f'#pragma clang loop unroll_count({n})\n'+target),[1])
    if wide:
        add('lane',wide_lane(base),[1])
        separate=base.replace('    if(a<128 && b<128 && ((a^b)&15)){','    if(0){')
        add('separate',separate,[5])
        for count in (2,6,8):
            add(f'sep{count}',scan(separate,count,False),[5])
    return out
