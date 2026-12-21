#include "simd.h"

// Compile-time row pairs reuse each right row across two adjacent outputs.
template<int col> static inline u64 rows(const byte *left,const byte *right){
    u64 a=inner64(left,right+64*col);
    u64 b=inner64(left+64,right+64*col);
    u64 s=a*a+b*b;
    if constexpr (col>0) s+=rows<col-1>(left,right);
    return s;
}
static inline unsigned boundaries(const byte *p,u64 &state){
    const u64 q=match64(p,34);
    const u64 d=match64(p,44)|match64(p,10);
    u64 inside=state^prefix_xor(q);
    state=0-(inside>>63);
    return __builtin_popcountll(d&~inside);
}
extern "C" int64_t zmath_bytes(const byte *p,size_t n,int64_t task){
    size_t i=0;
    u64 sum=0;
    switch(task){
    case 1:
        for(;i+1024<=n;i+=1024)
            for(int r=0;r<512;r+=128)
                sum+=rows<7>(p+i+r,p+i+512);
        break;
    case 2: {
        const size_t h=n/2;
        unsigned distance=0;
#if defined(__AVX2__)
        __m256i s[2]={_mm256_setzero_si256(),_mm256_setzero_si256()};
        for(;i+64<=h;i+=64) for(int k=0;k<2;k++){
            auto q=p+i+32*k;
            s[k]=_mm256_add_epi64(s[k],_mm256_sad_epu8(
                _mm256_loadu_si256((const __m256i*)q),_mm256_loadu_si256((const __m256i*)(q+h))));
        }
        auto both=_mm256_add_epi64(s[0],s[1]);
        u64 parts[4];memcpy(parts,&both,32);
        for(auto v:parts)distance+=v;
#elif defined(__aarch64__)
        auto s=vdupq_n_u32(0);
        for(;i+16<=h;i+=16)
            s=vpadalq_u16(s,vpaddlq_u8(vabdq_u8(vld1q_u8(p+i),vld1q_u8(p+i+h))));
        distance=vaddvq_u32(s);
#endif
        if(i+32<=h){distance+=distance32(p+i,p+i+h);i+=32;}
        for(;i<h;i++) distance+=__builtin_abs(p[i]-p[h+i]);
        return distance;
    }
    case 3: {
        #pragma clang loop unroll_count(8)
        for(;i+8<=n;i+=8)sum+=bits64(p+i);
        for(;i<n;i++)sum+=__builtin_popcount(p[i]);
        break;
    }
    case 4:{
        uint32_t energy=0;
        if(n<5)return 0;
        #pragma clang loop vectorize(enable)
        for(i=2;i<n-2;i++){
            int16_t d=(p[i-2]+p[i+2])+6*p[i]-4*(p[i-1]+p[i+1]);
            energy+=__builtin_abs(d);
        }
        return energy;
    }
    default:
        u64 state=0;
        for(;i+128<=n;i+=128){
            sum+=boundaries(p+i,state);
            sum+=boundaries(p+i+64,state);
        }
        if(i+64<=n){sum+=boundaries(p+i,state);i+=64;}
        bool quoted=state!=0;
        for(;i<n;i++){
            quoted^=p[i]==34;
            sum+=(!quoted)&((p[i]==44)|(p[i]==10));
        }
    }
    return sum;
}
