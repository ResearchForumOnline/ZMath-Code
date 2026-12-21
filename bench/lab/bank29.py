"""Unscored front/back and striped memory scans, byte-pair and Arm lane schedules."""
from mirror_variants import narrow,scan
def regions(src,groups,each,direction=1):
    a=src.index('    for(;i+128<=n;i+=128){',src.index('static ZM_WALK I zm_sad8_walk'))
    b=src.index('    __m256i s=_mm256_add_epi64',a)
    stride=groups*each*32
    index='k' if direction==1 else '(span-k-'+str(each*32)+')'
    return src[:a]+f'''    I span=((n-i)/{stride})*{each*32};
#pragma clang loop unroll(disable)
    for(I k=0;k<span;k+={each*32}){{
#pragma clang loop unroll(full)
        for(int j=0;j<{groups};j++){{
#pragma clang loop unroll(full)
            for(int u=0;u<{each};u++){{
                I index=i+j*span+{index}+32*u;
                __m256i x=_mm256_loadu_si256((const __m256i*)(left+index));
                __m256i y=_mm256_loadu_si256((const __m256i*)(right+index));
                int h=(j*{each}+u)%4;
                lanes[h]=_mm256_add_epi32(lanes[h],_mm256_sad_epu8(x,y));
            }}
        }}
    }}
    i+=span*{groups};
'''+src[b:]
def direct(src,ways):
    a=src.index('    if(n>=128){',src.index('    __m256i lanes[4]'))
    b=src.index('    __m256i s=_mm256_add_epi64',a)
    return src[:a]+f'''#pragma clang loop unroll(disable)
    for(;i+{ways*32}<=n;i+={ways*32}){{
#pragma clang loop unroll(full)
        for(int j=0;j<{ways};j++){{
            __m256i x=_mm256_loadu_si256((const __m256i*)(left+i+32*j));
            __m256i y=_mm256_loadu_si256((const __m256i*)(right+i+32*j));
            lanes[j%4]=_mm256_add_epi32(lanes[j%4],_mm256_sad_epu8(x,y));
        }}
    }}
'''+src[b:]
def compact(x,unroll,side):
    a=x.index('    uint16_t left[512];')
    b=x.index('    __m256i cols[32];',a)
    s=x[:a]+x[b:]
    start=s.index('    __m256i sum[8]={0};')
    end=s.index('    __m256i total=',start)
    if side==0:
        block='''            uint16_t pair;
            memcpy(&pair,x+64*r+2*k,2);
            __m256i a=_mm256_cvtepu8_epi16(_mm_set1_epi16((short)pair));'''
    else:
        block='''            uint32_t pair=(uint32_t)x[64*r+2*k]+((uint32_t)x[64*r+2*k+1]<<16);
            __m256i a=_mm256_set1_epi32((int)pair);'''
    return s[:start]+f'''    __m256i sum[8]={{0}};
#pragma clang loop unroll_count({unroll})
    for(int k=0;k<32;k++){{
#pragma clang loop unroll(full)
        for(int r=0;r<8;r++){{
{block}
            sum[r]=_mm256_add_epi32(sum[r],_mm256_madd_epi16(a,cols[k]));
        }}
    }}
'''+s[end:]
def arm(x,rows,cols,split):
    entry=x.index('    if(cols%4==0){',x.index('static inline U zm_energy(V'))
    ops='\n'.join(f'                        acc[i][j][{k%split}]=vdotq_laneq_u32(acc[i][j][{k%split}],b{k},left[i],{k});' for k in range(4))
    small=''.join(f'                    uint8x16_t b{k}=vreinterpretq_u8_u64(vzip{1+k%2}q_u64(t{k//2},w{k//2}));\n' for k in range(4))
    return x[:entry]+f'''    if(rows==8 && cols==8){{
        uint64x2_t lo=vdupq_n_u64(0),hi=lo;
        for(I r=0;r<8;r+={rows})for(I c=0;c<8;c+={cols}){{
            uint32x4_t acc[{rows}][{cols//4}][{split}]={{0}};
#pragma clang loop unroll(disable)
            for(int k=0;k<64;k+=16){{
                uint8x16_t left[{rows}];
                for(int i=0;i<{rows};i++)left[i]=vld1q_u8(v.p+a+64*(r+i)+k);
#pragma clang loop unroll(full)
                for(int j=0;j<{cols//4};j++){{
                    const uint8_t *p=v.p+b+64*(c+4*j)+k;
                    uint32x4_t u=vreinterpretq_u32_u8(vld1q_u8(p)),v1=vreinterpretq_u32_u8(vld1q_u8(p+64));
                    uint32x4_t z=vreinterpretq_u32_u8(vld1q_u8(p+128)),v2=vreinterpretq_u32_u8(vld1q_u8(p+192));
                    uint64x2_t t0=vreinterpretq_u64_u32(vzip1q_u32(u,v1)),w0=vreinterpretq_u64_u32(vzip1q_u32(z,v2));
                    uint64x2_t t1=vreinterpretq_u64_u32(vzip2q_u32(u,v1)),w1=vreinterpretq_u64_u32(vzip2q_u32(z,v2));
{small}
#pragma clang loop unroll(full)
                    for(int i=0;i<{rows};i++){{
{ops}
                    }}
                }}
            }}
            for(int i=0;i<{rows};i++)for(int j=0;j<{cols//4};j++){{
                uint32x4_t z=acc[i][j][0];
                for(int k=1;k<{split};k++)z=vaddq_u32(z,acc[i][j][k]);
                lo=vmlal_u32(lo,vget_low_u32(z),vget_low_u32(z));
                hi=vmlal_high_u32(hi,z,z);
            }}
        }}
        return vaddvq_u64(vaddq_u64(lo,hi));
    }}
'''+x[entry:]
def plans(x,flags):
    out={'entry':(x,[1,2,5])}
    if '__ARM_FEATURE_DOTPROD ' in flags:
        for r in [4,8]:
            for c in (4,8):
                for s in (1,2):
                    out[f'panel_{r}_{c}_{s}']=(arm(x,r,c,s),[1])
    else:
        assert '__AVX2__ ' in flags and '__AVX512BW__ ' not in flags
        for n in [2,4,8,12,16]:
            out[f'direct{n}']=(direct(x,n),[2])
            out[f'banks{n}']=(narrow(x,n,4),[2])
        for n in (1,2,4,8):
            for s in (0,1):out[f'left{n}_{s}']=(compact(x,n,s),[1])
        for n,k in [(1,4),(2,2),(2,4),(4,1),(4,2)]:
            for direction in (1,-1):
                out[f'strip{n}_{k}_{direction}']=(regions(x,n,k,direction),[2])
        for n in (1,2,3,6,8):
            out[f'scan{n}']=(scan(x,n),[5])
    return out
