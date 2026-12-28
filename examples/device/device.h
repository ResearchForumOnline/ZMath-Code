/* C17 or C++11. Include the generated pcm.h from your build directory. */
#ifndef ZMATH_DEVICE_PCM_ADAPTER_H
#define ZMATH_DEVICE_PCM_ADAPTER_H
#include "pcm.h"

/* Sizes are element counts. A successful call returns the number of
 * interleaved int16_t samples. An error leaves the destination untouched.
 * The caller owns all arrays and must supply accurate lengths. */
static inline zmh_result pcm_fill(int64_t mode, int64_t frames,
                                  int64_t start, int64_t target,
                                  const float *left, size_t nl,
                                  const float *right, size_t nr,
                                  int16_t *out, size_t capacity) {
    int16_t scratch[2048 * 2];
    const size_t limit = sizeof scratch / sizeof scratch[0];
    const size_t available = capacity < limit ? capacity : limit;
    const zmh_result invalid = {ZMH_INPUT, 0, 0, 0.0};
    if (!out) return invalid;
    /* Discovery runs separately. No OS callback is bound while rendering. */
    const zmi_pcm_ports ports = {
        NULL, NULL, {left, nl}, {right, nr}, {scratch, available}
    };
    zmh_result r = zmh_pcm_render(&ports, mode, frames, start, target);
    if (r.error) return r;
    if (r.value <= 0 || (uint64_t)r.value > available) return invalid;
    memcpy(out, scratch, (size_t)r.value * sizeof scratch[0]);
    return r;
}
#endif
