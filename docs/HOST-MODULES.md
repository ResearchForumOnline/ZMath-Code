# One ZMath function in four applications

Write your calculation once in a .zm file. **emit-host** generates a module for Python, JavaScript, Kotlin or Go. Version 0.1.12 adds Go and read-only integer vectors, including **dot** and **zdot**, on all four targets. The app needs no native extension, subprocess, package server or installed ZMath runtime.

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

## Pass a read-only vector

Use the 0.1.14 CLI from the extracted archive or build it from source. The example takes a series of CPU readings and a ceiling. It returns one only when the last two samples are both within the limit. Generate each module into a new file.

~~~sh
zmath emit-host examples/host/input.zm -o load.py
zmath emit-host examples/host/input.zm -o load.mjs
zmath emit-host examples/host/input.zm -o Load.kt
zmath emit-host examples/host/input.zm -o load.go
~~~

Python takes lists or tuples of exact integers. JavaScript accepts dense arrays of safe integer Numbers or signed 64-bit BigInts, and BigInt64Array. Both take arguments in declaration order.

~~~python
from load import zmath_call
assert zmath_call("can_resume", [90, 60, 55], 70) == 1
assert zmath_call("can_resume", [60, 90, 55], 70) == 0
~~~

~~~js
import { zmathNumber } from "./load.mjs"
console.assert(zmathNumber("can_resume", [90, 60, 55], 70) === 1)
~~~

Kotlin and Go accept scalar values first, then the vectors. Within each group, keep the order of declaration. Pass an empty scalar array when the function takes only vectors. Kotlin's scalar-only call interface stays unchanged.

~~~kotlin
check(Load.callWithVectors("can_resume", longArrayOf(70), longArrayOf(90, 60, 55)) == 1L)
~~~

The Go output uses package main and Go 1.21 or newer. Generate one module per package. Combine related functions into the same .zm file. Save the following as check.go beside load.go and run go run check.go load.go.

~~~go
package main

func main() {
    got, err := ZMathCall("can_resume", []int64{70}, []int64{90, 60, 55})
    if err != nil || got != 1 {
        panic("unexpected load decision")
    }
}
~~~

The host copies up to 65,536 input elements **in total** per call. A helper reuses those copies. A vector may be empty. Use len before indexing. Every platform rejects negative indices and indices at or beyond the length. A vector may be passed to another function, including through a local alias. Generated modules reject element writes, allocation, returning a vector and unsupported built-ins, even in a helper.

## Score two vectors

The [scoring example](../examples/host/score.zm) adds a bias to a dot product. Use `dot` for ordinary signed integers. For `zdot`, encode **both** vectors with `pack5`. Each pair represents signed values from −16 through 15.

~~~sh
zmath emit-host examples/host/score.zm -o score.py
~~~

~~~python
from score import zmath_call
assert zmath_call("raw_score", [3, -4], 0, [-5, 2]) == -23
assert zmath_call("packed_score", [4461, 11921], 0, [15649, 6325]) == -23
~~~

Both calculations return 3 × (−5) + (−4) × 2 = −23. The second takes the V14 words for those same values. A ZChip offset-16 weight needs a [conversion](ZCHIP-SIGNED.md) first. A valid word can have different meanings in those two encodings.

Both vectors must have the same length. Empty vectors produce a dot product of zero. The sum wraps to a signed 64-bit result. A malformed word anywhere in `zdot` stops the call. The operation never guesses a replacement.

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

## Native, classic script and CommonJS targets in the development compiler

Version 0.1.14 can also emit **.h** for C17 and C++11. See [native host modules](NATIVE-HOST.md) for callbacks, floating point, read-only buffers, application errors and an offline Windows app. The four original targets remain compatible with 0.1.12.

For a classic browser script, emit input.zm to **load.js** and include the script before using **ZMath_load.zmathNumber("can_resume", [90,60,55], 70)**. The object is frozen and the script refuses to replace an existing global. Use an ASCII identifier for the file stem. To load the same code in Node.js or Electron, emit **load.cjs** and use **const {zmathCall, zmathNumber} = require("./load.cjs")**. In a CommonJS environment the API is assigned to module.exports. Both formats support the same arguments and checks as the ES module.

## What the interpreter targets export

The generated module includes the compiler's integer instruction stream and a small interpreter. Every function is callable by its original ASCII name, including helpers. Check the function name and argument count at the application boundary. Avoid exposing internal helpers directly to incoming network requests. No .zm source comments, local paths or input data files are copied. The SHA-256 in the header covers the integer program and V14 table, including source line numbers. It does not cover the enclosing interpreter. Pin the complete generated file if you need repeatable builds.

Supported code includes i64 and vec parameters and locals, functions returning i64 or void, assignments, branches, loops, calls, comparisons and signed arithmetic. A void call returns zero through this interface. The supported built-ins are `len`, `dot`, `zdot`, `min`, `max`, `assert`, `v14`, `unv14`, `valid14`, `recover14`, `pack5`, `signed5`, `popcount`, `ctz`, `parity64` and `pymod`. Apply the same limits to any helpers in the file. Unsupported instructions stop export. Put printing, files, floating-point work, device control and UI code outside the exported module.

- Addition, subtraction and multiplication wrap to signed 64 bits. The quotient from / truncates toward zero. // rounds down. % follows the truncated quotient and pymod uses the floor quotient.
- Shifts require counts from 0 through 63. Division by zero, an invalid strict word conversion, failed assertions, zero range steps and range overflow raise errors.
- Each invocation has a shared budget of 1,000,000 steps and permits 64 active call frames. Each `dot` or `zdot` instruction also costs one step per pair of elements. Instruction text is limited to 1 MiB. These are resource limits for trusted build inputs. Use ordinary application isolation for untrusted projects.
- Catch ValueError in Python, RangeError in JavaScript or IllegalArgumentException in Kotlin. Go returns an error alongside the integer. Keep the user's draft intact on an error.
- For byte streams see [C17 buffers](BYTE-KERNELS.md). To process numeric vectors in a native library see [native host modules](NATIVE-HOST.md). Indexed updates such as `bins[i] += 1` work there. Host modules accept read-only vectors and return a scalar.

## Check an update

Generate into a new directory. The command refuses to replace an existing file. Compare a normal case, both signed limits and at least one invalid word on every supported host. Check in the .zm source and the generated file if your app builds offline. Run `tests/host.py` in a source checkout with ZMATH set to the path of the CLI. Set ZMATH_HOST_TEST_DIR to an unused directory to retain the vectors, Check.kt and ZMathKernel.kt. Compile those two Kotlin files into one jar and run CheckKt from the vector directory.

The modules are designed for deterministic calculations. Running a function that decides which action to recommend gives no permission to carry out the action.
