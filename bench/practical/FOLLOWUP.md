# ZMath Code on five file-processing tasks

**21 December 2026 · Experimental compiler · [Scored revision](https://github.com/ResearchForumOnline/ZMath-Code/commit/c772bce3720e78f59dd5713937c2d31b8287c1f4) · [Three-host run](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50720047558)**

Round 07 recorded a lower median than each tested C17, C++17 and Rust program in **45/45 batch and 45/45 single-launch comparisons**. Across five tasks on three hosts, the geometric mean of the fastest reference median divided by the ZMath median was 1.589× in batches and 1.058× in single launches. The released 0.1.2 binaries predate this work.

[Protocol](README.md) · [Previous result](RESULTS.md) · [All comparisons](results/comparisons.csv) · [Offline HTML report](results/report.html) · [Source](task.zm) · [Credits](SOURCES.md)

## What changed

All five single-launch losses in round 05 were on numeric CSV. Round 06 introduced sparse reductions and checked two-field decimal decoding. Round 07 combined wide comparison masks with fewer repeated span checks. The compiler can use wide x86 masks when available and a more compact Arm mask calculation. General fallback paths handle other inputs and machines. This workload reads two known unsigned decimal fields with fixed separators. Quoted or arbitrary CSV needs a different parser.

| Round | Batch wins | Single wins | Batch intervals above 1 | Single intervals above 1 |
|---|---:|---:|---:|---:|
| [01](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50715343171) | 0 | 0 | 0 | 0 |
| [02](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50716075869) | 27 | 27 | 21 | 21 |
| [03](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50716622912) | 42 | 42 | 40 | 33 |
| [04](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50717405318) | 45 | 37 | 44 | 33 |
| [05](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50717811664) | 45 | 40 | 45 | 38 |
| [06](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50719447158) | 45 | 43 | 45 | 34 |
| [07](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50720047558) | 45 | 45 | 45 | 42 |

## Five earlier CSV losses, measured again in round 07

| Host | Control | ZMath median (µs) | Control median (µs) | Time saved (µs) |
|---|---|---:|---:|---:|
| Linux x64 | C | 567.651 | 585.389 | 17.738 |
| Linux x64 | C++ | 567.651 | 589.515 | 21.864 |
| Linux x64 | Rust | 567.651 | 588.085 | 20.434 |
| macOS Arm64 | C | 2507.500 | 2602.667 | 95.167 |
| macOS Arm64 | C++ | 2507.500 | 2582.959 | 75.459 |

Every score in the last row comes from the first complete three-host run of one candidate. The inputs, schedule, driver, build flags, references, oracle and timing code are unchanged from round 01. Each host ran 31 measured batches of 32 requests and 101 measured single launches per task and implementation. Every one of 459,060 timed outputs across the seven rounds matched an independent Python/NumPy oracle. The same input schedule recurs across programs, hosts and rounds.

The paired median ratios use 5,000 bootstrap resamples. Three single-launch 95% intervals include a tie, covering Windows update sizing versus C++ and Rust and macOS power peak versus C. These intervals describe the observed runs without adjustment for multiple comparisons. Inputs informed optimization. C and C++ compile the same compatible source separately. ZMath emits C17 with explicit vector paths. These results compare particular implementations on hosted machines and do not establish a general language ranking or isolate the six-symbol encoding.

## Replay

Run `python bench/practical/audit.py` and `python bench/practical/report.py` from the repository root with the [documented dependencies](README.md). The audit checks the 21 raw archives and regenerates all 630 rows. For new measurements use a checkout of the scored revision. Run `host.py`, then `check.py`, `vectors.py` and `sparse.py` under `bench/practical/` as in [the workflow](../../.github/workflows/practical.yml).

Shafaet Brady Hussain directed this work. OpenAI Codex assisted with algorithm design, coding, execution, verification, analysis and writing.
