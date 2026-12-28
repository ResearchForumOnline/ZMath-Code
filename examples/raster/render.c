/* A small scene made entirely from projected triangles. No graphics library. */
#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include "target.h"

enum { W = 960, H = 540, WATER = 318 };
static uint8_t pixels[H * W * 3];
static int32_t depths[H * W];
static target canvas;
static int triangles;

typedef struct { int x, y, z, color; } point;
static point p(int x, int y, int z, int color) {
    point q = {x, y, z, color};
    return q;
}

static void triangle(point a, point b, point c) {
    const point q[] = {a,b,c};
    int64_t vertices[18];
    for (int i = 0; i < 3; ++i) {
        int64_t *v = vertices + 6*i;
        v[0] = 16*q[i].x;
        v[1] = 16*q[i].y;
        v[2] = q[i].z;
        v[3] = (q[i].color >> 16) & 255;
        v[4] = (q[i].color >> 8) & 255;
        v[5] = q[i].color & 255;
    }
    zmh_result r = draw(&canvas, vertices);
    if (r.error) {
        fprintf(stderr, "triangle %d, ZMath error %d at line %d\n", triangles, r.error, r.line);
        exit(EXIT_FAILURE);
    }
    ++triangles;
}

static void band(int y, int bottom, int z, int top_color, int bottom_color) {
    point a = p(0,y,z,top_color), b = p(W,y,z,top_color);
    point c = p(W,bottom,z,bottom_color), d = p(0,bottom,z,bottom_color);
    triangle(a,b,c);
    triangle(a,c,d);
}

static void streak(int x, int y, int l, int h, int z, int tint) {
    triangle(p(x-l,y,z,tint), p(x+l,y,z,tint), p(x+l/3,y+h,z,tint));
}

static void peak(int x, int y, int radius, int floor_y, int z, int shade, int light, int haze) {
    point top = p(x,y,z,light), fold = p(x+radius/4,floor_y,z+500,haze);
    triangle(top, fold, p(x+radius,floor_y,z+300,haze));
    top.color = shade;
    fold.color = shade;
    triangle(p(x-radius,floor_y,z+300,haze), top, fold);
}

static point rim(int i) {
    double angle = i * (6.283185307179586 / 64);
    int dy = (int)lround(88*sin(angle));
    int tint = 0xff0000 | ((208-36*dy/88) << 8) | (144-46*dy/88);
    return p(611+(int)lround(88*cos(angle)), 202+dy, 53000, tint);
}

/* The lighter center strip gives the reflected sun a diffuse glow. */
static void lake(int left, int right, int top1, int top2, int bottom1, int bottom2) {
    point a = p(left,WATER,14000,top1), b = p(right,WATER,14000,top2);
    point c = p(right,H,14000,bottom2), d = p(left,H,14000,bottom1);
    triangle(a,b,c);
    triangle(a,c,d);
}

static void boat(void) {
    /* Nearer folded sail in front of the gold sail. Vary depth along the mast. */
    point mast = p(312,225,3400,0xffffe0);
    triangle(mast, p(304,380,2400,0xffda98), p(211,380,2600,0xff8057));
    triangle(mast, p(302,378,2250,0xfff6cc), p(266,363,2200,0xffaa74));
    triangle(p(319,245,3600,0xffebbf), p(317,377,2300,0xff9771), p(399,377,2850,0xe64e68));
    triangle(p(319,245,3100,0xffebbf), p(345,346,2000,0xffb368), p(399,377,2600,0xff715e));
    triangle(p(315,221,1800,0x211942), p(310,395,1600,0x36254e), p(316,395,1700,0x211942));
    triangle(p(316,222,1500,0xffdb86), p(317,237,1500,0xff5149), p(349,230,1500,0xf93758));
    point stern = p(203,387,1100,0x151737), keel = p(235,411,900,0x162044);
    point prow = p(420,382,1200,0x722455), bow = p(388,410,850,0x1c2150);
    triangle(stern,keel,prow);
    triangle(keel,bow,prow);
    triangle(stern, p(208,392,800,0xeb5864), p(415,387,800,0xffb166));
    streak(311,410,112,5,700,0x221e48);
    for (int i = 0; i < 12; ++i)
        streak(306+(i*17%27),419+i*7,77-i*5,3,800, i%2 ? 0x734774 : 0xd76c70);
}

