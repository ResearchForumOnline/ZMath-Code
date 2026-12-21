/* C17 / C++17 target primitives. Vectorize 64-byte rows and 64-byte
 * delimiter blocks. Unaligned input is allowed. Apache-2.0. */
#include <stdint.h>
#include <string.h>
#include <stddef.h>
typedef uint8_t byte;
typedef uint64_t u64;
#if defined(__AVX2__)
#include <immintrin.h>
static inline uint32_t inner64(const byte *x,const byte *y){
    __m256i acc=_mm256_setzero_si256();
    for(int k=0;k<64;k+=16) {
        __m256i a=_mm256_cvtepu8_epi16(_mm_loadu_si128((const __m128i*)(x+k)));
        __m256i b=_mm256_cvtepu8_epi16(_mm_loadu_si128((const __m128i*)(y+k)));
        acc=_mm256_add_epi32(acc,_mm256_madd_epi16(a,b));
    }
    __m128i h=_mm_add_epi32(_mm256_castsi256_si128(acc),_mm256_extracti128_si256(acc,1));
    h=_mm_add_epi32(h,_mm_srli_si128(h,8));
    return _mm_cvtsi128_si32(_mm_add_epi32(h,_mm_srli_si128(h,4)));
}
static inline unsigned distance32(const byte *x,const byte *y){
    __m256i d=_mm256_sad_epu8(_mm256_loadu_si256((const __m256i*)x),_mm256_loadu_si256((const __m256i*)y));
    __m128i z=_mm_add_epi64(_mm256_castsi256_si128(d),_mm256_extracti128_si256(d,1));
    return _mm_cvtsi128_si32(_mm_add_epi64(z,_mm_srli_si128(z,8)));
}
static inline u64 match64(const byte *x,byte c){
#if defined(__AVX512BW__)
    return _mm512_cmpeq_epi8_mask(_mm512_loadu_si512((const void*)x),_mm512_set1_epi8((char)c));
#else
    __m256i b=_mm256_set1_epi8((char)c);
    uint32_t lo=_mm256_movemask_epi8(_mm256_cmpeq_epi8(_mm256_loadu_si256((const __m256i*)x),b));
    uint32_t hi=_mm256_movemask_epi8(_mm256_cmpeq_epi8(_mm256_loadu_si256((const __m256i*)(x+32)),b));
    return lo|((u64)hi<<32);
#endif
}
#elif defined(__aarch64__)
#include <arm_neon.h>
static inline uint32_t inner64(const byte *x,const byte *y){
    uint32x4_t acc=vdupq_n_u32(0);
    for(int k=0;k<64;k+=16) {
        uint8x16_t u=vld1q_u8(x+k),v=vld1q_u8(y+k);
#ifdef __ARM_FEATURE_DOTPROD
        acc=vdotq_u32(acc,u,v);
#else
        acc=vpadalq_u16(acc,vmull_u8(vget_low_u8(u),vget_low_u8(v)));
        acc=vpadalq_u16(acc,vmull_high_u8(u,v));
#endif
    }
    return vaddvq_u32(acc);
}
static inline unsigned distance32(const byte *x,const byte *y){
    uint16x8_t a=vpaddlq_u8(vabdq_u8(vld1q_u8(x),vld1q_u8(y)));
    return vaddvq_u16(vpadalq_u8(a,vabdq_u8(vld1q_u8(x+16),vld1q_u8(y+16))));
}
static inline u64 match64(const byte *x,byte c){
    const uint8x16_t weight={1,2,4,8,16,32,64,128,1,2,4,8,16,32,64,128};
    uint8x16_t z[4];
    for(int k=0;k<4;k++)z[k]=vandq_u8(vceqq_u8(vld1q_u8(x+16*k),vdupq_n_u8(c)),weight);
    uint8x16_t w=vpaddq_u8(vpaddq_u8(z[0],z[1]),vpaddq_u8(z[2],z[3]));
    return vget_lane_u64(vreinterpret_u64_u8(vpadd_u8(vget_low_u8(w),vget_high_u8(w))),0);
}
#else
static inline uint32_t inner64(const byte*x,const byte*y){
    unsigned t=0; for(int i=0;i<64;i++) t+=x[i]*y[i]; return t;
}
static inline unsigned distance32(const byte*x,const byte*y){
    unsigned t=0; for(int i=0;i<32;i++) t+=__builtin_abs(x[i]-y[i]); return t;
}
static inline u64 match64(const byte*x,byte c){
    u64 m=0; for(int i=0;i<64;i++)m|=(u64)(x[i]==c)<<i; return m;
}
#endif
static inline u64 prefix_xor(u64 b){
#if defined(__PCLMUL__) && defined(__AVX2__)
    return _mm_cvtsi128_si64(_mm_clmulepi64_si128(_mm_cvtsi64_si128(b),_mm_set1_epi64x(-1),0));
#else
    b^=b<<1;b^=b<<2;b^=b<<4;b^=b<<8;b^=b<<16;return b^(b<<32);
#endif
}
static inline u64 bits64(const byte *x){u64 w;memcpy(&w,x,8);return __builtin_popcountll(w);}
