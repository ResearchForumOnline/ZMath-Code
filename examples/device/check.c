/* Offline PCM tests. No OS APIs or device required. */
#include <float.h>
#include <stdio.h>
#include "device.h"

#define CHECK(expr) do { if (!(expr)) { \
    fprintf(stderr, "Failed line %d: %s\n", __LINE__, #expr); return 1; \
} } while (0)

static int simulated(void *ctx, int64_t index, int64_t *flags) {
    if (!ctx || index != 0) return 0;
    *flags = *(const int64_t *)ctx;
    return 1;
}

static int check_formats(void) {
    int64_t flags;
    const int64_t preference[] = {32768, 2048, 16384, 1024};
    zmi_pcm_ports ports = {&flags, simulated, {NULL, 0}, {NULL, 0}, {NULL, 0}};
    for (int mask = 0; mask < 16; ++mask) {
        int64_t expected = 0;
        flags = 0x80000001; /* Other bits must not select a format. */
        for (int j = 3; j >= 0; --j) {
            if (mask & (1 << j)) {
                flags |= preference[j];
                expected = preference[j];
            }
        }
        zmh_result mode = zmh_pcm_choose(&ports, 0);
        CHECK(!mode.error && mode.value == expected);
        if (expected) {
            zmh_result rate = zmh_pcm_sample_rate(&ports, expected);
            zmh_result channels = zmh_pcm_channels(&ports, expected);
            CHECK(!rate.error && rate.value == (expected >= 16384 ? 48000 : 44100));
            CHECK(!channels.error && channels.value ==
                (expected == 2048 || expected == 32768 ? 2 : 1));
        }
    }
    flags = -1;
    CHECK(zmh_pcm_choose(&ports, 0).error == ZMH_ASSERT);
    flags = INT64_C(4294967296);
    CHECK(zmh_pcm_choose(&ports, 0).error == ZMH_ASSERT);
    CHECK(zmh_pcm_choose(&ports, -1).error == ZMH_ASSERT);
    CHECK(zmh_pcm_choose(&ports, 1).error == ZMH_CALLBACK);
    ports.on_formats = NULL;
    CHECK(zmh_pcm_choose(&ports, 0).error == ZMH_CALLBACK);
    CHECK(zmh_pcm_sample_rate(&ports, 0).error == ZMH_ASSERT);
    return 0;
}

/* Independent reference uses a convex blend and half-away-from-zero rounding. */
static int16_t reference(double x) {
    double scaled = x * 32768.0;
    if (scaled <= -32768.0) return -32768;
    if (scaled >= 32767.0) return 32767;
    return (int16_t)(scaled < 0.0 ? ceil(scaled - 0.5) : floor(scaled + 0.5));
}

static int compare(int mode, int channels, int frames, int start, int target) {
    float l[2048], r[2048];
    int16_t output[4098];
    const int count = frames * channels;
    for (int i = 0; i < frames; ++i) {
        l[i] = (float)((i * 47) % 256 - 128) / 64.0f;
        r[i] = (float)((i * 13) % 256 - 128) / 128.0f;
    }
    l[0] = FLT_MAX;
    r[0] = -FLT_MAX;
    if (frames > 1) {
        l[1] = 1.0f / 65536.0f;
        r[1] = -l[1];
    }
    /* Guard samples on both sides, including unused destination capacity. */
    for (int i = 0; i < 4098; ++i) output[i] = 10137;
    zmh_result result = pcm_fill(mode, frames, start, target, l, frames, r, frames,
                                 output + 1, 4096);
    CHECK(!result.error && result.value == count);
    CHECK(output[0] == 10137);
    for (int i = 0; i < frames; ++i) {
        double gain = ((frames - 1 - i) * start + (i + 1) * target) / (frames * 1000.0);
        if (channels == 1) {
            double mean = (double)l[i] / 2.0 + (double)r[i] / 2.0;
            CHECK(output[i + 1] == reference(mean * gain));
        } else {
            CHECK(output[2 * i + 1] == reference((double)l[i] * gain));
            CHECK(output[2 * i + 2] == reference((double)r[i] * gain));
        }
    }
    for (int i = count + 1; i < 4098; ++i) CHECK(output[i] == 10137);
    return 0;
}

static int check_failure(void) {
    float l[4] = {0.75f, 0.25f, -0.5f, 1.0f};
    float r[4] = {-0.25f, -0.75f, 0.5f, -1.0f};
    int16_t out[8] = {101, 102, 103, 104, 105, 106, 107, 108};
    int16_t before[8];
    memcpy(before, out, sizeof out);
    /* Several failures happen after samples have been written to scratch. */
    CHECK(pcm_fill(32768,4,0,1000,l,4,r,4,out,7).error == ZMH_INDEX);
    CHECK(pcm_fill(32768,4,0,1000,l,4,r,3,out,8).error == ZMH_INDEX);
    CHECK(pcm_fill(16384,4,0,1000,l,3,r,4,out,8).error == ZMH_INDEX);
    CHECK(pcm_fill(32768,4,0,1000,NULL,4,r,4,out,8).error == ZMH_INPUT);
    CHECK(pcm_fill(32768,4,0,1000,l,4,r,4,NULL,8).error == ZMH_INPUT);
    CHECK(pcm_fill(32768,4,0,1000,l,4,r,SIZE_MAX,out,8).error == ZMH_INPUT);
    CHECK(pcm_fill(32768,4,-1,1000,l,4,r,4,out,8).error == ZMH_ASSERT);
    CHECK(pcm_fill(32768,4,0,4001,l,4,r,4,out,8).error == ZMH_ASSERT);
    CHECK(pcm_fill(32768,0,0,1000,l,4,r,4,out,8).error == ZMH_ASSERT);
    CHECK(pcm_fill(32768,2049,0,1000,l,4,r,4,out,8).error == ZMH_ASSERT);
    CHECK(pcm_fill(32768+2048,4,0,1000,l,4,r,4,out,8).error == ZMH_ASSERT);
    r[3] = NAN;
    CHECK(pcm_fill(32768,4,0,1000,l,4,r,4,out,8).error == ZMH_INPUT);
    r[3] = INFINITY;
    CHECK(pcm_fill(16384,4,0,1000,l,4,r,4,out,8).error == ZMH_INPUT);
    CHECK(memcmp(before, out, sizeof out) == 0);
    return 0;
}

int main(void) {
    const int modes[] = {32768, 2048, 16384, 1024};
    const int sizes[] = {1, 2, 17, 128, 441, 480, 2048};
    const int gains[][2] = {{1000,1000}, {0,1000}, {4000,0}, {200,3400}, {0,0}};
    int samples = 0;
    CHECK(!check_formats());
    for (int m = 0; m < 4; ++m) {
        for (int n = 0; n < 7; ++n) {
            for (int g = 0; g < 5; ++g) {
                int channels = m < 2 ? 2 : 1;
                CHECK(!compare(modes[m], channels, sizes[n], gains[g][0], gains[g][1]));
                samples += channels * sizes[n];
            }
        }
    }
    CHECK(!check_failure());
    printf("16 capability masks, 140 blocks, %d PCM samples and error paths passed.\n", samples);
    return 0;
}
