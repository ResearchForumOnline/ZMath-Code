# ZMath Code 0.1.6 | From first file to debugger

## Run a local file

In the GitHub packages, `zmath-run main.zm` uses the same interpreter as `zmath run main.zm`. Arguments go after the file name. For repeated runs, first use `zmath build main.zm -o main.zmb` in a folder with no existing main.zmb, then `zmath-run main.zmb`. The runner can read sealed files with the original keys. Use `zmath` for Studio, libraries, the debugger and the AI agent. If you use the Microsoft Store alias, `zmath run` works as before.

## Make something change

In an empty folder, run `zmath pkg add std:stats`. Save this as `main.zm`.

~~~text
use stats
fn twice(x: i64) -> i64:
    let y = x * 2
    return y
fn main(x: i64) -> i64:
    let v = twice(x)
    return clamp(v, 0, 100)
~~~

Try `zmath run main.zm 21`. The answer is 42. Change the input to 60. The answer becomes 100 because the library caps the result.

## Look inside

Run `zmath debug main.zm 21`. Press Enter after each command.

| Type | What to look for |
| --- | --- |
| `break 4` | The return inside twice |
| `step` | Enter twice with the argument 21 |
| `stack` | The call from main |
| `continue` | Stop before line 4 executes |
| `locals` | x is 21 and y is 42 |
| `out` | Go back to main |
| `print v` | The value returned to main |
| `continue` | Result 42 |

Use `next` to step over a call, `list` to view nearby code, `clear` to remove breakpoints and `quit` to stop. A breakpoint names an executable line. Use a separate line for each statement. The debugger supports .zm source in the VM with scalar command-line inputs. Imported functions are appended after the main source. Their line numbers refer to this combined program. Native executables, sealed artifacts and browser sessions are separate.

Run `zmath profile main.zm 21` for the number of executed VM instructions on each line. A single built-in can do much more work than an addition. Use a timer for elapsed time.

## Save a working copy

~~~sh
zmath pkg verify
zmath build main.zm -o main.zmb
zmath run main.zmb 21
~~~

The bytecode includes the resolved functions. It runs without the package folder. Keep `zmath.lock` and `.zmath/packages` in version control with the source. Review new code with `zmath pkg show stats`. A hash checks a file against the lock. Only use a reviewed lock and trusted sources.

## Share your own functions

Create a folder for the library and run `zmath pkg init ramps 1.0.0` inside it. Edit lib.zm. Each library contains zmath.json and lib.zm and must compile by itself without a main function. Names use lowercase letters, digits and underscores, starting with a letter. Versions are three non-negative numbers separated by dots.

Back in the application, run `zmath pkg add ../ramps` and put `use ramps` before the first instruction. The path is relative to your current terminal directory. Duplicate function names are rejected. The bundled examples/ramps directory shows a complete package.

| Command | Behaviour |
| --- | --- |
| `zmath pkg list` | Show names, versions and origins |
| `zmath pkg add std:stats` | Install clamp, sum_values and mean offline |
| `zmath pkg add github:OWNER/REPO/PATH@COMMIT` | Fetch one public library. Use a full 40-character lowercase commit. Omit /PATH for a library at the repository root. |
| `zmath pkg update SOURCE` | Replace an existing pin deliberately |
| `zmath pkg install` | Restore missing bundled or GitHub files from their pins |
| `zmath pkg remove NAME` | Remove the entry, keeping cached content |

For a missing local file, restore the cached snapshot from version control or add the identical library again. Modified cached files fail verification. Keep a backup and inspect changes before replacing any file. The first version uses a flat namespace, up to 64 direct dependencies and a combined 1 MiB source limit. It has no central registry, transitive resolution, hooks or automatic updates. Use the desktop CLI for imports. The standalone browser compiler, JSON source bridge and Studio text buffer work with self-contained programs.

## Edit with completions

Install the compiler, then get **zmath-code-0.1.6.vsix** from the release. In VS Code select **Extensions**, the **…** menu, then **Install from VSIX**. Open a trusted local folder and create a .zm file. A custom compiler location can be set in the user setting `zmath.executable` with an absolute path. Reopen VS Code after a PATH change. The extension uses the local CLI.

Type `zmstart` for a starter, `zmfn` for a function, `zmfor` for a loop or `zmword` for a mirrored pair. Click the triangle to run or right-click for Check, Debug or Profile. Debug opens the terminal. Use `break 4` there. The native VS Code debug sidebar and gutter are outside this version.

Other editors can start `zmath lsp` on standard input and output with full-document sync and UTF-16 positions. It supports compile diagnostics, completions, function hover, outline and definitions in the open document. Restart the server after changing packages. The server does not run the program.

## Explore the six symbols

Open [the offline diagram](mirrors.html) or run `zmath lab my-lab.html` to produce a fresh copy. Open the saved HTML directly. The restricted preview disables JavaScript. Run `zmath demo symbols` for the exhaustive error tests. See [the measurements and limitations](SYMBOLS.md).
