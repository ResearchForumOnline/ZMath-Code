/* Read-only Windows discovery. No stream, microphone or volume APIs. */
#include <windows.h>
#include <mmsystem.h>
#include <stdio.h>
#include "device.h"

#if WAVE_FORMAT_48S16 != 32768 || WAVE_FORMAT_4S16 != 2048 || \
    WAVE_FORMAT_48M16 != 16384 || WAVE_FORMAT_4M16 != 1024
#error Unexpected WinMM capability constants
#endif

static int output_formats(void *ctx, int64_t index, int64_t *flags) {
    WAVEOUTCAPSW caps;
    if (!ctx || !flags || (uint64_t)index >= *(const UINT *)ctx) return 0;
    if (waveOutGetDevCapsW((UINT_PTR)index, &caps, sizeof caps) != MMSYSERR_NOERROR)
        return 0; /* The device may have disconnected since enumeration. */
    *flags = caps.dwFormats;
    return 1;
}

int main(void) {
    UINT count = waveOutGetNumDevs();
    const zmi_pcm_ports ports = {
        &count, output_formats, {NULL, 0}, {NULL, 0}, {NULL, 0}
    };
    UINT scanned = 0, unavailable = 0;
    /* Deliberate discovery limit. Keep all device names private. */
    for (UINT i = 0; i < count && i < 32; ++i) {
        ++scanned;
        zmh_result mode = zmh_pcm_choose(&ports, i);
        if (mode.error == ZMH_CALLBACK) { ++unavailable; continue; }
        if (mode.error) return 1;
        if (!mode.value) continue;
        zmh_result rate = zmh_pcm_sample_rate(&ports, mode.value);
        zmh_result channels = zmh_pcm_channels(&ports, mode.value);
        if (rate.error || channels.error ||
            (rate.value != 48000 && rate.value != 44100) ||
            (channels.value != 1 && channels.value != 2)) return 1;
        /* Ten milliseconds of synthetic floats, converted in memory only. */
        int frames = (int)(rate.value / 100);
        float left[480], right[480];
        int16_t pcm[960];
        for (int j = 0; j < frames; ++j) {
            left[j] = 0.75f;
            right[j] = -0.25f;
        }
        zmh_result result = pcm_fill(mode.value, frames, 0, 1000,
            left, (size_t)frames, right, (size_t)frames, pcm, 960);
        if (result.error || result.value != frames * channels.value) return 1;
        if (pcm[result.value - 1] != (channels.value == 1 ? 8192 : -8192)) return 1;
        printf("WinMM advertised PCM16, %d Hz, %d channel(s). "
               "Converted %d synthetic frames in memory. No audio played.\n",
               (int)rate.value, (int)channels.value, frames);
        return 0;
    }
    printf("No matching PCM16 format advertised by %u checked output(s). "
           "%u unavailable. No stream opened.\n", scanned, unavailable);
    return 0;
}
