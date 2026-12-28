# ZMath Code 0.1 language reference

See [native byte buffers](BYTE-KERNELS.md) for read-only byte inputs, comparison masks, little-endian reads, decimal pairs and the C17 host interface.

Since 0.1.1, `print!("A", 42, "B")` emits exactly `A42B`. It joins arguments without spaces and adds no newline. Ordinary `print` keeps spaces and a trailing newline. This lets a static page combine trusted markup with numeric output or split a long document into chunks of up to 8,192 UTF-8 bytes each. It performs no HTML escaping. The usual output limit and instruction budget apply. A literal containing a path remains text. Nothing is read from disk by the program.

A file contains one or more functions. Use a main function for a runnable program, or use zmath call to select another entry point. UTF-8 source supports spaces for indentation, braces, decimal, hexadecimal and binary integers, floating point literals and # comments. Keep variable names to ASCII letters, digits and underscores and begin with a letter or underscore. The compiler checks calls, type consistency, scope and return paths.

~~~text
fn scale(x: z5, k: z5) -> z5:
    return x*k

fn main():
    let a: z5 = pair("−0", "0")
    print(a, ~a, scale(a, z5(5)))
~~~

~~~text
fn main(n: i64) -> i64 {
    let total = 0;
    for i in range(n) {
        total += i * i;
    }
    return total;
}
~~~

## Types

| Type | Meaning |
|---|---|
| i64 | Signed 64-bit two's complement, wrapped addition, subtraction and multiplication |
| f64 | Finite IEEE binary64. Infinite and NaN results signal errors |
| z5 | A V14 codeword with an unsigned payload from 0 through 31 |
| vec | A reference to a mutable, zero-based array of i64 values |
| void | No result, used by default |

Integers convert to f64 as needed. Use i64(x) to truncate a floating result towards zero. Integer / truncates toward zero, // floors, % returns the signed remainder and pymod(a,b) follows Python integer modulus. Tests and conditions use integers. The comparisons return 0 or 1. Both and and or short circuit. Shifts take counts 0 through 63. String literals are double quoted print arguments and literal phase names. They are not general-purpose mutable strings. Use print to emit text, with one space between arguments and a final newline.

Use let to declare a block-local variable. A range uses an excluded end and supports one, two or three arguments. Negative steps, break, continue, if, else and while are supported. A zero step or counter overflow signals an error. See [examples](../examples).

## Zero Boundary Algebra

ZBA means Zero Boundary Algebra. These are six distinct symbols in three opposing pairs. They are labels from the author's research. They do not alter ordinary arithmetic on numeric zero.

| Index | Name | Opposite |
|---|---|---|
|0|−0|−-0|
|1|−-0|−0|
|2|0|+.0|
|3|+.0|0|
|4|+0|++0|
|5|++0|+0|

The [V14 table](../data/vocabulary.csv) assigns 32 of the 36 ordered pairs. pair(a,b) accepts two symbol strings or numeric indices and rejects unused pairs. first(w) and second(w) return the two indices. Prefix minus may be an ASCII hyphen or the mathematical minus sign in those strings. Use z5(i), raw14(w), value5(w) and from14(bits) to convert. The plus, minus, multiply and bitwise operators work between two typed z5 words, with arithmetic reduced modulo 32. Complement ~ flips the paired signs and 12 stored bits, preserving a two-bit marker. For raw i64 signals use v14, unv14, mirror, showword and valid14.

A signal 01110001011001 represents payload 1. Its mirror 10001110100101 represents 30. Arithmetic on these words is a finite 32-value algebra implemented with a specific signal representation. This is software running on ordinary CPUs.

