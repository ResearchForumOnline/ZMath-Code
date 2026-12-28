# One ZMath function in three applications

Version 0.1.11 adds **emit-host** for small integer decisions that have to agree across applications. The compiler writes a self-contained Python module, an ECMAScript module or a Kotlin object. Keep the .zm file as the source of truth. No native extension, subprocess, package server or installed ZMath runtime is required in the app.

## A signed weight in three languages

From the extracted release directory, first verify the ZMath result. Use the full path to the executable if it is outside PATH. On Windows you can use `.\zmath.exe` in place of `zmath`.

~~~sh
zmath run examples/host/weights.zm
zmath call examples/host/weights.zm contribution 3 12382
zmath emit-host examples/host/weights.zm -o weights.py
zmath emit-host examples/host/weights.zm -o weights.mjs
zmath emit-host examples/host/weights.zm -o ZMathWeights.kt
~~~

Both commands that compute a value print 15. The example takes a raw *offset-16* ZChip word, checks its membership in the V14 table, and uses `unv14(raw) - 16`. That convention is part of this function's contract. A valid word alone cannot identify the convention. With this encoding 12382 means 5. Passing 12383 instead fails the assertion.

In Python 3.10 or newer, use ordinary integers. The function rejects booleans, floats and values outside the signed 64-bit range.

~~~python
from weights import zmath_call
assert zmath_call("contribution", 3, 12382) == 15
~~~

In JavaScript, import the module from a browser with BigInt support or a current Node.js release. Inputs can be safe integer Numbers or signed 64-bit BigInts. The exact result is always a BigInt. Use the convenience function for applications that need a safe Number.

~~~js
import { zmathCall, zmathNumber } from "./weights.mjs"
console.assert(zmathCall("contribution", 3n, 12382n) === 15n)
console.assert(zmathNumber("contribution", 3, 12382) === 15)
~~~

In Kotlin/JVM, add ZMathWeights.kt to the same source set. The file name determines the object name. Use a fresh name that begins with a capital letter, followed by ASCII letters, digits or underscores. The generated object has no package declaration. Import it from the root package or add your application's package declaration during the build.

~~~kotlin
import ZMathWeights

fun score(): Long = ZMathWeights.call("contribution", 3L, 12382L)
~~~

## Test whether a model tracks the unit

A shop ships five cartons of four notebooks each. How much does packing cost at $3 **per carton**? Now ask the same question at $3 **per notebook**. Use a fresh chat for each question so the first answer cannot influence the second.

The [Fit 3 exercise](https://talktoai.org/research/spectramind-q-zchip-fit-3/#try-pair) lets you copy both prompts and reveal the answers. This is a separate teaching example. Its questions do not contribute to the 200 results in the [paper](https://doi.org/10.5281/zenodo.25676708).

From the root of this repository, run the [packing program](../examples/host/packing.zm) with ZMath Code 0.1.11 or later. The last argument selects the unit.

~~~sh
zmath call examples/host/packing.zm example 5 4 3 0
zmath call examples/host/packing.zm example 5 4 3 1
zmath emit-host examples/host/packing.zm -o packing.mjs
~~~

- `0` charges for five cartons. The first command prints `15`.
- `1` charges for twenty notebooks. The second command prints `60`.

The third command creates a JavaScript module for the same calculation. Choose a new output name if `packing.mjs` already exists. To check both answers without running a model, save the following as `check.mjs` beside the module and run `node check.mjs`.

~~~js
import { zmathNumber } from "./packing.mjs"
console.assert(zmathNumber("example", 5, 4, 3, 0) === 15)
console.assert(zmathNumber("example", 5, 4, 3, 1) === 60)
~~~

Try 2 to 12 cartons, 2 to 10 notebooks per carton and a whole-dollar fee from 1 to 9. That gives 891 question pairs. `example` encodes these three numbers as unsigned V14 words. `packing_cost` checks and decodes them before multiplying. The unit selector stays an ordinary integer. If the answer stays the same when the unit changes, inspect which quantity the model charged for.

## What gets exported

The generated module includes the compiler's integer instruction stream and a small interpreter. Every function is callable by its original ASCII name, including helpers. Check the function name and argument count at the application boundary. Avoid exposing internal helpers directly to incoming network requests. No .zm source comments, local paths or input data files are copied. The SHA-256 in the header covers the integer program and V14 table, including source line numbers. It does not cover the enclosing interpreter. Pin the complete generated file if you need repeatable builds.

Supported code includes i64 parameters and locals, functions returning i64 or void, assignments, branches, loops, calls, comparisons and signed arithmetic. A void call returns zero through this interface. The supported built-ins are `min`, `max`, `assert`, `v14`, `unv14`, `valid14`, `recover14`, `pack5`, `signed5`, `popcount`, `ctz`, `parity64` and `pymod`. Apply the same limits to any helpers in the file. Unsupported instructions stop export. Put printing, files, vectors, floating-point work, device control and UI code outside the exported module.

- Addition, subtraction and multiplication wrap to signed 64 bits. The quotient from / truncates toward zero. // rounds down. % follows the truncated quotient and pymod uses the floor quotient.
- Shifts require counts from 0 through 63. Division by zero, an invalid strict word conversion, failed assertions, zero range steps and range overflow raise errors.
- Each invocation has a shared budget of 1,000,000 instructions and permits 64 active call frames. Instruction text is limited to 1 MiB. These are resource limits for trusted build inputs. Use ordinary application isolation for untrusted projects.
- Catch ValueError in Python, RangeError in JavaScript or IllegalArgumentException in Kotlin. Keep the user's draft intact on an error.
- For high-throughput vector kernels, see [C17 buffers](BYTE-KERNELS.md) or use the regular VM. Indexed updates such as `bins[i] += 1` work there. The integer module format only handles scalars.

## Check an update

Generate into a new directory. The command refuses to replace an existing file. Compare a normal case, both signed limits and at least one invalid word on every supported host. Check in the .zm source and the generated file if your app builds offline. Run `tests/host.py` in a source checkout with ZMATH set to the path of the CLI. Set ZMATH_HOST_TEST_DIR to an unused directory to retain the vectors, Check.kt and ZMathKernel.kt. Compile those two Kotlin files into one jar and run CheckKt from the vector directory.

The modules are designed for deterministic calculations. Running a function that decides which action to recommend gives no permission to carry out the action.
