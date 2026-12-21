/* Unscored diagnostic. The same adapter and already compiled kernel,
 * with the file read and worker startup moved before the timer. */
#define main file_driver_main
#include "driver.c"
#undef main
#ifdef _WIN32
static double now(void){
    LARGE_INTEGER x,f;
    QueryPerformanceCounter(&x);QueryPerformanceFrequency(&f);
    return (double)x.QuadPart/f.QuadPart;
}
#else
#include <time.h>
static double now(void){
    struct timespec t;clock_gettime(CLOCK_MONOTONIC,&t);
    return t.tv_sec+t.tv_nsec*1e-9;
}
#endif
int main(int argc,char **argv){
    if(argc!=4)return 2;
    int t=atoi(argv[1]),n=atoi(argv[2]);
    long long seed=atoll(argv[3]);
    if(t<1||t>5||n<1||n>550000||seed<=0||seed>=2147483647)return 2;
    FILE *f=fopen(t==5?"quoted.csv":"samples.bin","rb");
    if(!f||fseek(f,0,SEEK_END))return 3;
    long size=ftell(f),stride=t==5?256:1;
    if(size<n||size>20000000)return 3;
    long off=(long)((seed*104729LL)%((size-n)/stride+1))*stride;
    if(fseek(f,off,SEEK_SET)||fread(data,1,n,f)!=(size_t)n)return 4;
    fclose(f);
    if(t==3)start();
    int64_t expected=work(data,n,t);
    double begin=now();
    int bad=0;
    for(int i=0;i<64;i++)bad|=work(data,n,t)!=expected;
    double elapsed=now()-begin;
    if(t==3)finish();
    if(bad)return 7;
    printf("%lld %.9f\n",(long long)expected,elapsed*1000/64);
}
