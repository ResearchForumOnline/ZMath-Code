/* Signed direction operations and bounded V14 recovery. Apache-2.0. */
static inline I zm_pair(I a,I b){
 if((U)a>=6||(U)b>=6||!PAIR[a][b])stop("unused phase pair");
 return PAIR[a][b];
}
static inline I phasedot(I a,I b){
 if((U)a>=6||(U)b>=6)stop("phase out of range");
 return (a==b)-(a==(b^1));
}
static inline I zreflect(I w,I mask){
 if((U)mask>=8)stop("reflection mask out of range");
 I k=dec(w),a=P[k][0],b=P[k][1];
 return zm_pair(a^((mask>>(a>>1))&1),b^((mask>>(b>>1))&1));
}
static inline I inner5(I a,I b){
 return phasedot(P[a][0],P[b][0])+phasedot(P[a][1],P[b][1]);
}
static inline I zinner(I a,I b){return inner5(dec(a),dec(b));}
static I zalign(ZM_FUEL V x,V y){
 if(x.n!=y.n)stop("mismatched vectors");
 charge(x.n);
 I sum=0;
 for(I i=0;i<x.n;i++)sum+=inner5(index5(x.p[i]),index5(y.p[i]));
 return sum;
}
static inline I zm_recover14(I x){
    if((U)x>=16384)return -1;
    for(int i=0;i<32;i++)if(zm_popcount(x^W[i])<=2)return i;
    return -1;
}
