# ZMath funnel archives

Experimental local command. Run the development executable from this source tree. A normal ZMath program still has no file access. The command does not install anything, execute the contents of an archive or replace an existing file.

```sh
zmath funnel pack models/optdigits.v14 -o digits.zmf
zmath funnel quick models/optdigits.v14 -o quick.zmf
zmath funnel unpack digits.zmf -o copy.v14
```

All three commands accept a file or standard input (`-`) and require a new output path. Maximum original size is 8 MiB. Each encoder checks the complete round trip in memory before writing. Keep the source file. ZMF1 is experimental and has no long-term compatibility promise. The CLI does not automatically compress normal builds.

For a continuous stream use [the moving funnel](FLOW.md). It has a separate frame format and can use V14 for the entire wire representation.

## Quick transport or size search

Use `quick` to skip the entropy models. It validates the 14-bit words, stores their five-bit ranks and keeps the frame checks. Other data is stored literally with 18 bytes of overhead. Use `pack` to search for the smallest frame. A normal program stays a .zmb. Unpacking an archive only writes a file.

For approximate mirrors the size search also tries `mirror-subsets`, mode 14. Earlier experimental decoders reject that mode. Keep the encoder and decoder together. Previous archives remain readable.

Split the rank stream into consecutive blocks of at most 64 pairs. For n pairs, store all n first ranks using five bits each. The default second rank is 31 minus the first. If k predictions fail, store k in bit_length(n) bits. In increasing order, the zero-based exception positions p[i] have colexicographic rank sum C(p[i],i+1). This value lies in [0,C(n,k)) and occupies bit_length(C(n,k)-1) bits, including zero bits for a unique subset. Follow it with each actual second rank in five bits, in ascending position order. Fields are low bit first, with zero padding only at the end. Reject impossible subsets, redundant changes, leftover bytes and nonzero padding. For the ranking method see [Cover, 1973](https://doi.org/10.1109/TIT.1973.1054929).

## What the shape means

Treat each byte or V14 rank as a position on a circle of M = 256 or M = 32 equally spaced points. Pair positions x and y. Choose the signed distance

    d = ((y - x + M/2) mod M) - M/2
    c = (x + floor(d/2)) mod M
    z = 2*d if d >= 0 else -2*d - 1

Keep c for the next, narrower ring. Keep z in the side stream. An unpaired position continues unchanged. A half-turn always takes the negative direction. With an eight-point input, the stream contains one final position and 1 + 2 + 4 detail values. Recover d by dividing even z by two and taking −(z+1)/2 for odd z. Then recover x = (c − floor(d/2)) mod M and y = (x+d) mod M. This proves the inverse at every level, including wraparound and odd distances.

A smaller ring alone saves no information. The benefit comes from predictable details. The mirror variant keeps x and predicts y as M−1−x, storing a folded correction. The special V14 route only discards a whole layer after verifying every correction is zero. With N ranks, h exact levels and K=N/2^h survivors, the payload takes ceil(5K/8) bytes. The original size and payload size fix h uniquely. On the family of sequences generated from K freely chosen ranks with that fixed h, there are 32^K choices, so a fixed-length payload needs at least 5K bits. That argument excludes the container and says nothing about arbitrary signals.

## Selection and storage

The first four bytes are ZMF1. Bytes 4 and 5 identify the source and method. The next eight bytes are the original byte count and CRC-32 of the original, both unsigned little-endian. An optional nine-byte public Z14P header is preserved verbatim. The payload follows. A little-endian CRC-32 over all previous bytes closes the file. CRCs are for accidental corruption. They provide no authentication or secrecy. Do not treat a valid archive as permission to run its contents.

The source kind is ordinary bytes, a verified stream of complete eight-word V14 groups, or a public Z14P prefix followed by such groups. For either packed kind each 14-bit word must have an exact match in the published V14 table. Each group of eight valid words corresponds to five bytes of ranks in most-significant-bit order. Unrecognised groups fall back to ordinary bytes. This is transport compression. The original fourteen-bit representation is restored at unpack time. Its redundancy is absent in the compact indices.

The encoder compares complete stored sizes and keeps the first smallest representation. It can store the original, use DEFLATE, pack ranks, compress the ranks or folded differences, or encode tree and sequential predictions. The 32-position models use a 32-bit arithmetic interval and adaptive binary decisions. Coarse counts back off by parent and position within an eight-word group. Each decision retains at least one frequency unit per outcome. Two-sided prediction can use the right endpoint because the coarser ring has already been decoded. The two-back control uses the same count tables with two preceding positions. The implementation and inverse are in `funnel.go` and `funnel_ring.go`.

Selection costs CPU time. Plain storage remains available with 18 bytes of framing. Compare the output with a five-bit stream and with ordinary compression before choosing a transport. Timings from this command do not enter the five-workload native comparison. The compiler benchmark still reads the original input files through the common driver.

## Background and checks

The implementation combines established ideas with the V14 table and mirror relation. [Calderbank et al.](https://scholars.duke.edu/publication/763243) describe integer-to-integer lifting. [FLAC, RFC 9639](https://www.rfc-editor.org/rfc/rfc9639.html#section-9.2.7) specifies folding signed residuals. [Witten, Neal and Cleary](https://doi.org/10.1145/214762.214771) describe arithmetic coding. [RFC 1951](https://www.rfc-editor.org/rfc/rfc1951.html) specifies DEFLATE. See NOTICE for the V14 source and Optdigits attribution.

Run `go test -count=1 ./...` to check the inverse, all complete four-word projections, invalid inputs, model restoration and command behaviour. Supply the public UCI Optdigits ZIP in ZMATH_DIGITS_ZIP to run the optional 1,797-image comparison.
