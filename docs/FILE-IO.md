# File handling and the 0.1.7 release decision

A faster operation on an in-memory buffer may barely affect a command that opens a file, reads it, writes a result and exits. We measured the two paths separately.

## What shipped

The compiler retains the native byte backend from Round 43. We checked that the C it emits for [the five workloads](../bench/general/task.zm) has the same SHA-256 as the three Round 43 jobs. The source reader, V14 stream and VM changes come from the later development rounds. The 0.1.7 Windows x64 packages contain the full `zmath` executable without the separate runner. Use `zmath run main.zm` on every platform.

## Full command tests

The [Round 49 development CLI](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50933232861) and 0.1.6 ran in randomized pairs on each host. The table gives the reduction in median elapsed time from the older CLI to the development CLI. Each cell has 31 pairs after three warmups. These are development results for the changes carried into 0.1.7. They are separate from the native comparison and do not predict release timings on every computer.

| Input | Windows x64 | Linux x64 | macOS Arm64 |
| --- | ---: | ---: | ---: |
| Pack 1 MiB with fast mode | 23.6% | 63.6% | 30.1% |
| Restore the same file | 7.7% | 39.5% | 4.7% |
| Run a 520 KB source file | 8.2% | 18.8% | 5.4% |
| Run a tiny program | 0.04% slower | 0.1% | 3.5% |

The file contained seeded random bytes. The large source was mostly comments. Both are synthetic. The output of each command was checked. All 32 tested combinations of stream flags had to match the previous archive bytes and restore the original input. Faster packing does not imply smaller output. V14 stream packing is not encryption.

## Native comparison

Each row is a complete hosted run. Three platforms, five tasks and three controls (C, C++ and Rust) give 45 cells per mode. A win is a strictly lower median. Each batch holds 32 requests and each task has 31 batches and 101 single launches. The shared driver owns process entry, file I/O, output, worker management and shutdown. The in-memory diagnostic excludes startup and file handling.

| Round | Batch | Single launch | In memory |
| --- | ---: | ---: | ---: |
| [43](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50921571324) | 40 | 33 | 45 |
| [44](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50922971949) | 37 | 29 | 42 |
| [45](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50929151591) | 40 | 27 | 43 |
| [46](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50930261688) | 42 | 28 | 41 |
| [47](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50930958048) | 37 | 31 | 42 |
| [48](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50932059014) | 39 | 25 | 41 |
| [49](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50933232924) | 30 | 26 | 42 |

Round 46 gained two batch wins but lost five single-launch wins against Round 43. Selecting a different build for each task would overstate end-to-end performance. The 95% paired intervals for Round 43 favoured ZMath in 29 batch and 15 single-launch comparisons. The hosts varied across runs. The results do not establish a general language ranking.

## Replay

Use Python 3.12 and NumPy 2.2.6 in a clean checkout. Run `python bench/general/audit.py` to regenerate [native comparisons](../bench/general/results/comparisons.csv) from hashed snapshots. Run `python bench/launch/replay_io.py` to verify the [command table](../bench/launch/commands.csv), [in-memory comparisons](../bench/launch/in-memory.csv) and [totals](../bench/launch/rounds.csv). Replay reads records without installing previous executables.

For the historical offline-runner timings, see [Round 43](STARTUP.md). The separate local offline-runner follow-up stopped when Defender flagged the old x64 runner. No timing from that interrupted comparison is included.
