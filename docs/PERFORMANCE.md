# Five V14 workloads on a Windows desktop

21 December 2026 · ZMath Code 0.1.0 · Shafaet Brady Hussain · engineering measurements assisted by OpenAI Codex

## What was faster?

The C17 backend in zmath fast compiled the [same ZMath program](../bench/task.zm) for each stage. On a Core i5-6400, its final build had lower median elapsed times than the three named native controls on all five tasks. C and C++ use the same C-compatible source. The strongest comparison here uses an eight-way update and 16-bit word buffers for the controls, and lossless one-byte states plus SIMD for eligible ZMath vectors. An equally specialized C implementation could implement those transformations too. This is a comparison of programs and compilation paths, not language speed in general.

Each table cell is median milliseconds per request in 15 measured batches. Each process performs 32 requests on 500,000 words each. Clock time includes process launch, input generation, reduction, printing and process exit, divided by 32. Lower is better. A warmup per task is excluded. Every answer must agree across implementations.

| Task | ZMath fast | C17 | C++17 | Rust |
|---|---:|---:|---:|---:|
| All-pairs distance | 1.558 | 1.806 | 1.826 | 2.184 |
| Count mirror pairs | 1.490 | 1.803 | 1.823 | 2.281 |
| Nearest vocabulary center | 1.506 | 1.792 | 1.776 | 2.188 |
| Invalid words after a one-bit change every 17 positions | 1.063 | 1.818 | 1.792 | 2.064 |
| Signed self-dot product | 1.125 | 1.775 | 1.799 | 2.192 |

A second run varied the input length between 450,000 and 550,000 and used a new seed schedule. Its five ZMath medians were 1.562, 1.667, 1.577, 1.122 and 1.165 ms. This ordering held on the second run. There are 4,800 measured requests per implementation across the two batch runs. These are correlated timings on one PC. They are not independent machines.

## What was close or slower?

Fresh-process latency was much closer. The final single-request medians were 14.299–15.082 ms at 500,000 words. In the variable-length run, the distance medians were 18.139 ms for ZMath and 18.164 for C. That tiny difference is inside timing noise. Some paired bootstrap intervals include parity. Do not promise individual wins. The ordinary Go backend lost to precompiled C, C++ and Rust on these same tasks. After adopting one-byte states but before adding SIMD, ZMath also lost four of five batch comparisons to the stronger C and C++ controls.

An earlier nine-trial fresh-process comparison measured Go-native ZMath at about 24–27 ms, Python at 259–298 ms, PHP at 145–157 ms and Node JavaScript / compiled TypeScript around 124–133 ms. This includes interpreter startup. A separate exploratory edit test changed a source constant each time and used 8,192 words. The VM returned results in median 35–41 ms. Python took 62–75 ms. The C, C++ and Rust tools had to recompile. This measures that development cycle, not steady execution. Running from source in an already active process is different.

A supplementary loopback check verified identical 3,407-byte HTML in every response. Nine timed runs of 400 sequential keep-alive requests measured 3,791 requests/s in ZMath preview and 533 in NGINX for Windows. Preview serves one in-memory page. NGINX used its static file handler. The storage path and server capabilities differ. No concurrency, TLS, production deployment or general web-server speed claim follows.

## How it works

Words use the published V14 table. For all-pairs distance, count the ones at each stored bit and sum ones × (n − ones). Mirrors are counted once using complementary histogram bins. The center searches only the 32 legal words, breaking ties toward the lowest payload. zinvalid tests membership. zdot interprets decoded values as signed five-bit integers. These workloads share the same input generator and vocabulary. Most of the common speed gain comes from the representation and input loop, not five unrelated discoveries.

1. A conservative compiler analysis selects a narrow cell when every store is bounded. Unproved values retain signed 64-bit storage.
2. A zero-filled array written only by v14 and at most one fixed single-bit toggle has at most 66 possible cell states. The compiler can retain an index, an initialization flag and a toggle flag, then reconstruct raw signals on demand. Invalid words still count as invalid. This internal representation has different physical resilience from literal 14-bit storage. The external format and its code distance do not change.
3. Counted loops with a suitable bounded multiplicative recurrence can produce eight values independently. Input order, the last state and the scalar remainder are preserved. An eligible fill hoists range checks. Supported x86-64 targets use AVX2 when the compiler enables it, AArch64 uses NEON, and other targets use a scalar path.
4. The native controls in controls.py receive the same eight-way sequence and 16-bit storage. They use optimized arithmetic and native compiler vectorization. The specialized tagged representation and explicit SIMD are features of the tested ZMath backend. All five reductions remain linear in the number of input words.

The results cover deterministic synthetic data. All runs here measured Windows x64, not a Mac or Linux machine. The C and C++ compilers use Zig 0.15.2 with -O3. Rust 1.100.1 uses optimization level 3 and target-cpu=native on the stronger controls. The test machine was shared and not frequency-locked. The development results are exploratory, with iterative tuning on the same family of inputs.

## Reproduce and audit

Start at the repository root. Set ZMATH to an absolute path to a freshly built CLI. Provide Zig, rustc, Node, TypeScript, Python 3.12 and PHP on PATH. ZIG, RUSTC, PHP and TSC can select tool paths. TSC points to the tsc JavaScript entry point. Each command below runs as a separate process.

~~~sh
python bench/compare.py
python bench/controls.py
python bench/match.py --matched --label vector-single
python bench/match.py --matched --fresh --label vector-repeat
python bench/batch.py --label vector
python bench/batch.py --label vector-fresh --fresh --seed 56731
python bench/summary.py build/bench/vector.json build/bench/vector-fresh.json
python bench/edit.py
python bench/web.py
~~~

The web script uses NGINX_BIN for a custom executable. A local benchmark needs no network service. For repeatability, close other jobs. Set ZMATH_FULL_WORDS=1 to disable one-byte vector storage or ZMATH_SCALAR=1 to disable the loop transformation. Test compiler availability and processor support. Tool versions, caches, system load and launch policy affect all results.

[Raw timing records](../bench/results/windows-i5-6400) retain initial, wide, results (16-bit), paired and fresh (unrolled), matched (stronger controls), tagged, batch (before SIMD), vector (final batch), vector-single and vector-repeat (final single). Run summary.py with the final files to obtain per-task paired ratios and percentile intervals. The script resamples complete paired batches 5,000 times. These intervals do not correct for repeated tuning or multiple comparisons. Earlier stages are snapshots, not permanent executable versions.
