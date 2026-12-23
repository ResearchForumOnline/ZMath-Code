# Direction lookup and CPU sampling

One Windows 11 x64 desktop with an Intel Core i5-6400 ran a clean [0.1.7 checkout](https://github.com/ResearchForumOnline/ZMath-Code/commit/99f8ecdda18c8dda5a395d64d62bea2275e0fb60) and this branch. Both executables used Go 1.27.5, CGO disabled, GOMAXPROCS=4 and the same build flags. This comparison measures warm JSON bridge requests on a CPU. It contains no quantum hardware results or comparisons against other languages.

| Work per request | 0.1.7 median | Branch median | Time ratio, old / new | 95% interval | Lower time on branch |
|---|---:|---:|---:|---:|---:|
| Reconstruct 120,000 pairs | 29.655 ms | 21.901 ms | 1.35× | 1.31–1.38 | 29/30 |
| Bell, 2 qubits, 500,000 shots | 3.169 ms | 2.438 ms | 1.30× | 1.27–1.35 | 29/30 |
| Uniform, 5 qubits, 100,000 shots | 6.255 ms | 0.909 ms | 6.88× | 6.61–7.11 | 30/30 |
| Weighted, 9 qubits, 500,000 shots | 24.383 ms | 4.052 ms | 6.02× | 5.87–6.19 | 30/30 |
| Uniform, 14 qubits, 500,000 shots | 96.084 ms | 18.121 ms | 5.30× | 5.17–5.59 | 30/30 |

Each program ran twice to warm up, then 30 times in each of two persistent processes. The harness shuffled the task order, changed the seed per pair and alternated which executable ran first. A measurement includes host encoding, pipes, compilation, VM work, printing every histogram bin and decoding JSON. Startup and file access are outside the interval.

Every pair had to match on the full reply including the output, result and VM steps. Every histogram had to sum to its requested shot count. This covered **48 million timed simulated shots per executable**. The reconstruction test included all 32 payloads with equal frequency. The paired bootstrap intervals use 5,000 resamples of 30 pairs within each task, with a ratio of medians on each draw. They describe timing variation on this machine. Background load, other processors, circuit distributions and short requests may change the result. The tasks target the changed paths and do not estimate performance across all programs.

## What changed

The VM looks up valid phase pairs directly and skips the general argument buffer for common conversions. For two occupied states and at least 1,024 shots, the sampler locates the exact boundary between the two outcomes in the 53-bit draw space once. For more states and at least 8,192 shots, an 8 KiB index narrows the cumulative probability search. The full floating-point comparison still decides boundary cases. Neither change alters the random sequence, collapses the state or changes the VM charge.

## Reproduce

From this checkout, with the baseline commit available locally, use new output paths. Windows users can append `.exe` to both executable names.

~~~sh
git worktree add --detach ../zmath-previous 99f8ecdda18c8dda5a395d64d62bea2275e0fb60
go build -C ../zmath-previous -trimpath -buildvcs=false -o ../previous .
go build -trimpath -buildvcs=false -o ../candidate .
python bench/directions.py ../previous ../candidate --pairs 30 --csv samples.csv
~~~

Set CGO_ENABLED to 0 and GOMAXPROCS to 4 in the shell to match the run. The [harness](../bench/directions.py) checks the two builds through `zmath spec`. The [raw paired timings](../bench/results/directions-windows.csv) give seeds, execution order and both durations in nanoseconds. The [sampler tests](../quantum_test.go) independently compare seeded bin counts against a cumulative distribution search. The [direction tests](../geometry_test.go) check the public CSV, reflections and recovery over the full input space.
