# Where the time went in ZMath Code 0.1.6

**The selected compiler won 40 of 45 batch comparisons and 33 of 45 single launches.** Its strongest result was the five-tap integer stencil, with lower medians against all three references on all three hosts in both modes. Quoted CSV remained difficult, with five batch wins and four single-launch wins out of nine.

## Choosing the backend

We started from Round 40. After testing, we selected one complete backend for all hosts. Round 43 had the largest total across the two scored columns and the most single-launch wins. Round 41 had two more batch wins but three fewer single-launch wins. No candidate reached the target of 45 in both columns.

| Hosted run | Change under test | Batch /45 | Launch /45 | Intervals favouring ZMath, batch / launch | Warm only /45 |
|---|---|---:|---:|---:|---:|
| [40](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50915618701) | Starting point | 39 | 31 | 24 / 9 | 44 |
| [41](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50919937024) | Smaller Arm cleanup paths and loop bodies | 42 | 30 | 29 / 11 | 42 |
| [42](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50920845360) | Wider Arm accumulation and x86 comparisons | 40 | 30 | 22 / 11 | 40 |
| [43](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50921571324) | Shorter AVX2 loop and independent prefix calculations | **40** | **33** | **29 / 15** | **45** |
| [44](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50922971949) | Six-bit lookup with a full-byte check on AVX-512 VBMI | 37 | 29 | 31 / 9 | 42 |

The table reports the first complete correct run for each candidate. The final package uses the Round 43 compiler code with a version bump, packaging changes and extra tests. For the frozen source, the native C output has SHA-256 `7faaee0a10abdf3c35eab29dcd9c15e7245c7c499ce3da54a0888d18cf8c19de`. The test in `tests/tooling.py` checks this. The last development round in `round.txt` identifies the last experiment, 44.

### Round 43 by platform

| Platform | Batch /15 | Single launch /15 | Warm only /15 |
|---|---:|---:|---:|
| Windows 2025 x64 | 14 | 13 | 15 |
| Ubuntu 24.04 x64 | 14 | 12 | 15 |
| macOS 15 Arm64 | 12 | 8 | 15 |

| Reference | Batch /15 | Single launch /15 |
|---|---:|---:|
| C17 | 14 | 10 |
| C++17 | 14 | 12 |
| Rust | 12 | 11 |

Each win requires a strictly lower median time per request. Each host uses 31 batches of 32 requests and 101 launches per task. The common driver reads the input file, runs the task, writes the answer and exits. Startup, reads, thread management and shutdown stay inside the timed process. The references, driver, inputs, flags, schedules, correctness checks and scoring code stayed fixed. ZMath emits C17. All four entries use the same driver.

The warm diagnostic uses 11 windows per task and times 64 calls after warm-up, excluding process creation, file reads and worker creation. It records the cost of repeated computation. It cannot substitute for a user's launch time or isolate the cost of shutdown.

We resampled the paired reference-to-ZMath ratios 5,000 times. In Round 43, 16 batch and 30 single-launch percentile intervals included parity. None lay wholly below 1. Median wins and paired intervals answer different questions. Host noise, development on the same tasks, selection across builds and unadjusted multiple comparisons limit generalisation. A different machine or even a repeat can change the rankings.

## A shorter path to a local program

Use `zmath-run main.zm` for a local program. For a saved build, use `zmath-run main.zmb`. The runner shares the VM, execution limits, package checks and sealed-file handling with the full CLI. It leaves out Studio, SSH, the online package installer and AI services. Both commands still work offline for local programs. The Windows x64 runner in Round 43 occupied 3,951,104 bytes against 9,650,176 for the full CLI.

These are separate end-to-end launch checks against `zmath run`. Each cell gives the full CLI time followed by the runner time in milliseconds. The test uses three warm-ups and 41 randomised pairs per cell, in the same directory, checking output, errors and exit status.

| Build and host | Source | Bytecode | Chip example |
|---|---:|---:|---:|
| [43](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50921571262) Windows | 12.347 → 10.853 | 12.344 → 10.906 | 12.470 → 11.043 |
| 43 Linux | 2.278 → 2.759 | 3.011 → 1.916 | 3.146 → 2.871 |
| 43 macOS | 7.735 → 5.399 | 8.209 → 5.962 | 10.051 → 6.956 |
| [44](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50922972003) Windows | 9.317 → 8.246 | 9.229 → 8.139 | 9.412 → 8.226 |
| 44 Linux | 1.504 → 1.259 | 1.460 → 1.281 | 1.539 → 1.363 |
| 44 macOS | 6.544 → 4.482 | 8.556 → 5.197 | 6.492 → 4.632 |

Linux source startup in Round 43 took longer at the median. The repeat reversed this finding. A one-shot test on shared hardware is sensitive to scheduling. These are CPU runs. The offline runner never substitutes for any entry in the four-way comparison.

## Reading and finishing files

Short sources avoid a separate size query where possible. A bounded reader still checks the actual data. The CLI can write buffered output and the return value together. Regular moving-funnel files use 64 KiB buffers. On success the writer flushes before syncing and closing. Errors still propagate and incomplete file outputs are cleaned up.

A separate Windows check used 31 randomised pairs after three warm-ups. Each process ran the full CLI. The 1 MiB pseudorandom input, fast packing output and recovered bytes matched across builds. Times include launching and waiting for the command to exit. We did not isolate a shutdown-only effect.

| Task | Round 40 median ms | Round 43 median ms | Faster pairs /31 |
|---|---:|---:|---:|
| Pack with `funnel flow --fast` | 80.187 | 55.204 | 28 |
| Restore with `funnel unflow` | 77.545 | 47.258 | 29 |
| Run short source | 27.416 | 28.123 | 16 |
| Run 520 kB source | 33.134 | 33.603 | 15 |
| Print and return | 26.889 | 26.916 | 18 |

Packing used 31.2% less median time and restoring used 39.1% less in this check. The other three full-CLI medians were slightly slower. This measures elapsed time on one Windows machine. No compression-ratio or general disk-speed claim follows.

## Replay

Use a fresh checkout of v0.1.6 and the [protocol and pinned dependencies](https://github.com/ResearchForumOnline/ZMath-Code/tree/v0.1.6/bench/general). Run `python bench/general/audit.py` to verify the archived hashes, schedules and answers and regenerate [comparisons.csv](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.6/bench/general/results/comparisons.csv). This release adds the Round 40 baseline and all four follow-ups to the earlier published rounds 01–08. The table above covers the selection starting from Round 40.

Run `python bench/launch/replay.py` to check the [supplementary records](https://github.com/ResearchForumOnline/ZMath-Code/tree/v0.1.6/bench/launch). To measure a new machine, set ZMATH to the full compiler path and run `python tests/runner.py --timings`. On Windows, run `python bench/launch/files.py OLD_EXE NEW_EXE` with two trusted local builds. It writes io-results.csv in the current directory.

Shafaet Brady Hussain. OpenAI Codex assisted with implementation, testing, analysis and documentation.
