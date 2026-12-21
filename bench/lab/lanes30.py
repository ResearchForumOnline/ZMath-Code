"""Independent byte lane variations for real clocks. Only compare to exact answers."""
def arm(x,u,split):
    a=x.index('#ifdef __clang__',x.index('    uint8x8_t center=vdup_n_u8((uint8_t)m);'))
    b=x.index('    /* At most 65536',a)
    tail=x[x.index('    for(I j=0;j<blocks;j++){',a):b].replace('for(I j=0;j<blocks;j++)','for(;j<blocks;j++)')
    def step(A,B,C,D,E,idx):
        return f'''        {{
            uint16x8_t x=vaddl_u8(vget_low_u8({A}),vget_low_u8({E}));
            uint16x8_t y=vaddl_high_u8({A},{E});
            x=vmlal_u8(x,vget_low_u8({C}),center);
            y=vmlal_high_u8(y,{C},vdupq_n_u8((uint8_t)m));
            uint16x8_t l=vmulq_n_u16(vaddl_u8(vget_low_u8({B}),vget_low_u8({D})),(uint16_t)k);
            uint16x8_t h=vmulq_n_u16(vaddl_high_u8({B},{D}),(uint16_t)k);
            lanes[{idx}]=vpadalq_u16(lanes[{idx}],vabaq_u16(vabdq_u16(x,l),y,h));
        }}
'''
    slot=('(j/2)%2*2' if split else '0')
    return x[:a]+f'''    I j=0;
    uint32x4_t lanes[4]={{0}};
#pragma clang loop unroll_count({u})
    for(;j+4<=blocks;j+=2){{
        uint8x16x2_t lo=vld2q_u8(p+j*16),hi=vld2q_u8(p+j*16+32);
        uint8x16_t a=lo.val[0],b=lo.val[1];
        uint8x16_t c=vextq_u8(a,hi.val[0],1),d=vextq_u8(b,hi.val[1],1);
        uint8x16_t e=vextq_u8(a,hi.val[0],2),f=vextq_u8(b,hi.val[1],2);
'''+step(*'abcde',slot)+step(*'bcdef',slot+'+1')+'''    }
    for(int u=0;u<4;u++)sum=vaddq_u32(sum,lanes[u]);
'''+tail+x[b:]
def bits(x,width,split,reverse):
    a=x.index('    for(;i+256<=n;i+=256){',x.index('__m512i sums[4]={0};',x.index('static ZM_WALK I zm_bits8_walk')))
    b=x.index('    __m512i count=',a)
    return x[:a]+f'''    I end=i+(n-i)/{64*width}*{64*width};
#pragma clang loop unroll(disable)
    for(I start=i;start<end;start+={64*width}){{
#pragma clang loop unroll(full)
        for(int j=0;j<{width};j++){{
            I pos={('end-(start-i)-'+str(64*width) if reverse else 'start')}+64*j;
            __m512i w=_mm512_loadu_si512(input+pos);
            sums[j%{split}]=_mm512_add_epi32(sums[j%{split}],_mm512_popcnt_epi64(w));
        }}
    }}
    i=end;
'''+x[b:]
def compress(x,groups):
    a=x.index('    for(;i+256<=n;i+=256){',x.index('__m512i sums[4]={0};',x.index('static ZM_WALK I zm_bits8_walk')))
    b=x.index('    __m512i count=',a)
    return x[:a]+f'''    __m512i high[4]={{0}};
#pragma clang loop unroll(disable)
    for(;i+{groups*192}<=n;i+={groups*192}){{
#pragma clang loop unroll(full)
        for(int j=0;j<{groups};j++){{
            const uint8_t *p=input+i+j*192;
            __m512i x=_mm512_loadu_si512(p),y=_mm512_loadu_si512(p+64),z=_mm512_loadu_si512(p+128);
            __m512i low=_mm512_ternarylogic_epi32(x,y,z,0x96);
            __m512i carry=_mm512_ternarylogic_epi32(x,y,z,0xe8);
            sums[j%4]=_mm512_add_epi64(sums[j%4],_mm512_popcnt_epi64(low));
            high[j%4]=_mm512_add_epi64(high[j%4],_mm512_popcnt_epi64(carry));
        }}
    }}
    for(int j=0;j<4;j++)sums[j]=_mm512_add_epi64(sums[j],_mm512_slli_epi64(high[j],1));
'''+x[b:]
def readback(x,width,reverse):
    arm='    uint32x4_t partial[4]={0};'
    a=x.index(arm,x.index('static ZM_WALK I zm_sad8_walk'))
    b=x.index('#endif\n    for(;i+16<=n;',a)
    return x[:a]+f'''    uint32x4_t partial[4]={{0}};
    I end=n/{16*width}*{16*width};
#pragma clang loop unroll(disable)
    for(;i<end;i+={16*width}){{
#pragma clang loop unroll(full)
        for(int j=0;j<{width};j++){{
            I p={('end-i-'+str(16*width) if reverse else 'i')}+16*j;
            uint8x16_t x=vld1q_u8(left+p),y=vld1q_u8(right+p);
            partial[j%4]=vdotq_u32(partial[j%4],vabdq_u8(x,y),vdupq_n_u8(1));
        }}
    }}
    for(int j=0;j<4;j++)s=vaddq_u32(s,partial[j]);
'''+x[b:]
def plans(x,flags):
    out={}
    if '__ARM_FEATURE_DOTPROD ' in flags:
        for k in (1,2,4):
            for s in (0,1):out[f'even{k}_{s}']=(arm(x,k,s),[4])
        for k in (4,8,12,16,24,32):
            for s in (0,1):out[f'skip{k}_{s}']=(readback(x,k,s),[2])
    elif '__AVX512VPOPCNTDQ__ ' in flags:
        for k in (4,8,12,16):
            for s in (2,4):
                for r in (0,1):out[f'bits{k}_{s}_{r}']=(bits(x,k,s,r),[3])
        for g in (1,2,4,8):out[f'carry{g}']=(compress(x,g),[3])
    else:
        for k in (1,2,3,4,6):
            out[f'pair{k}']=(x.replace('for(;i+1024<=n;i+=1024){',f'for(;i+{k*512}<=n;i+={k*512}){{').replace('for(int batch=0;batch<2;batch++){',f'for(int batch=0;batch<{k};batch++){{'),[3])
    return dict(entry=(x,sorted({t for s,ts in out.values() for t in ts})),**out)
