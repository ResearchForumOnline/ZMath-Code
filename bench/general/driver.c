/* Common driver for every target. One worker and one caller for task 3. */
#include <stdio.h>
#include <stdint.h>
#include <stdlib.h>
#include <stdatomic.h>
#ifdef _WIN32
#include <windows.h>
#define YIELD() SwitchToThread()
#else
#include <pthread.h>
#include <sched.h>
#define YIELD() sched_yield()
#endif
extern int64_t zmath_bytes(const uint8_t *,size_t,int64_t);
static uint8_t data[550000];
static atomic_int state; /* idle, ready, exit */
static const uint8_t *right;
static size_t count;
static int64_t partial;
#ifdef _WIN32
static DWORD WINAPI worker(void *unused)
#else
static void *worker(void *unused)
#endif
{
    (void)unused;
    for(;;){
        int x;
        while(!(x=atomic_load_explicit(&state,memory_order_acquire))) YIELD();
        if(x==2)break;
        partial=zmath_bytes(right,count,3);
        atomic_store_explicit(&state,0,memory_order_release);
    }
    return 0;
}
#ifdef _WIN32
static HANDLE thread;
static void start(void){thread=CreateThread(NULL,0,worker,NULL,0,NULL);if(!thread)exit(5);}
static void finish(void){
    atomic_store_explicit(&state,2,memory_order_release);
    if(WaitForSingleObject(thread,INFINITE)!=WAIT_OBJECT_0)exit(6);
    CloseHandle(thread);
}
#else
static pthread_t thread;
static void start(void){if(pthread_create(&thread,NULL,worker,NULL))exit(5);}
static void finish(void){
    atomic_store_explicit(&state,2,memory_order_release);
    if(pthread_join(thread,NULL))exit(6);
}
#endif
static int64_t work(const uint8_t *p,size_t n,int t){
    if(t!=3)return zmath_bytes(p,n,t);
    right=p+n/2;count=n-n/2;
    atomic_store_explicit(&state,1,memory_order_release);
    int64_t left=zmath_bytes(p,n/2,3);
    while(atomic_load_explicit(&state,memory_order_acquire))YIELD();
    return left+partial;
}
int main(int argc,char **argv){
    if(argc!=5)return 2;
    int t=atoi(argv[1]),n=atoi(argv[2]),reps=atoi(argv[4]);
    long long seed=atoll(argv[3]);
    if(t<1||t>5||n<1||n>550000||seed<1||seed>=2147483647||(reps!=1&&reps!=32))return 2;
    FILE *f=fopen(t==5?"quoted.csv":"samples.bin","rb");
    if(!f||fseek(f,0,SEEK_END))return 3;
    long size=ftell(f);
    if(size<n||size>20000000)return 3;
    long stride=t==5?256:1;
    if(t==3)start();
    for(int i=0;i<reps;i++){
        long off=(long)(((seed+i*137)*104729LL)%((size-n)/stride+1))*stride;
        if(fseek(f,off,SEEK_SET)||fread(data,1,n,f)!=(size_t)n)return 4;
        printf("%lld\n",(long long)work(data,n,t));
    }
    if(t==3)finish();
    fclose(f);
    return 0;
}
