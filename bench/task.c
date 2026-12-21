// C17 and C++17 intentionally use identical source. v14.h is generated from the CSV.
#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
#include "v14.h"
typedef long long I;
static int rev[16384];
static I run(int task, int n, I seed) {
    static int a[1048576];
    for(int i=0;i<16384;i++) rev[i]=-1;
    for(int i=0;i<32;i++) rev[W[i]]=i;
    for(int i=0;i<n;i++){seed=seed*48271%2147483647;a[i]=W[seed%32];}
    I sum=0;
    if(task==0){for(int i=0;i<n;i++)for(int j=0;j<i;j++)sum+=__builtin_popcount(a[i]^a[j]);return sum;}
    if(task==4){for(int i=0;i<n;i+=17)a[i]^=4;for(int i=0;i<n;i++)sum+=rev[a[i]]<0;return sum;}
    if(task==5){for(int i=0;i<n;i++){int x=(rev[a[i]]^16)-16;sum+=x*x;}return sum;}
    if(task==6){for(I i=0;i<n;i++)sum+=i*i;return sum;}
    I hist[32]={0},ones[14]={0};
    for(int i=0;i<n;i++)hist[rev[a[i]]]++;
    if(task==2){for(int i=0;i<16;i++)sum+=hist[i]*hist[31-i];return sum;}
    for(int i=0;i<32;i++)for(int j=0;j<14;j++)ones[j]+=((W[i]>>j)&1)*hist[i];
    if(task==1){for(int j=0;j<14;j++)sum+=ones[j]*(n-ones[j]);return sum;}
    I cost=1LL<<60;int best=0;
    for(int i=0;i<32;i++){I x=0;for(int j=0;j<14;j++)x+=((W[i]>>j)&1)?n-ones[j]:ones[j];if(x<cost){best=i;cost=x;}}
    return best;
}
int main(int argc,char**argv){
    if(argc!=4)return 2;
    int n=atoi(argv[2]);I seed=atoll(argv[3]);
    if(n<1||n>1048576||seed<1||seed>=2147483647)return 2;
    printf("%lld\n",run(atoi(argv[1]),n,seed));
    return 0;
}
