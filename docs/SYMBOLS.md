# What the six symbols do

For a single-file copy of the editor and compiler, run `python tools/pages.py --offline` at the repository root with Go and Python installed. Open `dist/pages/zmath-offline.html` in a browser with WebAssembly support. This edition starts with the directions example and embeds its own compiler. It needs no server, account or download at run time. Use **Save project** to keep edited source before closing the page.

[Open the interactive diagram](mirrors.html) · [ZMath source](../examples/mirrors.zm) · [Executable checks](../examples/symbols.zm)

ZBA means Zero Boundary Algebra. Picture three axes. Each axis has two directions. These are symbolic states. Numeric zero keeps its ordinary meaning.

| Direction | Opposite | Numeric indices |
| --- | --- | --- |
| −0 | −-0 | 0 and 1 |
| 0 | +.0 | 2 and 3 |
| +0 | ++0 | 4 and 5 |

A pair is ordered. The table assigns 32 of 36 possible pairs to five-bit values. The compiler rejects unknown labels and the runtime rejects the four unused combinations. Ordinary arithmetic on a z5 uses residues modulo 32.

## Computing with the directions

This checkout adds a geometric interpretation. In index order, assign **+X, −X, +Y, −Y, +Z, −Z** to the six symbols. For example, the symbol `"0"` represents +Y here. The number `0` as a phase index selects +X. Use quotes in ZMath source to select a name. This choice of basis uses standard Euclidean geometry. The codebook, numeric zero and existing operators keep their original meanings.

* `phasedot(a,b)` takes phase names or indices. The dot product of the two signed unit vectors is 1 for the same direction, −1 for opposites and 0 for different axes. All 36 comparisons exist, including the four unused storage pairs.
* `zinner(a,b)` compares two typed words. Put the first and second directions in separate three-dimensional spaces. Their six-dimensional dot product is the sum of the two slot scores. It ranges from −2 to 2. The maximum identifies the same word and the minimum identifies its mirror. Squared Euclidean distance is 4 − 2 times the score.
* `zalign(x,y)` sums those inner products at matching positions in two equal-length vectors of **raw V14** words. The empty score is zero. It rejects unequal lengths and invalid words. A reversed step lowers the score twice as much as a perpendicular step. This is a position-by-position score, with no time shifts or gaps. Use `zdot` for signed payloads and `zdist` for Hamming distances between stored bits.
* `zreflect(w,mask)` reverses any selection of axes. Use bit values 1 for X, 2 for Y and 4 for Z. Applying mask 0 leaves the word unchanged and 7 gives `~w`. Values outside 0 through 7 raise an error.

For example, `pair("−0","0")` encodes (+X,+Y). Reflecting X gives (−X,+Y). The first slot now contributes −1 and the second contributes +1, for a total of 0. Reflecting both words by the same mask always preserves their score.

### Why the operations work

Reflection changes a sign in both slots wherever that axis occurs. Each of the four excluded pairs, (0,0), (1,1), (2,2) and (3,3), maps to another excluded pair or itself. Each reflection is its own inverse, so it permutes the 32 allowed words. Applying two masks in sequence XORs their bits. The eight masks form a group acting on the vocabulary. A shared sign flip leaves each coordinate product unchanged. These facts establish closure under reflection, composition and preservation of the inner product. The vocabulary itself is a finite subset of the six-dimensional space. General vector addition need not give a valid word.

Run `zmath demo geometry` for [a ZMath implementation of the tests](../examples/geometry.zm). It checks 1,024 word comparisons, 8,192 simultaneous reflections and 2,048 compositions. [The Go test](../geometry_test.go) derives expected results from explicit coordinate vectors and the published CSV. It also checks all 36 direction comparisons against the ideal circuit simulator. These checks establish conformance to the stated definitions. They do not establish priority, a new physical effect or a quantum speed advantage.

### Recover a noisy word

