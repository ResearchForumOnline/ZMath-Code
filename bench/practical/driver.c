/* Identical file and process adapter for all four compiled kernels. */
#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
extern int64_t zmath_bytes(const uint8_t *, size_t, int64_t);
static uint8_t data[550000];

static long length(FILE *f){
    if (!f || fseek(f,0,SEEK_END)) exit(3);
    long n=ftell(f);
    if (n<0 || n>20000000) exit(3);
    return n;
}
static void read_at(FILE *f,long offset,uint8_t *out,size_t n){
    if (fseek(f,offset,SEEK_SET) || fread(out,1,n,f)!=n) exit(4);
}
int main(int argc,char **argv){
    if (argc!=5) return 2;
    int t=atoi(argv[1]), n=atoi(argv[2]), reps=atoi(argv[4]);
    long long seed=atoll(argv[3]);
    if (t<1||t>5||n<1||n>550000||seed<1||seed>=2147483647||(reps!=1 && reps!=32)) return 2;
    const char *files[]={"","pages.bin","clock.csv","blue.bin","v1.bin","watts.bin"};
    FILE *a=fopen(files[t],"rb"),*b=t==4?fopen("v2.bin","rb"):NULL;
    int chunk=t==4?n/2:n;
    long last=length(a)-chunk;
    if (t==4){
        long other=length(b)-(n-chunk);
        if (other<last) last=other;
    }
    if (last<0) return 3;
    int stride=t==3?1200:t==5?2:1;
    for(int i=0;i<reps;i++){
        long off=(long)(((seed+i*137)*104729LL)%(last/stride+1))*stride;
        read_at(a,off,data,chunk);
        if (t==4) read_at(b,off,data+chunk,n-chunk);
        printf("%lld\n",(long long)zmath_bytes(data,n,t));
    }
    fclose(a);
    if(b) fclose(b);
    return 0;
}
