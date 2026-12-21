/* Independent sequence replay for the timing records, not a timed control.
 * Pass 32 codewords then (task,n,seed) triples on stdin, one result per line.
 * Copyright 2026 Shafaet Brady Hussain. SPDX-License-Identifier: Apache-2.0 */
#include <stdio.h>
#include <stdint.h>
static int pop(unsigned x){
    int n=0;
    while(x){x&=x-1;n++;}
    return n;
}
int main(void){
    unsigned w[32], distance[32][32], ok[16384]={0};
    for(unsigned i=0;i<32;i++){
        if(scanf("%u",w+i)!=1 || w[i]>=16384 || ok[w[i]])return 1;
        ok[w[i]]=1;
    }
    for(int i=0;i<32;i++)for(int j=0;j<32;j++)distance[i][j]=pop(w[i]^w[j]);
    unsigned task,n,seed;
    while(scanf("%u%u%u",&task,&n,&seed)==3){
        if(!task||task>5||!n||n>1048576||!seed||seed>=2147483647u)return 2;
        uint64_t freq[32]={0}, answer=0, best=UINT64_MAX;
        for(unsigned i=0;i<n;i++){
            /* Schrage's decomposition for the positive 48271 sequence.
             * 2147483647 = 44488 * 48271 + 3399. */
            int64_t x=48271LL*(seed%44488)-3399LL*(seed/44488);
            seed=(unsigned)(x>0?x:x+2147483647LL);
            unsigned u=seed&31;
            if(task==4)answer+=!ok[w[u]^(i%17==0?4:0)];
            else freq[u]++;
        }
        for(int i=0;i<32;i++){
            if(task==1)for(int j=i+1;j<32;j++)answer+=freq[i]*freq[j]*distance[i][j];
            if(task==2)for(int j=i+1;j<32;j++)if((w[i]^w[j])==0x3ffc)answer+=freq[i]*freq[j];
            if(task==3){
                uint64_t cost=0;
                for(int j=0;j<32;j++)cost+=distance[i][j]*freq[j];
                if(cost<best){best=cost;answer=i;}
            }
            if(task==5){int a=i<16?i:i-32;answer+=freq[i]*(a*a);}
        }
        printf("%llu\n",(unsigned long long)answer);
    }
    return ferror(stdin)!=0;
}
