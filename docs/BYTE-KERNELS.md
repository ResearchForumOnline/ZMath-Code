# Native byte buffers

Available in the command-line compiler since 0.1.3. A 64-bit C17 compiler is needed to link the result. The browser playground runs the interpreter.

Use a short ZMath function to process bytes owned by another program. For example, count the line feeds in a file that has already been loaded into memory.

```python
fn main(a: vec, target: i64) -> i64:
    let total = 0
    for i in range(0,len(a),64):
        total += popcount(eqmask(a,i,target,min(64,len(a)-i)))
    return total
```

From the top of the distribution, use the included [ZMath program](byte-kernel/lines.zm) and [sample host](byte-kernel/count.c). With ZMath and Clang on PATH, run

```sh
zmath emit-bytes docs/byte-kernel/lines.zm -o lines.c
clang -std=c17 -O3 lines.c docs/byte-kernel/count.c -o count
./count
```

On Windows, use `-o count.exe` and run `.\count.exe`. The expected result is 2. The compiler leaves existing output files alone, so choose a fresh file name when running the example again. From 0.1.5 multiple host threads can call the byte entry point with immutable buffers. Each call gets a thread-local budget.

```c
#include <stdint.h>
#include <stddef.h>
int64_t zmath_bytes(const uint8_t *data, size_t n, int64_t arg);
```

Pass 10 for the example's target. Keep data valid throughout the call. The compiler rejects writes through aliases, new vector allocations, printed output and incompatible entry signatures. Use a 64-bit target. The ABI accepts zero through 1,048,576 bytes. The 50 million unit budget includes one unit per input byte. As with the stand-alone numeric backend, invalid operations terminate the worker with exit status 1. A failing call terminates the process, including other threads. Use separate processes if errors must be isolated. Treat generated C as trusted application code and use your normal isolation for external programs.

## General operations

For interleaved unsigned payloads, pass the number of pairs as the second argument. This example reads two bytes per pair. Each value must be from 0 to 31. It scores two signed directions per payload, with no need to store a temporary vector.

~~~text
fn main(a:vec, pairs:i64) -> i64:
    let total = 0
    for i in range(pairs):
        total += zinner(z5(a[2*i]),z5(a[2*i+1]))
    return total
~~~

The numeric backend can check a complete range of positive record strides up to 64 before a read-only loop. It keeps payload checks. If an address range is uncertain or the loop could exhaust its budget before a payload check, the compiler retains the original checked path. See `tests/stride.py` for comparisons with scalar execution.

* `eqmask(v,start,value,n)` compares n elements with one value. Bit zero represents start. The result is a signed i64 carrying a bit pattern.
* `diffmask(v,a,b,n)` sets a bit wherever corresponding elements at offsets a and b differ. Both comparison primitives accept 0 through 64 elements, check every span and charge for n comparisons.
* `popcount(x)` counts bits in the 64-bit representation. `ctz(x)` counts trailing zero bits, with 64 for zero.
* `u16le(v,i)` and `u64le(v,i)` read two or eight consecutive bytes, least significant first. The wider result preserves all 64 bits. The ordinary integer-vector implementation also checks each element fits a byte.
* `decimal_pair(word,separator)` decodes two ASCII fields of one to three digits, each followed by the same non-digit byte. The first value occupies bits 0–15 and the second occupies bits 16–31. A missing delimiter, wider field or invalid digit returns −1. A caller can fall back to a general parser.

An eligible loop over byte positions may collect matches for a constant byte before calling a read-only helper at each matching offset. The compiler preserves input order, handles dense regions and charges for every test and call. See [the additional replay checks](../bench/practical/sparse.py).

The compiler can move a range check before certain read-only loops, with a checked fallback. It computes bounds before narrowing vector values. On supported Clang targets it can execute independent byte reductions in parallel or combine a running sum with a prefix maximum using a vector scan. The latter preserves the incoming sum and falls back when the next block might overflow. The source remains ordinary integer code. `ZMATH_SCALAR=1` disables loop transformations for comparison. Explicit comparison masks may still use the CPU's vector instructions.

## Byte reductions in 0.1.5

- `dot8(v,a,b,n)` multiplies n corresponding unsigned bytes at offsets a and b, then sums the products.
- `sad8(v,a,b,n)` sums absolute byte differences over the same spans.
- `bits8(v,a,n)` counts set bits in n bytes at offset a.
- `parity64(x)` returns an inclusive prefix XOR, starting at the least significant bit. It is useful for tracking quote state across a separator mask.

The indices are zero-based. Spans may overlap. Empty spans are valid at the end of a vector. The three byte reductions charge n units and reject negative or out-of-bounds spans. Ordinary VM vectors must contain byte values wherever read. The byte backend can group four checked 64-byte dot products when their right spans are adjacent and the left input stays fixed. Unsupported layouts retain checked single operations.

See [the five applications](../bench/practical/task.zm), [the shared C host](../bench/practical/driver.c), [bounds tests](../bench/practical/check.py) and [additional compiler checks](../bench/practical/vectors.py).