The [direction operations](SYMBOLS.md#computing-with-the-directions) use signed X, Y and Z axes. `phasedot(a,b)` accepts two indices or literal names and returns an integer in −1 through 1. `zinner(a,b)` takes two z5 words and returns −2 through 2. `zreflect(w,mask)` returns a z5 word, with mask bits 1, 2 and 4 selecting X, Y and Z. `recover14(w)` returns a payload from 0 through 31 or −1. Reliable recovery assumes at most two flipped bits.

These built-ins, including `zalign`, reserve their function names. Rename any older helper with the same name before recompiling. Programs using these operations need a runtime that lists them in `zmath spec`. The on-disk vocabulary and existing opcodes have not changed.

## Vectors and inference

In .zm files a vector cell supports +=, -=, *=, /= and %=. The vector expression and the index are each evaluated once. The old cell value is read before evaluating the right-hand side. The store uses the original index even if a function on the right changes that cell. Out-of-range reads and zero divisors stop execution. See [the counter example](../examples/host/counts.zm). Foreign import dialects still require explicit indexed assignments.

zeros(n) returns a new vector. Assignment aliases the same storage. Use len, a[i], a[i]=n, dot(a,b) and assert(condition). A z5 value needs raw14 before ordinary vector storage.

| Operation | Result |
|---|---|
| zdist(a) | Sum of Hamming distances between all unordered pairs of raw words |
| zmirrors(a) | Number of unordered pairs that are exact mirrors |
| zcenter(a) | A typed word minimizing total Hamming distance to the non-empty vector. The lowest payload wins ties |
| zhist(a) | Vector of 32 frequencies |
| zinvalid(a) | Number of invalid raw words |
| zdot(a,b) | Dot product of decoded signed five-bit values |
| zalign(a,b) | Sum of direction inner products at matching positions of two equal-length V14 vectors |

The signal reductions other than zinvalid require valid words. pack5 accepts -16 through 15 and signed5 recovers the signed value. Four simulated lanes accept mac(lane, packedInput, packedWeight). Each issues one product per simulated cycle, retiring after two. Read lane(i), wait with sync(), inspect macs() and reset accumulators with clear(). No clock speed is implied.

The VM and the Go native backend use a separate four-lane simulation for dot and zdot. Each request uses a fresh bank and retires after ceil(n/4)+1 modeled cycles for n>0. An empty dot product takes zero simulated cycles. Both calls keep their existing charge of one unit per vector element in addition to the instruction. They leave lane, sync and macs untouched. Ordinary dot preserves 64-bit integer arithmetic. Only zdot interprets its inputs as V14. No background process is started. Run zmath profile to inspect the modeled counts. The C17 export continues to use its own optimized integer reductions.

Run zmath q to see an XOR example with simulated gates. Run zmath q digit to try a [trained digit classifier](../bench/automatic/README.md). It works offline and uses no quantum gates.

Use qinit(n) for a new state with 1 to 14 qubits, initially all zero. Qubit 0 is the least significant index bit. Gates include h, x, z, ry, rz, cx and cz. Rotation angles use radians. prob(i), ez(q), ezz(a,b) and gates() return state statistics. Probabilities are computed by a classical statevector simulator. No measurement sampling, hardware access, speedup or trained language model is implied. Studio calls [rank.zm](../examples/rank.zm) to score three starter categories. This is an experimental keyword scorer with a circuit feature. It can defer. Use a coding assistant for open-ended requests.

## Build modes

- zmath run executes checked source. zmath build serializes it. zmath inspect lists the actual instruction words. zmath word 1 prints a signal and its mirror.
- zmath native uses a local Go 1.24+ toolchain for a native executable. It supports simulations, vectors and floating point. Scalar command-line inputs only.
- zmath fast compiles integer and V14 kernels via a trusted clang, gcc, cc or zig on PATH. Set ZMATH_CC to one compiler executable path to choose it. zmath emit-c generates a standalone C17 file. Use a 64-bit target. Define helpers before callers. This backend rejects recursion, floating point, simulated chip operations and some built-ins. It streams print output, so a failed program can leave earlier lines visible. VM and full native output are buffered.
- zmath encode input output.z14 and zmath decode input.z14 new-file transport arbitrary data up to 8 MiB. These commands never overwrite the destination or encrypt the contents.
- zmath preview serves a static snapshot on loopback. zmath web writes standalone HTML. The preview disables JavaScript and remote assets. Opening exported HTML in a normal browser removes these restrictions. Review files before deployment.

## Formats and limits

The five bytes Z14P, Z14S or Z14D plus version 01 consist of four ASCII letters/digits and one binary version byte. A four-byte unsigned big-endian length follows. Public bytecode uses DEFLATE, a SHA-256 checksum, then V14 packing. Sealed bytecode uses DEFLATE, authenticated encryption and V14 packing. The bytecode length counts the packed input before zero padding. A data file length counts the original bytes before its 32-byte checksum. Each five bytes become eight codewords, or fourteen stored bytes, most-significant bits first. The final group has zero padding. This costs 2.8 times the pre-packing size, plus the header and final group overhead.

Instruction words encode operation indices 0 to 30. Index 31 introduces a second V14 word for an extended opcode. Integer operands use signed varints. See [the serializer](../binary.go) and [the interpreter](../vm.go). Native code preserves language behavior without replaying instruction fetches. Compact storage in optimized builds is internal and has different physical error-detection properties.

The VM allows 1 MiB source, 1 MiB text output, 1,048,576 total vector cells, 8,192 vectors, 256 active calls and a default 50 million step budget. Studio and MCP use 5 million. The language has no general file, network, package import, OS, shell or object system. Read [interoperability](INTEROP.md) before translating existing code.
