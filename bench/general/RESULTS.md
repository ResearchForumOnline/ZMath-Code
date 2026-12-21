# Five new workloads on three operating systems

[See the five subsequent compiler trials, including all losses and intervals.](FOLLOWUP.md)

## Original 0.1.5 study

The [protocol](README.md) scores a win only when ZMath has a strictly lower median time per request. There are five workloads, three reference programs and three hosted systems, yielding 45 comparisons per mode. [Full data](results/comparisons.csv) · [Build flags](build.py) · [Shared driver](driver.c) · [ZMath](task.zm) · [C](reference.c) · [C++](reference.cpp) · [Rust](reference.rs)

## Development history

| Complete run | Batch wins | Single wins | Batch intervals above parity | Single intervals above parity |
| --- | ---: | ---: | ---: | ---: |
| [01](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50740117501) | 20 | 19 | 7 | 3 |
| [02](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50741035202) | 17 | 22 | 11 | 4 |
| [03](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50741857607) | 27 | 29 | 13 | 4 |

Round two added shared dot-product checks, wider native operations and an Arm bit-count path. Round three grouped four adjacent dot products, paired CSV scans and revised streaming reductions. Processor features and system load can differ between hosted runs. These observations do not isolate the contribution of each change.

## Round 03

The complete [scored revision](https://github.com/ResearchForumOnline/ZMath-Code/commit/3f05e0757949f28b0574301becad25823b2c58ba) produced the same generated C hash on all three hosts. The release checks compare the shipped compiler's generated source with this hash. Native binaries still depend on the host and toolchain.

| Host | Batch wins out of 15 | Single wins out of 15 |
| --- | ---: | ---: |
| Windows x64 | 7 | 7 |
| Linux x64 | 13 | 12 |
| macOS Arm64 | 7 | 10 |

| Workload | Batch wins out of 9 | Single wins out of 9 | Batch intervals above parity | Single intervals above parity |
| --- | ---: | ---: | ---: | ---: |
| Matrix product | 4 | 4 | 3 | 0 |
| Memory difference | 7 | 5 | 2 | 0 |
| Two-thread bitmap | 9 | 7 | 4 | 1 |
| Fourth difference | 6 | 5 | 4 | 3 |
| CSV separators | 1 | 8 | 0 | 0 |

ZMath had the lowest median of all four implementations on 6 of 15 task and host combinations in batches and 5 of 15 for single launches. The geometric mean of the fastest reference median divided by the ZMath median was **1.0201** in batches and **0.9979** for single launches. A value above one favours ZMath. These ratios use each task and host once.

The paired bootstrap intervals are a separate description of timing variability. For batches, 13 intervals favoured ZMath, 6 favoured a reference and 26 included parity. For single launches the corresponding counts were 4, 0 and 41. They are unadjusted for multiple comparisons. Many median differences were small. Inputs informed the optimizations, the three languages share parts of the toolchain, C and C++ share SIMD primitives, and host machines can vary. Other implementations or workloads can yield different results.

The strongest batch win count was on two-thread bitmap population. Every program used the same host threading and file adapter. This result does not measure a general-purpose thread scheduler. CSV separation remained weak in the separate warm-buffer measurements. The five tests use unsigned bytes and integer arithmetic. They do not measure the contribution of the symbolic vocabulary, interpreted code, floating point, networking or database performance.

## Check the evidence

Run `python bench/general/audit.py` with the protocol dependencies. It verifies the digests of nine raw archives, the frozen schedule, the input hashes, each stored result against the NumPy oracle and the source hash agreement across each round. It regenerates 270 comparison rows from recorded measurements. Each hosted test checked every implementation before recording a timing, totalling 65,580 timed outputs per round and 196,740 across three rounds. Each archive also stores the unscored diagnostic and target features.

[Raw files for 01](results/01) · [02](results/02) · [03](results/03). Replaying stored timings is an internal audit. Independent reproduction requires fresh measurements. Shafaet Brady Hussain directed the work. OpenAI Codex assisted with software, experiment design, execution, analysis and writing.
