/* Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
 * Optional four-arm bloom. Arms and tile support are generated from
 * examples/schedule/orbit.zm. Each pass owns only its range of rows.
 * Keeping the frame width a multiple of 16 gives one bit per whole tile. */
#if defined(__SSE2__)
#include <emmintrin.h>
#endif
enum { P=W+80,NPIX=(H+80)*P,B=40*P+40 };
_Static_assert(W==640 && H==360,"glow tile geometry");
typedef uint64_t wide;
static wide groups[4][H+40],light[NPIX],blur[NPIX];
static wide occupied_rows[H+40],dirty[H+40],possible[H];
static uint32_t gain[W*H];
static const unsigned threshold=700;
#include "arms.h"
static void mark_span(int y,int left,int right,unsigned pixel){
    if((pixel>>16)+((pixel>>8)&255)+(pixel&255)>=threshold)
        possible[y]|=((wide)2<<((right-1)/16))-((wide)1<<(left/16));
}
/* A tap carries 3 disjoint 16-bit channels. 800*63=50400, so complete
   sums fit exactly even for a pure-white scene. Outside is zero. */
static inline wide bright(uint32_t p) {
    unsigned r=p>>16,g=(p>>8)&255,b=p&255;
    if(r+g+b<threshold)return 0;
    return ((wide)(r>192?r-192:0)<<32)|((wide)(g>192?g-192:0)<<16)|(b>192?b-192:0);
}
static inline wide around(const wide *p){
    return p[-2]|p[-1]|p[0]|p[1]|p[2];
}
static inline wide support(const wide *p){
    wide b=0;
    for(int j=-17;j<=17;j++)b|=p[j];
    wide m=b|(b<<1)|(b>>1);
    return m|(around(p-3)>>2)|(around(p+3)<<2);
}
/* Track possible highlights while rendering spans. Earlier bright spans can
   be covered later. Inspect the final packed color for every candidate tile.
   A previous tile also participates, so moving lights leave no ghost. */
static void glow_trace(int top,int bottom){
    for(int y=top;y<bottom;y++){
        wide *row=light+B+y*P;
        const uint32_t *src=pixels+W*y;
        wide occupied=0,delta=0,q0=0,q1=0,q2=0,q3=0;
        wide inspect=possible[y]|occupied_rows[y+20];
        while(inspect) {
            int lane=__builtin_ctzll(inspect);
            wide bit=(wide)1<<lane;
            inspect&=inspect-1;
            int x=lane*16;
            wide seen=0,diff[4]={0};
            if(possible[y]&bit){
                for(int g=0;g<4;g++){
                    wide d=0;
                    for(int i=x+4*g;i<x+4*(g+1);i++){
                        wide u=bright(src[i]);
                        d|=u^row[i];
                        row[i]=u;
                        seen|=u;
                    }
                    diff[g]=d;
                }
            }else{
                for(int g=0;g<4;g++)for(int j=0;j<4;j++)diff[g]|=row[x+4*g+j];
                memset(row+x,0,16*sizeof(wide));
            }
            if(seen)occupied|=bit;
            if((diff[0]|diff[1]|diff[2]|diff[3])){
                delta|=bit;
                if(diff[0])q0|=bit;
                if(diff[1])q1|=bit;
                if(diff[2])q2|=bit;
                if(diff[3])q3|=bit;
            }
        }
        occupied_rows[y+20]=occupied;
        dirty[y+20]=delta;
        groups[0][y+20]=q0;groups[1][y+20]=q1;
        groups[2][y+20]=q2;groups[3][y+20]=q3;
    }
}
static void glow_square(int top,int bot) {
    const wide *l=light+B;
    wide *v=blur+B;
    int begin=top?top:-2,end=bot<H?bot:H+2;
    /* The shared plane persists while the current renderer is active.
       Update each touched cell once, then join before crossing a seam.
       Changed source groups at either outer edge can alter a neighbor. */
    for(int y=begin;y<end;y++){
        wide t=around(dirty+y+20);
        if(!t)continue;
        t=(t<<1)|around(groups[0]+y+20)|(around(groups[3]+y+20)<<2);
        while(t){
            int x=(__builtin_ctzll(t)-1)*16;
            t&=t-1;
            for(int j=0;j<16;j++)v[y*P+x+j]=square(l+y*P+x+j);
        }
    }
}
static inline uint32_t stored_glow(wide sum){
    return (uint32_t)(((sum>>9)&127)|((sum>>17)&0x7f00)|((sum>>25)&0x7f0000));
}
static inline uint32_t saturate_rgb(uint32_t col,uint32_t inc){
    uint32_t result=0;
    for(int k=0;k<24;k+=8){
        unsigned v=((col>>k)&255)+((inc>>k)&255);
        result|=(v>255?255u:v)<<k;
    }
    return result;
}
static inline void composite(uint32_t *out,const uint32_t *src,const uint32_t *g){
#if defined(__SSE2__)
    for(int j=0;j<16;j+=4){
        __m128i a=_mm_loadu_si128((const __m128i*)(src+j));
        __m128i b=_mm_loadu_si128((const __m128i*)(g+j));
        _mm_storeu_si128((__m128i*)(out+j),_mm_adds_epu8(a,b));
    }
#else
    for(int j=0;j<16;j++)out[j]=saturate_rgb(src[j],g[j]);
#endif
}
static void glow_combine(int top,int bot){
    const wide *v=blur+B;
    /* Cache the unsaturated ADDITION, not the old frame. Underlying
       pixels always come from this tick, even if the glow is static. */
    for(int y=top;y<bot;y++){
        wide changed=reach(y+20);
        wide lit=support(occupied_rows+y+20);
        wide todo=changed & (((wide)1<<40)-1);
        while(todo){
            int x=__builtin_ctzll(todo)*16;
            todo&=todo-1;
            uint32_t *g=gain+y*W+x;
            if(!(lit&((wide)1<<(x/16))))memset(g,0,16*sizeof(uint32_t));
            else for(int j=0;j<16;j++)g[j]=stored_glow(row_major(v+y*P+x+j));
        }
        for(int x=0;x<W;x+=16)
            composite(pixels+y*W+x,pixels+y*W+x,gain+y*W+x);
    }
}

/* Dense reference used only for --glow --check. It recomputes the box
 * sum and all 32 offsets at every pixel without any temporal state. */
static int glow_reference(void) {
    wide *source=calloc(NPIX,sizeof(wide)),*tmp=calloc(NPIX,sizeof(wide));
    if (!source||!tmp) {free(source);free(tmp);return 0;}
    wide *a=source+B,*b=tmp+B;
    for(int y=0;y<H;y++)for(int x=0;x<W;x++)a[y*P+x]=bright(reference[y*W+x]);
    for(int y=-15;y<H+15;y++)for(int x=-15;x<W+15;x++){
        wide total=0;
        for(int dy=-2;dy<=2;dy++)for(int dx=-2;dx<=2;dx++)total+=a[(y+dy)*P+x+dx];
        b[y*P+x]=total;
    }
    for(int y=0;y<H;y++)for(int x=0;x<W;x++){
        wide total=0;
        for(int i=0;i<32;i++)total+=b[(y+coord[i][1])*P+x+coord[i][0]];
        uint32_t inc=(uint32_t)((total&65535)/512) |
            (uint32_t)(((total>>16)&65535)/512<<8) |
            (uint32_t)(((total>>32)&65535)/512<<16);
        reference[y*W+x]=saturate_rgb(reference[y*W+x],inc);
    }
    free(tmp);free(source);return 1;
}
