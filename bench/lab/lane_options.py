"""Unscored reductions. Keep every answer and randomized measurement."""
def one(s,a,b):
    if s.count(a)!=1:raise ValueError(a)
    return s.replace(a,b,1)
def armgrid(s,full,step):
    a=s.index('    uint64x2_t lo=',s.index('static ZM_SHORT U zm_i8mm_grid'))
    b=s.index('    return vaddvq_u64',a)
    rows=4 if full else 2
    text=f'''    uint64x2_t lo=vdupq_n_u64(0),hi=lo;
    for(int r=0;r<8;r+={rows*2}){{
        uint32x4_t acc[{rows}][4]={{0}};
#pragma clang loop unroll_count({step})
        for(int k=0;k<64;k+=16){{
            uint64x2_t al[{rows}],ah[{rows}];
#pragma clang loop unroll(full)
            for(int i=0;i<{rows};i++){{
                uint64x2_t a=vreinterpretq_u64_u8(vld1q_u8(x+64*r+128*i+k));
                uint64x2_t b=vreinterpretq_u64_u8(vld1q_u8(x+64*r+128*i+k+64));
                al[i]=vzip1q_u64(a,b); ah[i]=vzip2q_u64(a,b);
            }}
#pragma clang loop unroll(full)
            for(int j=0;j<4;j++){{
                uint64x2_t c=vreinterpretq_u64_u8(vld1q_u8(y+128*j+k));
                uint64x2_t d=vreinterpretq_u64_u8(vld1q_u8(y+128*j+k+64));
                uint8x16_t bl=vreinterpretq_u8_u64(vzip1q_u64(c,d));
                uint8x16_t bh=vreinterpretq_u8_u64(vzip2q_u64(c,d));
#pragma clang loop unroll(full)
                for(int i=0;i<{rows};i++){{
                    acc[i][j]=vmmlaq_u32(acc[i][j],vreinterpretq_u8_u64(al[i]),bl);
                    acc[i][j]=vmmlaq_u32(acc[i][j],vreinterpretq_u8_u64(ah[i]),bh);
                }}
            }}
        }}
        for(int i=0;i<{rows};i++)for(int j=0;j<4;j++){{
            uint32x4_t v=acc[i][j];
            lo=vmlal_u32(lo,vget_low_u32(v),vget_low_u32(v));
            hi=vmlal_high_u32(hi,v,v);
        }}
    }}
'''
    return s[:a]+text+s[b:]
def armbits(s,length,lanes):
    a=s.index('    uint32x4_t lanes[16]',s.index('static ZM_WALK I zm_bits8_walk'))
    b=s.index('#else',a)
    t=f'''    uint32x4_t lanes[{lanes}]={{0}};
#pragma clang loop unroll(disable)
    for(;i+{16*length}<=n;i+={16*length}){{
#pragma clang loop unroll(full)
        for(int j=0;j<{length};j++){{
            uint8x16_t counts=vcntq_u8(vld1q_u8(input+i+16*j));
            lanes[j%{lanes}]=vdotq_u32(lanes[j%{lanes}],counts,vdupq_n_u8(1));
        }}
    }}
    for(int j=0;j<{lanes};j++)sum=vaddq_u32(sum,lanes[j]);
'''
    return s[:a]+t+s[b:]
def avxwide(s,width,lanes,flat=False):
    pos=s.index('static ZM_WALK I zm_sad8_walk')
    a=s.index('    if(n>=256){',pos)
    b=s.index('    for(;i+64<=n;',a)
    guard='' if flat else s[a:s.index('        /* Each SAD',a)]
    head='{' if flat else guard
    t=f'''    {head}
        __m512i sums[{lanes}]={{0}};
#pragma clang loop unroll(disable)
        for(;i+{64*width}<=n;i+={64*width}){{
#pragma clang loop unroll(full)
            for(int j=0;j<{width};j++){{
                __m512i x=_mm512_loadu_si512(left+i+64*j);
                __m512i y=_mm512_loadu_si512(right+i+64*j);
                sums[j%{lanes}]=_mm512_add_epi64(sums[j%{lanes}],_mm512_sad_epu8(x,y));
            }}
        }}
        for(int j=0;j<{lanes};j++)s=_mm512_add_epi64(s,sums[j]);
    }}
'''
    s=s[:a]+t+s[b:]
    pos=s.index('static ZM_WALK I zm_bits8_walk')
    a=s.index('    __m512i sums[4]',pos)
    b=s.index('    for(;i+64<=n;',a)
    head='' if flat else s[s.index('#if defined(__AVX512BW__)',a):s.index('    for(;i+256<=n;',a)]
    t=f'''    __m512i sums[{lanes}]={{0}};
{head}
#pragma clang loop unroll(disable)
    for(;i+{64*width}<=n;i+={64*width}){{
#pragma clang loop unroll(full)
        for(int j=0;j<{width};j++){{
            __m512i x=_mm512_loadu_si512(input+i+64*j);
            sums[j%{lanes}]=_mm512_add_epi64(sums[j%{lanes}],_mm512_popcnt_epi64(x));
        }}
    }}
    __m512i count=_mm512_setzero_si512();
    for(int j=0;j<{lanes};j++)count=_mm512_add_epi64(count,sums[j]);
'''
    return s[:a]+t+s[b:]
def avxnarrow(s,width):
    a=s.index('    for(;i+128<=n;',s.index('    __m256i lanes[4]={0};',s.index('static ZM_WALK I zm_sad8_walk')))
    b=s.index('    __m256i s=_mm256_add_epi64',a)
    t=f'''#pragma clang loop unroll(disable)
    for(;i+{32*width}<=n;i+={32*width}){{
#pragma clang loop unroll(full)
        for(int j=0;j<{width};j++){{
            __m256i x=_mm256_loadu_si256((const __m256i*)(left+i+32*j));
            __m256i y=_mm256_loadu_si256((const __m256i*)(right+i+32*j));
            lanes[j%4]=_mm256_add_epi32(lanes[j%4],_mm256_sad_epu8(x,y));
        }}
    }}
'''
    return s[:a]+t+s[b:]
def plans(s,flags):
    arm='__ARM_FEATURE_DOTPROD ' in flags
    wide='__AVX512BW__ ' in flags and '__AVX512VPOPCNTDQ__ ' in flags
    q={}
    if arm:
        q['entry']=s,[1,3]
        for depth in [1,2,4]:
            for rows in [0,1]:
                q[f'zip{4+4*rows}d{depth}']=armgrid(s,rows,depth),[1]
        for n,k in [(8,4),(8,8),(16,4),(16,8)]:
            q[f'byte{n}x{k}']=armbits(s,n,k),[3]
        q['short']=one(s,'#pragma clang loop unroll_count(2)\n#endif\n        for(int k=0;k<64;k+=8)', '#pragma clang loop unroll(disable)\n#endif\n        for(int k=0;k<64;k+=8)'),[1]
    elif wide:
        q['entry']=s,[2,3]
        for w,l in [(4,2),(4,4),(8,4),(8,8),(12,4),(16,4)]:
            for flat in [0,1]:
                q[f'width{w}x{l}f{flat}']=avxwide(s,w,l,flat),[2,3]
    else:
        q['entry']=s,[2]
        for w in [4,8,12,16]:q[f'width{w}']=avxnarrow(s,w),[2]
    return q
