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
static ZM_SHORT U zm_filter5(const uint8_t *p,I blocks,int k,int m){
    const zm_fblock a=ZF(set1_epi16)((short)(1-256*k)),b=ZF(set1_epi16)((short)(m-256*k));
    const zm_fblock c=ZF(set1_epi16)((short)(256*(m+1)-k)),d=ZF(set1_epi16)((short)(512-k));
    zm_fblock sum=ZF(set1_epi32)(0);
#ifdef __clang__
#pragma clang loop unroll_count(2)
#endif
    for(I j=0;j<blocks;j++){
        /* Slide by pairs. For ABCDEF the even result uses (1,-k)AB,
         * (m,-k)CD and E. The odd uses B, (-k,m)CD and (-k,1)EF.
         * Reading offsets 0,2,4 covers every phase without a fourth load. */
        const uint8_t *s=p+j*ZM_FILTER;
        zm_fblock ab,cd,ef;
        memcpy(&ab,s,ZM_FILTER);memcpy(&cd,s+2,ZM_FILTER);memcpy(&ef,s+4,ZM_FILTER);
        zm_fblock u=ZF(add_epi16)(ZF(maddubs_epi16)(ab,a),ZF(maddubs_epi16)(cd,b));
        zm_fblock v=ZF(add_epi16)(ZF(maddubs_epi16)(cd,c),ZF(maddubs_epi16)(ef,d));
#if defined(__AVX512BW__)
        ef=_mm512_and_si512(ef,ZF(set1_epi16)(255));
#else
        ef=_mm256_and_si256(ef,ZF(set1_epi16)(255));
#endif
        zm_fblock even=ZF(abs_epi16)(ZF(add_epi16)(u,ef));
        zm_fblock odd=ZF(abs_epi16)(ZF(add_epi16)(v,ZF(srli_epi16)(ab,8)));
        sum=ZF(add_epi32)(sum,ZF(madd_epi16)(ZF(add_epi16)(even,odd),ZF(set1_epi16)(1)));
    }
    /* At most 32768 groups of four responses per lane. */
    uint32_t lanes[ZM_FILTER/4]; memcpy(lanes,&sum,sizeof lanes);
    U total=0;
    for(int i=0;i<ZM_FILTER/4;i++)total+=lanes[i];
    return total;
}
#undef ZF
#elif defined(__aarch64__) && defined(__ARM_NEON)
#define ZM_FILTER 16
static ZM_SHORT U zm_filter5(const uint8_t *p,I blocks,int k,int m){
    uint32x4_t sum=vdupq_n_u32(0);
    uint8x8_t center=vdup_n_u8((uint8_t)m);
    I j=0;
    /* Both nonnegative contributions are at most 8*255. Each
     * absolute response fits 2040, so 4 pairs need at most 16320.
     * Build shifted windows from consecutive full vectors. Leave
     * the last block to the exact four-byte lookahead loop below. */
    if(k>=0 && k<=4 && m>=0 && m<=6){
#ifdef __clang__
#pragma clang loop unroll(disable)
#endif
        for(;j+4<blocks;j+=4){
            uint8x16_t current=vld1q_u8(p+j*16);
            uint16x8_t subtotal=vdupq_n_u16(0);
#ifdef __clang__
#pragma clang loop unroll(full)
#endif
            for(int lane=0;lane<4;lane++){
                uint8x16_t a=current;
                current=vld1q_u8(p+(j+lane+1)*16);
                uint8x16_t b=vextq_u8(a,current,1),c=vextq_u8(a,current,2);
                uint8x16_t d=vextq_u8(a,current,3),e=vextq_u8(a,current,4);
                uint16x8_t x=vaddl_u8(vget_low_u8(a),vget_low_u8(e));
                uint16x8_t y=vaddl_high_u8(a,e);
                x=vmlal_u8(x,vget_low_u8(c),center);
                y=vmlal_u8(y,vget_high_u8(c),center);
                uint16x8_t l=vmulq_n_u16(vaddl_u8(vget_low_u8(b),vget_low_u8(d)),(uint16_t)k);
                uint16x8_t h=vmulq_n_u16(vaddl_high_u8(b,d),(uint16_t)k);
                uint16x8_t pair=vabaq_u16(vabdq_u16(x,l),y,h);
                subtotal=vaddq_u16(subtotal,pair);
            }
            sum=vpadalq_u16(sum,subtotal);
        }
    }
#ifdef __clang__
#pragma clang loop unroll(disable)
#endif
    for(;j<blocks;j++){
        const uint8_t *s=p+j*16;
        uint8x16_t a=vld1q_u8(s),b=vld1q_u8(s+1),c=vld1q_u8(s+2),d=vld1q_u8(s+3),e=vld1q_u8(s+4);
        uint16x8_t x=vaddl_u8(vget_low_u8(a),vget_low_u8(e));
        uint16x8_t y=vaddl_high_u8(a,e);
        x=vmlal_u8(x,vget_low_u8(c),center);
        y=vmlal_u8(y,vget_high_u8(c),center);
        uint16x8_t l=vmulq_n_u16(vaddl_u8(vget_low_u8(b),vget_low_u8(d)),(uint16_t)k);
        uint16x8_t h=vmulq_n_u16(vaddl_high_u8(b,d),(uint16_t)k);
        sum=vpadalq_u16(sum,vabaq_u16(vabdq_u16(x,l),y,h));
    }
    /* At most 65536 groups of four responses per lane. */
    return vaddlvq_u32(sum);
}
#endif
#endif
