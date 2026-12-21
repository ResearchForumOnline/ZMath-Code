/* Unsigned byte reductions. Apache-2.0. See NOTICE.
 * All spans are verified and charged before pointer arithmetic. */
static inline I zm_parity64(I v) {
    U x = (U)v;
#if defined(ZM_BYTES) && defined(__PCLMUL__)
    return (I)_mm_cvtsi128_si64(_mm_clmulepi64_si128(
        _mm_cvtsi64_si128(v), _mm_set1_epi64x(-1), 0));
#else
    x ^= x << 1; x ^= x << 2; x ^= x << 4;
    x ^= x << 8; x ^= x << 16; x ^= x << 32;
    return (I)x;
#endif
}
static inline void zm_byte_bounds(V v, I a, I b, I n) {
    if (n < 0 || a < 0 || b < 0 || a > v.n-n || b > v.n-n)
        stop("invalid byte span");
    charge(n);
}
static inline I zm_octet(Cell c) {
    I x = raw(c);
    if ((U)x > 255) stop("byte out of range");
    return x;
}
static ZM_SHORT I zm_dot8(V v, I a, I b, I n) {
    zm_byte_bounds(v,a,b,n);
    I total=0,i=0;
    /* Accumulate at most 4096 products between widenings. */
#if defined(ZM_BYTES) && defined(__AVX2__)
    if(n<=4096){
        __m256i s=_mm256_setzero_si256();
        #ifdef __clang__
        #pragma clang loop unroll(enable)
        #endif
        for (;i+16<=n;i+=16) {
            __m256i x=_mm256_cvtepu8_epi16(_mm_loadu_si128((const __m128i*)(v.p+a+i)));
            __m256i y=_mm256_cvtepu8_epi16(_mm_loadu_si128((const __m128i*)(v.p+b+i)));
            s=_mm256_add_epi32(s,_mm256_madd_epi16(x,y));
        }
        __m128i h=_mm_add_epi32(_mm256_extracti128_si256(s,1),_mm256_castsi256_si128(s));
        h=_mm_add_epi32(h,_mm_srli_si128(h,8));
        total+=_mm_cvtsi128_si32(_mm_add_epi32(h,_mm_srli_si128(h,4)));
    }else
    while (i+16<=n) {
        I k=i+4096<n?i+4096:n;
        __m256i s=_mm256_setzero_si256();
        for (;i+16<=k;i+=16) {
            __m256i x=_mm256_cvtepu8_epi16(_mm_loadu_si128((const __m128i*)(v.p+a+i)));
            __m256i y=_mm256_cvtepu8_epi16(_mm_loadu_si128((const __m128i*)(v.p+b+i)));
            s=_mm256_add_epi32(s,_mm256_madd_epi16(x,y));
        }
        __m128i h=_mm_add_epi32(_mm256_extracti128_si256(s,1),_mm256_castsi256_si128(s));
        h=_mm_add_epi32(h,_mm_srli_si128(h,8));
        total+=_mm_cvtsi128_si32(_mm_add_epi32(h,_mm_srli_si128(h,4)));
    }
#elif defined(ZM_BYTES) && defined(__aarch64__) && defined(__ARM_NEON)
    if(n<=4096){
        uint32x4_t s=vdupq_n_u32(0);
        #ifdef __clang__
        #pragma clang loop unroll(enable)
        #endif
        for (;i+16<=n;i+=16) {
            uint8x16_t x=vld1q_u8(v.p+a+i), y=vld1q_u8(v.p+b+i);
#ifdef __ARM_FEATURE_DOTPROD
            s=vdotq_u32(s,x,y);
#else
            s=vpadalq_u16(s,vmull_u8(vget_low_u8(x),vget_low_u8(y)));
            s=vpadalq_u16(s,vmull_high_u8(x,y));
#endif
        }
        total+=vaddvq_u32(s);
    }else
    while (i+16<=n) {
        I k=i+4096<n?i+4096:n;
        uint32x4_t s=vdupq_n_u32(0);
        for (;i+16<=k;i+=16) {
            uint8x16_t x=vld1q_u8(v.p+a+i), y=vld1q_u8(v.p+b+i);
#ifdef __ARM_FEATURE_DOTPROD
            s=vdotq_u32(s,x,y);
#else
            s=vpadalq_u16(s,vmull_u8(vget_low_u8(x),vget_low_u8(y)));
            s=vpadalq_u16(s,vmull_high_u8(x,y));
#endif
        }
        total+=vaddvq_u32(s);
    }
#endif
    for(;i<n;i++) total+=zm_octet(v.p[a+i])*zm_octet(v.p[b+i]);
    return total;
}
static ZM_SHORT I zm_sad8(V v, I a, I b, I n) {
    zm_byte_bounds(v,a,b,n);
    I total=0,i=0;
#if defined(ZM_BYTES) && defined(__AVX2__)
    __m256i s=_mm256_setzero_si256();
    for(;i+32<=n;i+=32) {
        __m256i x=_mm256_loadu_si256((const __m256i*)(v.p+a+i));
        __m256i y=_mm256_loadu_si256((const __m256i*)(v.p+b+i));
        s=_mm256_add_epi64(s,_mm256_sad_epu8(x,y));
    }
    __m128i h=_mm_add_epi64(_mm256_castsi256_si128(s),_mm256_extracti128_si256(s,1));
    total=_mm_cvtsi128_si64(_mm_add_epi64(h,_mm_srli_si128(h,8)));
#elif defined(ZM_BYTES) && defined(__aarch64__) && defined(__ARM_NEON)
    uint32x4_t s=vdupq_n_u32(0);
    for(;i+16<=n;i+=16) {
        uint8x16_t x=vld1q_u8(v.p+a+i), y=vld1q_u8(v.p+b+i);
        s=vpadalq_u16(s,vpaddlq_u8(vabdq_u8(x,y)));
    }
    total=vaddvq_u32(s);
#endif
    for(;i<n;i++){I d=zm_octet(v.p[a+i])-zm_octet(v.p[b+i]);total+=d<0?-d:d;}
    return total;
}
static ZM_SHORT I zm_bits8(V v, I a, I n) {
    zm_byte_bounds(v,a,a,n);
    I total=0,i=0;
#if defined(ZM_BYTES) && defined(__aarch64__) && defined(__ARM_NEON)
    uint32x4_t sum=vdupq_n_u32(0);
    for (;i+16<=n;i+=16)
        sum=vpadalq_u16(sum,vpaddlq_u8(vcntq_u8(vld1q_u8(v.p+a+i))));
    total=vaddvq_u32(sum);
#elif defined(ZM_BYTES) && defined(__AVX2__) && !defined(__AVX512VPOPCNTDQ__)
    const __m256i table=_mm256_setr_epi8(0,1,1,2,1,2,2,3,1,2,2,3,2,3,3,4,
                                         0,1,1,2,1,2,2,3,1,2,2,3,2,3,3,4);
    const __m256i mask=_mm256_set1_epi8(15);
    __m256i sum=_mm256_setzero_si256();
    for(;i+32<=n;i+=32){
        __m256i x=_mm256_loadu_si256((const __m256i*)(v.p+a+i));
        __m256i lo=_mm256_shuffle_epi8(table,_mm256_and_si256(x,mask));
        __m256i hi=_mm256_shuffle_epi8(table,_mm256_and_si256(_mm256_srli_epi16(x,4),mask));
        sum=_mm256_add_epi64(sum,_mm256_sad_epu8(_mm256_add_epi8(lo,hi),_mm256_setzero_si256()));
    }
    __m128i h=_mm_add_epi64(_mm256_castsi256_si128(sum),_mm256_extracti128_si256(sum,1));
    total=_mm_cvtsi128_si64(_mm_add_epi64(h,_mm_srli_si128(h,8)));
#endif
#ifdef ZM_BYTES
    for(;i+8<=n;i+=8){U w;memcpy(&w,v.p+a+i,8);total+=zm_popcount((I)w);}
#endif
    for(;i<n;i++)total+=zm_popcount(zm_octet(v.p[a+i]));
    return total;
}
