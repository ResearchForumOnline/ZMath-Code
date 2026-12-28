# A V14 feed-forward block for one token

Run a small transformer feed-forward block and a two-logit projection on your CPU. [block.zm](block.zm) computes RMS normalization, three quantized matrix-vector products, a SiLU gate and the residual addition. [check.c](check.c) supplies ordinary arrays and checks the results against a separate dense calculation. All example data are synthetic. No downloaded model or network service is needed.

## Run the example

Work in a copy of this folder. If the starter already includes `block.h`, skip generation and compile directly. Otherwise use ZMath Code 0.1.13 or 0.1.14 with this exact binding list. The emitter expects a new output path.

~~~sh
zmath emit-host block.zm -o block.h --bind "activation:f32,gain:f32,weight:i16,row_scale:f32,work:f64,put_work:f64,store:f32"
~~~

Build the check with a C17 compiler.

~~~sh
cc -std=c17 -O2 -ffp-contract=off -fno-fast-math check.c -lm -o check
./check
~~~

On Windows with Zig and PowerShell, use these commands instead.

~~~powershell
zig cc -std=c17 -O2 -ffp-contract=off -fno-fast-math check.c -lm -o check.exe
.\check.exe
~~~

The same code also builds with `c++ -x c++ -std=c++11 -O2 -ffp-contract=off -fno-fast-math check.c -lm -o check`. Preserve finite-value checks and the order of floating-point operations. The optional command `zmath run block.zm` prints `1` for a small VM self-check. The native program runs the tensor tests using real memory bindings.

## Follow one input

Start with `[1, -2, 0.5]`, gain `[1, 0.75, 1.5]`, epsilon `0.00001` and four hidden channels. Each matrix row in this first example uses a scale of `0.25`. The first three lines should be close to the following.

~~~text
FFN 3 -> 4 -> 3 = [1.13088500, -1.89011002, 0.59268779]
Two logits = [2.37228394, -2.07594013]
PASS 86 block tensors, 3 wide projections, 15700 outputs, 16384 word patterns, invalid buffers and numeric limits
~~~

The check also reports the largest error divided by `max(1, abs(reference))`. Its output tolerance is `2e-6`. The independent reference uses signed integers, expands the matrices and accumulates in `long double`. It does not call the generated decoder. The test includes all-zero inputs, non-square shapes, incomplete last tiles, all 16,384 possible 14-bit words, nonfinite inputs, short buffers and overflow on a float write.

## Use your own arrays

For input width `D` and hidden width `H`, call `zmh_block_feed_forward(&p, D, H, epsilon)`. Look at `ports` in [check.c](check.c) for the C initializer. Each length counts elements. All matrices are contiguous and row-major.

| Port | Element type | Layout for the full block |
| --- | --- | --- |
| `activation` | float | D input values |
| `gain` | float | D learned RMS multipliers |
| `weight` | int16_t | Gate H×D, up H×D, then down D×H |
| `row_scale` | float | H gate scales, H up scales, D down scales, all positive |
| `work` and `put_work` | double | Two views of the **same** D + H element scratch array |
| `store` | float | D output values in a separate array |

Use separate, non-overlapping input, scratch and output allocations. Keep buffers alive throughout the call and use private scratch per concurrent invocation. If `result.error` is nonzero, discard both output and scratch. Earlier writes may already have occurred. On success `result.value` is the number of results.

Each stored weight is a strict ZChip offset-16 V14 word. For a signed integer `q` from −16 through 15, use `v14(q + 16)`. Its effective weight is `q × row_scale`. The `pack5` signed convention would give different values. The host stores one raw word per 16-bit cell. This layout carries five payload bits per weight and uses two bytes per cell. It is an example layout independent of any GGUF file format.

~~~text
n = gain * x / sqrt(mean(x * x) + epsilon)
h = SiLU(Gate @ n) * (Up @ n)
y = x + Down @ h
~~~

Here `*` is elementwise multiplication and `@` is matrix-vector multiplication. The gate uses separate positive and negative branches to avoid exponential overflow. Intermediate sums and scratch use double precision.

## Reuse just one operation

- `zmh_block_rms_norm(&p, D, epsilon)` writes D doubles into scratch. It needs activation, gain and put_work. D ranges from 1 to 8,192. Epsilon must be finite and positive.
- `zmh_block_gemv(&p, D, R)` projects D activations to R outputs without normalization or a residual. Supply D scratch cells, D×R weight words, R scales and R output cells. D ≤ 8,192, R ≤ 2,048 and D×R ≤ 8,192. Both dimensions must be positive.
- For more output rows, advance the weight, scale and output pointers by complete rows. The `wide_projection` test runs widths 768, 4,096 and 8,192. A 4,096-wide matrix with five rows uses three calls covering two rows, two rows and one row. The input stays unchanged.
- The combined `feed_forward` call has a smaller limit to keep all three projections within the native instruction budget. D and H are positive, D ≤ 512, H ≤ 2,048 and D×H ≤ 4,096.

This block has no bias, tokenization, attention, model loader or sampler. The two example logits demonstrate how to chain another projection. They are synthetic scores with no language meaning. No performance or model-quality improvement is claimed.

## License and attribution

Example code uses Apache-2.0. The V14 table in `check.c` selects the raw word column in payload order from Shafaet Brady Hussain, [Quantum Seal V](https://doi.org/10.5281/zenodo.25464668) (2026), [vocabulary data](https://github.com/ResearchForumOnline/research/blob/main/papers/quantum-seal-v-1.0/vocabulary.csv), [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The original table has been reformatted as an integer array. Keep this attribution when redistributing it.
