/* C17 / C++11 reference tests for the generated block.h. Apache-2.0.
 * The signed V14 table follows ZMath Code 0.1.13, zmath spec, payload order.
 * See README.md for V14 attribution and encoding details. */
#include <float.h>
#include <math.h>
#include <stdint.h>
#include <stdio.h>
#include "block.h"

#define CHECK(test) do { if (!(test)) { \
    fprintf(stderr, "check failed on line %d: %s\n", __LINE__, #test); return 1; \
} } while (0)

/* Deliberately independent of the generated encoder. */
static const int16_t words[32] = {
    3629,7257,6325,4461,733,1465,2929,5857,
    6458,2894,4002,1658,5578,4782,7270,502,
    15882,9114,11602,10806,14726,12382,13490,9926,
    10525,13453,14917,15649,11921,10057,9125,12753
};

enum { WIDTH=512, HIDDEN=2048, CELLS=4096 };
static float x[WIDTH], gain[WIDTH], scales[2*HIDDEN+WIDTH], out[HIDDEN+1];
static double scratch[WIDTH+HIDDEN+1];
static int16_t encoded[3*CELLS];
static int raw[3*CELLS];
static long double dense[3*CELLS], normalized[WIDTH], gated[HIDDEN];
static int checked_outputs;
static long double largest_relative;

static zmi_block_ports ports(int n, int h) {
    zmi_block_ports p = {
        NULL, {x,(size_t)n}, {gain,(size_t)n}, {encoded,(size_t)(3*n*h)},
        {scales,(size_t)(2*h+n)}, {scratch,(size_t)(n+h)},
        {scratch,(size_t)(n+h)}, {out,(size_t)n}
    };
    return p;
}

static int matches(float got, long double want) {
    const long double scale = fmaxl(1.0L, fabsl(want));
    const long double relative = fabsl((long double)got - want) / scale;
    if (relative > largest_relative) largest_relative = relative;
    ++checked_outputs;
    return isfinite(got) && relative <= 2e-6L;
}

/* Compare one real contraction against an independently expanded matrix.
 * The reference starts with plain signed weights and never decodes V14. */
