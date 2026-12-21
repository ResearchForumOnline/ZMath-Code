# Exact byte reductions and mirror rotations

Run `zmath profile examples/mirror-bytes.zm` on a desktop build. The example compares all 65,536 pairs of unsigned bytes using the ZMath Q state vector and a signed V14 dot product. It is a check of the arithmetic, separate from the native timing test.

## Why it works

For a threshold t in 1 through 255, encode the bit [x ≥ t] at one of two rotation indices, 0 or 16. For these two indices the ideal probability sin²(π(a − b)/32) is exactly 0 on matching bits and 1 on different bits. Equivalently the expectation relative to index 0 is +1 or −1. The example computes these two signs once using simulated rotations and packs them as V14 words.

Define S(x) as the 255 signs. The two threshold patterns disagree exactly on the thresholds between the smaller and larger byte. A signed product is +1 on equal signs and −1 otherwise. Therefore

**|x − y| = (255 − zdot(S(x), S(y))) / 2.**

One simulated pass uses four gates to derive the two signs, 16,711,680 V14 products and 4,259,840 modeled cycles. It checks every integer answer and the total of 5,592,320. The identity uses only the two endpoints. Substituting arbitrary bytes into the sine formula would wrap around and change the task.

## Implementation

The expanded demonstration is expensive. The VM executes the collapsed integer difference, distributing the terms of sad8, dot8 and bits8 across four private accumulators. The mask operations pack four Boolean results at a time. Input range, invalid-byte errors and the original instruction budget remain enforced. Profiling counts a group of up to four terms as one modeled cycle, plus one final cycle for each nonempty reduction. These counters are independent of the explicit mac and sync operations. They do not measure CPU clock cycles.

The separate C17 backend implements the same byte operations directly with native integer arithmetic. It already used accelerated absolute differences before this work. The new variants change how the compiled program reads, schedules and adds data. The benchmark never starts a simulator, runs a neural network or queries physical hardware. The weighted dot products and the Boolean mirror example are different implementations of the same discrete identity. Any speed claim needs a matched timing study.

To run an unscored VM comparison against the round 22 sources, use a full Git checkout with Go and Python 3.12 and a fresh destination.

~~~sh
python bench/automatic/byte_compare.py build/byte-probe 31
~~~

This checks two vector lengths for three operations with the same answers and execution budgets. It excludes file reads, application startup and setup. Only the separate general protocol reports C, C++ and Rust comparisons.

## Automatic signal filters

For ordinary VM execution, four adjacent outputs can share an eight-sample input window. The compiler and VM share the coefficient check for symmetric five-tap filters with weights (1, −k, m, −k, 1). The VM checks that there is just one read-only source, a unit step, a single running sum and no observable operations in the skipped span. At least 256 positions must remain. Groups of four execute on private lanes using modular i64 arithmetic. One to four final iterations execute normally to restore every visible register. Each output costs two modeled products. The program pays exactly the original instruction budget.

When the proof fails or fuel is insufficient the interpreter follows the original instructions. Debug and profile modes always visit each instruction and therefore do not use this shortcut. The C backend already recognized this filter. Check the standalone VM separately from the scored native program.
