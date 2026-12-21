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
static inline __m128i zm_horizontal4(__m256i a,__m256i b,__m256i c,__m256i d){
    __m256i u=_mm256_hadd_epi32(a,b),v=_mm256_hadd_epi32(c,d);
    __m256i s=_mm256_hadd_epi32(u,v);
    return _mm_add_epi32(_mm256_castsi256_si128(s),_mm256_extracti128_si256(s,1));
}
#endif
static inline U zm_energy(V v,I a,I b,I rows,I cols){
    I i=0;
    U total=0;
#if defined(__AVX512VNNI__) && defined(__AVX512BW__)
    if(cols==8) return zm_energy8(v.p+a,v.p+b,rows);
#elif defined(__aarch64__) && defined(__ARM_FEATURE_DOTPROD)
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
    if(cols%4==0){
        __m256i energy=_mm256_setzero_si256();
        for(;i+2<=rows;i+=2){
            for(I j=0;j<cols;j+=4){
                __m256i s[2][4]={0};
                for(int k=0;k<64;k+=16){
                    __m256i x=_mm256_cvtepu8_epi16(_mm_loadu_si128((const __m128i*)(v.p+a+64*i+k)));
                    __m256i w=_mm256_cvtepu8_epi16(_mm_loadu_si128((const __m128i*)(v.p+a+64*i+k+64)));
                    for(int c=0;c<4;c++){
                        __m256i y=_mm256_cvtepu8_epi16(_mm_loadu_si128((const __m128i*)(v.p+b+64*(j+c)+k)));
                        s[0][c]=_mm256_add_epi32(s[0][c],_mm256_madd_epi16(x,y));
                        s[1][c]=_mm256_add_epi32(s[1][c],_mm256_madd_epi16(w,y));
                    }
                }
                for(int r=0;r<2;r++){
                    __m256i z=_mm256_cvtepu32_epi64(zm_horizontal4(s[r][0],s[r][1],s[r][2],s[r][3]));
                    energy=_mm256_add_epi64(energy,_mm256_mul_epu32(z,z));
                }
            }
        }
        U parts[4];memcpy(parts,&energy,sizeof parts);
        total=parts[0]+parts[1]+parts[2]+parts[3];
    }
#endif
    for(;i<rows;i++)for(I j=0;j<cols;j++){
        U d=(U)zm_dot8_core(v,a+64*i,b+64*j,64);
        total+=d*d;
    }
    return total;
}
#endif
