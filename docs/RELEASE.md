# ZMath Code 0.1.12

Write a calculation once in ZMath and use it from **Python, JavaScript, Kotlin or Go**. The generated module runs inside the app without an installed compiler. Go is new in this release. All four targets now accept read-only integer vectors, including through helper functions.

## Try a signed score

Extract the archive and open a terminal in its top folder. On Windows use `.\zmath.exe` in place of `./zmath`. Generate into a fresh file.

~~~sh
./zmath emit-host examples/host/score.zm -o score.py
python -c "from score import zmath_call; print(zmath_call('raw_score', [3, -4], 0, [-5, 2]))"
~~~

Expect **−23**. The same file exports `packed_score` for V14 words made with `pack5` on both sides. Keep the encoding explicit when using ZChip offset-16 weights. See the [four-language guide](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.12/docs/HOST-MODULES.md) for the conversion and a CPU load example.

## What changed

- Use `len`, checked indexing, `dot` and `zdot` on integer vector inputs. Both dot products require equal lengths. An invalid V14 word stops `zdot`.
- Host functions share a limit of 65,536 input elements per call. The compiler rejects vector writes and allocation during export. Ordinary ZMath programs still support those operations.
- In VS Code, try `zmwindow` to check recent CPU readings or `zmscore` for the two scoring functions. The extension needs the separate compiler.
- Updated packaging preserves archive order across Windows, Linux and macOS. Existing V14 word values and bytecode formats are unchanged.

Choose the archive matching your operating system and CPU and verify its SHA-256 against `SHA256SUMS.txt`. Windows x64 includes the CLI and Studio without the optional separate runner. Use `zmath run main.zm` on every platform.
