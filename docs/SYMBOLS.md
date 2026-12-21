# What the six symbols do

[Open the interactive diagram](mirrors.html) · [ZMath source](../examples/mirrors.zm) · [Executable checks](../examples/symbols.zm)

ZBA means Zero Boundary Algebra. Picture three axes. Each axis has two directions. These are symbolic states. Numeric zero keeps its ordinary meaning.

| Direction | Opposite | Numeric indices |
| --- | --- | --- |
| −0 | −-0 | 0 and 1 |
| 0 | +.0 | 2 and 3 |
| +0 | ++0 | 4 and 5 |

A pair is ordered. The table assigns 32 of 36 possible pairs to five-bit values. The compiler rejects unknown labels and the runtime rejects the four unused combinations. This is a finite vocabulary with a mirror operation. Ordinary arithmetic on a z5 uses residues modulo 32. The labels alone imply no new arithmetic law.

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