static int run_shape(int n, int h, int kind) {
    const double eps = 1e-5;
    const int cells = n*h;
    if (kind == 1) {
        const int chosen[] = {
            1,-2,3,   4,0,-1,  -2,1,2,   0,1,1,
            2,1,-1,   1,-1,2,   1,0,-3,  -2,2,1,
            1,2,-1,0,   -2,1,0,1,   0,1,-1,2
        };
        CHECK(n == 3 && h == 4);
        x[0]=1.0f; x[1]=-2.0f; x[2]=0.5f;
        gain[0]=1.0f; gain[1]=0.75f; gain[2]=1.5f;
        for (int i=0; i<36; ++i) raw[i]=chosen[i];
        for (int i=0; i<11; ++i) scales[i]=0.25f;
    } else {
        for (int i=0; i<n; ++i) {
            x[i]=kind == 2 ? 0.0f : (float)sin(0.27*i + h);
            gain[i]=(float)(0.75+0.25*cos(i));
        }
        for (int i=0; i<3*cells; ++i)
            raw[i]=((13*i + 7*(i/17) + n + 5*h) % 32) - 16;
        for (int i=0; i<2*h+n; ++i)
            scales[i]=(float)((1.0 + i%7) / 160.0);
    }
    for (int i=0; i<3*cells; ++i) {
        const int row = i < 2*cells ? i/n : 2*h + (i-2*cells)/h;
        encoded[i]=words[raw[i]+16];
        dense[i]=(long double)raw[i] * scales[row];
    }

    zmi_block_ports p=ports(n,h);
    /* The separate GEMV must also work with only its own matrix and space. */
    p.buf_store.len=(size_t)h;
    p.buf_weight.len=(size_t)cells;
    p.buf_row_scale.len=(size_t)h;
    p.buf_work.len=p.buf_put_work.len=(size_t)n;
    out[h]=127.0f;
    zmh_result r=zmh_block_gemv(&p,n,h);
    if (r.error) fprintf(stderr,"GEMV %dx%d error %d line %d\n",n,h,r.error,r.line);
    CHECK(!r.error && r.value==h && out[h]==127.0f);
    for (int j=0; j<h; ++j) {
        long double sum=0;
        for (int i=0; i<n; ++i) sum+=dense[j*n+i]*x[i];
        CHECK(matches(out[j],sum));
    }

    p=ports(n,h);
    long double sq=0;
    for (int i=0; i<n; ++i) sq+=(long double)x[i]*x[i];
    r=zmh_block_rms_norm(&p,n,eps);
    CHECK(!r.error && r.value==n);
    for (int i=0; i<n; ++i) {
        normalized[i]=(long double)x[i]*gain[i]/sqrtl(sq/n+eps);
        CHECK(fabsl(scratch[i]-normalized[i])<1e-12L);
    }
    for (int j=0; j<h; ++j) {
        long double gate=0, up=0;
        for (int i=0; i<n; ++i) {
            gate+=normalized[i]*dense[j*n+i];
            up+=normalized[i]*dense[cells+j*n+i];
        }
        gated[j]=(gate/(1.0L+expl(-gate)))*up;
    }
    for (int i=0; i<n+h; ++i) scratch[i]=NAN;
    scratch[n+h]=239.0;
    out[n]=227.0f;
    r=zmh_block_feed_forward(&p,n,h,eps);
    if (r.error) fprintf(stderr,"FFN %dx%d error %d line %d\n",n,h,r.error,r.line);
    CHECK(!r.error && r.value==n && out[n]==227.0f && scratch[n+h]==239.0);
    for (int i=0; i<n; ++i) {
        long double y=x[i];
        for (int j=0; j<h; ++j) y+=dense[2*cells+i*h+j]*gated[j];
        CHECK(matches(out[i],y));
    }
    if (kind == 1) {
        printf("FFN 3 -> 4 -> 3 = [%.8f, %.8f, %.8f]\n",out[0],out[1],out[2]);
        /* Project this residual into two example logits, with independent buffers. */
        const int16_t head[]={words[18],words[15],words[17],words[14],words[17],words[16]};
        const float scale[]={0.5f,0.5f};
        float logits[2];
        p.buf_activation.data=out;
        p.buf_weight.data=head; p.buf_weight.len=6;
        p.buf_row_scale.data=scale; p.buf_row_scale.len=2;
        p.buf_store.data=logits; p.buf_store.len=2;
        r=zmh_block_gemv(&p,3,2);
        CHECK(!r.error && r.value==2);
        CHECK(matches(logits[0],out[0]-0.5L*out[1]+0.5L*out[2]));
        CHECK(matches(logits[1],0.5L*out[1]-out[0]));
        printf("Two logits = [%.8f, %.8f]\n",logits[0],logits[1]);
    }
    return 0;
}

/* Plan consecutive row tiles using pointer offsets only. One 4096-wide row
 * is the same dot product whether it is in a two-row tile or the tail. */
static int wide_projection(int n, int rows) {
    static float input[8192], g[8192], scale[32], result[33];
    static int16_t matrix[3*8192];
    static double temp[8192];
    static long double ref[32];
    CHECK(n >= 1 && n <= 8192 && rows >= 1 && rows <= 32 && n*rows <= 3*8192);
    long double squares=0.0L;
    for (int i=0; i<n; ++i) {
        input[i]=(float)((i*19+7)%23-11)/13.0f;
        g[i]=(float)(1+(i%4))/4.0f;
        squares+=(long double)input[i]*input[i];
    }
    for (int r=0; r<rows; ++r) {
        scale[r]=(r+1)/512.0f;
        ref[r]=0.0L;
        for (int i=0; i<n; ++i) {
            int q=((i*5+r*7)%32)-16;
            matrix[r*n+i]=words[q+16];
            ref[r]+=(long double)q*scale[r]*input[i];
        }
    }
    zmi_block_ports p = {
        NULL, {input,(size_t)n}, {g,(size_t)n}, {matrix,0}, {scale,0},
        {temp,(size_t)n}, {temp,(size_t)n}, {result,0}
    };
    zmh_result xnorm=zmh_block_rms_norm(&p,n,1e-5);
    CHECK(!xnorm.error && xnorm.value==n);
    for (int i=0; i<n; ++i)
        CHECK(fabsl(temp[i]-(long double)input[i]*g[i]/sqrtl(squares/n+1e-5L))<1e-12L);
    result[rows]=137.0f;
    const int limit=(8192/n<2048 ? 8192/n : 2048);
    for (int r=0; r<rows; r+=limit) {
        int m=rows-r < limit ? rows-r : limit;
        p.buf_weight.data=matrix+r*n; p.buf_weight.len=(size_t)m*n;
        p.buf_row_scale.data=scale+r; p.buf_row_scale.len=(size_t)m;
        p.buf_store.data=result+r; p.buf_store.len=(size_t)m;
        zmh_result run=zmh_block_gemv(&p,n,m);
        if (run.error) fprintf(stderr,"Tile %dx%d error %d line %d\n",n,m,run.error,run.line);
        CHECK(!run.error && run.value==m);
    }
    CHECK(result[rows]==137.0f);
    for (int r=0; r<rows; ++r) CHECK(matches(result[r],ref[r]));
    CHECK(zmh_block_gemv(&p,8192,2).error==ZMH_ASSERT);
    return 0;
}

