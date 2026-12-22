# ZMath Code 0.1.7

Use `zmath run main.zm` to run a local program on Windows, macOS or Linux. This update reduces work when reading source and packing or restoring V14 streams. It keeps the Round 43 native backend.

## Windows x64

The x64 download includes the full CLI, compiler and Studio. It omits the optional `zmath-run.exe` after a [Defender alert in 0.1.6](https://github.com/ResearchForumOnline/ZMath-Code/releases/tag/v0.1.6). Subsequent scans of the previous packages reported no threats, but the cause remains unconfirmed. Keep protection enabled and leave any flagged file quarantined. Install in a fresh folder and use `zmath run` even if an old runner is on your PATH.

## Get started

Choose **amd64** for Intel or AMD x64 and **arm64** for Apple silicon or Windows and Linux on Arm. The macOS files use **darwin**. Verify the download against SHA256SUMS.txt and extract the entire archive. With the compiler on your PATH, open a terminal in the extracted folder.

~~~sh
zmath version
zmath run examples/hello.zm
zmath run examples/chip.zm
zmath q bell
zmath studio
~~~

For VS Code, select **Extensions → … → Install from VSIX**, choose **zmath-code-0.1.7.vsix**, open a trusted .zm file and type `zmstart`. [Try the browser playground](https://researchforumonline.github.io/ZMath-Code/).

## What changed

- The scanner processes source one line at a time. The package reader stops scanning for imports at the first program statement.
- Fast stream encoding skips work when a block cannot shrink. Decoding reuses buffers and retains the exact last rank across stored blocks.
- The interpreter delays the V14 product table until a vector operation needs it. The bytecode instruction order is unchanged.
- Five experimental native variants were tested. Round 43 retained the best combined result in this comparison, with 40/45 lower batch medians and 33/45 lower single-launch medians. The 45/45 result applies only to a separate in-memory diagnostic.

[Read the measurements and limitations](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.7/docs/FILE-IO.md) · [Beginner guide](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.7/docs/FIRST-STEPS.md) · [V14 guide](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.7/docs/SYMBOLS.md)

Original software by Shafaet Brady Hussain, Apache 2.0. OpenAI Codex assisted with design, development, testing and analysis. See NOTICE for V14 and third-party licences.
