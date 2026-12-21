# Five V14 workloads on Windows, Linux and macOS

21 December 2026 · ZMath Code 0.1.0, 0.1.1 and 0.1.2 · Shafaet Brady Hussain · engineering measurements assisted by OpenAI Codex

## Hosted measurements

Shafaet Brady Hussain (2026). [ZMath Code | Six symbols, a compiler and a live website](https://doi.org/10.5281/zenodo.25468550). Working paper, Zenodo. [Archived paper, data, code and BibTeX](https://github.com/ResearchForumOnline/research/tree/main/papers/zmath-code-0.1.2).

[Unrounded medians for every task, run and host](../bench/results/hosted/medians.csv) are available as a CSV. Run `python bench/medians.py` to reproduce it. Savings are calculated from the recorded trial times before rounding for display.

### 0.1.2 on the original tasks

[Run 50710426883](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50710426883) was the first complete run of this build. The [plan in the measured commit](PROTOCOL-012.md) counts a win only when the observed ZMath median is strictly below a reference median. The archived schedules match 0.1.1, down to the order of executables and the printed answers. No timing driver, seed, reference source, compiler flag or warm-up count changed. The measurement workflow changed the version in its label. All four rounds remain available.

| Host | Lower batch medians | Lower launch medians | Batch time saved | Launch time saved |
|---|---:|---:|---:|---:|
| macOS ARM64 | 15/15 | 15/15 | 60.0% to 74.5% | 17.5% to 28.6% |
| Linux x64 | 15/15 | 15/15 | 33.9% to 53.1% | 26.2% to 37.6% |
| Windows x64 | 15/15 | 15/15 | 29.9% to 45.5% | 9.2% to 11.4% |

The ranges use the fastest of the three reference medians for each task. Across all hosts the score was **45/45 in each mode**. Of the underlying paired times, 1,395/1,395 in batches and 4,493/4,545 in fresh launches favored ZMath. Each batch contributes one paired observation per reference. These are correlated measurements of five related V14 tasks. The optimizing path emits C17. The C and C++ reference builds share source and use wider storage. A different implementation could apply the same optimizations.

On macOS, mirror counting took 2.191 ms against C++ at 2.695 ms, and invalid-word counting took 2.074 ms against C at 2.630 ms. The absolute times moved for the references too. To measure the compiler change more directly, a [separate diagnostic](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50710808680) built both versions on a single virtual Apple M1. It used the same recorded inputs, randomized the two versions within pairs, and checked every output. Version 0.1.2 reduced median launch times by 8.3% for mirrors and 6.1% for invalid words. Median batch savings were 38.5% and 43.8% respectively. [All ten outcomes](../bench/results/hosted/versions/results.csv) compare versions only and have no effect on the primary score.

ARM64 code packs 16 tags from doubled 31-bit factors when the modulus allows it. It counts raw tag bins with a validation check and sums byte comparisons in bounded blocks. The loop still carries the full numerical state. Integer output avoids the general-purpose formatter. The [additional interpreter comparisons](../tests/fast.py) cover transition sizes, invalid tails and different generator constants. Run `python bench/version_report.py` to rebuild the separate diagnostic table. With full Git history, the specified toolchain and a Mac, `python bench/mac_versions.py` repeats that diagnostic.

### Earlier runs

**Follow-up on 0.1.1.** The [web-output patch rerun](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50706164929) repeated the expanded protocol without a change to the numeric optimizer. All 45 batch medians again favored ZMath. Median batch times were 32.2% to 62.8% lower than the fastest reference for each task and host, measured as (reference − ZMath) / reference. All 45 paired median time ratios for single launches favored ZMath, with one interval including parity. Two separate time medians on macOS favored a reference. For mirrors C++ took 4.990 ms against 5.255 ms. For invalid words C took 4.737 ms against 4.933 ms. Those same paired comparisons favored ZMath in 69 and 68 of 101 trials respectively. Marginal medians and the median of paired ratios answer different questions. Single-launch results are sensitive to machine load. See [the three patch summaries](../bench/results/hosted).

In the [expanded run](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50704877371) the optimizing backend had lower median times in all 90 comparisons across five tasks, three controls, two modes and three hosts. Each batch handled 32 requests. Timings below are milliseconds per request from 31 batches or 101 single-process launches per task. Each trial used new inputs of 450,000 to 550,000 words. The single reference column is the lowest of the three separate medians. See [all timing summaries and paired intervals](../bench/results/hosted) for every control.

| Host | Task | Batch ZMath | C17 | C++17 | Rust | Single ZMath | Single best reference |
|---|---|---:|---:|---:|---:|---:|---:|
| macOS ARM64 | Distance | 0.529 | 0.879 | 0.864 | 0.936 | 3.618 | 3.839 |
| macOS ARM64 | Mirrors | 0.521 | 0.870 | 0.859 | 0.929 | 3.437 | 3.834 |
| macOS ARM64 | Center | 0.525 | 0.861 | 0.891 | 0.935 | 3.657 | 3.959 |
| macOS ARM64 | Invalid | 0.351 | 0.811 | 0.802 | 1.044 | 3.623 | 3.916 |
| macOS ARM64 | Dot | 0.319 | 0.771 | 0.766 | 0.908 | 3.344 | 4.229 |
| Windows x64 | Distance | 0.537 | 0.698 | 0.700 | 0.835 | 4.187 | 4.470 |
| Windows x64 | Mirrors | 0.54 | 0.689 | 0.692 | 0.831 | 4.226 | 4.503 |
| Windows x64 | Center | 0.545 | 0.707 | 0.708 | 1.013 | 4.31 | 4.608 |
| Windows x64 | Invalid | 0.387 | 0.663 | 0.649 | 0.810 | 4.104 | 4.469 |
| Windows x64 | Dot | 0.379 | 0.662 | 0.633 | 0.849 | 4.153 | 4.489 |
| Linux x64 | Distance | 0.497 | 0.752 | 0.765 | 0.767 | 0.998 | 1.345 |
| Linux x64 | Mirrors | 0.492 | 0.743 | 0.742 | 0.754 | 1.008 | 1.362 |
| Linux x64 | Center | 0.51 | 0.774 | 0.771 | 0.776 | 1.003 | 1.342 |
| Linux x64 | Invalid | 0.334 | 0.738 | 0.741 | 0.756 | 0.847 | 1.343 |
| Linux x64 | Dot | 0.374 | 0.760 | 0.762 | 0.736 | 0.887 | 1.366 |

Those are 16,395 measured requests per implementation across the three hosts, with the same trial schedule on each host. Answers agreed throughout. Median time savings versus the best control range from 21.6% to 58.4% for batches and 5.8% to 36.9% for launches. Each paired 95% bootstrap interval in this run also lay above unity for control time divided by ZMath time. Operating system, hardware and runner load vary together. Timings are rounded.

The [first hosted run](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50703948694) showed lower median times in all batches. On macOS, some single-process controls beat ZMath on tasks 3 and 4. The ARM64 backend now groups four eight-word fills and splits long histogram updates across four independent bins per value. The expanded run used different seeds, repetitions and shared hosts. It cannot isolate the effect of that one change. Run `python bench/host.py` with the dependencies in [the measurement workflow](../.github/workflows/measure.yml). Each program uses the same inputs and must agree on every result. Hosted raw measurements are also attached to each workflow run for the artifact retention period.

## Windows development machine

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

The results cover deterministic synthetic data. The local development runs used Windows x64. The C and C++ compilers use Zig 0.15.2 with -O3. Rust 1.100.1 uses optimization level 3 and target-cpu=native on the stronger controls. The test machine was shared and not frequency-locked. The development results are exploratory, with iterative tuning on the same family of inputs.

## Reproduce and audit

The [twelve raw hosted archives](../bench/results/hosted/raw) preserve all four timed series beyond workflow retention. The three expanded schedules intentionally repeat the same inputs. From a checkout of main with Python 3.10+ and Zig 0.15.2 installed, run `python bench/replay.py`. It checks each artifact against its recorded GitHub digest, compares duplicate requests and compiles an [independent C replay](../bench/oracle.c). The verifier uses the quotient-and-remainder form of the recurrence, a 32 × 32 Hamming distance matrix, a complementary-word test and a histogram-based signed sum. It never uses ZMath output as its calculation. It reproduced all 8,020 unique task, length and seed combinations over 4,012,670,497 generated values. That covers 56,850 recorded requests when repeated hosts and runs are counted. It verifies answers, not timing accuracy.

For a deployment example, [run a program on TalkToAI](https://talktoai.org/zmath-code/). The 0.1.1 web compiler generated 131 HTML pages. A separate WebAssembly worker handles the interactive editor on demand. The programming language, browser client and Cloudflare file serving have different roles.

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