static int rejection_tests(void) {
    CHECK(!run_shape(3,4,1));
    zmi_block_ports p=ports(3,4);
    const double eps=1e-5;
    #define RUN() zmh_block_feed_forward(&p,3,4,eps)
    #define SHORT(name) do { --p.buf_##name.len; CHECK(RUN().error==ZMH_INDEX); ++p.buf_##name.len; } while (0)
    SHORT(activation); SHORT(gain); SHORT(weight); SHORT(row_scale);
    SHORT(work); SHORT(put_work); SHORT(store);
    CHECK(zmh_block_feed_forward(NULL,3,4,eps).error==ZMH_INPUT);
    CHECK(zmh_block_feed_forward(&p,0,4,eps).error==ZMH_ASSERT);
    CHECK(zmh_block_feed_forward(&p,512,9,eps).error==ZMH_ASSERT);
    CHECK(zmh_block_feed_forward(&p,INT64_MAX,INT64_MAX,eps).error==ZMH_ASSERT);
    CHECK(zmh_block_feed_forward(&p,3,4,0).error==ZMH_ASSERT);
    CHECK(zmh_block_feed_forward(&p,3,4,NAN).error==ZMH_INPUT);
    const int16_t original=encoded[35];
    encoded[35]=0; CHECK(RUN().error==ZMH_ASSERT);
    encoded[35]=-1; CHECK(RUN().error==ZMH_ASSERT);
    encoded[35]=original;
    scales[0]=0; CHECK(RUN().error==ZMH_ASSERT);
    scales[0]=-1; CHECK(RUN().error==ZMH_ASSERT);
    scales[0]=INFINITY; CHECK(RUN().error==ZMH_INPUT);
    scales[0]=0.25f;
    x[0]=NAN; CHECK(RUN().error==ZMH_INPUT);
    x[0]=FLT_MAX;
    scales[0]=FLT_MAX;
    CHECK(zmh_block_gemv(&p,1,1).error==ZMH_ARITHMETIC);
    zmh_result r=zmh_block_silu(NULL,-1000.0);
    CHECK(!r.error && r.real==0.0);
    r=zmh_block_silu(NULL,1000.0);
    CHECK(!r.error && r.real==1000.0);
    return 0;
}

int main(void) {
    for (int code=0; code<16384; ++code) {
        int payload=-1;
        for (int i=0; i<32; ++i) if (words[i]==code) payload=i;
        zmh_result r=zmh_block_unpack(NULL,code);
        if (payload<0) CHECK(r.error==ZMH_ASSERT);
        else CHECK(!r.error && r.value==payload-16);
    }
    CHECK(!rejection_tests());
    CHECK(!run_shape(1,1,0));
    CHECK(!run_shape(32,128,2));
    CHECK(!run_shape(2,2048,0));
    CHECK(!run_shape(512,8,0));
    CHECK(!run_shape(64,64,0));
    for (int i=1; i<=80; ++i) {
        int n=1+(i*37)%256, h=1+(i*11)%(4096/n);
        CHECK(!run_shape(n,h,0));
    }
    CHECK(!wide_projection(768,17));
    CHECK(!wide_projection(4096,5));
    CHECK(!wide_projection(8192,3));
    printf("PASS 86 block tensors, 3 wide projections, %d outputs, 16384 word patterns, invalid buffers and numeric limits\n",
           checked_outputs);
    printf("Maximum error / max(1, abs(reference)) = %.3g\n",(double)largest_relative);
    return 0;
}
