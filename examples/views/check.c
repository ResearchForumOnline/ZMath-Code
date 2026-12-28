/* Compile as C17 or C++11. No half-precision extensions are needed. */
#include "views.h"
#include <stdio.h>
#define CHECK(expr) do { if (!(expr)) { fprintf(stderr,"Line %d failed %s\n",__LINE__,#expr); return 1; } } while (0)

int main(void) {
    /* Two rows of three half-precision values with a padding cell between.
       Row 0 is [1,2,3], row 1 is [4,5,6]. Padding is a NaN sentinel. */
    uint16_t x[]={0x3c00,0x4000,0x4200,0x7e00,0x4400,0x4500,0x4600};
    uint16_t gain[]={0x3f00}; /* bfloat16 0.5 */
    uint16_t w[3]={0}, raw[3]={0};
    uint32_t rgb[5]={0};
    zmi_views_ports ports={
        NULL,{x,7,2,3,4},{gain,1},{w,3,1,3,3},{w,3,1,3,3},
        {rgb,5,2,2,3},{raw,3,1,3,3},{raw,3,1,3,3}
    };
    /* Public constructors and the generated matrix writer share the same
       exact V14 validation. A valid word containing payload 31 means -1. */
    const int values[]={1,31,2};
    for(int i=0;i<3;i++){
        zmh_result word=zmh_views_encode(&ports,values[i]);
        CHECK(!word.error && !zmh_views_save(&ports,0,i,word.value).error);
    }
    zmh_result first=zmh_views_project(&ports,0,0,3);
    zmh_result second=zmh_views_project(&ports,1,0,3);
    CHECK(!first.error && !second.error && first.real==2.5 && second.real==5.5);
    CHECK(zmh_views_activation(&ports,0,3).error==ZMH_INDEX);
    CHECK(!zmh_views_pixel(&ports,1,1,UINT32_MAX).error);
    CHECK(rgb[4]==UINT32_MAX && rgb[2]==0);
    CHECK(zmh_views_pixel(&ports,0,2,9).error==ZMH_INDEX && rgb[2]==0);
    CHECK(zmh_views_pixel(&ports,0,0,-1).error==ZMH_ARITHMETIC);
    CHECK(zmh_views_pixel(&ports,0,0,INT64_C(4294967296)).error==ZMH_ARITHMETIC);
    CHECK(!zmh_views_put_code(&ports,0,2,65535).error);
    CHECK(zmh_views_code(&ports,0,2).value==65535);
    CHECK(zmh_views_put_code(&ports,0,2,65536).error==ZMH_ARITHMETIC && raw[2]==65535);
    CHECK(zmh_views_put_code(&ports,-1,0,1).error==ZMH_INDEX);
    CHECK(zmh_views_put_code(&ports,0,INT64_MAX,1).error==ZMH_INDEX);
    ports.buf_activation.len=6;
    CHECK(zmh_views_activation(&ports,0,0).error==ZMH_INPUT);
    ports.buf_activation.len=7;
    ports.buf_activation.stride=SIZE_MAX;
    CHECK(zmh_views_activation(&ports,0,0).error==ZMH_INPUT);
    ports.buf_activation.stride=0;
    CHECK(zmh_views_activation(&ports,0,0).error==ZMH_INPUT);
    ports.buf_activation.stride=2;
    CHECK(zmh_views_activation(&ports,0,0).error==ZMH_INPUT);
    ports.buf_activation.stride=4;
    ports.buf_activation.rows=SIZE_MAX;
    CHECK(zmh_views_activation(&ports,0,0).error==ZMH_INPUT);
    ports.buf_activation.rows=2;
    ports.buf_activation.len=SIZE_MAX;
    CHECK(zmh_views_activation(&ports,0,0).error==ZMH_INPUT);
    ports.buf_activation.len=7;
    w[1]=0;
    CHECK(zmh_views_project(&ports,0,0,3).error==ZMH_V14);
    CHECK(zmh_views_save(&ports,0,1,0).error==ZMH_V14 && w[1]==0);
    printf("Padded V14 projection %g %g, range and layout checks passed\n",first.real,second.real);
    return 0;
}
