ZMath Code 0.1.1 adds exact output for static websites. Use `print!("word-", 7)` to write `word-7` with no extra spaces or newline. See [the example](https://github.com/ResearchForumOnline/ZMath-Code/blob/main/examples/signal-card.zm). Ordinary print and the V14 format stay unchanged.

Ask your AI to code with ZMath Code. Try a website, a calculator or a four-lane simulated chip in the [browser playground](https://researchforumonline.github.io/ZMath-Code/). The browser runs locally after loading. It needs no API key.

This release includes the typed language, V14 bytecode and interpreter, Studio, local previews, Python and Node bindings, stdio MCP, an optional paid OpenAI coding agent, opt-in sealed builds, and two native compiler paths.

**Give AI a workbench with limits.** The VM checks memory indexes and execution budgets and exposes no file, network or shell operations to ZMath programs. Studio uses a private local session link and a script-disabled preview frame. [Scope and safety tests](https://github.com/ResearchForumOnline/ZMath-Code/blob/main/docs/SECURITY.md) explain where these controls end.

Choose windows, linux or darwin (macOS). Use amd64 for x64 and arm64 for Apple silicon or other 64-bit ARM machines. [Installation and AI quickstart](https://github.com/ResearchForumOnline/ZMath-Code#install). The portable tools have no publisher signature or Apple notarization. Check SHA256SUMS.txt. Keep the notices with distributions.

The [0.1.1 measurements](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50706164929) reproduced the lower median times for all five batched V14 tasks against the tested C, C++ and Rust implementations across three operating systems. Single launches on macOS gave mixed results. See the full comparison before drawing conclusions.

[Language scope](https://github.com/ResearchForumOnline/ZMath-Code/blob/main/docs/LANGUAGE.md) · [Measurements and limits](https://github.com/ResearchForumOnline/ZMath-Code/blob/main/docs/PERFORMANCE.md) · [Privacy](https://github.com/ResearchForumOnline/ZMath-Code/blob/main/PRIVACY.md)
