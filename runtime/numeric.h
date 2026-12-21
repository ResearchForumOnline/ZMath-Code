/* ZMath Code integer backend. Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
 * Requires a 64-bit two's complement C17 target with arithmetic right shift.
 * W and reverse map follow the V14 table in NOTICE. */
#include <stdint.h>
#include <inttypes.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <errno.h>
typedef int64_t I;
typedef uint64_t U;
#ifdef ZM_BYTES
typedef const uint8_t Cell;
#elif defined(ZM_SIGNAL)
typedef uint8_t Cell;
#elif defined(ZM_COMPACT)
typedef uint16_t Cell;
#else
typedef I Cell;
#endif
typedef struct {Cell *p; I n;} V;
static Cell mem[1048576];
static I used, allocations, written;
#ifdef ZM_BYTES
/* The caller owns the counter on its stack. Helpers share that counter
 * for this one entry only, with no thread-local storage initialization. */
#define ZM_FUEL I *remaining,
#define ZM_PASS remaining,
#define budget (*remaining)
#else
#define ZM_FUEL
#define ZM_PASS
static I budget=50000000;
#endif
#if defined(__clang__) || defined(__GNUC__)
__attribute__((cold,noreturn))
#endif
#ifdef ZM_BYTES
static void zm_fail(const char *msg,size_t n){fwrite(msg,1,n,stderr);exit(1);}
/* Byte-mode diagnostics are all literals. Form the complete line at
 * translation time instead of depending on variadic formatting. */
#define stop(msg) zm_fail("zmath: " msg "\n",sizeof("zmath: " msg "\n")-1)
#else
static void stop(const char *msg){fprintf(stderr,"zmath: %s\n",msg);exit(1);}
#endif
static inline void zm_charge(ZM_FUEL I n){if(n<0||budget<n)stop("execution budget exceeded");budget-=n;}
#define charge(n) zm_charge(ZM_PASS (n))
static inline I word(I x){if((U)x>=32)stop("z5 out of range");return W[x];}
#ifdef ZM_TAGS
/* A projection is only an address. Empty slots have tag zero. Full
 * equality with the original 64-bit input rejects aliases and high bits. */
