# ZMath Code for Visual Studio Code

Use the `zmwindow` snippet for an exportable read-only vector input. This snippet accepts CPU readings and returns one when the latest two are at or below a ceiling.

Type `zmscore` in a new file for two vector scoring functions, `zmhost` for one ZChip weight or `zmcount` inside a function to count V14 payloads. See [Host modules](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.13/docs/HOST-MODULES.md).

Type `zmsigned` inside a function to compare ZMath and ZChip encodings of a signed weight. Try `zmdirection` or `zmrecover` to compare directions or handle bounded recovery. Recovery assumes no more than two flipped bits per word.

Install ZMath Code 0.1.13 on PATH, then install this VSIX using **Extensions > Install from VSIX**. If the compiler is in a different location, set **ZMath: Executable** to its absolute path in your user settings. Open a trusted local folder. Create a file named `main.zm` and type `zmstart` or paste this program.

~~~text
fn twice(x: i64) -> i64:
    return x * 2

fn main() -> i64:
    return twice(21)
~~~

Choose the triangle above the editor. Look for **42** in the integrated terminal. Right-click the file to check, run, debug or profile it. In the debugger, type `step`, then `locals`, then `continue`. The debugger uses the terminal. Gutter breakpoints and the VS Code debug panel are outside this version.

The extension starts the local compiler's language server. It reports errors while you type and provides completion, hover information, a function outline and same-file definitions. Type `zmfor`, `zmword` or `zmfn` for more snippets. Use **ZMath Code: Restart Language Server** after changing a dependency. The extension never installs a compiler or sends your program to an online service.
