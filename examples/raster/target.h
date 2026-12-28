/* Host storage and submission. Coverage and shading live in raster.zm. */
#ifndef RASTER_TARGET_H
#define RASTER_TARGET_H
#include <stdint.h>
#include <stddef.h>
#include "raster.h"

typedef struct {
    int width, height, stride;
    zmi_raster_ports ports;
} target;

/* counts are actual array lengths: depth elements and RGB bytes respectively */
static target bind_target(int width, int height, int stride,
                          int32_t *depth, size_t count, uint8_t *rgb, size_t bytes) {
    target t = {width, height, stride,
                {NULL, {depth, count}, {depth, count}, {rgb, bytes}}};
    return t;
}

/* Use a private back buffer. A failed draw can leave partial output. */
static zmh_result draw(target *t, const int64_t vertices[18]) {
    if (t->width < 1 || t->width > 4096 || t->height < 1 || t->height > 4096) {
        zmh_result invalid = {ZMH_INPUT, 0, 0, 0};
        return invalid;
    }
    zmh_span v = {vertices, 18};
    zmh_result total = {ZMH_OK, 0, 0, 0};
    const int rows = 4096 / t->width;
    for (int y = 0; y < t->height; y += rows) {
        int n = t->height - y;
        if (n > rows) n = rows;
        zmh_result r = zmh_raster_strip(&t->ports, t->width, t->height, t->stride, y, n, v);
        if (r.error) return r;
        total.value += r.value;
    }
    return total;
}
#endif