static void scene(void) {
    /* Submit foreground first. Later, farther geometry must stay behind it. */
    boat();
    for (int i = 0; i < 86; ++i) {
        int y = WATER + (i*73)%221;
        int spread = 75 + (y-WATER)/3;
        int x = 611 + (i*53)%(spread*2) - spread;
        streak(x,y,12+(i*19)%67,2+i%4,6000+i,i%3 ? 0xffbd7a : 0xffec9f);
    }
    for (int i = 0; i < 48; ++i)
        streak((i*137)%W,WATER+(i*71)%220,11+(i*13)%50,2,9000+i,0x8273a4);
    lake(0,390,0xa36d92,0xde7890,0x171f48,0x292659);
    lake(390,611,0xde7890,0xffae76,0x292659,0x86436d);
    lake(611,807,0xffae76,0xd37390,0x86436d,0x362b60);
    lake(807,W,0xd37390,0x976793,0x362b60,0x181e44);

    peak(-12,137,351,WATER,17000,0x171e49,0x614475,0x302955);
    peak(958,182,298,WATER,17000,0x272152,0x574575,0x302955);
    peak(143,206,304,WATER,21000,0x403068,0xa95581,0x50386e);
    peak(813,121,254,WATER,22000,0x533970,0xd2607d,0x704172);
    peak(266,138,214,WATER,26000,0x794679,0xdc7880,0x87517e);
    peak(729,222,180,WATER,28500,0x93507b,0xf89784,0xaa5771);
    peak(402,218,267,WATER,30000,0xa5587e,0xffad83,0xcf6b7e);
    peak(536,271,173,WATER,34000,0xe38482,0xffb882,0xe17b74);
    for (int i = 0; i < 64; ++i)
        triangle(p(611,202,53000,0xffeb95),rim(i),rim(i+1));
    for (int i = 0; i < 5; ++i) {
        int x = 470+i*28, y = 168-(i*23)%44;
        point wing = p(x,y,39000,0x582952);
        triangle(wing,p(x-10,y-7,39000,0x442456),p(x-2,y-3,39000,0x442456));
        triangle(wing,p(x+10,y-9,39000,0x442456),p(x+2,y-4,39000,0x442456));
    }
    for (int i = 0; i < 30; ++i)
        streak((i*313+i*i*19)%W,8+(i*31)%86,1+i%2,2,48000,0xf1c2ba);
    band(0,155,60000,0x171840,0xb85b91);
    band(155,WATER,60000,0xb85b91,0xffcb8a);
}

int main(int argc, char **argv) {
    if (argc != 2) { fprintf(stderr, "Usage: render new-file.ppm\n"); return 2; }
    for (int i = 0; i < W*H; ++i) depths[i] = 65535;
    canvas = bind_target(W, H, W, depths, W*H, pixels, sizeof pixels);
    scene();
    for (int i = 0; i < W*H; ++i)
        if (depths[i] == 65535) { fprintf(stderr, "Uncovered pixel %d\n", i); return 1; }
    FILE *file = fopen(argv[1], "wbx");
    if (!file) { perror(argv[1]); return 1; }
    int ok = fprintf(file,"P6\n%d %d\n255\n", W, H) > 0 &&
             fwrite(pixels, 1, sizeof pixels, file) == sizeof pixels;
    if (fclose(file) || !ok) { fprintf(stderr,"Could not finish the image.\n"); return 1; }
    printf("%d triangles, %d x %d pixels, %s\n", triangles, W, H, argv[1]);
    return 0;
}
