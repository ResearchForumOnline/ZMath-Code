# Compiler follow-up | Five byte workloads

The target was 45/45 against C, C++ and Rust in each mode. Each of three operating systems contributes 15 comparisons per mode. The five workloads are fixed and were used during development. The numbers below describe these implementations and machines. They cannot rank programming languages in general.

**No complete sweep.** Round 05 improved both median-win counts, from 27 to 40 in batch mode and from 29 to 32 on single launches. Round 08 had fewer pairwise wins but led all three references on more of the 15 single-launch task and host pairs. There is no overall single-launch speed lead supported across all tasks.

[Protocol](README.md) · [All 720 comparisons](results/comparisons.csv) · [Raw timing archives](results/) · [Previous release study](RESULTS.md)

## Complete rounds

| Run | Compiler | Batch wins | Single wins | Fastest of four, batch / single | Intervals favouring ZMath, batch / single |
| --- | --- | ---: | ---: | ---: | ---: |
| [03](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50741857607) | [3f05e07](https://github.com/ResearchForumOnline/ZMath-Code/commit/3f05e0757949f28b0574301becad25823b2c58ba) | 27/45 | 29/45 | 6/15 · 5/15 | 13/45 · 4/45 |
| [04](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50748008323) | [20840e2](https://github.com/ResearchForumOnline/ZMath-Code/commit/20840e245345a569dc3b803c0d2fe07048b59611) | 37/45 | 28/45 | 10/15 · 7/15 | 19/45 · 8/45 |
| [05](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50749305937) | [872a507](https://github.com/ResearchForumOnline/ZMath-Code/commit/872a50726fcf91d340c0c92c21b2db6f183b25a9) | 40/45 | 32/45 | 11/15 · 7/15 | 31/45 · 11/45 |
| [06](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50750358788) | [b70ab18](https://github.com/ResearchForumOnline/ZMath-Code/commit/b70ab180c8b5e5d5d72e985d6a7a0bcce5a5a75a) | 30/45 | 26/45 | 6/15 · 4/15 | 21/45 · 10/45 |
| [07](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50751209261) | [4d33a9f](https://github.com/ResearchForumOnline/ZMath-Code/commit/4d33a9fb57c8cb524632b411db1614f2eea2bac5) | 30/45 | 31/45 | 7/15 · 8/15 | 24/45 · 11/45 |
| [08](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50752250479) | [c42b3c2](https://github.com/ResearchForumOnline/ZMath-Code/commit/c42b3c2c78cf34e12274df6c62bf2a76f8bcdc55) | 33/45 | 31/45 | 7/15 · 9/15 | 22/45 · 9/45 |

03 generated the same C as the 0.1.5 release. The following rows are development candidates. Every row is the first complete correct measurement for that change. A win requires a strictly lower per-request median. Ties do not count. A strict sweep on a task and host requires beating all three references in that row. Intervals are paired median ratios with 5,000 bootstrap draws, without adjustment for multiple comparisons. They never determine the score.

Round 05 had the largest total number of wins across the two modes. This is a descriptive selection after measurement. Round 08 is the latest candidate. Neither mode borrows results from a different round or host.

## What changed

- 04 passed the fuel counter through the call stack, checked mask spans in groups and fused row products and symmetric filters. The original scalar paths remain available.
- 05 packed adjacent pairs for AVX2, accumulated Arm byte distances in independent lanes and reduced duplicate fallback code.
- 06 separated large functions, aligned memory reads and used a small lookup for disjoint low nibbles in two-literal ASCII searches.
- 07 grouped independent mask iterations, restored the earlier AVX2 matrix packing and evaluated indexed Arm dot products.
- 08 used binary carry planes for AVX2 population counts, enabled Arm I8MM when supported, restored regular four-row dots otherwise and preformatted literal diagnostics.

## Consistency across the five new candidates

Each cell counts 45 observations for **one** workload, five compiler versions times three hosts times three references. These totals describe stability through development. They do not replace any round score. Hosts differed, and each revision was informed by earlier results. These are dependent observations.

| Workload | Batch wins | Single wins | Batch intervals favouring ZMath | Single intervals favouring ZMath |
| --- | ---: | ---: | ---: | ---: |
| Matrix product | 34 | 32 | 25 | 16 |
| Memory difference | 31 | 30 | 16 | 2 |
| Two-thread bitmap | 35 | 26 | 21 | 3 |
| Fourth difference | 43 | 37 | 40 | 28 |
| CSV separators | 27 | 23 | 15 | 0 |

The five-tap filter was the clearest repeatable improvement. In round 05 it won every comparison in both modes. CSV illustrates why win counts need context. Over all five new candidates, 23 CSV launch medians beat a reference but none of the 45 paired intervals fell wholly in ZMath’s favour. Launch times include work outside the calculation. No samples were removed.

## Round 05

| Host | Batch wins | Single wins |
| --- | ---: | ---: |
| Windows | 12/15 | 13/15 |
| Linux | 13/15 | 12/15 |
| macOS | 15/15 | 7/15 |

| Workload | Batch wins | Single wins |
| --- | ---: | ---: |
| Matrix product | 8/9 | 8/9 |
| Memory difference | 6/9 | 5/9 |
| Two-thread bitmap | 9/9 | 5/9 |
| Fourth difference | 9/9 | 9/9 |
| CSV separators | 8/9 | 5/9 |

**Batch.** The geometric mean of the fastest reference median divided by ZMath was 1.1389 across 15 task and host pairs. Of 45 paired intervals, 31 favoured ZMath, 0 favoured a reference and 14 included equality. Exact median ties numbered 0.

**Single launch.** The geometric mean of the fastest reference median divided by ZMath was 1.0064 across 15 task and host pairs. Of 45 paired intervals, 11 favoured ZMath, 0 favoured a reference and 34 included equality. Exact median ties numbered 1.

### Which comparisons were missed?

| Mode | Host | Task | Reference | ZMath µs | Reference µs | Gap µs |
| --- | --- | --- | --- | ---: | ---: | ---: |
| Batch | Linux | Memory difference | C++ | 34.719 | 34.711 | 0.008 |
| Batch | Linux | CSV separators | Rust | 40.898 | 40.703 | 0.195 |
| Batch | Windows | Matrix product | C | 243.472 | 240.716 | 2.756 |
| Batch | Windows | Memory difference | C++ | 200.862 | 200.803 | 0.059 |
| Batch | Windows | Memory difference | Rust | 200.862 | 200.572 | 0.290 |
| Single | macOS | Matrix product | C++ | 3553.917 | 3542.542 | 11.375 |
| Single | macOS | Memory difference | C++ | 3530.083 | 3509.584 | 20.499 |
| Single | macOS | Two-thread bitmap | C | 3640.917 | 3490.208 | 150.709 |
| Single | macOS | Two-thread bitmap | C++ | 3640.917 | 3574.084 | 66.833 |
| Single | macOS | Two-thread bitmap | Rust | 3640.917 | 3535.292 | 105.625 |
| Single | macOS | CSV separators | C | 3673.083 | 3606.334 | 66.749 |
| Single | macOS | CSV separators | C++ | 3673.083 | 3550.542 | 122.541 |
| Single | macOS | CSV separators | Rust | 3673.083 | 3609.750 | 63.333 |
| Single | Linux | Memory difference | C++ | 544.088 | 543.354 | 0.734 |
| Single | Linux | Memory difference | Rust | 544.088 | 538.569 | 5.519 |
| Single | Linux | CSV separators | Rust | 541.246 | 539.776 | 1.470 |
| Single | Windows | Memory difference | Rust | 5356.800 | 5352.600 | 4.200 |
| Single | Windows | Two-thread bitmap | Rust | 5458.600 | 5458.600 | 0.000 |

The separate warm-buffer diagnostic had 39/45 lower medians. In 8 single-launch comparisons the median gap against ZMath exceeded its entire median warm calculation time on that host and task. The diagnostic uses different windows and excludes startup and file I/O. This comparison gives a sense of scale only. It cannot isolate overhead or set a lower bound.

## Round 08

| Host | Batch wins | Single wins |
| --- | ---: | ---: |
| Windows | 9/15 | 5/15 |
| Linux | 14/15 | 14/15 |
| macOS | 10/15 | 12/15 |

| Workload | Batch wins | Single wins |
| --- | ---: | ---: |
| Matrix product | 7/9 | 6/9 |
| Memory difference | 7/9 | 7/9 |
| Two-thread bitmap | 6/9 | 3/9 |
| Fourth difference | 9/9 | 9/9 |
| CSV separators | 4/9 | 6/9 |

**Batch.** The geometric mean of the fastest reference median divided by ZMath was 1.1103 across 15 task and host pairs. Of 45 paired intervals, 22 favoured ZMath, 0 favoured a reference and 23 included equality. Exact median ties numbered 0.

**Single launch.** The geometric mean of the fastest reference median divided by ZMath was 1.0130 across 15 task and host pairs. Of 45 paired intervals, 9 favoured ZMath, 0 favoured a reference and 36 included equality. Exact median ties numbered 0.

### Which comparisons were missed?

| Mode | Host | Task | Reference | ZMath µs | Reference µs | Gap µs |
| --- | --- | --- | --- | ---: | ---: | ---: |
| Batch | macOS | Matrix product | C | 174.546 | 163.357 | 11.189 |
| Batch | macOS | Two-thread bitmap | C | 178.906 | 178.861 | 0.045 |
| Batch | macOS | CSV separators | C | 190.208 | 180.301 | 9.907 |
| Batch | macOS | CSV separators | C++ | 190.208 | 177.887 | 12.321 |
| Batch | macOS | CSV separators | Rust | 190.208 | 186.359 | 3.849 |
| Batch | Linux | Two-thread bitmap | Rust | 43.015 | 42.893 | 0.122 |
| Batch | Windows | Matrix product | C | 266.419 | 264.062 | 2.357 |
| Batch | Windows | Memory difference | C | 230.366 | 219.569 | 10.797 |
| Batch | Windows | Memory difference | Rust | 230.366 | 222.719 | 7.647 |
| Batch | Windows | Two-thread bitmap | Rust | 227.313 | 226.497 | 0.816 |
| Batch | Windows | CSV separators | C | 232.450 | 231.403 | 1.047 |
| Batch | Windows | CSV separators | C++ | 232.450 | 231.137 | 1.313 |
| Single | macOS | Two-thread bitmap | C | 4684.292 | 4220.917 | 463.375 |
| Single | macOS | Two-thread bitmap | C++ | 4684.292 | 4323.500 | 360.792 |
| Single | macOS | Two-thread bitmap | Rust | 4684.292 | 4388.416 | 295.876 |
| Single | Linux | Two-thread bitmap | Rust | 629.225 | 627.700 | 1.525 |
| Single | Windows | Matrix product | C | 5843.400 | 5835.300 | 8.100 |
| Single | Windows | Matrix product | C++ | 5843.400 | 5832.700 | 10.700 |
| Single | Windows | Matrix product | Rust | 5843.400 | 5837.000 | 6.400 |
| Single | Windows | Memory difference | C | 5664.000 | 5660.600 | 3.400 |
| Single | Windows | Memory difference | C++ | 5664.000 | 5637.000 | 27.000 |
| Single | Windows | Two-thread bitmap | C | 5867.100 | 5853.700 | 13.400 |
| Single | Windows | Two-thread bitmap | Rust | 5867.100 | 5844.500 | 22.600 |
| Single | Windows | CSV separators | C | 5770.500 | 5740.700 | 29.800 |
| Single | Windows | CSV separators | C++ | 5770.500 | 5725.700 | 44.800 |
| Single | Windows | CSV separators | Rust | 5770.500 | 5734.000 | 36.500 |

The separate warm-buffer diagnostic had 41/45 lower medians. In 9 single-launch comparisons the median gap against ZMath exceeded its entire median warm calculation time on that host and task. The diagnostic uses different windows and excludes startup and file I/O. This comparison gives a sense of scale only. It cannot isolate overhead or set a lower bound.

## Architecture checks

A separate check compiled each system’s native code with the regular byte-release tests. It exercised 262,144 two-literal masks, 2,232,320 byte spans, 16,110 independent task answers and 936 rectangular products per host in round 08. The [macOS test job](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50752250550/job/156611608839) used Arm dot instructions. The optional I8MM path was cross-compiled for an M2 target and its row layout was tested with a software model. Hardware execution of that path is unconfirmed.

The timing and verification workflows run on separately assigned machines. In round 08 the Windows timing archive reports AVX2 and the separate Windows verification job reports VNNI. Generated C hashes matched on all timed hosts. Native machine code can differ.

## Reproduction and limits

Across 5 new three-host rounds the timing harness checked 327,900 timed outputs against NumPy. With the earlier three rounds it checked 524,640. The [common protocol](README.md), [.zm source](task.zm), inputs, C17, C++17 and Rust references, toolchain flags, adapter, oracle, schedule, [timing](host.py) and [scoring](audit.py) are unchanged from 0.1.5. The timing harness starts a process for each single request or each batch of 32. It includes file operations, computation, output and exit. Only three hosted combinations were scored, Windows x64, Linux x64 and macOS Arm64. Target CPU features, cloud load and startup times vary between runs.

The byte compiler emits C17. The results cover integer kernels on CPUs. They say nothing about quantum acceleration, the cost of the six-symbol vocabulary, interpreter throughput, web servers or unseen applications. The same optimisations can be implemented in other languages. The experiments are developer-run and have no independent replication yet.

From the repository root use Python 3.12 and NumPy 2.2.6 with `python bench/general/audit.py` to verify the archived hashes, schedule, input windows and answers, then regenerate [all 720 rows](results/comparisons.csv). The expected output hashes of generated C are pinned in [the tooling test](../../tests/tooling.py) at each compiler commit. Hardware-specific instructions depend on the target chosen by the native compiler. The [extra checks](../../tests/fusion.c) exercise fresh inputs and run outside scoring.

Shafaet Brady Hussain directed the project. OpenAI Codex assisted with implementation, tests, execution and analysis.