static inline I readrank(I x){
    unsigned t=tags[((U)x>>2)&63];
    return t && (I)(t>>6)==x ? (I)(t&31) : -1;
}
#else
static inline I readrank(I x){return (U)x<16384?(I)rev[x]-1:-1;}
#endif
static inline I valid(I x){return readrank(x)>=0;}
static inline I dec(I x){I r=readrank(x);if(r<0)stop("invalid V14");return r;}
#ifdef ZM_SIGNAL
static inline Cell tagged(I x){if((U)x>=32)stop("z5 out of range");return (Cell)(64+x);}
static inline I raw(Cell t){return ((t&64)?W[t&31]:0)^((t&32)?ZM_SIGNAL:0);}
static inline I good(Cell t){return (t&96)==64;}
static inline I index5(Cell t){if(!good(t))stop("invalid V14");return t&31;}
#else
static inline I raw(Cell t){return t;}
static inline I good(Cell t){return valid(t);}
static inline I index5(Cell t){return dec(t);}
#endif
static inline I signed5(I x){return (dec(x)^16)-16;}
static inline I pack(I x){if(x<-16||x>15)stop("signed input out of range");return W[x&31];}
static inline I mirror(I x){dec(x);return x^0x3ffc;}
static I pair(I a,I b){for(int i=0;i<32;i++)if(P[i][0]==a&&P[i][1]==b)return W[i];stop("unused phase pair");return 0;}
static inline V vec(ZM_FUEL I n){if((U)n>(U)(1048576-used)||allocations>=8192)stop("allocation limit");charge(n);V v={mem+used,n};used+=n;allocations++;return v;}
static inline Cell *cell(V v,I k){if((U)k>=(U)v.n)stop("index out of bounds");return v.p+k;}
static inline I dot(ZM_FUEL V v,V w,int coded){
 if(v.n!=w.n)stop("mismatched vectors");
 charge(v.n);U total=0;
#ifdef ZM_SIGNAL
 if(coded){
    unsigned bad=0;
    for(I i=0;i<v.n;i++){
       unsigned x=v.p[i],y=w.p[i];
       bad|=((x^64)|(y^64))&96;
       int a=((int)(x&31)^16)-16,b=((int)(y&31)^16)-16;
       total+=(U)(a*b);
    }
    if(bad)stop("invalid V14");
    return (I)total;
 }
#endif
 for(I i=0;i<v.n;i++){
    I a,b;
    if(coded){a=(index5(v.p[i])^16)-16;b=(index5(w.p[i])^16)-16;}
    else{a=raw(v.p[i]);b=raw(w.p[i]);}
    total+=(U)a*(U)b;
 }
 return (I)total;
}
#if defined(ZM_SIGNAL) && defined(__aarch64__) && defined(__ARM_NEON)
#include <arm_neon.h>
#endif
static I invalid(ZM_FUEL V v){
 charge(v.n); I i=0,count=0;
#if defined(ZM_SIGNAL) && defined(__aarch64__) && defined(__ARM_NEON)
 // Accumulate at most 128 comparisons per byte, then widen before summing.
 const uint8x16_t mask=vdupq_n_u8(96),valid_tag=vdupq_n_u8(64);
 for(;i+4096<=v.n;i+=4096){
   uint8x16_t a=vdupq_n_u8(0),b=a;
   for(int j=0;j<4096;j+=32){
     uint8x16_t lo=vandq_u8(vld1q_u8(v.p+i+j),mask);
     uint8x16_t hi=vandq_u8(vld1q_u8(v.p+i+j+16),mask);
     a=vsubq_u8(a,vceqq_u8(lo,valid_tag));
     b=vsubq_u8(b,vceqq_u8(hi,valid_tag));
   }
   count+=4096-vaddlvq_u8(a)-vaddlvq_u8(b);
 }
#endif
 for(;i<v.n;i++)count+=!good(v.p[i]);
 return count;
}
static void histogram(ZM_FUEL V v,I *h){
 charge(v.n);
#ifdef ZM_SIGNAL
 unsigned bad=0;
 I i=0;
#if defined(__aarch64__) && defined(__ARM_NEON)
 // Separate bins prevent a stream of identical words from serializing every increment.
 if(v.n>=4096){
   // Count raw tags directly, then check that every observation landed
   // in a valid bin. No data-dependent branch or masking in the loop.
   uint32_t groups[4][256]={{0}};
   for(;i+4<=v.n;i+=4){
     for(int j=0;j<4;j++)groups[j][v.p[i+j]]++;
   }
   uint32_t valid_count=0;
   for(int b=0;b<32;b++){
     uint32_t total=0;
     for(int j=0;j<4;j++)total+=groups[j][64+b];
     h[b]+=total;valid_count+=total;
   }
   if(valid_count!=i)stop("invalid V14");
 }
#endif
 for(;i<v.n;i++){unsigned x=v.p[i];bad|=(x^64)&96;h[x&31]++;}
 if(bad)stop("invalid V14");
#else
 for(I i=0;i<v.n;i++)h[index5(v.p[i])]++;
#endif
}
#ifndef ZM_COMPACT
static V counts(V v){V h=vec(32);histogram(v,h.p);return h;}
#endif
static I stats(ZM_FUEL V v,int mode){
 I h[32]={0},ones[14]={0},sum=0;
 histogram(ZM_PASS v,h);
 if(mode==2){charge(16);for(int i=0;i<16;i++)sum+=h[i]*h[31-i];return sum;}
 charge(mode==1?448:896);
 for(int i=0;i<32;i++)for(int j=0;j<14;j++)ones[j]+=((W[i]>>j)&1)*h[i];
 if(mode==1){for(int j=0;j<14;j++)sum+=ones[j]*(v.n-ones[j]);return sum;}
 if(!v.n)stop("empty center");
 I cost=INT64_MAX,best=0;
 for(int i=0;i<32;i++){I t=0;for(int j=0;j<14;j++)t+=(W[i]>>j)&1?v.n-ones[j]:ones[j];if(t<cost){best=i;cost=t;}}
 return W[best];
}
static inline I divop(I a,I b,int op){
 if(!b)stop("division by zero");
 if(a==INT64_MIN&&b==-1)return op<2?a:0;
 I q=a/b,r=a%b,adjust=r&&((a<0)!=(b<0));
 return op==0?q:op==1?q-adjust:op==2?r:adjust?r+b:r;
}
static inline I shift(I x){if((U)x>=64)stop("invalid shift");return x;}
static inline I advance(I a,I b){I c=(I)((U)a+(U)b);if((b>0&&c<a)||(b<0&&c>a))stop("range overflow");return c;}
static inline I within(I a,I b,I s){return (s>0&&a<b)||(s<0&&a>b);}
static I scalar(const char *s,int coded){
 char *end;errno=0;
 if(!*s||strchr(" \r\t\n\v\f",*s)||(coded&&(*s=='+'||*s=='-')))stop("invalid integer");
 I v=strtoll(s,&end,10);if(errno||*end)stop("invalid integer");return coded?word(v):v;
}
static void text(const char *s,size_t n){if(n>1048576-written)stop("output limit");written+=(I)n;fwrite(s,1,n,stdout);}
static void printnum(I x,int coded){
 if(coded){const char *s=LABEL[dec(x)];text(s,strlen(s));return;}
 // Nineteen digits and a sign. Unsigned subtraction also handles INT64_MIN.
 char buf[20],*end=buf+sizeof buf,*p=end;
 U magnitude=x<0?0-(U)x:(U)x;
 do{*--p=(char)('0'+magnitude%10);magnitude/=10;}while(magnitude);
 if(x<0)*--p='-';
 text(p,(size_t)(end-p));
}
