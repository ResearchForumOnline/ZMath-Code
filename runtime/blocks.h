/* Bounded comparison masks for byte slices and integer vectors. Apache-2.0. */
#if defined(__GNUC__) || defined(__clang__)
#define ZM_SHORT inline __attribute__((always_inline))
#define ZM_OUTLINE __attribute__((noinline))
#else
#define ZM_SHORT inline
#define ZM_OUTLINE
#endif
/* On large-register targets separate the stack frames of loops.
 * Leave smaller targets to the C inliner. */
#if defined(__AVX512BW__) || defined(__aarch64__)
#define ZM_LOOP_FN ZM_OUTLINE
#else
#define ZM_LOOP_FN
#endif
static inline int zm_span(V v,U first,U delta){
    return first<(U)v.n && delta<(U)v.n-first;
}
static inline I zm_u16le(V v,I i){
    if(i<0 || i>=v.n-1)stop("invalid byte pair");
    I a=raw(v.p[i]),b=raw(v.p[i+1]);
    if(((U)a|(U)b)>255)stop("byte out of range");
    return a+256*b;
}
static inline I zm_u64le(V v,I i){
    if(i<0 || i>v.n-8)stop("invalid byte span");
    U word=0;
#if defined(ZM_BYTES) && defined(__BYTE_ORDER__) && __BYTE_ORDER__==__ORDER_LITTLE_ENDIAN__
    memcpy(&word,v.p+i,8);
#else
    for(int j=0;j<8;j++){
        U b=(U)raw(v.p[i+j]);
        if(b>255)stop("byte out of range");
        word|=b<<(8*j);
    }
#endif
    return (I)word;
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
#if __BYTE_ORDER__==__ORDER_LITTLE_ENDIAN__
#if defined(__APPLE__) && defined(__ARM_FEATURE_DOTPROD)
/* A matching comparison byte is signed -1. Each signed dot therefore
 * sets up to four bits, including bit 7 via (-1)*(-128). Pairwise sums
 * are at most 255 before the narrowing steps. */
#define ZM_DOT_MASK 1
static ZM_SHORT U zm_mask_pack(const uint8x16_t *hits){
    const int8x16_t weights={-1,-2,-4,-8,-16,-32,-64,-128,
                            -1,-2,-4,-8,-16,-32,-64,-128};
    int32x4_t z[4];
    for(int j=0;j<4;j++)
        z[j]=vdotq_s32(vdupq_n_s32(0),vreinterpretq_s8_u8(hits[j]),weights);
    int16x8_t pair=vmovn_high_s32(vmovn_s32(vpaddq_s32(z[0],z[1])),
                                  vpaddq_s32(z[2],z[3]));
    return vget_lane_u64(vreinterpret_u64_s8(vmovn_s16(pair)),0);
}
#else
static ZM_SHORT U zm_mask_pack(const uint8x16_t *hits){
    const uint8x16_t weights={1,2,4,8,16,32,64,128,1,2,4,8,16,32,64,128};
    uint8x16_t parts[4];
    for(int k=0;k<4;k++)parts[k]=vandq_u8(weights,hits[k]);
    uint8x16_t left=vpaddq_u8(parts[0],parts[1]);
    uint8x16_t right=vpaddq_u8(parts[2],parts[3]);
    uint8x16_t pairs=vpaddq_u8(left,right);
    return vget_lane_u64(vreinterpret_u64_u8(vpadd_u8(vget_low_u8(pairs),vget_high_u8(pairs))),0);
}
#endif
/* Four independent comparisons give one 64-bit mask. */
static inline U zm_mask64(const uint8_t *a,const uint8_t *b,int diff,uint8_t value){
    uint8x16_t parts[4];
    for(int k=0;k<4;k++){
        uint8x16_t other=diff?vld1q_u8(b+16*k):vdupq_n_u8(value);
        parts[k]=vceqq_u8(vld1q_u8(a+16*k),other);
    }
    return zm_mask_pack(parts);
}
#endif
#endif

/* Call only following a checked, charged span. */
static ZM_SHORT I zm_compare_span(V v,I a,I b,I n,int diff){
    U out=0;
    I i=0;
#ifdef ZM_BYTES
    if(!diff && (U)b>255)return 0;
#if defined(__AVX512BW__)
    if(n==64){
        __m512i x=_mm512_loadu_si512((const void*)(v.p+a));
        __m512i y=diff?_mm512_loadu_si512((const void*)(v.p+b)):_mm512_set1_epi8((char)b);
        U match=(U)_mm512_cmpeq_epi8_mask(x,y);
        return (I)(diff?~match:match);
    }
#elif defined(__aarch64__) && defined(__ARM_NEON) && __BYTE_ORDER__==__ORDER_LITTLE_ENDIAN__
    if(n==64){
        U match=zm_mask64(v.p+a,diff?v.p+b:v.p,diff,(uint8_t)b);
        return (I)(diff?~match:match);
    }
#endif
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
#ifdef ZM_BYTES
/* Two equalities on the same checked span need just one extraction. */
static ZM_SHORT I zm_either(const uint8_t *p,uint8_t a,uint8_t b){
#if defined(__AVX2__)
    /* Distinct low nibbles give two slots in a 16-entry ASCII table.
     * A high-bit byte shuffles to zero, which can never match itself.
     * Fill empty slots with 255 so an input NUL never matches by accident. */
    if(a<128 && b<128 && ((a^b)&15)){
        uint8_t table[16];memset(table,255,sizeof table);
        table[a&15]=a;table[b&15]=b;
        __m128i t=_mm_loadu_si128((const __m128i*)table);
#if defined(__AVX512BW__)
        __m512i x=_mm512_loadu_si512(p);
        __m512i y=_mm512_shuffle_epi8(_mm512_broadcast_i32x4(t),x);
        return (I)_mm512_cmpeq_epi8_mask(x,y);
#else
        U bits=0;
        for(int j=0;j<64;j+=32){
            __m256i x=_mm256_loadu_si256((const __m256i*)(p+j));
            __m256i y=_mm256_shuffle_epi8(_mm256_broadcastsi128_si256(t),x);
            bits|=(U)(uint32_t)_mm256_movemask_epi8(_mm256_cmpeq_epi8(x,y))<<j;
        }
        return (I)bits;
#endif
    }
#endif
#if defined(__AVX512BW__)
    __m512i x=_mm512_loadu_si512(p);
    return (I)(_mm512_cmpeq_epi8_mask(x,_mm512_set1_epi8((char)a)) |
              _mm512_cmpeq_epi8_mask(x,_mm512_set1_epi8((char)b)));
#elif defined(__AVX2__)
    U answer=0;
    for(int j=0;j<64;j+=32){
        __m256i x=_mm256_loadu_si256((const __m256i*)(p+j));
        __m256i mask=_mm256_or_si256(_mm256_cmpeq_epi8(x,_mm256_set1_epi8((char)a)),
                                      _mm256_cmpeq_epi8(x,_mm256_set1_epi8((char)b)));
        answer|=(U)(uint32_t)_mm256_movemask_epi8(mask)<<j;
    }
    return (I)answer;
#elif defined(__aarch64__) && defined(__ARM_NEON) && __BYTE_ORDER__==__ORDER_LITTLE_ENDIAN__
    uint8x16_t m[4];
    for(int j=0;j<4;j++){
        uint8x16_t x=vld1q_u8(p+16*j);
        /* Two literals with equal parity are exactly the endpoints at
         * distance |a-b|/2 from their integral midpoint. Use unsigned
         * distance so high bytes and values near zero cannot wrap. */
        uint8x16_t hit;
        if(!((a^b)&1)){
            uint8_t mid=(uint8_t)(((unsigned)a+b)/2);
            uint8_t radius=(uint8_t)(a>mid?a-mid:mid-a);
            hit=vceqq_u8(vabdq_u8(x,vdupq_n_u8(mid)),vdupq_n_u8(radius));
        }else{
            hit=vorrq_u8(vceqq_u8(x,vdupq_n_u8(a)),vceqq_u8(x,vdupq_n_u8(b)));
        }
        m[j]=hit;
    }
    return (I)zm_mask_pack(m);
#else
    U answer=0;
    for(int j=0;j<64;j++)answer|=(U)(p[j]==a || p[j]==b)<<j;
    return (I)answer;
#endif
}
#endif
static ZM_SHORT I zm_compare(ZM_FUEL V v,I a,I b,I n,int diff){
    if((U)n>64 || a<0 || a>v.n-n || (diff&&(b<0||b>v.n-n))) stop("invalid comparison span");
    charge(n);
    return zm_compare_span(v,a,b,n,diff);
}
static ZM_SHORT I zm_eqmask(ZM_FUEL V v,I a,I value,I n){return zm_compare(ZM_PASS v,a,value,n,0);}
static ZM_SHORT I zm_diffmask(ZM_FUEL V v,I a,I b,I n){return zm_compare(ZM_PASS v,a,b,n,1);}

/* Decode two 1-3 digit fields, each terminated by the chosen separator.
 * Invalid layouts select a high byte containing -48. Padding selects zero.
 * The table contains only digit positions, never any parsed numbers. */
static inline I zm_decimal_pair(I value,I sep){
    if((U)sep>255 || (sep>=48 && sep<=57))return -1;
#if defined(ZM_PAIR_TABLE) && defined(__SSSE3__)
    __m128i input=_mm_cvtsi64_si128(value);
    unsigned char key=(unsigned char)_mm_movemask_epi8(_mm_cmpeq_epi8(input,_mm_set1_epi8((char)sep)));
    __m128i lanes=_mm_loadl_epi64((const __m128i*)zm_order[key]);
    __m128i d=_mm_shuffle_epi8(_mm_sub_epi8(input,_mm_set1_epi8(48)),lanes);
    if(__builtin_expect(_mm_cvtsi128_si64(_mm_subs_epu8(d,_mm_set1_epi8(9)))!=0,0))return -1;
    __m128i sums=_mm_maddubs_epi16(d,_mm_set1_epi32(0x00010a64));
    return (I)(uint32_t)_mm_cvtsi128_si32(_mm_hadd_epi16(sums,sums));
#elif defined(ZM_PAIR_TABLE) && defined(__aarch64__) && defined(__ARM_NEON) && defined(__BYTE_ORDER__) && __BYTE_ORDER__==__ORDER_LITTLE_ENDIAN__
    uint8x8_t input=vreinterpret_u8_u64(vcreate_u64((U)value));
    const uint8x8_t flags={1,2,4,8,16,32,64,128},weights={100,10,1,0,100,10,1,0};
    unsigned key=vaddv_u8(vand_u8(flags,vceq_u8(input,vdup_n_u8((uint8_t)sep))));
    uint8x16_t digits=vcombine_u8(vsub_u8(input,vdup_n_u8(48)),vdup_n_u8(208));
    uint8x8_t d=vqtbl1_u8(digits,vld1_u8(zm_order[key]));
    if(__builtin_expect(vmaxv_u8(d)>9,0))return -1;
    uint16x4_t sums=vpadd_u16(vget_low_u16(vmull_u8(d,weights)),vget_high_u16(vmull_u8(d,weights)));
    return (I)vget_lane_u32(vreinterpret_u32_u16(vpadd_u16(sums,sums)),0);
#else
    U w=(U)value;
    I result=0;
    for(int j=0;j<2;j++){
        I field=0;
        for(int count=0;;count++){
            I b=w&255;w>>=8;
            if(b==sep && count>0)break;
            if(count>=3||b<48||b>57)return -1;
            field=field*10+b-48;
        }
        result|=field<<(16*j);
    }
    return result;
#endif
}

/* Clang vector expressions are an optional path for proven integer ranges. */
#if defined(ZM_BYTES) && defined(__clang__) && __clang_major__ >= 16 && \
    (__BYTE_ORDER__==__ORDER_LITTLE_ENDIAN__) && (defined(__AVX2__) || defined(__ARM_NEON) || defined(__SSE2__))
#define ZM_VECTOR 1
#ifdef __AVX2__
#define ZM_N 8
#else
#define ZM_N 4
#endif
#if defined(__AVX512BW__)
#define ZM_S 32
#else
#define ZM_S (2*ZM_N)
#endif
typedef uint8_t zm_octets __attribute__((ext_vector_type(ZM_S)));
typedef int16_t zm_short __attribute__((ext_vector_type(ZM_S)));
typedef int32_t zm_sum __attribute__((ext_vector_type(ZM_S)));
typedef uint16_t zm_halves __attribute__((ext_vector_type(ZM_N)));
typedef int32_t zm_int __attribute__((ext_vector_type(ZM_N)));
static inline zm_short zm_octet_lanes(const uint8_t *ptr){
    zm_octets x; memcpy(&x,ptr,sizeof x);return __builtin_convertvector(x,zm_short);
}
static inline zm_int zm_word_lanes(const uint8_t *ptr){
    zm_halves x; memcpy(&x,ptr,sizeof x);return __builtin_convertvector(x,zm_int);
}
static inline zm_int zm_prefix(zm_int x){
    zm_int z={0};
#if ZM_N==8
    x+=__builtin_shufflevector(z,x,0,8,9,10,11,12,13,14);
    x+=__builtin_shufflevector(z,x,0,0,8,9,10,11,12,13);
    x+=__builtin_shufflevector(z,x,0,0,0,0,8,9,10,11);
#else
    x+=__builtin_shufflevector(z,x,0,4,5,6);
    x+=__builtin_shufflevector(z,x,0,0,4,5);
#endif
    return x;
}
#endif
