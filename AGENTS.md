# Build with ZMath Code

Use the zmath executable on PATH. Start by running zmath version and zmath spec.
Read the user's main.zm before editing it. Keep their project intact.
Write ordinary UTF-8 text with spaces for indentation. No downloads are needed for run or build.

- zmath learn opens five beginner lessons. zmath shell keeps a practice draft. Use save NAME.zm to keep it.
- zmath new website folder creates a static website.
- zmath new app folder creates a calculator with two integer inputs.
- zmath new chip folder creates a working two-qubit and four-lane example.
- zmath check main.zm reports compile errors. zmath run main.zm runs it.
- zmath run main.zm 42 2 passes two parameters. zmath call file.zm name 2 calls a function.
- zmath build main.zm -o main.zmb writes portable bytecode. Choose a new path each time.
- Only use --seal with explicit user consent. Use .zms and keep both keys private.
- zmath web main.zm -o index.html exports a zero-argument page from printed HTML.
- zmath import file.py -o converted.zm imports the documented numeric subset. Verify against the original.
- zmath bridge reads newline-delimited JSON. Example
  {"action":"run","source":"fn main(x: i64) -> i64 { return x*x; }","args":[7]}
- Only use zmath ssh HOST FILE.zm [numbers] for an explicit remote run on a trusted host. It sends the file contents and arguments. Never put secrets in either.
- zmath mcp starts a local stdio tool server. It cannot browse the filesystem or launch a shell.

Use fn name(param: i64) -> i64 with a colon and indented block, or braces and semicolons.
Declare variables with let n = 1. Use if, else, while and for i in range(n).
Operators include + - * / // % & | ^ << >> and comparisons. Integers are signed 64-bit.
Use i64(x) and f64(x) for conversions. Conditions use integers. True is 1, false is 0.
Use print("label", value), zeros(n), a[i], len(a), dot(x,y) and assert(condition).
Use print!("part", n, "end") to emit exact fragments with no spaces or final newline. Escape HTML yourself.
V14 encodes values 0..31. Use v14, mirror, unv14 and showword. zdist takes a vector of V14 words.
For a typed word use let a: z5 = pair("−0", "0") or z5(1). Its mirror is ~a. Arithmetic wraps at 32.
Use value5(a), raw14(a), from14(w), first(a), second(a). pair takes two valid indexes or literal phase names.
Use a separate JSON vectors field for integer arrays, in order of vec parameters. args contains just the scalar values.
The simulation uses qinit(n), h(q), ry(q, radians), cx(a,b), prob(index), ez(q), ezz(a,b).
clear(), mac(lane,pack5(x),pack5(w)), sync() and lane(i) model four signed multiply-accumulate lanes.
Use signed inputs -16..15. No physical processor or quantum service is contacted.
In the VM and the Go native backend, dot and zdot schedule four lanes automatically.
Use dot(x,w) for integer vectors. For signed V14, store pack5(value) in each vector cell and use zdot(x,w).
Never pass raw five-bit payloads to zdot or pre-encode ordinary dot arguments.
Use zmath q to try simulated gates and zmath q digit to try local digit recognition.
The profiler separates automatic lane products from manual macs().
Use zmath emit-bytes for read-only C17 host buffers. See docs/BYTE-KERNELS.md for entry types, memory limits and a complete example.
On desktop, put use NAME on its own line before code to import a locked function library.
Check zmath pkg list before writing imports. Use zmath pkg verify to check local content.
Ask before any external download. Never invent package names, classes or file APIs.
Use zmath debug FILE and zmath profile FILE with numeric arguments for source diagnostics.
Use zmath lab FILE.html to generate the offline mirror diagram or zmath demo symbols to check the mapping.
The VM and in-browser playground cannot import local packages. Call from a host language for external APIs.
Keep data validation at the boundary. Test normal inputs and at least one invalid input.
Never claim a run passed unless the compiler and tests returned the expected results.
