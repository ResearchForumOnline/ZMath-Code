# Native host modules

The 0.1.15 compiler turns a ZMath module into a self-contained header for C17 and C++11. Use this when the same calculations must run inside a microphone callback, window event or inference loop. The generated functions run in the caller's process without a command shell, VM startup, file I/O, mutable global state or an operating-system permission prompt.

## Start with the Windows example

Run `zmath new desktop DigitLab` in a new location. It creates [a native drawing window](../examples/desktop/README.md), the same [digit classifier](../models/digit.zm) as `zmath q digit`, its 5,120 V14 weights, a generated header, licences and build instructions. The ZMath program chooses ink levels, checks hit targets, drives the layout, reads CPU and available memory counters and classifies nonempty drawings. The C adapter implements four typed callbacks and owns the Windows handles. Unusual drawings can be misclassified. The ordinary interpreter uses deterministic substitutes for the host callbacks.

## Use a pure kernel

~~~sh
zmath emit-host examples/host/score.zm -o score.h
~~~

~~~c
#include "score.h"

int main(void) {
    int64_t input[] = {3, -4}, weights[] = {-5, 2};
    zmh_span a = {input, 2}, b = {weights, 2};
    zmh_result result = zmh_score_raw_score(a, 0, b);
    if (result.error) return 1;
    return result.value == -23 ? 0 : 2;
}
~~~

Save the example as check.c beside score.h. On a system with a C compiler, use `cc -std=c17 -O2 -ffp-contract=off check.c -o check -lm`. Use `-std=c++11` with a C++ compiler. The output stem prefixes all entry points. Choose distinct, simple ASCII module and function names beginning with a letter and containing only letters, digits and single internal underscores. Keep names under 97 characters. Do not reuse a public symbol in the same translation unit.

Parameters follow ZMath declaration order. **i64** maps to int64_t, **f64** to finite double, **z5** to int64_t holding a validated raw codeword, and **vec** to `zmh_span {const int64_t *data; size_t len;}`. Each invocation borrows its input, so keep the data valid and unchanged through the call. Use NULL only with zero length. The sum of all input lengths may be at most 65,536 cells. For zdot both sides must use pack5. Convert ZChip offset-16 values before supplying them.

A function returns `zmh_result {int error, line; int64_t value; double real;}`. Check error first. A zero error makes value available for an integer, typed word or void (zero), and real for an f64. Line zero means validation at the host boundary. Other lines refer to the compiled ZMath source. The engine returns an error if an input, callback, assertion, index, budget or calculation fails. The generated code never calls exit. A callback can have side effects before an error. Stage writes in the application and commit them after a successful call.

## Bind a device reading

Save this portable file as gain.zm. The ordinary VM can exercise the computation without a device.

~~~text
fn sample(channel: i64) -> f64:
    return 0.25

fn level(channel: i64) -> f64:
    assert(channel >= 0 and channel < 2)
    return sqrt(sample(channel))
~~~

~~~sh
zmath call gain.zm level 0
zmath emit-host gain.zm -o gain.h --bind sample
~~~

The first command prints 0.5. The second replaces only the named function body in that header. The generated port type contains a user context followed by the bound callbacks in **source declaration order**. Pass a pointer to that type as the first parameter of each public entry. Use comma-separated names without spaces as the final CLI option. A callback receives its user context, typed parameters, then one output pointer unless the return type is void. Return 1 after writing the result. Missing callbacks and any other return code yield ZMH_CALLBACK when the program reaches that operation.

~~~c
#include "gain.h"
static int read_level(void *ctx, int64_t channel, double *out) {
    if (!ctx || (uint64_t)channel >= 2) return 0;
    *out = ((const double *)ctx)[channel];
    return 1;
}
int main(void) {
    double values[] = {0.0625, 0.25};
    zmi_gain_ports port = {values, read_level};
    zmh_result reading = zmh_gain_level(&port, 0);
    return reading.error || reading.real != 0.25;
}
~~~

A bound function uses the application's callback, even if called from another ZMath function. The application supplies and limits the resources. Bind only narrow operations, such as reading a sample from a particular buffer. Check the buffer bounds and ownership on the host side. Keep callbacks nonblocking in time-sensitive code. The step ceiling cannot interrupt an arbitrary callback. Do not store temporary spans or call back recursively into the same entry.

