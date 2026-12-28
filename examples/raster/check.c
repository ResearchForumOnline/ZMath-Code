/* C17. Whole-buffer comparison against an independent ray/plane implementation. */
#include <stdio.h>
#include <string.h>
#include "target.h"
#define CHECK(cond) do { if (!(cond)) { \
    fprintf(stderr, "failed line %d: %s\n", __LINE__, #cond); return 1; } } while (0)

enum { CAP = 16384 };
static int32_t depth[CAP], ref_z[CAP];
static uint8_t rgb[CAP*3], ref_rgb[CAP*3];
static int comparisons;

static target setup(int w, int h, int pitch) {
    memset(rgb, 0xa5, sizeof rgb);
    for (int i = 0; i < CAP; ++i) depth[i] = 65535;
    memcpy(ref_rgb, rgb, sizeof rgb);
    memcpy(ref_z, depth, sizeof depth);
    return bind_target(w, h, pitch, depth, CAP, rgb, sizeof rgb);
}

/* A horizontal ray to +X intersects only edges spanning [low_y, high_y).
 * Count intersections strictly to the right. This handles exact boundary
 * samples without using the kernel's incremental edge functions. */
static int inside(const int64_t *v, int64_t x, int64_t y) {
    int odd = 0;
    for (int j = 0; j < 3; ++j) {
        const int64_t *lo = v + j * 6, *hi = v + ((j + 1) % 3) * 6;
        if (lo[1] > hi[1]) { const int64_t *tmp = lo; lo = hi; hi = tmp; }
        if (lo[1] <= y && y < hi[1] &&
            (x - lo[0]) * (hi[1] - lo[1]) < (hi[0] - lo[0]) * (y - lo[1]))
            odd ^= 1;
    }
    return odd;
}

/* Solve one affine attribute plane directly relative to vertex A.
 * Use exact integer differences and round half up. */
static int plane(const int64_t *v, int k, int64_t x, int64_t y, int64_t det) {
    int64_t db = v[6+k] - v[k], dc = v[12+k] - v[k];
    int64_t dx = db * (v[13] - v[1]) - dc * (v[7] - v[1]);
    int64_t dy = dc * (v[6] - v[0]) - db * (v[12] - v[0]);
    int64_t numerator = v[k]*det + dx*(x-v[0]) + dy*(y-v[1]);
    return (int)((2*numerator+det)/(2*det));
}

static int reference(const target *t, const int64_t *v) {
    int64_t det = v[0]*(v[7]-v[13]) + v[6]*(v[13]-v[1]) + v[12]*(v[1]-v[7]);
    if (!det) return 0;
    int writes = 0;
    for (int j = 0; j < t->height; ++j) {
        for (int i = 0; i < t->width; ++i) {
            int x = 16*i+8, y = 16*j+8, p = j*t->stride+i;
            if (!inside(v, x, y)) continue;
            int z = plane(v, 2, x, y, det);
            if (z >= ref_z[p]) continue;
            ref_z[p] = z;
            for (int k = 0; k < 3; ++k)
                ref_rgb[3*p+k] = (uint8_t)plane(v, 3+k, x, y, det);
            ++writes;
        }
    }
    return writes;
}

static int compare(target *t, const int64_t *v) {
    int expected = reference(t, v);
    zmh_result r = draw(t, v);
    if (r.error || r.value != expected ||
        memcmp(rgb, ref_rgb, sizeof rgb) || memcmp(depth, ref_z, sizeof depth)) {
        fprintf(stderr, "case %d, error %d at ZMath line %d, expected %d writes, got %lld\n",
                comparisons, r.error, r.line, expected, (long long)r.value);
        return 1;
    }
    ++comparisons;
    return 0;
}

static uint32_t rng = 271828;
static int next_int(int n) {
    rng = rng * UINT32_C(1664525) + UINT32_C(1013904223);
    return (int)((rng >> 8) % (unsigned)n);
}

int main(void) {
    int64_t a[] = {0,0,30,255,0,0, 128,0,30,255,0,0, 0,128,30,255,0,0};
    int64_t b[] = {128,128,30,0,0,255, 0,128,30,0,0,255, 128,0,30,0,0,255};
    target t = setup(8, 8, 11);
    CHECK(!compare(&t, a));
    CHECK(!compare(&t, b));
    for (int y = 0; y < 8; ++y) for (int x = 0; x < 8; ++x) {
        int p = y*11+x;
        CHECK(depth[p] == 30 && rgb[3*p] == (x+y < 7 ? 255 : 0));
    }
    t = setup(8, 8, 11);
    CHECK(!compare(&t, b));
    CHECK(!compare(&t, a));  /* shared diagonal must have exactly one owner */
    for (int j = 0; j < 3; ++j) a[6*j+3] = 1;
    CHECK(!compare(&t, a));  /* equal depth retains first color */
    CHECK(rgb[0] == 255);
    for (int j = 0; j < 3; ++j) a[6*j+2] = 29;
    CHECK(!compare(&t, a) && rgb[0] == 1);
    int64_t line[] = {0,0,1,1,1,1, 16,16,1,1,1,1, 32,32,1,1,1,1};
    CHECK(!compare(&t, line));
    int64_t big[] = {-524288,-524288,65534,0,255,0, 524288,-524288,65534,129,1,3,
                     0,524288,65534,255,255,255};
    t = setup(4096, 2, 4099);
    CHECK(!compare(&t, big) && depth[4095] == 65534);
    t = setup(1, 4096, 2);
    CHECK(!compare(&t, big) && depth[8190] == 65534);
    t = setup(97, 113, 101);
    CHECK(!compare(&t, big));
    for (int i = 0; i < 480; ++i) {
        int64_t v[18];
        if (i % 4 == 0) t = setup(21, 19, 25);
        for (int j = 0; j < 3; ++j) {
            for (int c = 0; c < 2; ++c)
                v[j*6+c] = (i%3 == 0) ? 16*next_int(25)+8 : next_int(850)-250;
            v[j*6+2] = next_int(65535);
            for (int c = 3; c < 6; ++c) v[j*6+c] = next_int(256);
        }
        CHECK(!compare(&t, v));
    }
    t = setup(8, 8, 8);
    zmh_span input = {a, 18};
    CHECK(zmh_raster_strip(&t.ports, 8, 8, 7, 0, 8, input).error == ZMH_ASSERT);
    CHECK(zmh_raster_strip(&t.ports, 8, 8, 8, 7, 2, input).error == ZMH_ASSERT);
    CHECK(zmh_raster_strip(&t.ports, 4096, 2, 4096, 0, 2, input).error == ZMH_ASSERT);
    input.len = 17;
    CHECK(zmh_raster_strip(&t.ports, 8, 8, 8, 0, 8, input).error == ZMH_ASSERT);
    a[0] = INT64_MIN;
    CHECK(draw(&t, a).error == ZMH_ASSERT);
    a[0] = 0; a[2] = 65535;
    CHECK(draw(&t, a).error == ZMH_ASSERT);
    a[2] = 0; a[17] = 256;
    CHECK(draw(&t, a).error == ZMH_ASSERT);
    CHECK(!memcmp(rgb, ref_rgb, sizeof rgb) && !memcmp(depth, ref_z, sizeof depth));
    a[17] = 0;
    t.ports.buf_depth.len = 0;
    CHECK(draw(&t, a).error == ZMH_INDEX);
    t.ports.buf_depth.len = CAP;
    t.ports.buf_store_rgb.len = 2;
    CHECK(draw(&t, a).error == ZMH_INDEX);
    t.ports.buf_store_rgb.len = sizeof rgb;
    t.ports.buf_store_depth.data = NULL;
    CHECK(draw(&t, a).error == ZMH_INPUT);
    printf("%d whole-buffer comparisons and 10 rejection cases passed.\n", comparisons);
    return 0;
}
