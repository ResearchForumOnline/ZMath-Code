/* Build with the two headers generated in README.md. C17 or C++11.
 * Copyright 2026 Shafaet Brady Hussain. Apache-2.0. */
#include <stdio.h>
#include <math.h>
#include <string.h>
#include "attention.h"
#include "meter.h"
#define REQUIRE(ok) do { if (!(ok)) {fprintf(stderr,"failed at line %d\n",__LINE__);return 1;} } while(0)

static int check_attention(int rows,int width,int extreme) {
    float q[256], k[12001], v[12001];
    double scratch[256], ref[12000];
    const int count=rows*width;
    for(int i=0;i<width;++i) {
        q[i]=(float)(cos(i+rows)*(extreme?1e6:0.83));
        scratch[i]=NAN;
    }
    for(int i=0;i<count;++i) {
        k[i]=(float)sin(i+width*0.1);
        v[i]=(float)(0.6*cos(i+0.03*rows));
    }
    /* A masked future entry would make any accidental extra read fail. */
    k[count]=NAN;
    v[count]=NAN;
    zmi_attention_ports p={NULL,{q,(size_t)width},{k,(size_t)count+1},
        {v,(size_t)count+1},{scratch,(size_t)width},{scratch,(size_t)width}};
    zmh_result result=zmh_attention_attention(&p,rows,width);
    REQUIRE(!result.error && result.value==width);
    /* Independent two-pass reference, retaining every score. */
    double peak=0.0,total=0.0;
    for(int t=0;t<rows;++t) {
        double score=0.0;
        for(int i=0;i<width;++i) score+=(double)q[i]*k[t*width+i];
        ref[t]=score/sqrt((double)width);
        if(!t || peak<ref[t]) peak=ref[t];
    }
    for(int t=0;t<rows;++t) {
        ref[t]=exp(ref[t]-peak);
        total+=ref[t];
    }
    for(int i=0;i<width;++i) {
        double wanted=0.0;
        for(int t=0;t<rows;++t) wanted+=ref[t]*v[t*width+i];
        REQUIRE(fabs(scratch[i]-wanted/total)<1e-9);
    }
    p.buf_value.len=(size_t)(count-1);
    REQUIRE(zmh_attention_attention(&p,rows,width).error==ZMH_INDEX);
    p.buf_value.len=(size_t)count;
    k[0]=NAN;
    REQUIRE(zmh_attention_attention(&p,rows,width).error==ZMH_INPUT);
    REQUIRE(zmh_attention_attention(&p,0,width).error==ZMH_ASSERT);
    return 0;
}

static int check_meter(void) {
    int16_t data[512];
    uint8_t pixels[40*520];
    memset(pixels,19,sizeof pixels);
    double energy=0.0;
    for(int i=0;i<512;i++) {
        data[i]=(int16_t)(i*127-32768);
        double x=data[i]/32768.0;
        energy+=x*x;
    }
    zmi_meter_ports p={NULL,{data,512},{pixels,sizeof pixels}};
    zmh_result r=zmh_meter_paint(&p,512,32,520);
    REQUIRE(!r.error && fabs(r.real-sqrt(energy/512))<1e-13);
    for(int y=0;y<32;y++) for(int x=0;x<520;x++) {
        int a=x<512 ? (32767-data[x])*31/65535 : 0;
        int b=x>0 && x<512 ? (32767-data[x-1])*31/65535 : a;
        int expected=x>=512?19:(y>=a && y<=b)?255:y==16?48:0;
        REQUIRE(pixels[y*520+x]==expected);
    }
    REQUIRE(zmh_meter_pixel(&p,0,256).error==ZMH_ARITHMETIC);
    REQUIRE(zmh_meter_pixel(&p,0,-1).error==ZMH_ARITHMETIC);
    REQUIRE(zmh_meter_pixel(&p,-1,3).error==ZMH_INDEX);
    REQUIRE(zmh_meter_pixel(&p,sizeof pixels,3).error==ZMH_INDEX);
    REQUIRE(zmh_meter_sample(NULL,0).error==ZMH_INPUT);
    REQUIRE(zmh_meter_paint(&p,512,32,510).error==ZMH_ASSERT);
    return 0;
}

int main(void) {
    for(int w=1;w<=256;w++)
        REQUIRE(!check_attention(1+(w*31)%(12000/w),w,(w%7)==0));
    REQUIRE(!check_attention(12000,1,0));
    REQUIRE(!check_attention(1,1,1));
    REQUIRE(!check_meter());
    puts("258 attention shapes, masked rows, PCM, 16640 pixel and padding bytes, invalid inputs passed");
    return 0;
}
