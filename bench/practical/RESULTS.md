# ZMath Code on five practical file tasks

This report records rounds 01–05. The [follow-up](FOLLOWUP.md) keeps those rounds and adds two more candidates under the same protocol.

**21 December 2026 • Experimental branch • [Final measured commit](https://github.com/ResearchForumOnline/ZMath-Code/commit/ba3fd134fbaccbd0ad556fa4351e9c0da24e503f)**

ZMath recorded a lower median in **45 of 45 batch comparisons** and **40 of 45 single-launch comparisons**. The strongest result came from processing many requests in one worker. Across 15 task and host combinations, the geometric mean of the fastest reference median divided by the ZMath median was **1.479×** for batches and **1.035×** for a new process per request.

[Full comparison table](results/comparisons.csv) · [Downloadable HTML report](results/report.html) · [Protocol](README.md) · [Programs](task.zm) · [Input credits](SOURCES.md) · [Byte-buffer interface](../../docs/BYTE-KERNELS.md)

## Where the gains came from

The five tasks read real file slices through one shared file driver. ZMath used its native C17 emitter with a new read-only byte interface. General comparison masks, checks for complete memory spans and vectorized sums let a single CPU instruction handle multiple elements. The final source also filters candidates before checking an HTML literal, decodes common decimal field widths in a single load and processes the ends of partial blocks separately.

Each cell below divides the **fastest of C, C++ and Rust** by ZMath for the same task and host. Larger than 1 means ZMath took less time. The official score still compares ZMath with each control individually.

| Task | Windows batch | Linux batch | Mac batch | Windows single | Linux single | Mac single |
|---|---:|---:|---:|---:|---:|---:|
| HTML literal search | 1.788× | 2.204× | 1.728× | 1.030× | 1.080× | 1.039× |
| CSV product sum | 1.362× | 1.052× | 1.153× | 1.012× | 0.981× | 0.986× |
| Sobel edge energy | 1.855× | 1.789× | 1.554× | 1.043× | 1.108× | 1.045× |
| Update size | 1.131× | 1.258× | 1.248× | 1.006× | 1.006× | 1.030× |
| 15-minute peak | 1.315× | 1.949× | 1.338× | 1.009× | 1.114× | 1.052× |
| **Individual wins** | **15/15** | **15/15** | **15/15** | **15/15** | **12/15** | **13/15** |

Linux HTML search took 60.573 µs per batched request, compared with 133.509 µs for Rust, the fastest reference. For one request per launch, the same comparison took 785.032 µs and 857.810 µs. Starting a new process and opening the file can account for much of a short request. The test cannot separate those costs from computation.

## Where ZMath lost

All five losses came from the CSV task with a fresh process. Against Linux C, C++ and Rust, the ZMath median was 15.132, 15.663 and 10.175 µs slower. On macOS it trailed C by 2.166 µs and C++ by 31.833 µs. It beat Rust on that Mac task.

The score uses strictly lower medians. As a separate check, 5,000 paired bootstrap resamples per comparison gave 95% intervals for the median of the paired time ratios. All 45 batch intervals and 38 of the 40 single-launch wins lay above 1. The Windows update-size comparisons with C and Rust were close enough for their intervals to include 1. Among the five losses, only Linux CSV against C and C++ had intervals wholly below 1. These are descriptive intervals without adjustment for multiple comparisons or tuning on the same inputs.

## All rounds

| Candidate and raw job | Batch wins | Single wins | Batch wins with interval above 1 | Single wins with interval above 1 |
|---|---:|---:|---:|---:|
| [01 · Scalar byte loops](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50715343171) | 0 | 0 | 0 | 0 |
| [02 · Comparison masks and span checks](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50716075869) | 27 | 27 | 21 | 21 |
| [03 · Vector reductions and prefix scans](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50716622912) | 42 | 42 | 40 | 33 |
| [04 · Block CSV reader](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50717405318) | 45 | 37 | 44 | 33 |
| [05 · Fixed spans and filtered search](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50717811664) | **45** | **40** | **45** | **38** |

All 15 hosted jobs succeeded. Each round used the first complete run. Earlier local development timings helped choose changes. The final row uses one candidate across all three operating systems. Runner hardware and load can vary between rounds, so use within-job comparisons. Every round used the same checksummed inputs, reference source, compile flags, shared driver, clock, oracle, warm-ups, measured schedule and score. Extra checks ran after timing.

## Evidence and limitations

* Each implementation processed 5,465 measured requests per host per round. Across four implementations and three hosts this gives **65,580 checked outputs per round**, or **327,900** across five rounds, excluding warm-ups. All matched the Python/NumPy reference. The schedules repeat across candidates, implementations and hosts. These counts do not represent independent datasets.
* The final jobs also checked 625 cases in each compiler mode, 1,459 additional cases in each mode on different loops and workloads, two span checks and five expected failures per host. The scalar mode disables loop transformations. Explicit masks can still use vector instructions.
* The input sizes in the previous V14 suite counted generated words. Here the same sizes count bytes from files. Each timed process includes opening files, reading, processing, emitting decimal answers and exiting. The batch divides process time by 32. The images and measurements are prepared before timing. No PNG decoding, DOM construction, general CSV parsing or patch application is measured.
* The C and C++ controls compile one compatible implementation separately. Rust uses a separate native implementation. ZMath emits C17 and uses explicit vector paths where supported. The references were fixed before tuning and do not all implement the same vector strategies. These results compare particular programs. They cannot establish a universal speed ranking, a six-symbol encoding effect or a security improvement.
* The compiler still reports its base version 0.1.2. Identify experimental builds by the commit in each host archive. The released 0.1.2 distribution predates these optimizations. This is an AI-assisted engineering benchmark on hosted CPUs.

## Reproduce

Use the dependencies and build instructions in [the protocol](README.md). From the repository root run `python bench/practical/audit.py` to verify all 15 archive digests, every measured answer and launch schedule, then regenerate the comparison CSV. It downloads the two public release archives if absent. Run `python bench/practical/report.py` for the offline report. The raw GitHub archives, IDs and digests live in [results](results).

For a new timing run use a Git checkout of the candidate and run `python bench/practical/host.py`, followed by `python bench/practical/check.py` and `python bench/practical/vectors.py`. The last two scripts test correctness outside the timing region. New hardware and host load will produce different times.
