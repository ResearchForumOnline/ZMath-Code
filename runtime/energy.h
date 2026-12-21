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
    __m512i bias=_mm512_setzero_si512(), total=bias;
    for(int k=0;k<8;k++)bias=_mm512_dpbusd_epi32(bias,b[k],_mm512_set1_epi8(1));
    bias=_mm512_slli_epi32(bias,7);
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
    /* Pair elements by column. Each eight-word transpose produces
     * eight vectors whose adjacent halfwords share an output. */
    uint16_t left[512];
    for(int i=0;i<512;i++)left[i]=x[i];
    __m256i cols[32];
    for(int k=0;k<4;k++){
        __m128i p[8],q[8],b[8];
        for(int j=0;j<8;j+=2){
            __m128i a=_mm_loadu_si128((const __m128i*)(y+64*j+k*16));
            __m128i c=_mm_loadu_si128((const __m128i*)(y+64*j+k*16+64));
            p[j]=_mm_unpacklo_epi16(a,c);
            p[j+1]=_mm_unpackhi_epi16(a,c);
        }
        for(int j=0;j<8;j+=4)for(int l=0;l<2;l++){
            q[j+l]=_mm_unpacklo_epi32(p[j+l],p[j+l+2]);
            q[j+l+2]=_mm_unpackhi_epi32(p[j+l],p[j+l+2]);
        }
        for(int l=0;l<4;l++){
            b[l]=_mm_unpacklo_epi64(q[l],q[l+4]);
            b[l+4]=_mm_unpackhi_epi64(q[l],q[l+4]);
        }
        for(int l=0;l<8;l++)
            cols[k*8+l]=_mm256_cvtepu8_epi16(b[(l>>2)|(l&2)|((l&1)<<2)]);
    }
    __m256i sum[8]={0};
#ifdef __clang__
#pragma clang loop unroll_count(4)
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
#if defined(__aarch64__) && defined(__ARM_FEATURE_DOTPROD) && defined(__ARM_NEON)
/* Four columns of four-byte chunks. After the transpose, lane c of
 * result[k] is chunk k of column c. No packing or alignment contract
 * is imposed on the caller. */
typedef struct { uint8x16_t y[4]; } zm_panel;
static ZM_SHORT zm_panel zm_panel4(const uint8_t *p){
    uint32x4_t a=vreinterpretq_u32_u8(vld1q_u8(p));
    uint32x4_t b=vreinterpretq_u32_u8(vld1q_u8(p+64));
    uint32x4_t c=vreinterpretq_u32_u8(vld1q_u8(p+128));
    uint32x4_t d=vreinterpretq_u32_u8(vld1q_u8(p+192));
    uint64x2_t ab=vreinterpretq_u64_u32(vzip1q_u32(a,b));
    uint64x2_t cd=vreinterpretq_u64_u32(vzip1q_u32(c,d));
    uint64x2_t ef=vreinterpretq_u64_u32(vzip2q_u32(a,b));
    uint64x2_t gh=vreinterpretq_u64_u32(vzip2q_u32(c,d));
    zm_panel panel={{
        vreinterpretq_u8_u64(vzip1q_u64(ab,cd)), vreinterpretq_u8_u64(vzip2q_u64(ab,cd)),
        vreinterpretq_u8_u64(vzip1q_u64(ef,gh)), vreinterpretq_u8_u64(vzip2q_u64(ef,gh))}};
    return panel;
}
static ZM_SHORT uint32x4_t zm_panel_add(uint32x4_t acc,zm_panel p,uint8x16_t x){
    acc=vdotq_laneq_u32(acc,p.y[0],x,0);
    acc=vdotq_laneq_u32(acc,p.y[1],x,1);
    acc=vdotq_laneq_u32(acc,p.y[2],x,2);
    return vdotq_laneq_u32(acc,p.y[3],x,3);
}
/* 16 independent accumulators produce 64 complete values. An 8-by-8
 * tile uses 256 vector dots and no horizontal reductions per product. */
static ZM_SHORT U zm_arm_grid(const uint8_t *x,const uint8_t *y){
    uint32x4_t s[8][2]={0};
#ifdef __clang__
#pragma clang loop unroll(disable)
#endif
    for(int k=0;k<64;k+=16){
        zm_panel a=zm_panel4(y+k),b=zm_panel4(y+k+256);
#ifdef __clang__
#pragma clang loop unroll(full)
#endif
        for(int i=0;i<8;i++){
            uint8x16_t v=vld1q_u8(x+64*i+k);
            s[i][0]=zm_panel_add(s[i][0],a,v);
            s[i][1]=zm_panel_add(s[i][1],b,v);
        }
    }
    uint64x2_t sums[2]={0};
    for(int i=0;i<8;i++)for(int j=0;j<2;j++){
        uint32x4_t v=s[i][j];
        sums[0]=vmlal_u32(sums[0],vget_low_u32(v),vget_low_u32(v));
        sums[1]=vmlal_high_u32(sums[1],v,v);
    }
    return vaddvq_u64(vaddq_u64(sums[0],sums[1]));
}
#endif
static inline U zm_energy(V v,I a,I b,I rows,I cols){
    I i=0;
    U total=0;
#if defined(__AVX512VNNI__) && defined(__AVX512BW__)
    if(cols==8) return zm_energy8(v.p+a,v.p+b,rows);
#elif defined(__aarch64__) && defined(__ARM_FEATURE_DOTPROD)
#if defined(__ARM_NEON)
    if(rows==8 && cols==8)return zm_arm_grid(v.p+a,v.p+b);
#endif
    if(cols%4==0){
        uint64x2_t energy=vdupq_n_u64(0);
        for(;i+4<=rows;i+=4){
            for(I j=0;j<cols;j+=4){
                uint32x4_t s[4][4]={0};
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
                    energy=vmlal_u32(energy,vget_low_u32(z),vget_low_u32(z));
                    energy=vmlal_high_u32(energy,z,z);
                }
            }
        }
        total=vaddvq_u64(energy);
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
