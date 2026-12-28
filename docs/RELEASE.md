# ZMath Code 0.1.14

Create an offline native project with one command. Each project includes ZMath source, a generated header, a C test program and instructions. Start with `zmath new raster Sunset` to draw the scene below.

![Sunset rendered by ZMath Code](https://raw.githubusercontent.com/ResearchForumOnline/ZMath-Code/v0.1.14/docs/raster.png)

- `zmath new raster` draws opaque triangles with clipping, depth tests and interpolated colour.
- `zmath new device` converts planar floating-point audio into interleaved PCM16. A separate read-only Windows probe queries supported output formats.
- `zmath new inference` runs RMS normalization, a gated feed-forward block and output projection on synthetic V14 tensors.
- `zmath new views` reads padded matrix rows, binary16 and bfloat16 input and validated V14 words.

The [native interface](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.14/docs/NATIVE-HOST.md) adds two-dimensional bindings, unsigned 16- and 32-bit storage, half-precision input and direct `z5` access. Existing one-dimensional layouts stay compatible. The operating system still owns device drivers. These CPU examples do not load or run an entire chat model.

Choose your operating system and CPU architecture. The archives contain the compiler, Studio and examples. Windows x64 uses `zmath run` and omits the separate runner. The VS Code extension is a separate download. Compare your file with SHA256SUMS.txt. Portable binaries are unsigned.
