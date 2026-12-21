/* Compile independently as C17 and C++17. Inputs are prevalidated. */
#include <stdint.h>
#include <stddef.h>
#include <stdlib.h>
#include <string.h>
typedef uint8_t byte;
static int watts(const byte *a){
    int x=a[0]+256*a[1];
    return x==65535?-1000000:x;
}
static const byte *lf(const byte *a,const byte *end){
    return (const byte*)memchr(a,'\n',(size_t)(end-a));
}
#ifdef __cplusplus
extern "C"
#endif
int64_t zmath_bytes(const byte *a, size_t n, int64_t t){
    int64_t total=0;
    if (t==1){
        const byte *end=a+n;
        while (end-a>=6){
            a=(const byte*)memchr(a,'h',(size_t)(end-a)-5);
            if (!a) break;
            total+=memcmp(a,"href=\"",6)==0;
            a++;
        }
    } else if(t==2){
        const byte *end=a+n,*p=lf(a,end);
        while (p && ++p<end){
            const byte *e=lf(p,end);
            if (!e) break;
            unsigned x=0,y=0;
            while(p<e && *p!=',') x=x*10+*p++-'0';
            if(p<e) p++;
            while(p<e && *p!=',') y=y*10+*p++-'0';
            total+=(uint64_t)x*y;
            p=e;
        }
    } else if(t==3){
        const size_t w=1200;
        for(size_t y=1;y+1<n/w;y++){
            const byte *p=a+y*w,*u=p-w,*d=p+w;
            for(size_t x=1;x<w-1;x++){
                int gx=u[x+1]+d[x+1]-u[x-1]-d[x-1]+2*(p[x+1]-p[x-1]);
                int gy=d[x-1]+d[x+1]-u[x-1]-u[x+1]+2*(d[x]-u[x]);
                total+=abs(gx)+abs(gy);
            }
        }
    } else if(t==4){
        unsigned prev=0;
        for(size_t i=0;i<n/2;i++){
            unsigned changed=a[i]!=a[n/2+i];
            total+=changed+8*(changed & (1-prev));
            prev=changed;
        }
    } else {
        if(n<30) return -1;
        int sum=0,best=-1;
        for(size_t i=0;i<28;i+=2) sum+=watts(a+i);
        for(size_t i=28;i+1<n;i+=2){
            sum+=watts(a+i);
            if(sum>best) best=sum;
            sum-=watts(a+i-28);
        }
        return best;
    }
    return total;
}
