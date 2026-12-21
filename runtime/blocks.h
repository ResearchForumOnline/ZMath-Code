/* Bounded comparison masks for byte slices and integer vectors. Apache-2.0. */
static inline int zm_span(V v,U first,U delta){
    return first<(U)v.n && delta<(U)v.n-first;
}
static inline I zm_popcount(I x){
#if defined(__GNUC__) || defined(__clang__)
    return __builtin_popcountll((U)x);
#else
    U v=(U)x; I n=0; for(;v;v&=v-1)n++; return n;
#endif
}
static inline I zm_ctz(I x){
    if(!x)return 64;
#if defined(__GNUC__) || defined(__clang__)
    return __builtin_ctzll((U)x);
#else
    U v=(U)x; I n=0; while(!(v&1)){v>>=1;n++;} return n;
#endif
}
#if defined(ZM_BYTES) && defined(__SSE2__)
#include <immintrin.h>
#elif defined(ZM_BYTES) && defined(__aarch64__) && defined(__ARM_NEON)
#include <arm_neon.h>
static inline U zm_mask16(uint8x16_t cmp){
    /* Each nonzero byte contributes its positional bit to one eight-byte group. */
    const uint8x16_t weights={1,2,4,8,16,32,64,128,1,2,4,8,16,32,64,128};
    uint8x16_t v=vandq_u8(cmp,weights);
    return vaddv_u8(vget_low_u8(v))|((U)vaddv_u8(vget_high_u8(v))<<8);
}
#endif

static inline I zm_compare(V v,I a,I b,I n,int diff){
    if((U)n>64 || a<0 || a>v.n-n || (diff&&(b<0||b>v.n-n))) stop("invalid comparison span");
    charge(n);
    U out=0;
    I i=0;
#ifdef ZM_BYTES
    if(!diff && (U)b>255)return 0;
#if defined(__AVX2__)
    for(;i+32<=n;i+=32){
        __m256i x=_mm256_loadu_si256((const __m256i *)(v.p+a+i));
        __m256i y=diff?_mm256_loadu_si256((const __m256i *)(v.p+b+i)):_mm256_set1_epi8((char)b);
        out|=(U)(uint32_t)_mm256_movemask_epi8(_mm256_cmpeq_epi8(x,y))<<i;
    }
#elif defined(__SSE2__)
    for(;i+16<=n;i+=16){
        __m128i x=_mm_loadu_si128((const __m128i *)(v.p+a+i));
        __m128i y=diff?_mm_loadu_si128((const __m128i *)(v.p+b+i)):_mm_set1_epi8((char)b);
        out|=(U)_mm_movemask_epi8(_mm_cmpeq_epi8(x,y))<<i;
    }
#elif defined(__aarch64__) && defined(__ARM_NEON)
    for(;i+16<=n;i+=16){
        uint8x16_t x=vld1q_u8(v.p+a+i);
        uint8x16_t y=diff?vld1q_u8(v.p+b+i):vdupq_n_u8((uint8_t)b);
        out|=zm_mask16(vceqq_u8(x,y))<<i;
    }
#endif
#endif
    for(;i<n;i++)out|=(U)(raw(v.p[a+i])==(diff?raw(v.p[b+i]):b))<<i;
    return (I)(diff ? out^(n==64?UINT64_MAX:((U)1<<n)-1) : out);
}
static inline I zm_eqmask(V v,I a,I value,I n){return zm_compare(v,a,value,n,0);}
static inline I zm_diffmask(V v,I a,I b,I n){return zm_compare(v,a,b,n,1);}
