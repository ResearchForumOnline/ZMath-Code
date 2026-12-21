"""Explore dot-product filters and stream orientation on the round 22 compiler."""
def dot(x,arm,balanced,unroll):
    at=x.index('    uint32x4_t sum=',x.index('#define ZM_FILTER 16')) if arm else x.index('    const zm_fblock a=',x.index('static ZM_SHORT U zm_filter5'))
    gate='defined(__ARM_FEATURE_DOTPROD) && __BYTE_ORDER__==__ORDER_LITTLE_ENDIAN__' if arm else 'defined(__AVX512VNNI__) && defined(__AVX512BW__)'
    # m=2k-2 makes the polynomial exactly divisible by 1-z.
    # First compute all length-four projections, then take one difference.
    code='\n#if '+gate+'\n    if(' + ('m==2*k-2' if balanced else '1') + '){\n'
    coef='(1u | ((uint32_t)(uint8_t)(1-k)<<8) | ((uint32_t)(k-1)<<16) | 0xff000000u)' if balanced else '(1u | ((uint32_t)(uint8_t)(-k)<<8) | ((uint32_t)m<<16) | ((uint32_t)(uint8_t)(-k)<<24))'
    code+='        const uint32_t taps='+coef+';\n'
    if arm:
        code+='''        int8x16_t coeff=vreinterpretq_s8_u32(vdupq_n_u32(taps));
        int32x4_t acc[4]={0};
        int32x4_t bias=vdupq_n_s32(128*(1-2*k+m));
'''
    else:
        code+='''        __m512i coeff=_mm512_set1_epi32((int)taps);
        __m512i acc[4]={0};
'''
    code+=f'''#ifdef __clang__
#pragma clang loop unroll_count({unroll})
#endif
        for(I j=0;j<blocks;j++){{
            const uint8_t *s=p+j*ZM_FILTER;
'''
    if arm:
        code+='            uint32x4_t end=vreinterpretq_u32_u8(vld1q_u8(s+4));\n'
        for h in range(4):
            base='vdupq_n_s32(0)' if balanced else f'vaddq_s32(bias,vreinterpretq_s32_u32(vandq_u32(vshlq_u32(end,vdupq_n_s32(-{8*h})),vdupq_n_u32(255))))'
            code+=f'            int32x4_t d{h}=vdotq_s32({base},vreinterpretq_s8_u8(veorq_u8(vld1q_u8(s+{h}),vdupq_n_u8(128))),coeff);\n'
        if balanced:
            code+='            int32x4_t d4=vdotq_s32(vdupq_n_s32(0),vreinterpretq_s8_u8(veorq_u8(vreinterpretq_u8_u32(end),vdupq_n_u8(128))),coeff);\n'
        for h in range(4):
            val=f'vsubq_s32(d{h},d{h+1})' if balanced else f'd{h}'
            code+=f'            acc[{h}]=vaddq_s32(acc[{h}],vabsq_s32({val}));\n'
        code+='''        }
        U s=0;
        for(int u=0;u<4;u++)s+=vaddlvq_u32(vreinterpretq_u32_s32(acc[u]));
        return s;
'''
    else:
        code+='            __m512i end=_mm512_loadu_si512(s+4);\n'
        for h in range(4):
            base='_mm512_setzero_si512()' if balanced else f'_mm512_and_si512(_mm512_srli_epi32(end,{8*h}),_mm512_set1_epi32(255))'
            code+=f'            __m512i d{h}=_mm512_dpbusd_epi32({base},_mm512_loadu_si512(s+{h}),coeff);\n'
        if balanced:code+='            __m512i d4=_mm512_dpbusd_epi32(_mm512_setzero_si512(),end,coeff);\n'
        for h in range(4):
            val=f'_mm512_sub_epi32(d{h},d{h+1})' if balanced else f'd{h}'
            code+=f'            acc[{h}]=_mm512_add_epi32(acc[{h}],_mm512_abs_epi32({val}));\n'
        code+='''        }
        __m512i all=_mm512_add_epi32(_mm512_add_epi32(acc[0],acc[1]),_mm512_add_epi32(acc[2],acc[3]));
        uint32_t parts[16];memcpy(parts,&all,sizeof parts);
        U s=0;
        for(int u=0;u<16;u++)s+=parts[u];
        return s;
'''
    return x[:at]+code+'    }\n#endif\n'+x[at:]
def banks(x,wide,n,swap,block):
    a=x.index('static ZM_WALK I zm_sad8_walk')
    h=x.index('    I total=0,i=0;',a)
    width=64 if wide else 32
    vec=f'__m{width*8}i'
    pref=f'_mm{width*8}_'
    s=x.index(f'        {vec} sums[4]={{0}};' if wide else '    for(;i+128<=n;i+=128){',h)
    e=x.index('    for(;i+64<=n;',s) if wide else x.index('    ZM_CLEANUP',s)
    choice=['0','1',f'((uintptr_t)right & {width-1})<((uintptr_t)left & {width-1})',f'(((uintptr_t)right-(uintptr_t)left)&{width//2})!=0'][swap]
    start='''    if('''+choice+'''){
        const Cell *t=left;left=right;right=t;
    }
'''
    loop=f'''    {vec} bank[4]={{0}};
#pragma clang loop unroll(disable)
    for(;i+{width*n}<=n;i+={width*n}){{
#pragma clang loop unroll(full)
        for(int k=0;k<{n};k++){{
            I j=i+{width}*k;
            {vec} a={pref}loadu_si{width*8}((const {vec}*)(left+j));
            {vec} b={pref}loadu_si{width*8}((const {vec}*)(right+j));
            bank[k%4]={pref}add_epi{block}(bank[k%4],{pref}sad_epu8(a,b));
        }}
    }}
'''
    if not wide:loop+='    __m256i s=_mm256_add_epi64(lanes[0],bank[0]);\n'
    else:loop+='    s=_mm512_add_epi64(s,bank[0]);\n'
    loop+=f'    for(int k=1;k<4;k++)s={pref}add_epi64(s,bank[k]);\n'
    if wide:loop+='    }\n'
    return x[:h]+start+x[h:s]+loop+x[e:]
def plans(x,flags):
    out={}
    arm='__ARM_FEATURE_DOTPROD ' in flags
    wide='__AVX512BW__ ' in flags
    if arm or (wide and '__AVX512VNNI__ ' in flags):
        for u in (1,2,4,8):
            for b in (0,1):out[f'proj_{u}_{b}']=(dot(x,arm,b,u),[4])
    if not arm:
        assert '__AVX2__ ' in flags
        for n in (4,8,12):
            for swap in (0,1,2,3):out[f'orient_{n}_{swap}']=(banks(x,wide,n,swap,32),[2])
    assert out
    return dict(entry=(x,sorted({t for s,ts in out.values() for t in ts})),**out)
