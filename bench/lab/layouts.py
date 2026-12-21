"""Unscored compiler development, using the pinned native emitter."""
from variants import change,scan
FULL={'base','outline','compact','short','entry','aligned','shortaligned','direct','combined'}
def size(src,flags):
    for key,word in [('e','ZM_OUTLINE I zm_end'),('w','ZM_WALK I zm_')]:
        if key in flags:
            name='static '+word
            prefix='static __attribute__((noinline,minsize)) '
            src=src.replace(name,prefix+word.split(' ',1)[1])
    if 'j' in flags:src=src.replace('int64_t zmath_bytes(','__attribute__((minsize)) int64_t zmath_bytes(')
    if 'a' in flags:
        src=src.replace('static ZM_OUTLINE I zm_end','static __attribute__((noinline,aligned(64))) I zm_end')
        src=src.replace('static ZM_WALK I zm_','static __attribute__((noinline,aligned(64))) I zm_')
    return src

def straight(src):
    start=src.index('    /* Align the first stream.')
    end=src.index('    for(;i+64<=n;',start)
    distance='''    __m512i sums[4]={0};
    for(;i+256<=n;i+=256){
        for(int k=0;k<4;k++){
            __m512i x=_mm512_loadu_si512(left+i+k*64);
            __m512i y=_mm512_loadu_si512(right+i+k*64);
            sums[k]=_mm512_add_epi64(sums[k],_mm512_sad_epu8(x,y));
        }
    }
    s=_mm512_add_epi64(_mm512_add_epi64(sums[0],sums[1]),
                       _mm512_add_epi64(sums[2],sums[3]));
'''
    src=src[:start]+distance+src[end:]
    start=src.index('    /* Align long scans')
    end=src.index('#endif',start)
    return src[:start]+src[end:]

def stripe(src,lanes):
    # Partition full lines, then handle the last 0..63 bytes once.
    start=src.index('    __m512i s=_mm512_setzero_si512();',src.index('static ZM_WALK I zm_sad8_walk'))
    stop=src.index('    if(i<n){',start)
    body=f'''    __m512i block[{lanes}]={{0}};
#pragma clang loop unroll(disable)
    for(;i+{lanes*64}<=n;i+={lanes*64}){{
        for(int j=0;j<{lanes};j++){{
            __m512i x=_mm512_loadu_si512(left+i+j*64);
            __m512i y=_mm512_loadu_si512(right+i+j*64);
            block[j]=_mm512_add_epi64(block[j],_mm512_sad_epu8(x,y));
        }}
    }}
    __m512i s=block[0];
    for(int j=1;j<{lanes};j++)s=_mm512_add_epi64(s,block[j]);
#pragma clang loop unroll(disable)
    for(;i+64<=n;i+=64){{
        __m512i x=_mm512_loadu_si512(left+i);
        __m512i y=_mm512_loadu_si512(right+i);
        s=_mm512_add_epi64(s,_mm512_sad_epu8(x,y));
    }}
'''
    return src[:start]+body+src[stop:]

def plans(base,flags):
    arm='__ARM_FEATURE_DOTPROD ' in flags
    wide='__AVX512BW__ ' in flags and '__AVX512VPOPCNTDQ__ ' in flags
    tasks=[1,2,3,4,5]
    out={'base':(base,tasks)}
    def add(name,code,t=tasks):
        assert code not in [s for s,m in out.values()],name
        out[name]=code,t
    add('outline',size(base,'e'))
    add('compact',size(base,'wej'))
    add('short',size(base,'w'))
    add('entry',size(base,'j'))
    add('aligned',size(base,'a'))
    add('shortaligned',size(base,'wa'))
    direct=base.replace('static ZM_OUTLINE I zm_end','static ZM_SHORT I zm_end')
    add('direct',size(direct,'wj'))
    shrink=change(base,'#define ZM_FILTER 16' if arm else '#define ZM_FILTER 64',
                    'unroll_count(4)' if arm else 'unroll_count(8)','unroll(disable)')
    a=shrink.index('/* Grouped mask spans. Complete')
    shrink=shrink[:a]+shrink[a:].replace('unroll_count(3)','unroll_count(2)',1).replace('unroll_count(4)','unroll_count(2)',1)
    add('combined',size(shrink,'wej'))
    if wide:
        add('straight',straight(base),[2,3])
        for n in [1,2,3,4,6,8]:
            add('lane'+str(n),stripe(base,n),[2])
        # Select the existing paired 32-byte shuffles in the mask helper.
        lines=base.index('static ZM_SHORT I zm_either')
        avx=base[:lines]+base[lines:].replace('#if defined(__AVX512BW__)','#if 0',1)
        add('half',avx,[5])
        add('half2',scan(avx,2,False),[5])
        full=base.index('static ZM_SHORT I zm_compare_span')
        both=avx[:full]+avx[full:].replace('#if defined(__AVX512BW__)','#if 0',1)
        add('both',both,[5])
        add('both2',scan(both,2,False),[5])
        narrow=change(base,'#define ZM_FILTER 64','unroll_count(8)','unroll(disable)')
        add('taps',narrow,[4])
    if arm:
        # Dot-product chains also support fusing absolute differences in
        # 16-byte groups into a 32-bit result before the final widening.
        from variants import streams
        for n in (3,5,7,10,16):
            add('channels'+str(n),streams(base,True,n),[2,3])
        add('one',change(base,'#define ZM_FILTER 16','unroll_count(4)','unroll(disable)'),[4])
    return out
