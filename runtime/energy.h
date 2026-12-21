/* Sum of squares over a grid of 64-byte dot products. Apache-2.0.
 * All spans and the complete operation budget are checked by rowEnergy.
 * Each dot is <= 4,161,600. The squared sum uses modular 64-bit addition. */
#ifdef ZM_BYTES
#if defined(__AVX512VNNI__) && defined(__AVX512BW__)
/* Eight columns, each split into eight groups of eight bytes. Transpose
 * the groups once, then share them across every row. */
static inline U zm_energy8(const uint8_t *x,const uint8_t *y,I rows){
    __m512i p[8],q[8],b[8];
    for(int j=0;j<8;j+=2){
        __m512i a=_mm512_loadu_si512(y+64*j);
        __m512i c=_mm512_loadu_si512(y+64*j+64);
        p[j]=_mm512_unpacklo_epi64(a,c);
        p[j+1]=_mm512_unpackhi_epi64(a,c);
    }
    for(int j=0;j<8;j+=4){
        for(int k=0;k<2;k++){
            q[j+k]=_mm512_shuffle_i64x2(p[j+k],p[j+k+2],0x88);
            q[j+k+2]=_mm512_shuffle_i64x2(p[j+k],p[j+k+2],0xdd);
        }
    }
    for(int k=0;k<4;k++){
        b[k]=_mm512_shuffle_i64x2(q[k],q[k+4],0x88);
        b[k+4]=_mm512_shuffle_i64x2(q[k],q[k+4],0xdd);
    }
    /* Subtract 128 per left byte to fit the signed multiplier.
     * Add back 128 times each right-column sum exactly once. */
    /* Four independent partials avoid an eight-dot-product dependency
     * before any output row can begin. */
    __m512i partial[4]={0},total=_mm512_setzero_si512();
    for(int k=0;k<8;k++)
        partial[k%4]=_mm512_dpbusd_epi32(partial[k%4],b[k],_mm512_set1_epi8(1));
    __m512i bias=_mm512_slli_epi32(_mm512_add_epi32(
        _mm512_add_epi32(partial[0],partial[1]),_mm512_add_epi32(partial[2],partial[3])),7);
    for(I i=0;i<rows;i++){
        __m512i even=bias,odd=_mm512_setzero_si512();
        for(int k=0;k<8;k+=2){
            U a,c;
            memcpy(&a,x+64*i+8*k,8);
            memcpy(&c,x+64*i+8*k+8,8);
            __m512i flip=_mm512_set1_epi8(-128);
            even=_mm512_dpbusd_epi32(even,b[k],_mm512_xor_si512(_mm512_set1_epi64((I)a),flip));
            odd=_mm512_dpbusd_epi32(odd,b[k+1],_mm512_xor_si512(_mm512_set1_epi64((I)c),flip));
        }
        __m512i t=_mm512_add_epi32(even,odd);
        t=_mm512_add_epi32(t,_mm512_srli_epi64(t,32));
        total=_mm512_add_epi64(total,_mm512_mul_epu32(t,t));
    }
    return (U)_mm512_reduce_add_epi64(total);
}
#endif

#if defined(__AVX2__) && !defined(__AVX512VNNI__)
static inline U zm_paired8(const uint8_t *x,const uint8_t *y) {
    /* Transpose two independent eight-by-eight panels together in the
     * two 128-bit lanes. The three interleaves reverse the three bits
     * of the pair index. Widen the panels into adjacent column pairs. */
    uint16_t left[512];
    for(int i=0;i<512;i++)left[i]=x[i];
    __m256i cols[32];
    for(int k=0;k<2;k++){
        __m256i p[8],q[8],b[8];
        for(int j=0;j<8;j+=2){
            __m256i a=_mm256_loadu_si256((const __m256i*)(y+64*j+k*32));
            __m256i c=_mm256_loadu_si256((const __m256i*)(y+64*j+k*32+64));
            p[j]=_mm256_unpacklo_epi16(a,c);
            p[j+1]=_mm256_unpackhi_epi16(a,c);
        }
        for(int j=0;j<8;j+=4)for(int l=0;l<2;l++){
            q[j+l]=_mm256_unpacklo_epi32(p[j+l],p[j+l+2]);
            q[j+l+2]=_mm256_unpackhi_epi32(p[j+l],p[j+l+2]);
        }
        for(int l=0;l<4;l++){
            b[l]=_mm256_unpacklo_epi64(q[l],q[l+4]);
            b[l+4]=_mm256_unpackhi_epi64(q[l],q[l+4]);
        }
        for(int l=0;l<8;l++){
            __m256i f=b[(l>>2)|(l&2)|((l&1)<<2)];
            cols[k*16+l]=_mm256_cvtepu8_epi16(_mm256_castsi256_si128(f));
            cols[k*16+l+8]=_mm256_cvtepu8_epi16(_mm256_extracti128_si256(f,1));
        }
    }
    __m256i sum[8]={0};
#ifdef __clang__
#pragma clang loop unroll_count(2)
#endif
    for(int k=0;k<32;k++){
        for(int r=0;r<8;r++){
            uint32_t pair;
            memcpy(&pair,left+64*r+2*k,4);
            __m256i a=_mm256_set1_epi32((int)pair);
            sum[r]=_mm256_add_epi32(sum[r],_mm256_madd_epi16(a,cols[k]));
        }
    }
    __m256i total=_mm256_setzero_si256();
    for(int r=0;r<8;r++){
        __m256i hi=_mm256_srli_epi64(sum[r],32);
        total=_mm256_add_epi64(total,_mm256_mul_epu32(sum[r],sum[r]));
        total=_mm256_add_epi64(total,_mm256_mul_epu32(hi,hi));
    }
    U parts[4];memcpy(parts,&total,sizeof parts);
    return parts[0]+parts[1]+parts[2]+parts[3];
}
#endif
#if defined(__aarch64__) && defined(__ARM_FEATURE_MATMUL_INT8) && defined(__ARM_NEON) && __BYTE_ORDER__==__ORDER_LITTLE_ENDIAN__
#define ZM_I8MM 1
/* Each pair of 16-byte rows supplies two 8-byte dot-product groups.
 * Zip the lower and upper halves separately to reuse each row load.
 * The four-by-four accumulator bank covers all 64 output cells. */