## Bind audio, pixels or tensors

For a function with the signature `fn sample(i: i64) -> i64`, generate with `--bind sample:i16`. In place of the callback the port struct now contains `buf_sample`, a pointer to const int16_t and an element count. Use the same syntax with a void function taking an index and a value for an output. The compiler derives direction from the function signature. Mix direct buffers and ordinary callbacks in a single comma-separated argument.

| Storage suffix | ZMath value | C element |
|---|---|---|
| u8, i8 | i64 | uint8_t, int8_t |
| u16, u32 | i64 | uint16_t, uint32_t |
| v14 | z5 | uint16_t, validated raw codeword |
| f16, bf16 | f64 | uint16_t, read-only bit pattern |
| i16, i32, i64 | i64 | int16_t, int32_t, int64_t |
| f32, f64 | f64 | float, double |

~~~c
#include "meter.h"
zmh_result render(const int16_t *audio, size_t n, uint8_t *image, size_t bytes) {
    zmi_meter_ports p = {NULL, {audio, n}, {image, bytes}};
    return zmh_meter_paint(&p, 512, 32, 520);
}
~~~

Pass valid, suitably aligned typed arrays with accurate counts. The host must keep them alive and synchronize access. A null buffer or a nonfinite sample reports ZMH_INPUT, an invalid index reports ZMH_INDEX and a write outside the storage range reports ZMH_ARITHMETIC. A valid float write can round to the destination precision. Writes are immediate. Use private scratch space and commit only after checking the result. Direct buffers give access to ordinary memory in the calling process. Keep device handles, kernel requests, volatile registers and GPU mapping on the platform side.

[Try the PCM renderer and attention head](../examples/native/README.md) with real C and C++ test drivers.

## Bind rows with padding

An image can contain extra bytes at the end of each scanline. A model can place its rows on aligned boundaries. Add `:2d` to a storage type to describe the layout once on the host. The program supplies a row and a column for reads. For writes it also supplies a value.

~~~text
fn value(row: i64, col: i64) -> f64:
    return f64(row + col)

fn output(row: i64, col: i64, x: f64):
    assert(row >= 0 and col >= 0)

fn amplify(row: i64, col: i64):
    output(row, col, 2.0 * value(row, col))
~~~

Save the source as `gain2.zm` and run `zmath emit-host gain2.zm -o gain2.h --bind "value:f16:2d,output:f32:2d"`. The port fields are `data, len, rows, cols, stride` in that order. All sizes are in **elements**. For this two-by-two matrix, only the first row has padding.

~~~c
#include "gain2.h"
int main(void) {
    uint16_t src[] = {0x3c00, 0x4000, 0x7e00, 0x4200, 0x4400};
    float dst[4] = {0};
    zmi_gain2_ports p = {NULL, {src,5,2,2,3}, {dst,4,2,2,2}};
    zmh_result r = zmh_gain2_amplify(&p, 1, 1);
    return r.error || dst[3] != 8.0f;
}
~~~

Each accessed port needs positive row and column counts, a stride at least as large as the visible column count and enough storage for the last visible element. Invalid layouts return `ZMH_INPUT` before indexing. Indexing outside the logical shape, including padding, returns `ZMH_INDEX`. One-dimensional bindings retain their original pointer and count layout. As with a linear buffer, an error does not roll back earlier writes.

For `f16` and `bf16` use native-order 16-bit words containing IEEE binary16 or bfloat16 bit patterns. Finite samples widen exactly to binary64. Subnormals and signed zeros are preserved. Infinities and NaNs return `ZMH_INPUT`. Write floating-point results with `f32` or `f64`. For `v14` use one raw codeword per 16-bit element. The compiler checks the entire word, including both high bits. Invalid encodings return `ZMH_V14`. The host still chooses the signed convention. See [the projection example](../examples/views/README.md).

## Read packed V14 weights directly

Bind a function with the signature `fn packed(i: i64) -> z5` as `--bind packed:v14le`. This read-only port uses a little-endian stream of 14-bit words. The first word starts at bit zero. Four consecutive words occupy seven bytes with no gaps. Each tensor begins at a new byte boundary.

