/* Independent scalar checks for the emitted code. No timed inputs. */
#include "vector.c"
#include <assert.h>
static unsigned char storage[1048576+64];
static unsigned state=271828;
static unsigned rnd(void){
    state^=state<<13;state^=state>>17;state^=state<<5;
    return state;
}
static U energy(const unsigned char *p,const unsigned char *q,int rows,int cols){
    U total=0;
    for(int r=0;r<rows;r++)for(int c=0;c<cols;c++){
        U d=0;
        for(int j=0;j<64;j++)d+=p[r*64+j]*q[c*64+j];
        total+=d*d;
    }
    return total;
}
static void verify(const unsigned char *p,int n){
    U correct[5]={0};
    for(int i=0;i+1024<=n;i+=1024)correct[0]+=energy(p+i,p+i+512,8,8);
    int inside=0;
    for(int i=0;i<n;i++){
        if(i<n/2)correct[1]+=abs(p[i]-p[i+n/2]);
        for(int j=0;j<8;j++)correct[2]+=(p[i]>>j)&1;
        if(i+4<n)correct[3]+=abs(p[i]-4*p[i+1]+6*p[i+2]-4*p[i+3]+p[i+4]);
        if(p[i]==34)inside=!inside;
        else if(!inside && (p[i]==10 || p[i]==44))correct[4]++;
    }
    for(int t=0;t<5;t++){
        U y=(U)zmath_bytes(p,n,t+1);
        if(y!=correct[t]){
            fprintf(stderr,"task %d length %d: %" PRIu64 " vs %" PRIu64 "\n",t+1,n,y,correct[t]);
            exit(2);
        }
    }
    /* Count the bytecode instructions and intrinsic charges independently.
     * Include the entry, final false test and return, even for empty input. */
    V v={p,n};
    I matrix_fuel=17+4678*(n/1024);
    I stencil_fuel=13+31*(n>4?n-4:0);
    I masks_fuel=26+439*(n/128)+21*(n%128);
    /* Verify the whole dispatch, including its return instruction. */
    I limits[5]={6+matrix_fuel,14+n/2,14+n,15+stencil_fuel,15+masks_fuel};
    for(int t=0;t<5;t++)if((U)f3(&limits[t],v,t+1)!=correct[t])exit(12);
    if((U)f0(&matrix_fuel,v)!=correct[0] || matrix_fuel ||
       (U)f1(&stencil_fuel,v)!=correct[3] || stencil_fuel ||
       (U)f2(&masks_fuel,v)!=correct[4] || masks_fuel){
        fprintf(stderr,"operation budget mismatch at length %d\n",n);
        exit(6);
    }
}
int main(int argc,char **argv){
    if(argc==5){
        I a=strtoll(argv[1],NULL,10),b=strtoll(argv[2],NULL,10);
        I n=strtoll(argv[3],NULL,10),fuel=INT64_MAX;
        V v={storage,33};
        zm_byte_bounds(&fuel,v,a,b,n);
        return fuel==INT64_MAX-n?0:21;
    }
    if(argc==4){
        int t=atoi(argv[1]),n=atoi(argv[2]);
        if(n<0 || n>1048576 || t<1 || t>5)return 3;
        I limits[5]={6+16+4678*(n/1024),13+n/2,13+n,
                     15+12+31*(n>4?n-4:0),15+25+439*(n/128)+21*(n%128)};
        V v={n?storage:NULL,n};
        f3(&limits[t-1],v,t);
        return 13;
    }
    if(argc==3){
        /* Deliberately one instruction short on empty, partial and
         * complete vector groups. All paths must stop before returning. */
        int t=atoi(argv[1]),n=atoi(argv[2]);
        if(n<0 || n>1048576)return 3;
        V v={storage,n};
        I a=16+4678*(n/1024);
        I b=12+31*(n>4?n-4:0);
        I c=25+439*(n/128)+21*(n%128);
        if(t==1)f0(&a,v);
        else if(t==4)f1(&b,v);
        else if(t==5)f2(&c,v);
        return 9;
    }
    int cases=0;
    verify(NULL,0);
#if defined(ZM_I8MM) && defined(__ARM_FEATURE_DOTPROD)
    puts("Matrix backend ARM I8MM");
#elif defined(__aarch64__) && defined(__ARM_FEATURE_DOTPROD)
    puts("Matrix backend ARM dot");
#elif defined(__AVX512VNNI__) && defined(__AVX512BW__)
    puts("Matrix backend VNNI");
#elif defined(__AVX2__)
    puts("Matrix backend AVX2");
#else
    puts("Matrix backend portable");
#endif
    for(int n=0;n<256;n++)storage[n]=(uint8_t)n;
    /* Cover the whole alphabet including NUL, high bits, duplicates and
     * pairs that cannot use a single low-nibble lookup. */
    for(int a=0;a<256;a++)for(int b=0;b<256;b++)for(int i=0;i<256;i+=64){
        U want=0;
        if(a/64==i/64)want|=UINT64_C(1)<<(a%64);
        if(b/64==i/64)want|=UINT64_C(1)<<(b%64);
        if((U)zm_either(storage+i,(uint8_t)a,(uint8_t)b)!=want)return 4;
    }
    /* Constant-folded tables also need to reject high-bit aliases.
     * Cross the 64-byte address boundary with both vacant and occupied slot 0. */
    for(int i=0;i<256;i+=64){
        U ab=0,cd=0,ef=0,gh=0;
        for(int j=0;j<64;j++){
            int v=i+j;
            ab|=(U)(v==0 || v==255)<<j;
            cd|=(U)(v==1 || v==128)<<j;
            ef|=(U)(v==44 || v==10)<<j;
            gh|=(U)(v==9 || v==73)<<j;
        }
        if((U)zm_either(storage+i,0,255)!=ab || (U)zm_either(storage+i,1,128)!=cd ||
           (U)zm_either(storage+i,44,10)!=ef || (U)zm_either(storage+i,9,73)!=gh)return 21;
    }
    /* Every position, its complement and every repeated 8-bit mask.
     * Check equality, inequality and a two-literal union. */
    unsigned saved=state;
    for(int t=0;t<32768;t++){
        U hi=rnd(),lo=rnd();
        U mask=t<64?UINT64_C(1)<<t:t<128?~(UINT64_C(1)<<(t-64)):
               t<384?UINT64_C(0x0101010101010101)*(t-128):(hi<<32)|lo;
        for(int j=0;j<64;j++){
            storage[j]=(mask>>j)&1?10:34;
            storage[64+j]=(mask>>j)&1?10:44;
        }
        V v={storage,128};
        if((U)zm_compare_span(v,0,10,64,0)!=mask ||
           (U)zm_compare_span(v,0,64,64,1)!=~mask ||
           (U)zm_either(storage,10,44)!=mask)return 15;
    }
    state=saved;
    puts("32768 independent mask patterns passed.");
    for(int i=0;i<2048;i++)storage[i]=(uint8_t)rnd();
    for(int a=0;a<64;a++)for(int b=0;b<64;b++){
        V v={storage,2048};
        I expected=0;
        for(int n=0;n<=544;n++){
            I fuel=n;
            if(zm_sad8(&fuel,v,a,b,n)!=expected || fuel!=0)return 5;
            expected+=abs(storage[a+n]-storage[b+n]);
        }
    }
    puts("262144 union masks and 2232320 aligned and overlapping spans passed.");
    /* Independent starts around two full 512-byte groups, including
     * alignments where an initial right load would require a prefix. */
    int long_checks=0;
    for(int i=0;i<8256;i++)storage[i]=(uint8_t)rnd();
    for(int a=0;a<64;a++)for(int b=0;b<64;b++){
        V v={storage,8256};
        I expected=0;
        for(int n=0;n<=4096;n++){
            if((n>=545 && n<=704) || (n>=1024 && n<=1216) || n>=4094){
                I fuel=n;
                if(zm_sad8(&fuel,v,a,4096+b,n)!=expected || fuel!=0)return 14;
                long_checks++;
            }
            expected+=abs(storage[a+n]-storage[4096+b+n]);
        }
    }
    printf("%d long byte-distance checks passed.\n",long_checks);
    /* Maximum possible differences across the 16 KiB widening boundary. */
    memset(storage,0,65536);
    memset(storage+65536,255,65536);
    for(int n=16383;n<=65536;n++){
        if(n%16384>2 && n%16384<16382)continue;
        I fuel=n;
        V v={storage,131072};
        if(zm_sad8(&fuel,v,0,65536,n)!=(I)n*255 || fuel!=0)return 20;
    }
    /* Vary alignment independently of length. Exercise every head and
     * tail around the Arm groups and successive AVX2 carry pairs. */
    int bit_checks=0;
    for(int pattern=0;pattern<3;pattern++){
        for(int i=0;i<8320;i++)
            storage[i]=(uint8_t)(pattern==0?255:pattern==1?rnd():i%7==0?128:0);
        V v={storage,8320};
        for(int off=0;off<64;off++){
            I bits=0;
            for(int n=0;n<=8192;n++){
                if(n<=640 || (n>=1920 && n<=3264) || (n>=3968 && n<=4224) ||
                   (n>=6016 && n<=6272) || n>=8128){
                    I fuel=n;
                    if(zm_bits8(&fuel,v,off,n)!=bits || fuel!=0)return 7;
                    bit_checks++;
                }
                for(int j=0;j<8;j++)bits+=(storage[off+n]>>j)&1;
            }
        }
    }
    printf("%d alignment and bit count checks passed.\n",bit_checks);
    /* Exercise changes of parity across both 64-byte halves and every
     * block of an interleaved group. Include partial groups at exit. */
    int scans=0;
    for(int i=0;i<4096;i++)storage[i]=(uint8_t)"x\n,,xx,\r"[i%8];
    for(int edge=64;edge<=2048;edge+=64){
        for(int j=edge-3;j<=edge+3;j++){
            uint8_t old=storage[j];
            storage[j]=34;
            for(int n=edge-3;n<=edge+135;n++){
                I inside=0,want=0;
                for(int k=0;k<n;k++){
                    if(storage[k]==34)inside=!inside;
                    else if(!inside && (storage[k]==44 || storage[k]==10))want++;
                }
                if(zmath_bytes(storage,n,5)!=want)return 8;
                scans++;
            }
            storage[j]=old;
        }
    }
    printf("%d quote-boundary scans passed.\n",scans);
    /* Probe equal and unequal inner coordinates across both 128-bit
     * lanes. Place one nonzero in each matrix and offset the tile. */
    int grid_checks=0;
    for(int i=0;i<64;i++)for(int j=0;j<64;j++){
        uint8_t *p=storage+((i*13+j*9)%64);
        memset(p,0,1024);
        p[64*(j%8)+i]=255;
        p[512+64*(i%8)+j]=253;
        I dot=i==j?255*253:0;
        if(zmath_bytes(p,1024,1)!=dot*dot)return 11;
        grid_checks++;
    }
    printf("%d matrix coordinate checks passed.\n",grid_checks);
#ifdef ZM_FILTER
    /* Exhaust all accepted coefficient pairs with signed responses
     * at the extremes and with independent source alignments. */
    int filters=0;
    for(int pat=0;pat<3;pat++){
        for(int i=0;i<4096;i++)storage[i]=(uint8_t)(pat==0?255:pat==1?255*(i%2):rnd());
        for(int k=1;k<=16;k++)for(int m=0;2*k+2+m<=64;m++){
            for(int groups=1;groups<=17;groups++){
                const uint8_t *p=storage+(rnd()%64);
                U want=0;
                for(int i=0;i<groups*ZM_FILTER;i++)
                    want+=abs(p[i]+p[i+4]+m*p[i+2]-k*(p[i+1]+p[i+3]));
                if(zm_filter5(p,groups,k,m)!=want)return 10;
                filters++;
            }
        }
    }
    printf("%d independent five-tap sums passed.\n",filters);
#endif
    for(int pat=0;pat<6;pat++){
        for(size_t i=0;i<sizeof storage;i++){
            storage[i]=(uint8_t)(pat==0?255:pat==1?0:pat==2?(i%2)*255:
                       pat==3?"\n\",,\"\"\n,\r\"xx\""[rnd()%13]:pat==4?rnd():i);
        }
        for(int i=0;i<=520;i++) {verify(storage+i%64,i);cases++;}
        const int lens[]={895,966,1023,1024,1025,2047,2048,2049,4095,16383,65537,526343,526344,526345,1048575,1048576};
        for(unsigned j=0;j<sizeof lens/sizeof *lens;j++){verify(storage+(rnd()%64),lens[j]);cases++;}
        for(int rows=1;rows<=13;rows++)for(int cols=1;cols<=12;cols++){
            V v={storage+rnd()%64,2048};
            U want=energy(v.p+7,v.p+961,rows,cols);
            if(zm_energy(v,7,961,rows,cols)!=want)return 3;
        }
    }
    printf("%d independent results and 936 rectangular products passed.\n",5*cases);
    printf("%d exact loop budgets passed.\n",3*cases);
}
