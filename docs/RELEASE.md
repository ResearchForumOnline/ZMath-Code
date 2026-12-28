# ZMath Code 0.1.11

Use a single ZMath function in Python, JavaScript and Kotlin. Compile the .zm source during development and distribute the resulting module with your app. The generated code needs no external ZMath process, network access or native extension.

## Try it

Extract the archive, open a terminal there and run the commands below. On Windows use .\zmath.exe in place of ./zmath.

~~~sh
./zmath run examples/host/weights.zm
./zmath emit-host examples/host/weights.zm -o weights.py
./zmath emit-host examples/host/weights.zm -o weights.mjs
./zmath emit-host examples/host/weights.zm -o ZMathWeights.kt
./zmath run examples/host/counts.zm
~~~

The first example multiplies 3 by a ZChip weight of 5 and returns 15. The last counts 32 valid words across the 16,384 possible patterns. Both use the original V14 vocabulary.

## Changes

- The installer now recognises older 0.1.x installations across the change from single to double digit patch numbers. It keeps unrelated files and newer installations intact. The 0.1.10 source tag was tested during development and received no release downloads. Use this version for installation.

- The new emit-host command exports pure signed 64-bit functions, V14 operations and bounded control flow. The modules share instruction and call-depth limits. See [the guide](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.11/docs/HOST-MODULES.md) for interfaces and limits.
- Update vector cells with +=, -=, *=, /= and %=. Even a stateful index expression runs only once. These operations work in ordinary ZMath programs. Vector code remains outside the scalar host exporter.
- The compatibility tests cover every raw 14-bit input, invalid words, integer limits, signed remainders, loops and invalid arguments.
- Windows x64 continues to ship the main CLI without the optional separate runner. Use zmath run on every platform. Existing V14 vocabulary and bytecode formats remain unchanged.

Download the archive for your operating system and CPU or install the VS Code extension. Verify downloads against SHA256SUMS.txt. The extension uses the separate compiler.