Set `ports.buf_packed.data` to the first byte and `ports.buf_packed.len` to the available byte count. The ZMath argument counts words from zero. The last word may share its last byte with padding or the next word. The generated reader checks the precise extent before every access. A negative or incomplete index returns `ZMH_INDEX`. A word outside the 32-word vocabulary returns `ZMH_V14`. Supply an independent logical length when a larger allocation contains unrelated data. Nothing is repaired implicitly.

Use `value5(packed(i)) - 16` **only** when the stored tensor uses the offset-16 convention. The word itself cannot distinguish offset-16 from a signed five-bit interpretation. Existing `v14` ports continue to use one 16-bit storage element per word. Packed ports have no writable or two-dimensional variant. Run `python tests/native_v14le.py` to check every word and alignment in both host languages.

## Shared activations in native projections

The compiler recognizes a read-only inner loop that uses one activation across one or more dot products. Bind both reads to contiguous one-dimensional `f32` ports. Accumulators remain `f64`.

```text
fn signal_at(i: i64) -> f64:
    return 0.0

fn coeff(i: i64) -> f64:
    return 0.0

fn contrast(width: i64, first_row: i64, other_row: i64) -> f64:
    let a = 0.0
    let b = 0.0
    for j in range(width):
        let u = signal_at(j)
        a += u * coeff(first_row + j)
        b += u * coeff(other_row + j)
    return a - b
```

Save as `Contrast.zm` and run `zmath emit-host Contrast.zm -o Contrast.h --bind signal_at:f32,coeff:f32`. The offsets count elements. Compile the header in precise floating-point mode with contraction disabled. The same optimization also handles single rows such as an attention score and paired sums of squared sums and differences. It evaluates both squared branches explicitly, so cancellation and floating-point rounding stay visible.

The compiler checks the input spans, call depth, remaining operation budget and loop step. When the checks pass, the generated loop accumulates in the original order and charges for each instruction and read. When a temporary might be used outside the loop, the final iteration uses the ordinary instructions to restore it. A failed guard or nonfinite sum replays the original checks from the original state, including the source location of an error. No optimization crosses a store or host callback. This change applies to newly generated native headers. Existing executables need a rebuild.

Run `python tests/native_dot.py` with the `ZMATH` and `CC` settings described below. It compares exact outputs and checks exceptional cases in C17 and C++11.

## Native starter projects

Run `zmath new device`, `zmath new raster`, `zmath new inference` or `zmath new views` to create a self-contained project. The compiler generates the header in memory and creates a new directory. It never invokes a system compiler or opens an audio stream. The host program handles device access, storage and presentation. The inference example uses synthetic tensors and includes a separate dense calculation for comparison.

## Limits

- The native header supports integer arithmetic, finite floating-point math, z5 operators, V14 encoding and validation, phase operations, loops, local functions, indexing, dot, zdot and zalign. It supports private vectors created with zeros. It rejects vector returns, printing, the quantum simulator and unsupported built-ins during export.
- A module may contain 32,768 instructions, with at most 256 registers per function. Calls share a one-million-step budget, 64 active frames and up to 8,192 private vector cells. Zeros and reductions charge per cell. A store through an input alias returns ZMH_READ_ONLY. Private vectors are local to the invocation. A module using zeros reserves 64 KiB of scratch stack space in its public entry. Allow room for call frames too.
- Build with two's-complement signed integers and binary64 doubles. Avoid fast-math and contraction when comparing sensitive thresholds. Libm results may differ across architectures. The unit checks include signed wraparound, division overflow, out-of-bounds shifts, invalid words, callback failure, non-finite values, read-only input and concurrent calls.
- For trusted application builds use a clean new output location. The command refuses to overwrite an existing file. The first line identifies the compiler and the hash of the generated body, including the ABI helpers. Treat native code and callbacks as trusted code. Run untrusted projects only in an appropriate isolation environment.

## Verify

Set ZMATH to the built development executable. Run `go test ./...`, `python tests/host.py` and `python tests/native_host.py`. The latter uses CC (for example `zig cc`) and generates C17 and C++11 test libraries in a temporary directory. It checks the same typed cases as other host targets and separately exercises local mutation and error paths. A mismatched signature is a compiler error at the native call site.
