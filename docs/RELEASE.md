# ZMath Code 0.1.5

Try the [interactive six-symbol lab](https://researchforumonline.github.io/ZMath-Code/mirrors.html). Choose two symbols, reflect them and change the stored bits. The lab also shows a six-bit change that passes the validity check.

## Get started

Download the archive for your operating system and CPU. The amd64 build works on 64-bit Intel and AMD systems. Choose darwin-arm64 for Apple silicon. Extract the archive and run `zmath version` from your installation. All six archives include the offline lab, examples, documentation and licences.

For VS Code, install the compiler first, then choose **Extensions → … → Install from VSIX** and select **zmath-code-0.1.5.vsix**. Open a .zm file in a trusted folder and type `zmstart`. The extension provides diagnostics, suggestions, hover help, a function outline and terminal commands. Other editors can use `zmath lsp`.

## New tools

- `zmath pkg add std:stats` installs an offline library. Import it with `use stats`. Libraries can also come from local folders or public GitHub repositories pinned to a commit.
- `zmath debug main.zm` steps through the VM with breakpoints, variables and stack frames. `zmath profile main.zm` counts instructions by line.
- `zmath lab` writes a local interactive HTML file. `zmath demo symbols` tests all 32 mirrored words and the error-detection limits.
- Native byte functions now support concurrent calls with independent execution budgets. The compiler adds dot8, sad8, bits8 and parity64, plus vector paths for supported CPUs.

[Beginner walkthrough](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.5/docs/TOOLING.md) · [Symbol tests](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.5/docs/SYMBOLS.md)

## Measured performance

In the third complete round on five new workloads, ZMath recorded lower medians in **27 of 45 batch** and **29 of 45 single-launch** comparisons against the tested C17, C++17 and Rust implementations. The two-thread bitmap count won all nine batch comparisons. CSV separation won one of nine in batches. Of the paired 95% intervals, 13 batch and four single-launch intervals favoured ZMath. These development measurements include file reads and startup. They cannot establish a universal ranking.

[All three rounds, limitations and raw data](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.5/bench/general/RESULTS.md)

Original software by Shafaet Brady Hussain, Apache 2.0. Development, testing and analysis assisted by OpenAI Codex. See NOTICE for V14 attribution and third-party licences.
