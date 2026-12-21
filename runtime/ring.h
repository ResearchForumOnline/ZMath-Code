/* Moving V14 rank predictor. Apache-2.0. Mutable vector programs only. */
static inline Cell zm_store_rank(U n) {
#ifdef ZM_SIGNAL
    return tagged((I)n);
#else
    return (Cell)W[n];
#endif
}
static inline I zm_ring_words(V v,I first,I n,I seed,int inverse) {
    if(first<0 || n<0 || first>v.n-n || (U)seed>31)
        stop("invalid V14 span or seed");
    charge(2*n);
    Cell *p=v.p+first;
    for(I i=0;i<n;i++) if(!good(p[i]))stop("invalid V14 word");
    const U ones=UINT64_C(0x0001000100010001),mask=31*ones;
    U prev=(U)seed;
    I j=0;
    for(;j+4<=n;j+=4){
        U a=(U)index5(p[j]) | ((U)index5(p[j+1])<<16) |
            ((U)index5(p[j+2])<<32) | ((U)index5(p[j+3])<<48);
        U z;
        if(inverse){
            /* Four inclusive sums, no cross-lane carry (4*31+31 < 65536). */
            U d=((a>>1)&(15*ones)) ^ ((a&ones)*31);
            d+=d<<16;
            d+=d<<32;
            z=(d+prev*ones)&mask;
            prev=z>>48;
        }else{
            U d=(a+32*ones-((a<<16)|prev))&mask;
            z=((d<<1)&mask) ^ (((d>>4)&ones)*31);
            prev=a>>48;
        }
        for(int i=0;i<4;i++)p[j+i]=zm_store_rank((z>>(16*i))&31);
    }
    for(;j<n;j++){
        U a=(U)index5(p[j]);
        if(inverse){
            prev=(prev+((a>>1)^-(a&1)))&31;
            p[j]=zm_store_rank(prev);
        }else{
            U d=(a-prev)&31;
            p[j]=zm_store_rank(((d<<1)&31)^(-(d>>4)&31));
            prev=a;
        }
    }
    return (I)prev;
}
