/* Unsigned byte reductions. Apache-2.0. See NOTICE.
 * All spans are verified and charged before pointer arithmetic. */
static inline I zm_parity64(I v) {
    U x = (U)v;
#if defined(ZM_BYTES) && defined(__PCLMUL__)
    return (I)_mm_cvtsi128_si64(_mm_clmulepi64_si128(
        _mm_cvtsi64_si128(v), _mm_set1_epi64x(-1), 0));
#elif defined(ZM_BYTES) && defined(__aarch64__) && defined(__ARM_NEON) && defined(__ARM_FEATURE_AES) && __BYTE_ORDER__==__ORDER_LITTLE_ENDIAN__
    /* In polynomial arithmetic, multiplying by 1+t+...+t^63
     * yields all 64 inclusive prefix parities in the low half. */
    return (I)vgetq_lane_u64(vreinterpretq_u64_p128(vmull_p64((poly64_t)x,(poly64_t)UINT64_MAX)),0);
#else
    x ^= x << 1; x ^= x << 2; x ^= x << 4;
    x ^= x << 8; x ^= x << 16; x ^= x << 32;
    return (I)x;
#endif
}
static inline void zm_byte_bounds(ZM_FUEL V v, I a, I b, I n) {
    if (n < 0 || a < 0 || b < 0 || a > v.n-n || b > v.n-n)
        stop("invalid byte span");
    charge(n);
}
static inline I zm_octet(Cell c) {
    I x = raw(c);
    if ((U)x > 255) stop("byte out of range");
    return x;
}
static ZM_SHORT I zm_dot8_core(V v, I a, I b, I n) {
    I total=0,i=0;
    /* VNNI multiplies unsigned by signed bytes. Subtract 128 from the
     * right operand, then restore 128 times each left byte. */
#if defined(ZM_BYTES) && defined(__AVX512VNNI__) && defined(__AVX512BW__)
    if(n==64){
        __m512i x=_mm512_loadu_si512((const void*)(v.p+a));
        __m512i y=_mm512_loadu_si512((const void*)(v.p+b));
        __m512i ones=_mm512_set1_epi8(1),zero=_mm512_setzero_si512();
        __m512i bias=_mm512_slli_epi32(_mm512_dpbusd_epi32(zero,x,ones),7);
        __m512i signedY=_mm512_xor_si512(y,_mm512_set1_epi8(-128));
        return _mm512_reduce_add_epi32(_mm512_dpbusd_epi32(bias,x,signedY));
    }
#endif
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
static ZM_SHORT I zm_dot8(ZM_FUEL V v,I a,I b,I n){
    zm_byte_bounds(ZM_PASS v,a,b,n);
    return zm_dot8_core(v,a,b,n);
}
/* Only form pointers after checking spans and charging fuel. An empty
 * vector may have a null data pointer. Keep bulky walks outside dispatch
 * so unused reductions need no vector saves or spill area at entry. */
#ifdef ZM_BYTES
#define ZM_WALK ZM_OUTLINE
#else
#define ZM_WALK ZM_SHORT
#endif
/* Never clone short cleanup loops. The wide scan has already
 * consumed all but a bounded remainder on the AVX2 path. */
#if defined(ZM_BYTES) && defined(__clang__) && defined(__AVX2__)
#define ZM_CLEANUP _Pragma("clang loop unroll(disable) interleave(disable) vectorize(disable)")
#else
#define ZM_CLEANUP
#endif
static ZM_WALK I zm_sad8_walk(const Cell *left,const Cell *right,I n){
    I total=0,i=0;
#if defined(ZM_BYTES) && defined(__AVX512BW__)
    __m512i s=_mm512_setzero_si512();
    /* Align the first stream. A masked leading chunk cannot read
     * outside the original span, and all skipped lanes contribute zero. */
    if(n>=256){
        I lead=(I)((0-(uintptr_t)(left))&63);
        if(lead){
            __mmask64 valid=(UINT64_C(1)<<lead)-1;
            s=_mm512_sad_epu8(_mm512_maskz_loadu_epi8(valid,left),
                              _mm512_maskz_loadu_epi8(valid,right));
            i=lead;
        }
#if defined(__AVX512VBMI__) && !defined(_WIN32)
        /* After aligning left, right may straddle consecutive lines.
         * Reuse each aligned line twice. The index selects bytes
         * [offset,offset+64) in the concatenation of two lines. */
        I offset=(I)((uintptr_t)(right+i)&63);
        if(offset>i){
            /* Do not round a load down before the beginning of right. */
            __m512i x=_mm512_load_si512(left+i);
            __m512i y=_mm512_loadu_si512(right+i);
            s=_mm512_add_epi64(s,_mm512_sad_epu8(x,y));
            i+=64;
        }
        const __m512i order=_mm512_set_epi8(
            63,62,61,60,59,58,57,56,55,54,53,52,51,50,49,48,
            47,46,45,44,43,42,41,40,39,38,37,36,35,34,33,32,
            31,30,29,28,27,26,25,24,23,22,21,20,19,18,17,16,
            15,14,13,12,11,10,9,8,7,6,5,4,3,2,1,0);
        const __m512i index=_mm512_add_epi8(_mm512_set1_epi8((char)offset),order);
        /* i<=127, n>=256. Include the entire final lookahead line
         * in the loop bound, even when only one byte is selected. */
        __m512i prev=_mm512_load_si512(right+(i-offset));
        /* Two banks of four. No dword can overflow. Even if all input
         * octets contributed to a single accumulator, the 1 MiB limit
         * gives a maximum of 255 * 1048576. PSADBW zeroes high parts. */
        __m512i sums[8]={0};
#ifdef __clang__
#pragma clang loop unroll(disable)
#endif
        for(;i+576-offset<=n;i+=512){
            for(int j=0;j<8;j++){
                __m512i next=_mm512_load_si512(right+(i-offset)+64+64*j);
                __m512i x=_mm512_load_si512(left+i+64*j);
                __m512i y=_mm512_permutex2var_epi8(prev,index,next);
                sums[j]=_mm512_add_epi32(sums[j],_mm512_sad_epu8(x,y));
                prev=next;
            }
        }
        for(int j=0;j<8;j++)s=_mm512_add_epi64(s,sums[j]);
#else
        __m512i sums[4]={0};
        for(;i+256<=n;i+=256){
            for(int k=0;k<4;k++){
                __m512i x=_mm512_load_si512(left+i+64*k);
                __m512i y=_mm512_loadu_si512(right+i+64*k);
                sums[k]=_mm512_add_epi64(sums[k],_mm512_sad_epu8(x,y));
            }
        }
        s=_mm512_add_epi64(s,_mm512_add_epi64(_mm512_add_epi64(sums[0],sums[1]),
                                               _mm512_add_epi64(sums[2],sums[3])));
#endif
    }
    for(;i+64<=n;i+=64) {
        __m512i x=_mm512_loadu_si512(left+i);
        __m512i y=_mm512_loadu_si512(right+i);
        s=_mm512_add_epi64(s,_mm512_sad_epu8(x,y));
    }
    if(i<n){
        __mmask64 valid=(UINT64_C(1)<<(n-i))-1;
        __m512i x=_mm512_maskz_loadu_epi8(valid,left+i);
        __m512i y=_mm512_maskz_loadu_epi8(valid,right+i);
        s=_mm512_add_epi64(s,_mm512_sad_epu8(x,y));
    }
    return _mm512_reduce_add_epi64(s);
#elif defined(ZM_BYTES) && defined(__AVX2__)
    const __m256i pos=_mm256_setr_epi8(0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,
                                      16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31);
    __m256i lanes[4]={0};
    if(n>=128){
        I lead=(I)((0-(uintptr_t)(left))&31);
        if(lead){
            __m256i keep=_mm256_cmpgt_epi8(_mm256_set1_epi8((char)lead),pos);
            __m256i x=_mm256_loadu_si256((const __m256i*)(left));
            __m256i y=_mm256_loadu_si256((const __m256i*)(right));
            lanes[0]=_mm256_sad_epu8(_mm256_and_si256(keep,x),_mm256_and_si256(keep,y));
            i=lead;
        }
    }
    /* A sum of 1 MiB of absolute byte differences fits in 28 bits.
     * PSADBW zeroes the unused pieces, so dword additions are exact.
     * Consume full 32-byte vectors only. The tail below is shared. */
#ifdef _WIN32
#ifdef __clang__
#pragma clang loop unroll(disable)
#endif
    for(;i+512<=n;i+=512){
#ifdef __clang__
#pragma clang loop unroll(full)
#endif
        for(int j=0;j<16;j++){
            __m256i x=_mm256_loadu_si256((const __m256i*)(left+i+32*j));
            __m256i y=_mm256_loadu_si256((const __m256i*)(right+i+32*j));
            lanes[j%4]=_mm256_add_epi32(lanes[j%4],_mm256_sad_epu8(x,y));
        }
    }
#else
    /* Four disjoint stripes, two consecutive vectors per step. */
    I span=((n-i)/256)*64;
#ifdef __clang__
#pragma clang loop unroll(disable)
#endif
    for(I k=span;k>0;k-=64){
#ifdef __clang__
#pragma clang loop unroll(full)
#endif
        for(int j=0;j<4;j++){
#ifdef __clang__
#pragma clang loop unroll(full)
#endif
            for(int u=0;u<2;u++){
                I p=i+j*span+(k-64)+32*u;
                __m256i x=_mm256_loadu_si256((const __m256i*)(left+p));
                __m256i y=_mm256_loadu_si256((const __m256i*)(right+p));
                int h=(j*2+u)%4;
                lanes[h]=_mm256_add_epi32(lanes[h],_mm256_sad_epu8(x,y));
            }
        }
    }
    i+=4*span;
#endif
    __m256i s=_mm256_add_epi64(_mm256_add_epi64(lanes[0],lanes[1]),
                               _mm256_add_epi64(lanes[2],lanes[3]));
    ZM_CLEANUP
    for(;i+32<=n;i+=32) {
        __m256i x=_mm256_loadu_si256((const __m256i*)(left+i));
        __m256i y=_mm256_loadu_si256((const __m256i*)(right+i));
        s=_mm256_add_epi64(s,_mm256_sad_epu8(x,y));
    }
    if(i<n && n>=32){
        /* Reread the last in-bounds vector, zeroing prior lanes. */
        __m256i keep=_mm256_cmpgt_epi8(pos,_mm256_set1_epi8((char)(31-(n-i))));
        __m256i x=_mm256_loadu_si256((const __m256i*)(left+n-32));
        __m256i y=_mm256_loadu_si256((const __m256i*)(right+n-32));
        s=_mm256_add_epi64(s,_mm256_sad_epu8(_mm256_and_si256(keep,x),_mm256_and_si256(keep,y)));
        i=n;
    }
    __m128i h=_mm_add_epi64(_mm256_castsi256_si128(s),_mm256_extracti128_si256(s,1));
    total=_mm_cvtsi128_si64(_mm_add_epi64(h,_mm_srli_si128(h,8)));
#elif defined(ZM_BYTES) && defined(__aarch64__) && defined(__ARM_NEON)
    uint32x4_t s=vdupq_n_u32(0);
#ifdef __ARM_FEATURE_DOTPROD
    /* Each Boolean threshold mismatch contributes one. The count
     * over a byte pair collapses to UABD. Dot with ones to distribute
     * eight vectors over four independent 32-bit accumulators. */
    uint32x4_t partial[4]={0};
#ifdef __clang__
#pragma clang loop unroll(disable)
#endif
    for(;i+128<=n;i+=128){
#ifdef __clang__
#pragma clang loop unroll(full)
#endif
        for(int j=0;j<8;j++){
            uint8x16_t x=vld1q_u8(left+i+16*j),y=vld1q_u8(right+i+16*j);
            partial[j%4]=vdotq_u32(partial[j%4],vabdq_u8(x,y),vdupq_n_u8(1));
        }
    }
    for(int j=0;j<4;j++)s=vaddq_u32(s,partial[j]);
#endif
    for(;i+16<=n;i+=16) {
        uint8x16_t x=vld1q_u8(left+i), y=vld1q_u8(right+i);
#ifdef __ARM_FEATURE_DOTPROD
        s=vdotq_u32(s,vabdq_u8(x,y),vdupq_n_u8(1));
#else
        s=vpadalq_u16(s,vpaddlq_u8(vabdq_u8(x,y)));
#endif
    }
    total=vaddvq_u32(s);
#endif
    ZM_CLEANUP
    for(;i<n;i++){I d=zm_octet(left[i])-zm_octet(right[i]);total+=d<0?-d:d;}
    return total;
}
static ZM_SHORT I zm_sad8(ZM_FUEL V v, I a, I b, I n) {
    zm_byte_bounds(ZM_PASS v,a,b,n);
    if(!n)return 0;
    return zm_sad8_walk(v.p+a,v.p+b,n);
}
#if defined(ZM_BYTES) && defined(__AVX2__) && !defined(__AVX512VPOPCNTDQ__)
/* Per bit, the low output has odd parity and the high output is the
 * majority. Thus pop(a)+pop(b)+pop(c)=pop(low)+2*pop(high). */
static ZM_SHORT __m256i zm_carry(__m256i *a,__m256i b,__m256i c){
    __m256i x=_mm256_xor_si256(*a,b);
    __m256i carry=_mm256_or_si256(_mm256_and_si256(*a,b),_mm256_and_si256(x,c));
    *a=_mm256_xor_si256(x,c);
    return carry;
}
static ZM_SHORT __m256i zm_count_lanes(__m256i x,__m256i table,__m256i mask){
    /* Both nibble counts are in [0,4]. Their sum is exactly the
     * distance between 4+low and 4-high, so SAD also performs the add. */
    __m256i center=_mm256_set1_epi8(4);
    __m256i lo=_mm256_shuffle_epi8(_mm256_add_epi8(center,table),_mm256_and_si256(x,mask));
    __m256i hi=_mm256_shuffle_epi8(_mm256_sub_epi8(center,table),_mm256_and_si256(_mm256_srli_epi16(x,4),mask));
    return _mm256_sad_epu8(lo,hi);
}
#endif
static ZM_WALK I zm_bits8_walk(const Cell *input,I n){
    I total=0,i=0;
#if defined(ZM_BYTES) && defined(__aarch64__) && defined(__ARM_NEON)
    uint32x4_t sum=vdupq_n_u32(0);
#if defined(__ARM_FEATURE_DOTPROD)
    /* Three popcounts per byte are at most 24. Widen once per
     * group, spreading the unsigned dot products across four lanes. */
    uint32x4_t lanes[4]={0};
#ifdef __clang__
#pragma clang loop unroll(disable)
#endif
    for(;i+192<=n;i+=192){
#ifdef __clang__
#pragma clang loop unroll(full)
#endif
        for(int j=0;j<4;j++){
            uint8x16_t w=vcntq_u8(vld1q_u8(input+i+16*j));
            w=vaddq_u8(w,vcntq_u8(vld1q_u8(input+i+16*j+64)));
            w=vaddq_u8(w,vcntq_u8(vld1q_u8(input+i+16*j+128)));
            lanes[j]=vdotq_u32(lanes[j],w,vdupq_n_u8(1));
        }
    }
    for(int j=0;j<4;j++)sum=vaddq_u32(sum,lanes[j]);
#else
    /* A byte lane sees at most 16*8 bits before widening. */
    for(;i+256<=n;i+=256){
        uint8x16_t a0=vdupq_n_u8(0),a1=a0;
        for(int j=0;j<256;j+=32){
            a0=vaddq_u8(a0,vcntq_u8(vld1q_u8(input+i+j)));
            a1=vaddq_u8(a1,vcntq_u8(vld1q_u8(input+i+j+16)));
        }
        sum=vpadalq_u16(sum,vpaddlq_u8(vaddq_u8(a0,a1)));
    }
#endif
    for (;i+16<=n;i+=16)
        sum=vpadalq_u16(sum,vpaddlq_u8(vcntq_u8(vld1q_u8(input+i))));
    total=vaddvq_u32(sum);
#elif defined(ZM_BYTES) && defined(__AVX512VPOPCNTDQ__)
    __m512i sums[4]={0};
#if defined(__AVX512BW__)
    /* Align long scans without reading either side of the slice. */
    if(n>=512){
        i=(I)((0-(uintptr_t)(input))&63);
        if(i){
            __mmask64 valid=(UINT64_C(1)<<i)-1;
            sums[0]=_mm512_popcnt_epi64(_mm512_maskz_loadu_epi8(valid,input));
        }
    }
#endif
    for(;i+256<=n;i+=256){
        for(int j=0;j<4;j++){
            __m512i w=_mm512_loadu_si512(input+i+64*j);
            sums[j]=_mm512_add_epi64(sums[j],_mm512_popcnt_epi64(w));
        }
    }
    __m512i count=_mm512_add_epi64(_mm512_add_epi64(sums[0],sums[1]),
                                   _mm512_add_epi64(sums[2],sums[3]));
    for(;i+64<=n;i+=64)
        count=_mm512_add_epi64(count,_mm512_popcnt_epi64(_mm512_loadu_si512(input+i)));
#if defined(__AVX512BW__)
    if(i<n){
        __mmask64 valid=(UINT64_C(1)<<(n-i))-1;
        count=_mm512_add_epi64(count,_mm512_popcnt_epi64(_mm512_maskz_loadu_epi8(valid,input+i)));
    }
    return _mm512_reduce_add_epi64(count);
#else
    total=_mm512_reduce_add_epi64(count);
#endif
#elif defined(ZM_BYTES) && defined(__AVX2__)
    const __m256i table=_mm256_setr_epi8(0,1,1,2,1,2,2,3,1,2,2,3,2,3,3,4,
                                         0,1,1,2,1,2,2,3,1,2,2,3,2,3,3,4);
    const __m256i mask=_mm256_set1_epi8(15);
    __m256i sum=_mm256_setzero_si256();
    /* Count the sixteens while retaining four binary carry planes.
     * Consume every byte exactly once and flush all residual planes. */
    if(n>=2048){
        /* Peel at most 31 bytes, keeping their count separate from
         * the weighted binary planes. All vector loads now align. */
        I head=(I)((0-(uintptr_t)(input))&31);
        ZM_CLEANUP
        for(;i<head;i++)total+=zm_popcount(input[i]);
        /* Process the carry tree in explicit pairs. An odd partial
         * block remains in the word loop. This avoids cloning a
         * separate 512-byte prologue before the 1024-byte loop. */
        __m256i one=sum,two=sum,four=sum,eight=sum;
#ifdef __clang__
#pragma clang loop unroll(disable)
#endif
        for(;i+1024<=n;i+=1024){
#ifdef __clang__
#pragma clang loop unroll(full)
#endif
            for(int batch=0;batch<2;batch++){
                __m256i c8[2];
                for(int h=0;h<2;h++){
                    __m256i c4[2];
                    for(int q=0;q<2;q++){
                        const uint8_t *p=input+i+batch*512+h*256+128*q;
                        __m256i x=zm_carry(&one,_mm256_loadu_si256((const __m256i*)p),
                                                _mm256_loadu_si256((const __m256i*)(p+32)));
                        __m256i y=zm_carry(&one,_mm256_loadu_si256((const __m256i*)(p+64)),
                                                _mm256_loadu_si256((const __m256i*)(p+96)));
                        c4[q]=zm_carry(&two,x,y);
                    }
                    c8[h]=zm_carry(&four,c4[0],c4[1]);
                }
                __m256i carry=zm_carry(&eight,c8[0],c8[1]);
                sum=_mm256_add_epi64(sum,zm_count_lanes(carry,table,mask));
            }
        }
        sum=_mm256_add_epi64(_mm256_slli_epi64(sum,4),
                             _mm256_slli_epi64(zm_count_lanes(eight,table,mask),3));
        sum=_mm256_add_epi64(sum,_mm256_slli_epi64(zm_count_lanes(four,table,mask),2));
        sum=_mm256_add_epi64(sum,_mm256_slli_epi64(zm_count_lanes(two,table,mask),1));
        sum=_mm256_add_epi64(sum,zm_count_lanes(one,table,mask));
    }
    /* On targets with scalar popcount, the bounded remainder
     * goes straight to the word loop. Otherwise keep vector counts. */
#ifndef __POPCNT__
    ZM_CLEANUP
    for(;i+32<=n;i+=32){
        __m256i x=_mm256_loadu_si256((const __m256i*)(input+i));
        sum=_mm256_add_epi64(sum,zm_count_lanes(x,table,mask));
    }
#endif
    __m128i h=_mm_add_epi64(_mm256_castsi256_si128(sum),_mm256_extracti128_si256(sum,1));
    total+=_mm_cvtsi128_si64(_mm_add_epi64(h,_mm_srli_si128(h,8)));
#endif
#ifdef ZM_BYTES
    ZM_CLEANUP
    for(;i+8<=n;i+=8){U w;memcpy(&w,input+i,8);total+=zm_popcount((I)w);}
#endif
    ZM_CLEANUP
    for(;i<n;i++)total+=zm_popcount(zm_octet(input[i]));
    return total;
}
static ZM_SHORT I zm_bits8(ZM_FUEL V v, I a, I n) {
    zm_byte_bounds(ZM_PASS v,a,a,n);
    if(!n)return 0;
    return zm_bits8_walk(v.p+a,n);
}
#undef ZM_WALK
#undef ZM_CLEANUP

#ifdef ZM_BYTES
/* When a guarded loop cannot run, retain the input checks and exact
 * operation order. Share one small leaf rather than copying the SIMD
 * expansion at every fallback call site. */
#if defined(__clang__) || defined(__GNUC__)
#define ZM_SLOW __attribute__((noinline,cold))
#else
#define ZM_SLOW
#endif
static ZM_SLOW I zm_checked_dot(ZM_FUEL V v,I a,I b,I n){
    zm_byte_bounds(ZM_PASS v,a,b,n);
    I s=0;
    for(I i=0;i<n;i++)s+=v.p[a+i]*v.p[b+i];
    return s;
}
static ZM_SLOW I zm_checked_mask(ZM_FUEL V v,I a,I b,I n){
    if((U)n>64 || a<0 || a>v.n-n)stop("invalid comparison span");
    charge(n);
    U result=0;
    for(I i=0;i<n;i++)result|=(U)(v.p[a+i]==b)<<i;
    return (I)result;
}
/* Four independent 64-byte dot products with a common left input.
 * Collapse four rows together, retaining all four exact 32-bit results.
 * Called only after all source spans have been checked and charged. */
typedef struct { uint32_t x[4]; } zm_quartet;
static ZM_SHORT zm_quartet zm_four(V v,I a,I b) {
    zm_quartet result;
#if defined(__AVX2__)
    __m256i rows[4];
#if defined(__AVX512VNNI__) && defined(__AVX512BW__)
    __m512i x=_mm512_loadu_si512((const void*)(v.p+a));
    __m512i bias=_mm512_slli_epi32(_mm512_dpbusd_epi32(
        _mm512_setzero_si512(),x,_mm512_set1_epi8(1)),7);
    for(int j=0;j<4;j++){
        __m512i y=_mm512_loadu_si512((const void*)(v.p+b+j*64));
        __m512i s=_mm512_dpbusd_epi32(bias,x,_mm512_xor_si512(y,_mm512_set1_epi8(-128)));
        rows[j]=_mm256_add_epi32(_mm512_castsi512_si256(s),_mm512_extracti64x4_epi64(s,1));
    }
#else
    for(int j=0;j<4;j++){
        __m256i s=_mm256_setzero_si256();
        for(int k=0;k<64;k+=16){
            __m256i x=_mm256_cvtepu8_epi16(_mm_loadu_si128((const __m128i*)(v.p+a+k)));
            __m256i y=_mm256_cvtepu8_epi16(_mm_loadu_si128((const __m128i*)(v.p+b+64*j+k)));
            s=_mm256_add_epi32(s,_mm256_madd_epi16(x,y));
        }
        rows[j]=s;
    }
#endif
    __m256i u=_mm256_hadd_epi32(rows[0],rows[1]);
    __m256i w=_mm256_hadd_epi32(rows[2],rows[3]);
    __m256i s=_mm256_hadd_epi32(u,w);
    _mm_storeu_si128((__m128i*)result.x,_mm_add_epi32(
        _mm256_castsi256_si128(s),_mm256_extracti128_si256(s,1)));
#elif defined(__aarch64__) && defined(__ARM_FEATURE_DOTPROD)
    uint32x4_t rows[4];
    for(int j=0;j<4;j++){
        uint32x4_t s=vdupq_n_u32(0);
        for(int k=0;k<64;k+=16)
            s=vdotq_u32(s,vld1q_u8(v.p+a+k),vld1q_u8(v.p+b+j*64+k));
        rows[j]=s;
    }
    vst1q_u32(result.x,vpaddq_u32(vpaddq_u32(rows[0],rows[1]),vpaddq_u32(rows[2],rows[3])));
#else
    for(int j=0;j<4;j++)result.x[j]=(uint32_t)zm_dot8_core(v,a,b+j*64,64);
#endif
    return result;
}
#endif