`recover14(w)` returns the **five-bit payload** of a word within Hamming distance two, or −1 for no match or an input outside 0 through 16,383. Check for −1 before calling `v14`. Valid payload zero is a successful result. The minimum distance of six means two different codewords cannot both be within two flips of the same observation. Exactly 32 × (1 + 14 + 91) = 3,392 of the 16,384 inputs have such a match, including the clean words. The test checks every input.

Use this operation only when the two-flip assumption is justified. Beyond that bound a damaged value can decode to the wrong message. The strict operations `valid14`, `from14`, file decoding and bytecode validation have no automatic repair step.

## A worked example

~~~text
fn main():
    let cue = pair("−0", "+0")
    showword(raw14(cue))
    showword(raw14(~cue))
~~~

| Cue | Coordinates | Value | Bits | Stored V14 |
| --- | --- | ---: | --- | --- |
| Original | −0 and +0 | 3 | 00011 | 01000101101101 |
| Reflected | −-0 and ++0 | 28 | 11100 | 10111010010001 |

Apply the mirror once to reverse both directions while keeping the axes. Apply it twice to recover the cue. On every valid pair it flips the low bit of each symbol index. Equivalently it changes the value x to 31 − x, or flips the upper 12 bits of the stored word using XOR with 0x3ffc. The bottom two bits stay unchanged. This makes a reversal easy to express and verify across symbolic, numeric and stored forms. Ordinary code can implement the same mapping.

## Separate tests for names, pairing and redundancy

1. We compiled all 32 pairs twice, once using their labels and once using their two numeric indices. The two .zmb files were byte-identical. Names give a human-readable interface with no extra execution step in this test.
2. We reassigned the same stored words by the permutation i ↦ 7i modulo 32. The distance distribution stayed identical. The fixed 0x3ffc mask still selected the intended opposite in 0 of 32 cases, down from 32 of 32. The mirror relationship depends on how the words are assigned. Other deliberate assignments can preserve it.
3. We kept 32 messages and changed the storage representation. This changes which errors can be detected just by checking membership in the table.

| Representation | Bits per message | Minimum distance | Guaranteed detection through | Missed single-bit changes |
| --- | ---: | ---: | ---: | ---: |
| Plain five-bit value | 5 | 1 | 0 | 160 / 160 |
| Two three-bit symbol indices | 6 | 1 | 0 | 128 / 192 |
| V14 table | 14 | 6 | 5 | 0 / 448 |
| RM14 reference in the same vocabulary | 14 | 6 | 5 | 0 / 448 |

Here distance is the number of differing positions between two bit strings. A change is missed when it transforms one valid word into another. The table counts every starting word and every bit position exactly once.

## When the protection is worth its space

Each V14 word has exactly seven ones. Sending 32 messages as tightly packed V14 takes 56 bytes versus 20 bytes for plain five-bit values, excluding framing. This costs 2.8 times the payload space. Neither number describes the in-memory size of a VM register or a complete bytecode file.

All 111,104 distinct changes of one through five bits across the 32 starting words were detected. With the additional assumption of at most two changed bits, a bounded nearest-word search recovered all 3,360 nonzero cases. The demonstration explicitly performs that search. Ordinary validity checks just reject bad words.

For exactly six flips, 672 of 96,096 patterns reached another valid V14 word. The RM14 reference missed 224 of 96,096, and its words have varying numbers of ones. Both provide the same minimum distance. A user who needs constant weight and the particular mirror convention has a concrete reason to consider V14. A user focused only on rejection of six-bit errors should weigh the RM14 result. Neither is a message authentication method. These are exhaustive combinatorial tests of the table, with no measured physical error rates or speed benefit implied.

## Reproduce

With ZMATH set to the executable, run `python tests/symbols.py` from the checkout. Run `zmath demo symbols` to repeat the exhaustive checks in the language itself. The [vocabulary](../data/vocabulary.csv) comes from Shafaet Brady Hussain's [Quantum Seal V](https://doi.org/10.5281/zenodo.25464668), CC BY 4.0. OpenAI Codex assisted with implementation, analysis and testing.
