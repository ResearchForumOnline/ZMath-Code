#include "simd.h"

int64_t zmath_bytes(const byte *a, size_t n, int64_t task){
    u64 total=0;
    size_t i=0;
    if(task==1){
        for(;i+1024<=n;i+=1024){
            const byte *x=a+i;
            for(int j=0;j<512;j+=64){
                #pragma clang loop unroll(full)
                for(int k=512;k<1024;k+=64){
                    u64 v=inner64(x+j,x+k);
                    total+=v*v;
                }
            }
        }
    }else if(task==2){
        n/=2;
        const byte *b=a+n;
#if defined(__AVX2__)
        __m256i acc=_mm256_setzero_si256();
        for(;i+32<=n;i+=32){
            __m256i x=_mm256_loadu_si256((const __m256i*)(a+i));
            __m256i y=_mm256_loadu_si256((const __m256i*)(b+i));
            acc=_mm256_add_epi64(acc,_mm256_sad_epu8(x,y));
        }
        u64 words[4];memcpy(words,&acc,32);
        total=words[0]+words[1]+words[2]+words[3];
#elif defined(__aarch64__)
        uint32x4_t acc=vdupq_n_u32(0);
        for(;i+16<=n;i+=16)
            acc=vpadalq_u16(acc,vpaddlq_u8(vabdq_u8(vld1q_u8(a+i),vld1q_u8(b+i))));
        total=vaddvq_u32(acc);
#endif
        for(;i<n;i++)total+=__builtin_abs(a[i]-b[i]);
    }else if(task==3){
        for(;i+32<=n;i+=32)
            total+=bits64(a+i)+bits64(a+i+8)+bits64(a+i+16)+bits64(a+i+24);
        for(;i<n;i++)total+=__builtin_popcount(a[i]);
    }else if(task==4){
        uint32_t sum=0; /* maximum 2040 * 550000 */
        if(n<5)return 0;
        #pragma clang loop vectorize(enable) interleave_count(4)
        for(i=0;i<n-4;i++){
            int d=a[i]+a[i+4]+6*a[i+2]-4*(a[i+1]+a[i+3]);
            sum+=__builtin_abs(d);
        }
        total=sum;
    }else{
        u64 carry=0;
        for(;i+64<=n;i+=64){
            u64 quote=prefix_xor(match64(a+i,'"'))^carry;
            total+=__builtin_popcountll((match64(a+i,',')|match64(a+i,'\n')) & ~quote);
            carry=0-(quote>>63);
        }
        for(;i<n;i++){
            carry^=0-(u64)(a[i]=='"');
            total+=((a[i]==',')|(a[i]=='\n')) & ~carry;
        }
    }
    return total;
}
