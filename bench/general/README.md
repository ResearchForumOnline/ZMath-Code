# General workloads | Protocol 01

[Release selection, rounds 40–44](../../docs/STARTUP.md) · [Compiler follow-up, rounds 04–08](FOLLOWUP.md) · [Original study, rounds 01–03](RESULTS.md)

The [practical protocol](../practical/README.md) defines the score. Each candidate uses its first complete correct run across Windows 2025 x64, Ubuntu 24.04 x64 and macOS 15 Arm64. Preserve every completed round, including losses. Report technical failures separately. After the first hosted candidate freeze the tasks, inputs, reference implementations, flags, common driver, schedule, oracle and timing code. The compiler and ZMath source can improve under the same rules. Development on these workloads precludes claims about unseen tasks.

## Work per request

1. Multiply an 8 by 64 unsigned byte matrix by a 64 by 8 matrix, supplied transposed, per complete 1,024-byte tile. Return the sum of squared entries of all the products. The largest possible total still fits in i64.
2. Stream the two halves of the input, summing absolute differences of corresponding bytes. Ignore a final unmatched byte. This measures memory comparison on cache-sized windows. It cannot measure peak DRAM bandwidth.
3. Count the set bits of a packed bitmap using two threads. The host splits at floor(n/2). A persistent helper and the calling thread both invoke the same kernel and combine their results. Include worker startup and shutdown once per process.
4. Compute the L1 norm of the fourth forward difference of unsigned signal samples. This is an exact five-tap integer stencil. Floating-point math remains outside this test.
5. Count commas and LF bytes outside quotes in a CSV stream. Start outside a field at a row boundary. Quoted commas, embedded LF, escaped double quotes, CRLF, empty fields and UTF-8 occur. Count separators even in the final partial row, without decoding fields or validating malformed CSV. The generator pads a final field so rows occupy 256 bytes. Timed code only gets the bytes and length.

The deterministic 1 MiB inputs come from fixtures.py, with SHA-256 checks in inputs.json. The same C process adapter reads each 450,000 to 550,000 byte window. The start is seed times 104729 modulo available starts, aligned to 256 only on task 5. All programs process the same windows. The seed increases by 137 inside a batch. Each measured answer must agree with the separate NumPy oracle. Alternate data and boundary checks run outside timing.

## Measurements

The archived schedule determines the task order, sizes, seeds and shuffled implementation order. One warm-up precedes 31 batches of 32 requests. Two warm-ups precede 101 single launches. Include process start, file open, reads, computation, output and exit. Divide batch time by 32. Builds, input preparation and validation occur outside timing. A win requires a strictly lower observed median time per request. Each mode has 5 tasks times 3 references times 3 hosts. Keep all samples. Report paired median ratios with 5,000-resample percentile intervals separately. No adjustment for multiple comparisons. Runs on shared hosts experience startup, caching and scheduler noise.

An additional diagnostic uses each of the first 11 measured batch windows in a separate process. Time 64 calls after one warm-up, including the two-thread handshake where applicable. Only this diagnostic excludes file I/O, process startup and thread creation. It never enters the score.

## Build and replay

Use Python 3.12, numpy 2.2.6, ziglang 0.15.2, Go 1.27.5 and a recent stable Rust toolchain. See [workflow](../../.github/workflows/general.yml). Run from the repository root.

~~~sh
python bench/general/host.py
python bench/general/diagnostic.py
~~~

ZMath emits C17. The C17, C++17 and generated code use Zig cc -O3 with its native host configuration. Rust uses opt-level=3, target-cpu=native, panic=abort and no_std. All link the same driver object. The C and C++ sources are distinct and share SIMD helpers. Rust has its own vector code. Compile-time target features choose appropriate paths. Two earlier competitors used a single C-compatible source. These tuned programs cannot establish the fastest possible implementation in any language. No per-language timing exemptions, cached answers or file shortcuts are permitted.

Original work by Shafaet Brady Hussain with OpenAI Codex assistance in design, programming, execution and analysis.
