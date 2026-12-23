# ZMath Code 0.1.8

This release adds signed direction comparisons, reflections and optional two-bit recovery. The previous word encoding and strict file decoder are unchanged.

## Try it

Extract the entire archive. Start a terminal inside it. On Windows, use `.\zmath.exe` in place of `./zmath`.

~~~sh
./zmath version
./zmath demo geometry
./zmath run examples/geometry.zm
./zmath run circuits/directions.zq
./zmath emit-cqasm circuits/directions.zq
~~~

The circuit commands use the local simulator and print cQASM 3.0 source. They never submit a job. The renderer and compiler run offline. An optional AI connection is described in PRIVACY.md.

## Lossless file experiments

~~~sh
./zmath funnel split README.md -o example.zbp rapid
./zmath funnel join example.zbp -o restored.md
./zmath funnel split help
~~~

Use new output paths. Compare the restored bytes with your original. The desktop CLI accepts files up to 8 MiB and checks each split for an exact round trip before writing. With no method, it compares the existing ZMF1 archive with additional reversible layouts and keeps a smaller candidate when available. The faster `rapid` search uses a bounded sample, which can miss the smallest option. Small files can grow.

Use `join` to read either ZMF1 or the experimental ZBP1 format. Older releases cannot open ZBP1. Preserve the source and a copy of this decoder. Checksums catch accidental damage. Anyone who can read the archive can recover the data.

## Changes

- `phasedot`, `zinner`, `zreflect` and `zalign` give the six named directions concrete vector operations. Read [the definitions](SYMBOLS.md).
- `recover14` returns a five-bit payload or −1. Only use it when at most two bit flips are assumed. Input and bytecode checks remain strict.
- The VM now uses direct pair lookup. For at least 262,144 samples the CPU simulator uses a 14-bit index and resolves ambiguous ranges against the cumulative probabilities. The C backend can reuse the checked inputs to a word comparison.
- Use `orient`, `unorient` and `barrier` in .zq files. [Learn the circuit syntax](Q.md). The word table is also available under `v14` in `zmath spec`.
- The optional VS Code extension provides `zmdirection` and `zmrecover` snippets. In a trusted workspace set the compiler path to this version if an older CLI is installed.
- A standalone WebAssembly editor works without a server. It runs the example on opening. The desktop compiler also supports native builds and local files.

Keep this build separate from earlier versions. The Windows x64 package contains only the main executable. Do not copy an older runner into it. On other builds the optional runner is available. Use `zmath run` everywhere.

Copyright 2026 Shafaet Brady Hussain. See NOTICE and LICENSE for attribution, third-party components and AI assistance.
