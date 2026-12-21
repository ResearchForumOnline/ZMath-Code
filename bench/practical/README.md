# Practical file tasks • frozen protocol 01

See the [seven-round follow-up](FOLLOWUP.md) for the final candidate, [first five rounds](RESULTS.md) for the previous result and [native interface guide](../../docs/BYTE-KERNELS.md) for the experimental compiler.

This is a development experiment on a separate branch. Use the first complete correct three-host result per compiler candidate. Retain every completed round and disclose technical retries. No reruns to chase timing variation, dropped outliers, or substitution of paired statistics for losses. Freeze the inputs, tasks, references, driver, flags and schedule before the first hosted timing. Development improvements may change ZMath source or compiler, with the same outputs and computational scope.

Run `python bench/practical/host.py` from the repository with Python 3.12, ziglang 0.15.2, NumPy 2.2.6, Go 1.27.5, rustc and curl. The reference job definition is [practical.yml](../../.github/workflows/practical.yml). See [input credits](SOURCES.md).

## What is measured

1. Count literal double-quoted href prefixes in a raw HTML window. This is byte search, with no DOM interpretation.
2. Sum a × b for clock CSV records between consecutive line feeds. Discard the initial and final fragments. Columns a and b are prevalidated unsigned decimals.
3. Sum absolute horizontal plus absolute vertical 3 × 3 Sobel responses on complete 1200-pixel rows of the blue plane, excluding the border.
4. Estimate a simple update size on equal-offset old and new program windows. Each contiguous run of changes costs eight header bytes plus the changed bytes. Compare floor(n/2) pairs. Ignore a final unpaired byte.
5. Find the largest sum of 15 successive complete minute readings, in watt-minutes. Ignore an odd trailing byte. Return −1 if all windows are incomplete. A missing sample contributes −1,000,000 in the kernels, which outweighs 14 valid values. The independent reference masks incomplete windows explicitly.

## Comparable rules and changes of scope

Follow [the preceding protocol](../../docs/PROTOCOL-012.md) on Windows 2025 x64, Ubuntu 24.04 x64 and macOS 15 Arm64. Compare ZMath separately with C17, C++17 and Rust. Per mode, five tasks × three controls × three hosts yield 45 comparisons. A win requires a strictly lower median of recorded times per request. Report paired ratios and 5,000-resample intervals separately. Timing includes process launch, file open, read, all kernel work, decimal output and exit. Setup, downloads, preprocessing, compilation and independent checks are outside the clock. File caches may be warm.

Each task gets one warm-up and 31 measured groups of 32 requests, then two warm-ups and 101 measured single launches. Reuse 0.1.2's shuffled order, n and seed schedule exactly. The schedule test checks the archived rows. A request now reads n bytes (450,000–550,000) in place of generating n V14 words. Use seed × 104729 modulo the available aligned starts. Alignment is a row for the image, two bytes for watts and one byte otherwise. The batch advances the seed by 137. A shared C driver owns file handling and process startup for all kernels. Each batch rereads its input for each request.

C and C++ compile the same compatible source separately as in the earlier test. Both use Zig cc at -O3, as does ZMath's C17 output. Rust uses edition 2021, opt-level 3 and target-cpu native, with no_std and panic abort for the shared ABI. These are specific implementations. All measured and warm-up outputs must match a separate Python/NumPy oracle. No tuned dataset offsets or precomputed results are available to the timed code. Report single-host noise and scope explicitly. The tasks test native byte processing and do not isolate the six-symbol encoding.
