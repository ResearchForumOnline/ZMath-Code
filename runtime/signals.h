/* Vectorized conversion of nonnegative products into tagged ZBA words.
 * For m = 2^k - 1 and x < m*m, (x >> k) + (x & m) is below 2*m.
 * The unsigned minimum with its wrapped difference selects the residue.
 * Bound gates in loops.go are required. A scalar alternative always exists. */
#if defined(ZM_SIGNAL) && defined(__AVX2__)
#include <immintrin.h>
#define ZM_SIMD8 1
static inline __m256i fold4(__m256i base,__m256i factors,int k,uint32_t m){
    __m256i v=_mm256_mul_epu32(base,factors);
    __m256i mask=_mm256_set1_epi64x(m);
    __m256i u=_mm256_add_epi32(_mm256_and_si256(v,mask),_mm256_srlv_epi64(v,_mm256_set1_epi64x(k)));
    return _mm256_min_epu32(u,_mm256_sub_epi32(u,mask));
}
static inline void signals8(Cell *out,I x,const uint32_t *c,int k,uint32_t m){
    __m256i base=_mm256_set1_epi64x(x);
    __m256i factors=_mm256_loadu_si256((const __m256i*)c);
    __m256i lo=fold4(base,factors,k,m);
    __m256i hi=fold4(base,_mm256_srli_epi64(factors,32),k,m);
    __m256i r=_mm256_blend_epi32(lo,_mm256_slli_epi64(hi,32),0xaa);
    r=_mm256_or_si256(_mm256_and_si256(r,_mm256_set1_epi32(31)),_mm256_set1_epi32(64));
    __m128i h=_mm_packus_epi32(_mm256_castsi256_si128(r),_mm256_extracti128_si256(r,1));
    _mm_storel_epi64((__m128i*)out,_mm_packus_epi16(h,h));
}
#elif defined(ZM_SIGNAL) && defined(__aarch64__) && defined(__ARM_NEON)
#include <arm_neon.h>
#define ZM_SIMD8 1
#define ZM_NEON32 1
/* Low five residue bits for m = 2^31 - 1. A doubled 31-bit factor
 * fits uint32_t. The two products thus have high parts p>>31 and
 * low parts 2*(p&m). Their folded sum u lies in [0,2*m).
 * Subtracting m when u>=m adds 1 modulo 32. (u+1)>>31 tests
 * exactly this condition, even for a multiple of m. Only use the
 * result as a tag payload. The loop keeps the full scalar state. */
static inline uint32x4_t payload31(uint32_t twice_x,const uint32_t *c){
    uint32x4_t w=vld1q_u32(c);
    uint32x4_t a=vreinterpretq_u32_u64(vmull_n_u32(vget_low_u32(w),twice_x));
    uint32x4_t b=vreinterpretq_u32_u64(vmull_high_n_u32(w,twice_x));
    uint32x4_t u=vsraq_n_u32(vuzp2q_u32(a,b),vuzp1q_u32(a,b),1);
    return vsraq_n_u32(u,vaddq_u32(u,vdupq_n_u32(1)),31);
}
static inline void signals16_31(Cell *out,uint32_t x,const uint32_t *c){
    uint32x4_t a=payload31(2u*x,c),b=payload31(2u*x,c+4);
    uint32x4_t d=payload31(2u*x,c+8),e=payload31(2u*x,c+12);
    uint16x8_t ab=vuzp1q_u16(vreinterpretq_u16_u32(a),vreinterpretq_u16_u32(b));
    uint16x8_t de=vuzp1q_u16(vreinterpretq_u16_u32(d),vreinterpretq_u16_u32(e));
    uint8x16_t bytes=vuzp1q_u8(vreinterpretq_u8_u16(ab),vreinterpretq_u8_u16(de));
    vst1q_u8(out,vorrq_u8(vandq_u8(bytes,vdupq_n_u8(31)),vdupq_n_u8(64)));
}
static inline uint32x2_t fold2(uint32_t x,const uint32_t *c,int k,uint32_t m){
    uint64x2_t v=vmull_u32(vdup_n_u32(x),vld1_u32(c));
    uint32x2_t u=vadd_u32(vand_u32(vmovn_u64(v),vdup_n_u32(m)),vmovn_u64(vshlq_u64(v,vdupq_n_s64(-k))));
    return vmin_u32(u,vsub_u32(u,vdup_n_u32(m)));
}
static inline void signals8(Cell *out,I x,const uint32_t *c,int k,uint32_t m){
    uint32x4_t a=vcombine_u32(fold2(x,c,k,m),fold2(x,c+2,k,m));
    uint32x4_t b=vcombine_u32(fold2(x,c+4,k,m),fold2(x,c+6,k,m));
    uint8x8_t r=vmovn_u16(vcombine_u16(vmovn_u32(a),vmovn_u32(b)));
    vst1_u8(out,vorr_u8(vand_u8(r,vdup_n_u8(31)),vdup_n_u8(64)));
}
#endif
