"""Probe big and small core schedules with ordinary checked input spans."""
from byte_sweep import prefetch,distance
from unix_variants import dot_sad
def grids(src,rows,rate):
    i=src.index('    if(cols%4==0){',src.index('static inline U zm_energy(V'))
    j=src.index('#elif defined(__AVX2__)',i)
    s=src[i:j]
    s=s.replace('i+4<=rows;i+=4',f'i+{rows}<=rows;i+={rows}').replace('s[4][4]',f's[{rows}][4]').replace('r<4;r++',f'r<{rows};r++')
    s=s.replace('                for(int k=0;k<64;k+=16){',f'#pragma clang loop unroll_count({rate})\n                for(int k=0;k<64;k+=16){{')
    return src[:i]+s+src[j:]

def tiled(src,rows,rate):
    i=src.index('    for(int r=0;r<8;r+=4){',src.index('static ZM_SHORT U zm_i8mm_grid'))
    j=src.index('    return vaddvq_u64',i)
    return src[:i]+f'''    for(int r=0;r<8;r+={rows}){{
        uint32x4_t acc[{rows//2}][4]={{0}};
#pragma clang loop unroll_count({rate})
        for(int k=0;k<64;k+=8){{
            uint8x16_t ys[4];
            for(int j=0;j<4;j++)ys[j]=zm_pairrows(y+128*j+k);
            for(int i=0;i<{rows//2};i++){{
                uint8x16_t a=zm_pairrows(x+64*r+k+128*i);
                for(int j=0;j<4;j++)acc[i][j]=vmmlaq_u32(acc[i][j],a,ys[j]);
            }}
        }}
        for(int i=0;i<{rows//2};i++)for(int j=0;j<4;j++){{
            uint32x4_t v=acc[i][j];
            lo=vmlal_u32(lo,vget_low_u32(v),vget_low_u32(v));
            hi=vmlal_high_u32(hi,v,v);
        }}
    }}
'''+src[j:]

def paired(src,unroll):
    # A and B both have eight rows. Zip pairs of rows for two output
    # columns, then broadcast either 8-byte half of the left operand.
    i=src.index('    if(cols%4==0){',src.index('static inline U zm_energy(V'))
    j=src.index('#if defined(ZM_I8MM)',src.index('static inline U zm_energy(V'))
    return src[:j]+f'''    if(cols==8 && rows==8){{
        uint64x2_t lo=vdupq_n_u64(0),hi=lo;
        for(int r=0;r<8;r+=4){{
            uint32x4_t q[4][4]={{0}};
#pragma clang loop unroll_count({unroll})
            for(int k=0;k<64;k+=16){{
                uint64x2_t x[4];
                for(int d=0;d<4;d++)x[d]=vreinterpretq_u64_u8(vld1q_u8(v.p+a+(r+d)*64+k));
                for(int j=0;j<4;j++){{
                    uint64x2_t u=vreinterpretq_u64_u8(vld1q_u8(v.p+b+128*j+k));
                    uint64x2_t w=vreinterpretq_u64_u8(vld1q_u8(v.p+b+128*j+64+k));
                    uint8x16_t first=vreinterpretq_u8_u64(vzip1q_u64(u,w));
                    uint8x16_t last=vreinterpretq_u8_u64(vzip2q_u64(u,w));
                    for(int d=0;d<4;d++){{
                        q[d][j]=vdotq_u32(q[d][j],first,vreinterpretq_u8_u64(vdupq_laneq_u64(x[d],0)));
                        q[d][j]=vdotq_u32(q[d][j],last,vreinterpretq_u8_u64(vdupq_laneq_u64(x[d],1)));
                    }}
                }}
            }}
            for(int d=0;d<4;d++)for(int j=0;j<4;j+=2){{
                uint32x4_t z=vpaddq_u32(q[d][j],q[d][j+1]);
                lo=vmlal_u32(lo,vget_low_u32(z),vget_low_u32(z));
                hi=vmlal_high_u32(hi,z,z);
            }}
        }}
        return vaddvq_u64(vaddq_u64(lo,hi));
    }}
'''+src[i:]

def plans(base,flags):
    out={'base':(base,[1,2,3,4,5])}
    def add(k,src,t):
        assert src not in [s for s,t in out.values()],k
        out[k]=src,[t]
    if '__ARM_FEATURE_DOTPROD ' in flags:
        for ways in (2,4,8,16):
            add('widen'+str(ways),dot_sad(base,ways),2)
        for rate in (1,2,4):
            add('paired'+str(rate),paired(base,rate),1)
            for n in (2,4,8):
                f=tiled if '__ARM_FEATURE_MATMUL_INT8 ' in flags else grids
                add(f'grid{n}_{rate}',f(base,n,rate),1)
    else:
        assert '__AVX2__ ' in flags and '__AVX512BW__ ' not in flags
        for n in (1,2,4,8):
            add('pair'+str(n),distance(base,n,32),2)
        for offset in (256,512,1024,2048,4096):
            for i,which in enumerate([['right'],['left','right']]):
                add(f'look{offset}_{i}',prefetch(base,32,offset,which),2)
        for n in (1,2,4,8):
            i=base.index('    uint16_t left[512];')
            j=base.index('    __m256i cols[32];',i)
            v=base[:i]+f'''    uint16_t left[512];
#pragma clang loop unroll_count({n})
    for(int k=0;k<512;k+=16){{
        __m128i part=_mm_loadu_si128((const __m128i*)(x+k));
        _mm256_storeu_si256((__m256i*)(left+k),_mm256_cvtepu8_epi16(part));
    }}
'''+base[j:]
            add('panel'+str(n),v,1)
    return out
FULL=set()
