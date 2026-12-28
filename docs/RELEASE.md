# ZMath Code 0.1.13

Use a ZMath function from an existing C17 or C++11 application. Bind a microphone buffer, a drawing surface or a model tensor by name. The compiler checks each function signature and emits a header with explicit errors and per-call state.

## Try it

Run `zmath new desktop DigitLab` in a fresh folder on Windows. The example uses 5,120 V14 words to classify a drawing. It includes a Win32 adapter and build instructions. A separate C compiler is needed to build the executable.

For a real-time example, follow the [native buffer guide](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.13/examples/native/README.md). The included programs draw an audio waveform and compute a single attention head. The [API reference](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.13/docs/NATIVE-HOST.md) describes typed callbacks, numeric ranges, resource limits and failure handling.

## Other changes

- Export classic browser scripts and CommonJS modules alongside ES modules, Python, Go and Kotlin.
- Borrow read-only integer vectors and pass direct buffers using seven storage types. Validate array bounds, nonfinite input and narrowing writes before access.
- Run native functions with checked arithmetic, private scratch space and a shared instruction limit. Platform drivers and model runtimes remain separate dependencies of their respective applications.

The download includes six portable archives and a VS Code extension. Use SHA256SUMS.txt to check files. The Windows x64 archive contains the main CLI and Studio. Use `zmath run` to execute a program. Other archives include the separate runner. The portable programs are unsigned.
