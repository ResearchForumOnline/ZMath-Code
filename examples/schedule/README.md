# V14 scheduling lab

Experiment with a synthetic queue, a frame-time guard and Aster’s four-arm light pattern. These are offline numerical examples. They never start extra workers, inspect machine counters, change settings or make network requests.

```text
zmath run team.zm
zmath call team.zm ceiling 4 8
zmath call team.zm keep 100 110 100 1000 1050 1
zmath call team.zm keep 100 110 101 1000 1050 1
zmath run policy.zm
zmath run orbit.zm
```

The first two self-checks, in `team.zm` and `policy.zm`, return 1. The three calls above return 4, 6 and 4. The last command prints 32 offsets.

## A brief trial of six workers

`team.zm` models an application that can change worker counts at safe boundaries. Treat every value in this example as illustrative. It makes no prediction about the performance of a real host.

1. Pass the physical core count and the number of logical CPUs the process can use to `ceiling`. A four-core machine with eight logical CPUs gets a cap of four. If the physical count is unknown, pass zero. A process confined to one logical CPU gets one.
2. Start with one or two workers. Encode the pressure from other programs in thousandths through `headroom`. Calculate it against the proposed team size. Pass a negative number for missing data. Allow a trial only when memory is sufficient and workload and queue depth justify one.
3. Pass the most recent V14 word, consecutive quiet observation count, waiting blocks and readiness flag to `trial`. Four follows two quiet readings. Six can follow four only on eligible hosts after four quiet readings. A result of six permits **one trial window**.
4. Measure four, six and four on successive matched batches. Account for worker start and drain overhead. Compare committed input KiB/s and CPU microseconds per MiB. Refuse incomparable entropy, block sizes or incomplete windows. Pass zero for readiness if other applications slow down, reads fail or stalls increase.
5. `keep` requires at least 10% more throughput than both control windows, with at most 5% more CPU time per MiB than the four-worker reference. Return to four when the evidence is inconclusive, and to two on pressure. The host must enforce cooldown, recheck the hardware cap and never discard in-flight work.

## Light and load

`policy.zm` is a separate two-to-four-worker frame policy. The host would supply pressure in hundredths of a logical CPU. It can revert after one busy observation or an 8 ms frame cost. Its thresholds do not transfer directly to compression.

`orbit.zm` builds eight radial groups of four offsets each. A 90-degree turn maps (x, y) to (−y, x). The `influence` function maps a source pixel’s phase and displacement to the affected 16-pixel output tile. The optional `--glow` pass in Aster Run uses a checked-in table built from these coordinates. Changing this exercise alone leaves that compiled table unchanged.

In a compiler source checkout, run `python tests/racer.py` with the ZMATH environment variable set to the compiler executable and a local C17 compiler available. This verifies the table, checks serial and default replay output, and exercises the native renderer. No CPU scheduling benchmark is implied by these checks.
