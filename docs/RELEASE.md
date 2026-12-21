ZMath Code 0.1.2 improves the native integer compiler on Apple silicon. It packs more V14 tags per operation, counts tags directly, and checks invalid words in blocks. Integer formatting also changed. The source language and V14 file format are unchanged. Rebuild existing numeric programs with `zmath fast` to use these changes. The browser and interpreter use separate execution paths.

Ask your AI to code with ZMath Code. Try a website, a calculator or a four-lane simulated chip in the [browser playground](https://researchforumonline.github.io/ZMath-Code/). The browser runs locally after loading. It needs no API key.

This release includes the typed language, V14 bytecode and interpreter, Studio, local previews, Python and Node bindings, stdio MCP, an optional paid OpenAI coding agent, opt-in sealed builds, and two native compiler paths.

**Give AI a workbench with limits.** The VM checks memory indexes and execution budgets and exposes no file, network or shell operations to ZMath programs. Studio uses a private local session link and a script-disabled preview frame. [Scope and safety tests](https://github.com/ResearchForumOnline/ZMath-Code/blob/main/docs/SECURITY.md) explain where these controls end.

Choose windows, linux or darwin (macOS). Use amd64 for x64 and arm64 for Apple silicon or other 64-bit ARM machines. [Installation and AI quickstart](https://github.com/ResearchForumOnline/ZMath-Code#install). The portable tools have no publisher signature or Apple notarization. Check SHA256SUMS.txt. Keep the notices with distributions.

On five related V14 workloads the [first 0.1.2 run](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50710426883) achieved 45/45 lower sample medians for batches and 45/45 for single launches against the tested C, C++ and Rust programs. A [separate same-Mac comparison](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50710808680) used 0.1.1 as the control. The measurements apply to these implementations and hosts.

[Language scope](https://github.com/ResearchForumOnline/ZMath-Code/blob/main/docs/LANGUAGE.md) · [Measurements and limits](https://github.com/ResearchForumOnline/ZMath-Code/blob/main/docs/PERFORMANCE.md) · [Privacy](https://github.com/ResearchForumOnline/ZMath-Code/blob/main/PRIVACY.md)
