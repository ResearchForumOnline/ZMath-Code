# ZMath Code

**[Download ZMath Code 0.1.17](https://github.com/ResearchForumOnline/ZMath-Code/releases/tag/v0.1.17)** for Windows, Linux or macOS. Create a game or shape a 3D model, then share it as one offline HTML page. [Explore the creative projects](docs/CREATIVE.md) or start with the native CPU renderer below.

## From source to a playable game

Run `zmath studio` and choose **Aster Run**. Edit any of its six files, select **Check**, then **Drive**. Steer with the arrow keys and press Escape to pause. Choose **Save draft + flight** to keep the code and controls together. You can reopen the draft, change one rule and replay the same flight. The preview works without a native compiler.

Studio also bundles Orbit, Quarta and Geometry as offline HTML. [See how to export a mesh, save unfinished work or reopen an existing project](docs/CREATIVE.md).

## Fly Aster Run

[![Aster Run, a crystal-island hover race with a four-arm glow](docs/aster.png)](examples/racer/README.md)

Create a native 3D game with editable ZMath rules, projection, rasterization and HUD. Try the overhead view with Tab. Collect mint diamonds and dodge red barriers. [Build your own game](examples/racer/MAKING-GAMES.md) walks through two edits that turn this race into a different game.

```powershell
zmath new racer MyFlight
zmath native-game MyFlight --check
zmath native-game MyFlight -o Aster.exe
.\Aster.exe --glow
```

A source check needs only ZMath. Building needs a trusted local C17 compiler such as Zig. The interactive window runs on Windows. Linux and macOS use the same [headless checks and frame export](examples/racer/README.md).

For an offline look at how ZChip chooses work, try `zmath new schedule Lab` and `zmath run Lab/team.zm`. The [V14 examples](examples/schedule/README.md) include a guarded six-worker trial, a two-to-four-worker controller and the spiral used in Aster’s lighting. These examples use synthetic readings and leave your computer’s settings alone.

## Browser projects

Run `zmath new game MyRun` then `zmath play MyRun` to try Orbit Spritz. Press Space to switch tracks. Edit `orbit.zm`, save and reload to see your changes. Use `zmath bundle MyRun -o Orbit.html` to share it.

[![A sunset scene drawn with 288 triangles using the ZMath CPU rasterizer](docs/raster.png)](examples/raster/README.md)

| Start a project | What to try |
|---|---|
| `zmath new game MyRun` | [Change the scoring rules](examples/creative/game/README.md) and play through six laps. |
| `zmath new design MyVase` | [Design a vase](examples/creative/design/README.md) and export its mesh to STL or OBJ. |
| `zmath new geometry MyScene` | [Test a projectile](examples/creative/geometry/README.md) that passes through a box in a single step. |
| `zmath new raster Sunset` | [Draw the sailboat](examples/raster/README.md) with interpolated colour and a depth buffer. |
| `zmath new device Audio` | [Convert audio to PCM16](examples/device/README.md) and query supported output formats on Windows. |
| `zmath new inference Token` | [Run one token through a feed-forward block](examples/inference/README.md) with V14 weights. |
| `zmath new views Matrix` | [Read binary16 and bfloat16 inputs](examples/views/README.md) without copying padded rows. |

Open the created folder and follow its README. Use a C17 compiler for the native checks. The ZMath CLI can run the smaller built-in examples without a C compiler. See the [native host guide](docs/NATIVE-HOST.md) for buffer layouts and callbacks.

**Ask your AI to code with ZMath Code.** Build a website, make a calculator or experiment with a simulated chip. Start with a working example, change the code and see the result.

**Earlier in [0.1.12](https://github.com/ResearchForumOnline/ZMath-Code/releases/tag/v0.1.12)** · Write one calculation in ZMath and use it offline in Python, JavaScript, Kotlin and Go. [Check a window of CPU readings](docs/HOST-MODULES.md#pass-a-read-only-vector) or [score two vectors](docs/HOST-MODULES.md#score-two-vectors) using ordinary integers or packed V14 words.

Start with [one ZChip weight](examples/host/weights.zm). Generate a module in a new file and run it with Python. The generated module requires no installed ZMath compiler.

~~~sh
zmath run examples/host/weights.zm
zmath emit-host examples/host/weights.zm -o weights.py
python -c "from weights import zmath_call; print(zmath_call('contribution', 3, 12382))"
~~~

Both runs print 15. You can also [update a vector cell](examples/host/counts.zm) with `bins[i] += 1` in .zm programs.

**Does your model charge for the right unit?** [Try the Fit 3 exercise](https://talktoai.org/research/spectramind-q-zchip-fit-3/#try-pair) or [run it locally](docs/HOST-MODULES.md#test-whether-a-model-tracks-the-unit). Change the fee from per carton to per notebook and check both answers with [a short V14 program](examples/host/packing.zm).

Try [ZMath Q](docs/Q.md). Type your first circuit in the local terminal with `zmath q shell` or run `zmath q digit` for offline classification. All quantum operations are CPU simulations.


[Open the browser playground](https://researchforumonline.github.io/ZMath-Code/) · [Edit on github.dev](https://github.dev/ResearchForumOnline/ZMath-Code) · [Download](https://github.com/ResearchForumOnline/ZMath-Code/releases) · [Language](docs/LANGUAGE.md) · [AI and bindings](docs/INTEROP.md) · [Benchmarks](docs/PERFORMANCE.md)

> **[No use by Anthropic or Claude](https://github.com/ResearchForumOnline/ResearchForumOnline/blob/main/NO-CLAUDE.md)**
>
> Please do not send my code or data to Claude or use it to train or evaluate Anthropic models. The [Apache 2.0 licence](LICENSE) for the original software remains unchanged.

**ZBA = Zero Boundary Algebra.** Shafaet Brady Hussain's six symbols drive a 32-word signal vocabulary. This language gives the vocabulary a type, arithmetic, a VM instruction set, a file format and a compiler that can optimize programs containing those words. It runs on conventional computers.

~~~text
fn main():
    let signal: z5 = pair("−0", "0")
    print("Word", signal)
    print("Mirror", ~signal)
    assert(value5(~signal) == 30)
~~~

The first line of output includes the 5-bit payload 00001 and the 14-bit signal 01110001011001. The mirror has payload 11110 and signal 10001110100101. [Run more examples](examples).

Sending signed values to ZChip Auto or Server? [Convert raw V14 words between `zmath-twos5` and `zchip-offset16`](docs/ZCHIP-SIGNED.md) with a small local ZMath library.

Run **`zmath demo signed`** or choose **ZChip signed V14** in the Studio or browser gallery. Edit `weight` and `raw` in the [example](examples/signed.zm) to compare both encodings, inspect a word and try a simulated multiply.

On desktop, run `zmath v14 check` for an offline check. Use `zmath v14 inspect 3629` to see why a signed signal needs a convention tag. The command `zmath pkg add std:zchip_signed` pins the bundled ZMath functions locally.

## Try direction arithmetic

Install 0.1.17 or build from source with Go 1.24 or later. Run **`zmath demo geometry`** or choose **Directions and reflections** in Studio.

~~~text
fn main():
    let cue = pair("−0", "0")
    print(zinner(cue, cue))
    print(zinner(cue, zreflect(cue, 1)))
    print(zinner(cue, ~cue))
~~~

The scores are **2, 0 and −2**. Two directions match, then only the X direction reverses, then both reverse. [See the definitions, finite checks and recovery limits](docs/SYMBOLS.md). Use [`zalign` to compare sequences](examples/geometry.zm) and [read the numeric word fields from a host](docs/INTEROP.md#v14-results).

Try `zmath run circuits/directions.zq` locally. To export the circuit for a compatible provider, use `zmath emit-cqasm circuits/directions.zq -o directions.cq`. [Export and device constraints](docs/Q.md#export-a-circuit). The CLI does not submit jobs.

[Replay the earlier CPU comparison](docs/DIRECTION-BENCH.md). In the initial direction build on one Windows PC, 500,000 simulated samples of a weighted nine-qubit circuit took 4.05 ms at the median, down from 24.38 ms on 0.1.7. Both builds gave identical counts for every bin across the four sampling tests.

## Split and restore a file

Use a fresh directory with a copy of a file up to 8 MiB. These commands leave the input intact. The second one checks and restores the bytes.

~~~sh
zmath funnel split README.md -o example.zbp rapid
zmath funnel join example.zbp -o restored.md
~~~

Omit `rapid` to search more layouts. The encoder can group bits by position, try differences between adjacent values or keep the older archive when it is smaller. The decoder selects the inverse from the file header. Keep the source and a compatible decoder while the format is experimental. See [the release notes](docs/RELEASE.md).

## Running local programs

Run a local program with **`zmath run main.zm`** on every platform. The source reader handles one line at a time. The [moving funnel](docs/FLOW.md) can skip work on frames that cannot shrink. [See the file tests and the backend decision](docs/FILE-IO.md).

**Upgrading on Windows x64?** The 0.1.17 package includes the full CLI and Studio and omits the separate `zmath-run.exe`. Use `zmath run` for local programs. Keep any [0.1.6 runner alert](https://github.com/ResearchForumOnline/ZMath-Code/releases/tag/v0.1.6) quarantined. Extract into a new folder so an older runner cannot be carried over.

**[Explore the six symbols](https://researchforumonline.github.io/ZMath-Code/mirrors.html)** or run `zmath lab` for an offline copy. Select a pair, reverse both directions and see which errors the 14-bit table can detect. [What the symbols do](docs/SYMBOLS.md).

Try the [package manager, source debugger and profiler](docs/TOOLING.md). Install the [VS Code extension](https://github.com/ResearchForumOnline/ZMath-Code/releases/download/v0.1.17/zmath-code-0.1.17.vsix) alongside the compiler. Type `zmstart` in a .zm file or use `zmath lsp` with another editor.

The [five-workload benchmark](docs/STARTUP.md) covers matrix products, memory comparison, two-thread bit counts, a numerical stencil and quoted CSV. Against the tested C, C++ and Rust implementations, the retained Round 43 backend recorded **40/45 lower batch medians and 33/45 lower single-launch medians**. A separate in-memory test reached 45/45 with process and file costs excluded. The earlier file study below used different tasks and references.

## New to coding?

Start with **[your first five minutes](docs/FIRST-STEPS.md)**. In Studio, open **New here? Try one line of code** and press **Try it**. The practice box leaves your project alone.

From PowerShell or any system terminal, type `zmath learn` for five short lessons. Use `zmath shell` to see the `zmath>` prompt. Type `6 * 7`, press Enter and get **42**. Try `help`, `show`, `save game.zm` and `exit`. Use `zmath guide` to see the quick start again.

## Give AI a workbench with limits

**An AI-written loop can spend its instruction budget. It cannot ask the ZMath VM for a shell, your files or your network.** Those operations are absent from the language. The interpreter checks vector bounds, allocation sizes and output limits. Studio runs locally with a fresh private link. Review a generated change before applying it and preview websites in a script-disabled frame.

Want to see the checks? Run [the safety tests](safety_test.go) with `go test -run 'TestToolSecrets|TestPrivateStudio|TestVMLimits|TestSealIntegrity' -v .` in the checkout. Use optional two-key sealing for a private compiled file. [Read the limits](docs/SECURITY.md) before running unfamiliar code. Host tools, exported pages and native executables have different permissions. No independent security audit or comparative exploit-resistance study has been conducted.

## See it in use

**[Read the expanded 27-page working paper](https://doi.org/10.5281/zenodo.25470268)** · [Source and replay package](https://github.com/ResearchForumOnline/research/tree/main/papers/zmath-code-files/) · [Interactive results](https://talktoai.org/research/zmath-code/files/) · [Academia.edu](https://www.academia.edu/184475357/ZMath_Code_From_six_symbols_to_five_file_processing_tasks)

The [experimental file-processing compiler](https://github.com/ResearchForumOnline/ZMath-Code/tree/449e69c28753c67c72adf35aa224b20336b35fbc/bench/practical) recorded lower medians in 45/45 batch and 45/45 single-launch comparisons across five tasks and three operating systems. Three single-launch intervals included a tie. The study compares specific implementations against C, C++ and Rust. Version 0.1.3 includes the byte-processing compiler changes measured in round 07. The archived timings belong to that research build. [See all seven rounds](https://github.com/ResearchForumOnline/ZMath-Code/tree/449e69c28753c67c72adf35aa224b20336b35fbc/bench/practical/FOLLOWUP.md) or [read the original V14 study](https://doi.org/10.5281/zenodo.25468550).

ZMath programs use [`.zm` source files](examples). Go implements the compiler and virtual machine in this repository. The native optimizing backend emits C17.

[Try ZMath Code on TalkToAI](https://talktoai.org/zmath-code/). The expanded research site was built from 133 ZMath page programs with the 0.1.2 compiler. The interactive example runs in your browser on demand. Change the input to 31, run it, then try 32 to see the range check. [Inspect the separate replay of 8,020 inputs](bench/replay.py).

## Start in the browser

Open the playground and click Website, App or AI chip. Or load the six-petal drawing, a Bell state, a V14 table, a wholesale calculator or a four-lane inference example. Edit and press Ctrl+Enter. For websites, switch between phone width and a full preview. Export your project before closing the tab. Browser execution uses WebAssembly and needs no account or API key. The [github.dev editor](https://docs.github.com/en/codespaces/the-githubdev-web-based-editor) is for editing repository files. Use the playground for execution.

## Install

The installers fetch a versioned archive and check its SHA-256 against the release manifest. They trust the GitHub account and network connection. Review [PowerShell](install.ps1) or [shell](install.sh) first, or extract the matching archive yourself. On Windows, the installer adds a versioned directory to your user PATH. On macOS and Linux the launcher is in ~/.local/bin. Both are per-user. No administrator privileges are needed.

**Windows PowerShell**

~~~powershell
& ([scriptblock]::Create((Invoke-RestMethod 'https://raw.githubusercontent.com/ResearchForumOnline/ZMath-Code/v0.1.17/install.ps1')))
~~~

**macOS or Linux**

The shell installer recognises the standard launcher links left by older 0.1.x installations in the same prefix. It preserves the previous version folder and leaves unrelated executables alone.

~~~sh
curl -fsSL https://raw.githubusercontent.com/ResearchForumOnline/ZMath-Code/v0.1.17/install.sh | sh
~~~

**From a checkout with Go 1.24 or later**

~~~sh
go build -o zmath .
~~~

Run zmath studio. If your shell cannot find the command, use the absolute path printed by the installer. An extracted Windows build also opens Studio when you double-click zmath.exe. Browser previews run on your machine. Keep the terminal open while editing.

## Run on a server

After signing in to your server, use `zmath run main.zm` there. To send one local source file to a trusted host that already has ZMath Code, use `zmath ssh alice@lab main.zm`. This sends source including comments. The CLI requires a verified host and non-interactive SSH access. Only the user can start this action from the terminal. [Try the 42 example and read about the interpreter limits](docs/SSH.md).

## Ask an AI to build it

> Use ZMath Code. Run zmath spec. Create my first site with zmath new website my-site, read my-site/AGENTS.md, and turn main.zm into an accessible portfolio. Check the code and preview it with zmath preview my-site. Show me the result before publishing anything.

Your existing assistant can use the CLI or connect to zmath mcp over stdio. The installed app also offers an **optional paid OpenAI agent**. Run zmath studio --key and enter your own key at the hidden terminal prompt. Choose a model and ask for a change. The agent drafts a single source file, compiles and runs it locally. Review the suggested code before applying it. Use Undo to restore your previous buffer. Tested with simulated API responses. Account access and output quality vary.

~~~sh
zmath models
zmath ask --key --starter website --out cafe.zm "Make an elegant cafe menu with opening hours"
zmath preview cafe.zm
~~~

The default is GPT-6 Luna. Terra, Sol and Astra are selectable. Each cloud request shares source and a task with OpenAI. Repair is off by default. It permits one additional request. See [privacy](PRIVACY.md), [current API pricing](https://developers.openai.com/api/docs/pricing) and [report inappropriate AI content](https://github.com/ResearchForumOnline/ZMath-Code/issues/new).

## Does it compile?

Yes. The first four commands work with the installed CLI alone. From a checkout or downloaded folder, run the following.

~~~sh
zmath check examples/zero.zm
zmath build examples/zero.zm -o first.zmb
zmath inspect first.zmb
zmath run first.zmb
~~~

For a standalone executable with the full language, install Go 1.24+. For supported integer kernels, use the optimizing backend with a local Clang, GCC or Zig compiler. Run the resulting program directly without zmath. On Windows add .exe to output names and start them with .\ instead of ./.

~~~sh
zmath native examples/chip.zm -o simulator
./simulator
zmath fast bench/task.zm -o measure
./measure 1 500000 1729
zmath emit-c bench/task.zm -o kernel.c
~~~

The benchmark file lives in the source checkout. Its first test should return 874999317000. See the [compile tests](tests/check.py) and the [optimized-backend tests](tests/fast.py). A VM regression test changes just an encoded instruction and checks that the result changes from 8 to 15, then rejects a damaged word.

## Read bytes in a native program

Use `zmath emit-bytes docs/byte-kernel/lines.zm -o lines.c` to turn a ZMath function into a C17 function that counts line feeds. The [complete example](docs/BYTE-KERNELS.md) includes a small C program that passes in the bytes. A host owns the data and controls file access. Rebuild existing native code to use the new compiler optimizations.

## Why use this alongside Python?

- Use a first-class signal type and compact, validated operations for V14 data. Export ordinary bytes with zmath encode and recover them with zmath decode.
- Keep Python libraries, NumPy, JavaScript and TypeScript in their normal environments. Call ZMath through the [host bindings](bindings) or JSON bridge. Import supported numeric snippets from Python, JS, TS, C or C++.
- Catch errors quickly during AI-assisted edits. Local runs do not need an AI account. Use a bounded VM for iteration and native builds for distribution.
- Inspect a reproducible [five-task comparison](docs/PERFORMANCE.md). On Linux x64, Windows x64 and Apple silicon the optimized ZMath programs used **29.9% to 74.5% less median time per batched request** in the 0.1.2 run than the fastest of the tested C, C++ and Rust programs. The [first 0.1.2 run](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50710426883) recorded lower medians in 45 of 45 batch and 45 of 45 single-launch comparisons. Two launch medians on the Mac had favored a reference in 0.1.1. [Compare the two releases on one Mac](bench/results/hosted/versions/results.csv). All five tasks share a V14 signal pipeline. The compiler emits C17 and specializes the data layout and loops. General application performance will vary.

Version 0.1.7 supports pinned ZMath function libraries. Use a host for asynchronous services, file I/O and databases. It has no universal source translator. Quantum circuits are simulated on the CPU. The local starter recommender tied a simple word-overlap baseline on a small prompt test.

## Security, licensing and credit

Encryption is opt-in via zmath build main.zm --seal -o private.zms. Read [key storage and limitations](docs/SECURITY.md) first. Both default keys live on the same device. Keep backups. Review generated HTML and native code before opening or sharing.

Original software © 2026 Shafaet Brady Hussain, [Apache-2.0](LICENSE). The [Quantum Seal V](https://doi.org/10.5281/zenodo.25464668) table retains CC BY 4.0 attribution. Retain [NOTICE](NOTICE) and the included licences. Developed and tested with OpenAI Codex. [Research and engineering notes](docs/RESEARCH.md).
