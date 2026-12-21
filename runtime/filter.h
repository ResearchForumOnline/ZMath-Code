/* Five-tap integer filters, sum of absolute outputs. Apache-2.0.
 * Sum of absolute coefficients <= 64, so |response| <= 16320.
 * Two responses fit a signed halfword. The final sum is unsigned 64-bit. */
#ifdef ZM_BYTES
#if defined(__AVX2__)
#if defined(__AVX512BW__)
#define ZM_FILTER 64
#define ZF(op) _mm512_##op
typedef __m512i zm_fblock;
#else
#define ZM_FILTER 32
#define ZF(op) _mm256_##op
typedef __m256i zm_fblock;
#endif
/* count >= ZM_FILTER. Finish a partial group by shifting the last
 * full load backwards. All addresses are in the verified input and
 * only previously uncounted responses survive the two masks. */
static ZM_SHORT zm_fblock zm_filter_group(const uint8_t *s,int k,int m,int skip){
    const zm_fblock a=ZF(set1_epi16)((short)(1-256*k)),b=ZF(set1_epi16)((short)(m-256*k));
    const zm_fblock c=ZF(set1_epi16)((short)(256*(m+1)-k)),d=ZF(set1_epi16)((short)(512-k));
    /* Both phases use exactly the same interior pairs. Given six
     * bytes ABCDEF, even uses A + (-k,m)BC + (-k,1)DE and odd
     * uses (1,-k)BC + (m,-k)DE + F. No load at offset two. */
    zm_fblock first,bc,de,last;
    memcpy(&first,s,ZM_FILTER);memcpy(&bc,s+1,ZM_FILTER);
    memcpy(&de,s+3,ZM_FILTER);memcpy(&last,s+4,ZM_FILTER);
    zm_fblock u=ZF(add_epi16)(ZF(maddubs_epi16)(bc,c),ZF(maddubs_epi16)(de,d));
    zm_fblock v=ZF(add_epi16)(ZF(maddubs_epi16)(bc,a),ZF(maddubs_epi16)(de,b));
#if defined(__AVX512BW__)
    first=_mm512_and_si512(first,ZF(set1_epi16)(255));
#else
    first=_mm256_and_si256(first,ZF(set1_epi16)(255));
#endif
    zm_fblock even=ZF(abs_epi16)(ZF(add_epi16)(u,first));
    zm_fblock odd=ZF(abs_epi16)(ZF(add_epi16)(v,ZF(srli_epi16)(last,8)));
    if(skip){
#if defined(__AVX512BW__)
        even=_mm512_maskz_mov_epi16((__mmask32)(UINT64_MAX<<((skip+1)/2)),even);
        odd=_mm512_maskz_mov_epi16((__mmask32)(UINT64_MAX<<(skip/2)),odd);
#else
        const __m256i rank=_mm256_setr_epi16(1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16);
        even=_mm256_and_si256(even,_mm256_cmpgt_epi16(rank,_mm256_set1_epi16((short)((skip+1)/2))));
        odd=_mm256_and_si256(odd,_mm256_cmpgt_epi16(rank,_mm256_set1_epi16((short)(skip/2))));
#endif
    }
    return ZF(madd_epi16)(ZF(add_epi16)(even,odd),ZF(set1_epi16)(1));
}
static ZM_SHORT U zm_filter5(const uint8_t *p,I count,int k,int m){
    zm_fblock sum=ZF(set1_epi32)(0);
    I blocks=count/ZM_FILTER;
#ifdef __clang__
#pragma clang loop unroll_count(8)
#endif
    for(I j=0;j<blocks;j++)
        sum=ZF(add_epi32)(sum,zm_filter_group(p+j*ZM_FILTER,k,m,0));
    int rest=(int)(count%ZM_FILTER);
    if(rest)sum=ZF(add_epi32)(sum,zm_filter_group(p+count-ZM_FILTER,k,m,ZM_FILTER-rest));
    /* At most 32768 groups of four responses per lane. */
    uint32_t lanes[ZM_FILTER/4]; memcpy(lanes,&sum,sizeof lanes);
    U total=0;
    for(int i=0;i<ZM_FILTER/4;i++)total+=lanes[i];
    return total;
}
#undef ZF
#elif defined(__aarch64__) && defined(__ARM_NEON)
#define ZM_FILTER 16
static ZM_SHORT uint32x4_t zm_filter_arm(uint32x4_t sum,const uint8_t *s,int k,int m,int skip){
    uint8x8_t center=vdup_n_u8((uint8_t)m);
    uint8x16_t a=vld1q_u8(s),b=vld1q_u8(s+1),c=vld1q_u8(s+2),d=vld1q_u8(s+3),e=vld1q_u8(s+4);
    uint16x8_t x=vaddl_u8(vget_low_u8(a),vget_low_u8(e));
    uint16x8_t y=vaddl_high_u8(a,e);
    x=vmlal_u8(x,vget_low_u8(c),center);
    y=vmlal_u8(y,vget_high_u8(c),center);
    uint16x8_t l=vmulq_n_u16(vaddl_u8(vget_low_u8(b),vget_low_u8(d)),(uint16_t)k);
    uint16x8_t h=vmulq_n_u16(vaddl_high_u8(b,d),(uint16_t)k);
    if(skip){
        const uint16x8_t low={0,1,2,3,4,5,6,7},high={8,9,10,11,12,13,14,15};
        uint16x8_t first=vdupq_n_u16((uint16_t)skip);
        uint16x8_t u=vandq_u16(vabdq_u16(x,l),vcgeq_u16(low,first));
        uint16x8_t v=vandq_u16(vabdq_u16(y,h),vcgeq_u16(high,first));
        return vpadalq_u16(sum,vaddq_u16(u,v));
    }
    return vpadalq_u16(sum,vabaq_u16(vabdq_u16(x,l),y,h));
}
static ZM_SHORT U zm_filter5(const uint8_t *p,I count,int k,int m){
    uint32x4_t sum=vdupq_n_u32(0);
    I blocks=count/16;
#ifdef __clang__
#pragma clang loop unroll_count(4)
#endif
    for(I j=0;j<blocks;j++)sum=zm_filter_arm(sum,p+j*16,k,m,0);
    int rest=(int)(count%16);
    if(rest)sum=zm_filter_arm(sum,p+count-16,k,m,16-rest);
    /* At most 65536 groups of four responses per lane. */
    return vaddlvq_u32(sum);
}
#endif
#endif
