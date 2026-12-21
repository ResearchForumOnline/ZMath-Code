"""Compiler layout and hardware-specific byte walks, outside the protocol."""
def unix_stdio(src):
    src=src.replace('#include <errno.h>','#include <errno.h>\n#include <unistd.h>')
    target='static void zm_fail(const char *msg,size_t n){fwrite(msg,1,n,stderr);exit(1);}'
    assert src.count(target)==1
    return src.replace(target,'''static void zm_fail(const char *msg,size_t n){
    while(n){
        ssize_t wrote=write(STDERR_FILENO,msg,n);
        if(wrote<0 && errno==EINTR)continue;
        if(wrote<=0)break;
        msg+=wrote;
        n-=(size_t)wrote;
    }
    exit(1);
}''')

def layout(src,n):
    return src.replace('static ZM_OUTLINE I zm_end',f'static __attribute__((noinline,aligned({n}))) I zm_end').replace('static ZM_WALK I zm_',f'static __attribute__((noinline,aligned({n}))) I zm_')

def split_sad(src,ways):
    # Turn each full 64-byte right input into two 32-byte halves.
    a=src.index('        __m512i sums[4]={0};')
    b=src.index('    for(;i+64<=n;',a)
    return src[:a]+f'''        __m256i chunks[{ways}]={{0}};
#pragma clang loop unroll(disable)
        for(;i+{ways*32}<=n;i+={ways*32}){{
            for(int j=0;j<{ways};j++){{
                __m256i a=_mm256_load_si256((const __m256i*)(left+i+j*32));
                __m256i b=_mm256_loadu_si256((const __m256i*)(right+i+j*32));
                chunks[j]=_mm256_add_epi64(chunks[j],_mm256_sad_epu8(a,b));
            }}
        }}
        __m256i part=chunks[0];
        for(int j=1;j<{ways};j++)part=_mm256_add_epi64(part,chunks[j]);
        s=_mm512_add_epi64(s,_mm512_zextsi256_si512(part));
    }}
'''+src[b:]

def permute_sad(src,ways):
    a=src.index('        __m512i sums[4]={0};')
    b=src.index('    for(;i+64<=n;',a)
    seq=','.join(str(i) for i in reversed(range(64)))
    return src[:a]+f'''        I peel=(I)((uintptr_t)(right+i)&63);
        if(peel>i){{
            s=_mm512_add_epi64(s,_mm512_sad_epu8(_mm512_load_si512(left+i),_mm512_loadu_si512(right+i)));
            i+=64;
        }}
        const __m512i index=_mm512_add_epi8(_mm512_set1_epi8((char)peel),_mm512_set_epi8({seq}));
        __m512i prev=_mm512_load_si512(right+i-peel);
        __m512i sums[{ways}]={{0}};
#pragma clang loop unroll(disable)
        for(;i+{(ways+1)*64}-peel<=n;i+={ways*64}){{
            for(int j=0;j<{ways};j++){{
                __m512i next=_mm512_load_si512(right+i-peel+64+64*j);
                __m512i x=_mm512_load_si512(left+i+64*j);
                __m512i y=_mm512_permutex2var_epi8(prev,index,next);
                sums[j]=_mm512_add_epi64(sums[j],_mm512_sad_epu8(x,y));
                prev=next;
            }}
        }}
        for(int j=0;j<{ways};j++)s=_mm512_add_epi64(s,sums[j]);
    }}
'''+src[b:]

def dot_sad(src,ways):
    start=src.index('    uint32x4_t partial[16]={0};')
    stop=src.index('#endif\n    for(;i+16<=n;',start)
    return src[:start]+f'''    for(;i+2048<=n;i+=2048){{
        uint16x8_t tmp[{ways}]={{0}};
#pragma clang loop unroll_count(2)
        for(int k=0;k<2048;k+={ways*16}){{
            for(int j=0;j<{ways};j++){{
                uint8x16_t a=vld1q_u8(left+i+k+16*j),b=vld1q_u8(right+i+k+16*j);
                tmp[j]=vabal_u8(tmp[j],vget_low_u8(a),vget_low_u8(b));
                tmp[j]=vabal_high_u8(tmp[j],a,b);
            }}
        }}
        for(int j=0;j<{ways};j++)s=vpadalq_u16(s,tmp[j]);
    }}
'''+src[stop:]

def plans(base,flags):
    arm='__ARM_FEATURE_DOTPROD ' in flags
    wide='__AVX512BW__ ' in flags and '__AVX512VBMI__ ' in flags
    tests={}
    def add(k,src,tasks=(1,2,3,4,5)):
        assert src not in [a for a,_ in tests.values()],k
        tests[k]=src,list(tasks)
    add('base',base)
    write=unix_stdio(base)
    add('write',write)
    add('fetch32',layout(base,32))
    add('fetch128',layout(base,128))
    add('stream32',layout(write,32))
    add('stream128',layout(write,128))
    add('cold',base.replace('cold,noreturn','cold,noreturn,noinline,minsize'))
    if wide:
        for ways in [2,4,6,8]:
            add('paired'+str(ways),permute_sad(base,ways),[2])
            add('half'+str(ways),split_sad(base,ways),[2])
    if arm:
        for ways in [2,4,8,16]:add('widen'+str(ways),dot_sad(base,ways),[2])
    return tests
FULL={'base','write','fetch32','fetch128','stream32','stream128','cold'}
