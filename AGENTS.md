# Build with ZMath Code

Use the zmath executable on PATH. Start by running zmath version and zmath spec.
Read the user's main.zm before editing it. Keep their project intact.
Write ordinary UTF-8 text with spaces for indentation. No downloads are needed for run or build.

- zmath learn opens five beginner lessons. zmath shell keeps a practice draft. Use save NAME.zm to keep it.
- zmath studio opens the project editor. zmath serve folder loads its known sources without writing to disk. Use Save .zm only to preserve a project's custom support files. Use Save draft to keep unfinished code or a recorded flight.
- zmath new game folder creates a game. Edit orbit.zm for game rules or arcade.js for presentation.
- zmath new schedule folder creates offline V14 scheduling, spiral support and load examples. Run zmath run folder/team.zm.
- zmath new racer folder creates a native 3D racer. Check with zmath native-game folder --check. Build with zmath native-game folder -o Aster.exe using a trusted C17 compiler. Read the local README before editing engine.zm, game.zm, canvas.zm, world.zm, overhead.zm or hud.zm.
- zmath new design folder creates a 3D editor. Edit quarta.zm for its geometry rules.
- zmath new geometry folder supplies fixed-point math, projection and collision helpers.
- Use zmath play folder on your own game or design and reload after edits. This runs the local HTML and JavaScript. Use zmath bundle folder -o NEW.html for an offline build. The main .zm source is listed in play.json. Keep generated JavaScript out of that file.
- zmath new website folder creates a static website.
- zmath new app folder creates a calculator with two integer inputs.
- zmath new chip folder creates a working two-qubit and four-lane example.
- zmath new desktop folder creates a Win32 drawing app with a local V14 classifier. Edit main.zm. See the project README for native builds.
- zmath check main.zm reports compile errors. zmath run main.zm runs it.
- Use zmath run main.zm on all platforms. Windows x64 packages omit the optional zmath-run executable.
- zmath run main.zm 42 2 passes two parameters. zmath call file.zm name 2 calls a function.
- zmath build main.zm -o main.zmb writes portable bytecode. Choose a new path each time.
- Only use --seal with explicit user consent. Use .zms and keep both keys private.
- zmath emit-host file.zm -o module.py embeds pure integer functions. Use .mjs for JavaScript, Kernel.kt for Kotlin or .go for Go. Host functions can read vec arguments with len, indexing, dot and zdot. Pass ordinary integers to dot. For zdot, use pack5 words on both sides. The inputs share a 65,536 element limit. See docs/HOST-MODULES.md.
- Use emit-host -o meter.js for a classic browser script named ZMath_meter, or meter.cjs for CommonJS. Use meter.h for C17 and C++11. The native backend supports f64, z5, private working vectors and explicit --bind callbacks. Check result.error before consuming .value or .real. Never bind untrusted operations or give callbacks access to arbitrary files or commands. See docs/NATIVE-HOST.md.
- Indexed updates like bins[i] += 1 read the original cell once before evaluating the right-hand side. Host export rejects allocation, mutation and vector returns. Use the VM for those features.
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
Use phasedot(a,b) on the six indices or phase names. In order they represent +X, -X, +Y, -Y, +Z, -Z.
Use zinner(a,b) on typed words and zalign(x,y) on equally long vectors of raw V14 words.
zreflect(a,mask) flips the X, Y and Z axes selected by mask bits 1, 2 and 4. zreflect(a,7) equals ~a.
recover14(raw) returns a payload or -1. Use it only when at most two flips are assumed. Strict decoding still rejects invalid words.
zmath demo geometry checks these operations. zmath spec lists all 32 words under v14. JSON z5 results include a word object.
Use a separate JSON vectors field for integer arrays, in order of vec parameters. args contains just the scalar values.
The simulation uses qinit(n), h(q), ry(q, radians), cx(a,b), prob(index), ez(q), ezz(a,b).
clear(), mac(lane,pack5(x),pack5(w)), sync() and lane(i) model four signed multiply-accumulate lanes.
Use signed inputs -16..15. No physical processor or quantum service is contacted.
In the VM and the Go native backend, dot and zdot schedule four lanes automatically.
Use dot(x,w) for integer vectors. For signed V14, store pack5(value) in each vector cell and use zdot(x,w).
Never pass raw five-bit payloads to zdot or pre-encode ordinary dot arguments.
Use zmath demo signed to see both readings of one raw word. Try zmath v14 check and zmath v14 inspect RAW --json offline.
For signed ZChip weights, use zmath pkg add std:zchip_signed and put use zchip_signed before code.
zchip_dot takes pack5 inputs and pack_offset16 weights. Do not convert either a second time.
The raw bits cannot identify their signed convention. Keep the convention with every source.
Use zmath q shell to code circuits and zmath q digit for offline digit recognition.
For a quantum circuit, create a .zq file with one instruction per line. Example lines are h 0, cx 0 1, shots 1024 and seed 42.
Use zmath check file.zq then zmath run file.zq. Use zmath import file.zq to inspect the .zm translation.
A JSON bridge request may set language to zq and source to the circuit. It runs on the CPU.
Supported gates are h, x, z, s, t, rx, ry, rz, cx, cz, swap, bell and ghz. Angles accept radians or pi/2.
Use orient 0 −0 then unorient 0 +0 to compare directions. The second argument is a phase name.
zmath emit-cqasm file.zq -o file.cq exports cQASM 3.0 locally. Check device limits and set shots separately on the provider.
Use zry 0 7 and mirror 0 7 for opposite V14 rotations. Add v14 to label up to five qubits.
Use probs instead of shots and seed for probabilities. In .zm use qsample(shots,seed) after qinit for a histogram vector.
When asked for a .zm program, use ordinary .zm functions. Keep .zq syntax in .zq files only.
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
For direct host memory use emit-host with a final --bind sample:i16,pixel:u8. A read function takes i64 and returns a scalar. A write takes i64 plus a scalar and returns void. Bind callbacks for device operations. See examples/native for a waveform and one attention head.
- zmath new device folder creates an audio adapter with PCM16 conversion and a read-only Windows capability probe.
- zmath new raster folder creates a CPU triangle renderer. The sample uses clipped strips and a depth buffer.
- zmath new inference folder creates a V14 feed-forward block and output projection with a dense reference check.
- zmath new views folder creates a padded matrix example using packed V14, binary16 and bfloat16 inputs.
- Each of those four native starters includes a generated C17/C++11 kernel header. Read the project README for the native test build. After editing a .zm file, regenerate the header in a fresh directory using the documented binding list. For strided storage use name:TYPE:2d and pass row, then column. Strides and lengths count elements. f16 and bf16 ports are read-only.
