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
