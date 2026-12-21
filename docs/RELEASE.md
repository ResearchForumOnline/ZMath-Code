# ZMath Code 0.1.6

Run a local program with `zmath-run main.zm`. This smaller executable uses the same VM, checks and execution limits as `zmath run`. Keep using `zmath` for Studio, the package manager, compilation, debugging, SSH and optional AI assistance.

## Try it

Download the archive for your operating system and CPU. Pick **amd64** for 64-bit Intel or AMD and **arm64** for Arm. The macOS archives use the name **darwin**. Extract everything together. After adding the directory to your PATH, run these examples from the extracted folder.

~~~sh
zmath version
zmath-run examples/hello.zm
zmath q bell
zmath q digit
zmath-run examples/moving-funnel.zm
~~~

For VS Code, install the compiler first. Select **Extensions → … → Install from VSIX**, choose **zmath-code-0.1.6.vsix**, then open a trusted .zm project and type `zmstart`.

## What changed

- Local scripts can start without loading the Studio and network tools. The offline runner accepts source, bytecode and sealed programs with their original keys.
- Short reads avoid an extra file query where possible. Output combines printed text and a return value in one write when possible. The moving funnel buffers file I/O and checks the final flush before success.
- [ZMath Q](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.6/docs/Q.md) includes a circuit terminal and examples. Simulation and the digit classifier run locally on the CPU.
- The [moving funnel](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.6/docs/FLOW.md) packs and restores binary and V14 streams. The format is experimental. Keep the original file. Compression provides no confidentiality.
- The native backend improves vector loops on x86 and Arm. The selected build retains the Round 43 backend.

## Measured results

Across five tasks on Windows, Linux and macOS, Round 43 recorded **40/45 lower batch medians** and **33/45 lower single-launch medians** against the tested C, C++ and Rust implementations. The paired 95% intervals favoured ZMath in 29 and 15 comparisons respectively. The separate warm-buffer diagnostic reached 45/45 with startup and file I/O excluded. Neither end-to-end mode reached 45/45.

The smaller runner reduced median time in eight of nine Round 43 launch comparisons with the full CLI. Linux source startup was slower in that run. A repeat on Round 44 favoured the runner in all nine. These separate measurements depend on the machine and workload.

[Results, raw data and replay instructions](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.6/docs/STARTUP.md) · [Beginner guide](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.6/docs/FIRST-STEPS.md) · [Interactive six-symbol lab](https://researchforumonline.github.io/ZMath-Code/mirrors.html)

Original software by Shafaet Brady Hussain, Apache 2.0. OpenAI Codex assisted with design, development, testing and analysis. See NOTICE for V14, model data and third-party licences.
