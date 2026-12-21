# ZMath Code 0.1.3

Process a buffer from your own application with a ZMath function. The new `emit-bytes` command generates a C17 function that takes a read-only byte buffer and one integer argument. Your host program retains control of file access. The [short example](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.3/docs/BYTE-KERNELS.md) counts line feeds and includes both source files.

The native compiler now supports byte comparisons, little-endian reads, checked decimal pairs, sparse matching and vector reductions on supported CPUs. Rebuild generated code to pick up the changes. The input limit is 1 MiB per call. Use separate workers for concurrent calls.

This release carries the compiler improvements from [round 07 of the five file tests](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.3/bench/practical/FOLLOWUP.md). The [paper and replay archive](https://doi.org/10.5281/zenodo.25470268) report measurements from that experimental build. Three single-launch intervals included a tie. CPU, data and compiler choices affect performance.

Ask your AI to code with ZMath Code. Try a website, a calculator or a four-lane simulated chip in the [browser playground](https://researchforumonline.github.io/ZMath-Code/). The browser runs locally after loading. It needs no API key.

This release includes the typed language, V14 bytecode and interpreter, Studio, local previews, Python and Node bindings, stdio MCP, an optional paid OpenAI coding agent, opt-in sealed builds, and two native compiler paths.

**Give AI a workbench with limits.** The VM checks memory indexes and execution budgets and exposes no file, network or shell operations to ZMath programs. Studio uses a private local session link and a script-disabled preview frame. [Scope and safety tests](https://github.com/ResearchForumOnline/ZMath-Code/blob/main/docs/SECURITY.md) explain where these controls end.

Choose windows, linux or darwin (macOS). Use amd64 for x64 and arm64 for Apple silicon or other 64-bit ARM machines. [Installation and AI quickstart](https://github.com/ResearchForumOnline/ZMath-Code#install). The portable tools have no publisher signature or Apple notarization. Check SHA256SUMS.txt. Keep the notices with distributions.

[Language scope](https://github.com/ResearchForumOnline/ZMath-Code/blob/main/docs/LANGUAGE.md) · [Measurements and limits](https://github.com/ResearchForumOnline/ZMath-Code/blob/main/docs/PERFORMANCE.md) · [Privacy](https://github.com/ResearchForumOnline/ZMath-Code/blob/main/PRIVACY.md)
