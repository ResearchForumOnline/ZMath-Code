# Work directly on native buffers

Generate both headers from this directory. The included check.c exercises them without a network connection, device permissions or model download. Use a clean directory for generated files.

~~~sh
zmath emit-host attention.zm -o attention.h --bind query:f32,key:f32,value:f32,acc:f64,put:f64
zmath emit-host meter.zm -o meter.h --bind sample:i16,pixel:u8
cc -std=c17 -O2 -ffp-contract=off check.c -o check -lm
./check
~~~

On Windows you can use Zig with `zig cc` in place of `cc`, write `check.exe` and run `.\check.exe`. The same source builds as C++11. The fallback functions in the .zm files are for checking control flow in the VM. Bind the actual buffers for data processing.

## One decoding step

[attention.zm](attention.zm) computes scaled dot-product attention for one query over the visible prefix of one key and value head. It rescales the running sum when the peak changes, avoiding exponential overflow and intermediate storage proportional to the sequence length. The caller decides which rows are visible. Supply contiguous row-major keys and values with a single query vector. Bind both acc and put to the same private scratch array of width doubles. Read the result only after success.

This example supports head widths 1 through 256 and at most 12,000 visible key cells per call, subject to the instruction budget. The test compares 258 shapes against an independent two-pass calculation, including extreme logits. An extra row containing NaNs checks that later tokens stay masked. An attention head is one operation in a language model. Tokenization, projection weights, model loading, scheduling and the rest of the network belong to the caller.

## Rendering audio

[meter.zm](meter.zm) reads a mono signed 16-bit PCM block and writes a connected waveform to a grayscale image. It returns the root mean square of the normalized samples. Supply one sample per column and an image stride in bytes, at least as wide as the image. The extra bytes at the end of each row remain untouched. The driver or audio library owns capture, the host owns synchronization and display. Discard the back buffer if the function returns an error.

For the full binding contract see [Native host modules](../../docs/NATIVE-HOST.md).
