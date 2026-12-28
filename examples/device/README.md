# Convert a stereo block to device PCM

[pcm.zm](pcm.zm) selects a supported 16-bit output format and converts two planes of floating-point samples into a device buffer. It ramps the gain, mixes to mono when needed, clips to the signed 16-bit range and writes stereo samples in left, right order. Both programs below use synthetic input. Neither opens a stream, records audio, changes settings or plays sound.

## Run offline

From this folder, run the VM example. It returns `960` for 480 stereo frames. The VM uses the four stand-in functions at the top of the source.

~~~sh
zmath run pcm.zm
~~~

If this folder already contains `pcm.h`, proceed to compilation. Otherwise generate it once with ZMath Code 0.1.13 or later. Keep the quoted binding list intact in PowerShell.

~~~sh
zmath emit-host pcm.zm -o pcm.h --bind "formats,left:f32,right:f32,write_pcm:i16"
~~~

After editing `pcm.zm`, regenerate in a clean folder with the same header name. The compiler protects existing files from replacement.

### Windows with Zig and PowerShell

~~~powershell
zig cc -std=c17 -O2 -ffp-contract=off check.c -o check.exe
.\check.exe
~~~

### Linux or macOS with a C compiler

~~~sh
cc -std=c17 -O2 -ffp-contract=off check.c -o check -lm
./check
~~~

[check.c](check.c) compares 93,510 sample values across 140 blocks against a separate C reference. It also checks the 16 combinations of supported flags, disconnected devices, oversized blocks, truncated buffers, nonfinite samples and guard values. An error late in a block must leave the entire destination unchanged.

## Optional read-only Windows probe

~~~powershell
zig cc -std=c17 -O2 -ffp-contract=off probe.c -o probe.exe -lwinmm
.\probe.exe
~~~

[probe.c](probe.c) enumerates up to 32 playback devices using `waveOutGetNumDevs` and `waveOutGetDevCapsW`. Only the `dwFormats` flags reach ZMath. Within the first compatible device, `choose` prefers stereo over mono and 48 kHz over 44.1 kHz within either layout. A missing format is a valid result. These legacy flags describe advertised capabilities and cannot establish whether a stream will open.

A match selects the format for ten milliseconds of synthetic input. The program reports only the selected rate, channel count and frames converted. No device names are printed.

## Use in an audio callback

Choose the format outside the callback. Supply the selected WinMM flag to [device.h](device.h) with two float arrays at the chosen sample rate. The adapter does no resampling. For a 10 ms stereo block at 48 kHz, a unity-gain call looks like this.

~~~c
/* left and right each hold 480 floats. out holds 960 int16_t samples. */
zmh_result r = pcm_fill(32768, 480, 1000, 1000, left, 480, right, 480, out, 960);
if (r.error) {
    /* This host chooses silence on failure. */
    memset(out, 0, 960 * sizeof *out);
}
~~~

- Supply 1 to 2,048 frames per call. All capacities count elements. Keep buffers valid and synchronized for the entire call.
- Gain uses thousandths from 0 through 4,000. Pass the previous block's final gain as `start`. The first frame takes one step toward `target` and the last reaches it.
- For mono, ZMath averages the channels before applying gain. It scales by 32,768, rounds ties away from zero and saturates to −32,768 through 32,767.
- The generated function writes directly to 8 KiB of stack scratch space. `pcm_fill` copies completed samples only after success. Check `r.error` before reading the sample count in `r.value`. The host owns the audio stream, deadlines and failure policy.