static ZM_SHORT U zm_i8mm_grid(const uint8_t *x,const uint8_t *y){
    /* Four row pairs can finish independently. Explicit pairwise
     * reductions avoid a single chain of 32 widening additions. */
    uint64x2_t squares[4]={0};
    {
        uint32x4_t acc[4][4]={0};
#ifdef __clang__
#pragma clang loop unroll(disable)
#endif
        for(int k=0;k<64;k+=16){
            uint64x2_t al[4],ah[4];
#ifdef __clang__
#pragma clang loop unroll(full)
#endif
            for(int i=0;i<4;i++){
                uint64x2_t a=vreinterpretq_u64_u8(vld1q_u8(x+128*i+k));
                uint64x2_t b=vreinterpretq_u64_u8(vld1q_u8(x+128*i+k+64));
                al[i]=vzip1q_u64(a,b); ah[i]=vzip2q_u64(a,b);
            }
#ifdef __clang__
#pragma clang loop unroll(full)
#endif
            for(int j=0;j<4;j++){
                uint64x2_t c=vreinterpretq_u64_u8(vld1q_u8(y+128*j+k));
                uint64x2_t d=vreinterpretq_u64_u8(vld1q_u8(y+128*j+k+64));
                uint8x16_t bl=vreinterpretq_u8_u64(vzip1q_u64(c,d));
                uint8x16_t bh=vreinterpretq_u8_u64(vzip2q_u64(c,d));
#ifdef __clang__
#pragma clang loop unroll(full)
#endif
                for(int i=0;i<4;i++){
                    acc[i][j]=vmmlaq_u32(acc[i][j],vreinterpretq_u8_u64(al[i]),bl);
                    acc[i][j]=vmmlaq_u32(acc[i][j],vreinterpretq_u8_u64(ah[i]),bh);
                }
            }
        }
        for(int i=0;i<4;i++){
            uint64x2_t lo=vdupq_n_u64(0),hi=lo;
            for(int j=0;j<4;j++){
                uint32x4_t v=acc[i][j];
                lo=vmlal_u32(lo,vget_low_u32(v),vget_low_u32(v));
                hi=vmlal_high_u32(hi,v,v);
            }
            squares[i]=vpaddq_u64(lo,hi);
        }
    }
    uint64x2_t a=vpaddq_u64(squares[0],squares[1]);
    uint64x2_t b=vpaddq_u64(squares[2],squares[3]);
    return vaddvq_u64(vaddq_u64(a,b));
}
#endif
static inline U zm_energy(V v,I a,I b,I rows,I cols){
    I i=0;
    U total=0;
#if defined(__AVX512VNNI__) && defined(__AVX512BW__)
    if(cols==8) return zm_energy8(v.p+a,v.p+b,rows);
#elif defined(__aarch64__) && defined(__ARM_FEATURE_DOTPROD)
#if defined(ZM_I8MM)
    if(rows==8 && cols==8)return zm_i8mm_grid(v.p+a,v.p+b);
#endif
    if(cols%4==0){
        /* Keep the two halves independent through the complete grid. */
        uint64x2_t low=vdupq_n_u64(0),high=low;
        for(;i+4<=rows;i+=4){
            for(I j=0;j<cols;j+=4){
                uint32x4_t s[4][4]={0};
                /* Only keep the current slices of the four columns live. */
#ifdef __clang__
#pragma clang loop unroll(disable)
#endif
                for(int k=0;k<64;k+=16){
                    uint8x16_t y[4];
                    for(int c=0;c<4;c++)y[c]=vld1q_u8(v.p+b+64*(j+c)+k);
                    for(int r=0;r<4;r++){
                        uint8x16_t x=vld1q_u8(v.p+a+64*(i+r)+k);
                        for(int c=0;c<4;c++)s[r][c]=vdotq_u32(s[r][c],x,y[c]);
                    }
                }
                for(int r=0;r<4;r++){
                    uint32x4_t z=vpaddq_u32(vpaddq_u32(s[r][0],s[r][1]),vpaddq_u32(s[r][2],s[r][3]));
                    low=vmlal_u32(low,vget_low_u32(z),vget_low_u32(z));
                    high=vmlal_high_u32(high,z,z);
                }
            }
        }
        total=vaddvq_u64(vaddq_u64(low,high));
    }
#elif defined(__AVX2__) && !defined(__AVX512VNNI__)
    if(rows==8 && cols==8)return zm_paired8(v.p+a,v.p+b);
#endif
    for(;i<rows;i++)for(I j=0;j<cols;j++){
        U d=(U)zm_dot8_core(v,a+64*i,b+64*j,64);
        total+=d*d;
    }
    return total;
}
#endif
