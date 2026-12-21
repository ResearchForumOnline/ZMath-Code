# A moving funnel for ZMath Code

The ZMF2 experiment reads a stream, checks each block and carries what it learned into the next one. Ordinary .zm programs still have no direct file or network access. The command runs in the local CLI.

## Try the moving equation

```sh
zmath run examples/moving-funnel.zm
zmath funnel flow models/optdigits.v14 -o moving.zmf2 --v14
zmath funnel unflow moving.zmf2 -o recovered.v14
```

Use an unused name for every output. The source stays in place. To compare the original with the output, use `cmp` on Linux or macOS, or `Get-FileHash` on both paths in PowerShell. The example's 16,384 rank transitions demonstrate the reversible arithmetic. The CLI additionally models probabilities and writes framed output.

| Option | Meaning |
|---|---|
| No flags | Treat the source as ordinary binary data. Model successive five-bit ranks. |
| `--v14` | Input is a stream of complete eight-word V14 groups, 14 bytes each. Invalid words and incomplete groups fail. A whole .zmb has a header, so use ordinary byte mode for that file. |
| `--wire-v14` | Put the header, data and terminator into V14 words too. This increases size. The decoder detects this automatically. |
| `--fold` | Encode the signed distance on the ring of 32 ranks from the previous rank. Try this with slowly changing values. |
| `--fast` | Use a width for each tile of up to 32 ranks in place of the probability model. Combine it with `--fold` to track circular changes. |
| `--reset` | Discard history at every block to compare with a moving predictor. |

For example, `zmath funnel flow recording.bin -o live.zmf2 --fast --fold` accepts any bytes. Decode with `zmath funnel unflow live.zmf2 -o restored.bin`. Flags belong on the encoder. Either file can be `-` in a binary-safe pipe. Some Windows shells transcode native output. File paths or a subprocess with binary streams avoid shell conversion.

## What moves

Ordinary bytes enter in groups of five, padded with zeros at end only. Eight valid V14 words map to the same five bytes of indices. In either case, eight ranks travel high bit first. One full block is 1,024 ranks, 640 ordinary bytes or 1,792 V14 bytes. The encoder writes a block when full or at EOF. A sparse producer can wait for a full block. It retains no history of the complete file.

At each step store rank y directly or take d = ((y − x + 16) mod 32) − 16 from the last rank x. Encode a nonnegative d as 2d and a negative d as −2d−1. Invert the parity, then add d back to x modulo 32. The first x is zero. The default model tracks the same binary decision tree by global count, previous rank and position within eight. Counts halve at 8,192. Each block closes the arithmetic interval. State continues even through a stored block or a mirror-subset block. The fast path tracks only the preceding rank. Block sizes keep the phase aligned.

## Stream layout

The prefix is ASCII ZMF2 followed by a flags byte. Bits from least to most significant select V14 input, V14 wire, fold, reset and fast. The upper three bits must be zero. Fields below are little endian.

* Each record starts with two bytes for source length, two for payload length and one for method. Method 0 stores compact ranks, 1 uses the requested model, 2 uses [mirror subsets](FUNNEL.md) on V14 input. The encoder always tries the compact fallback and only changes for a shorter payload.
* Each record ends in a rolling IEEE CRC-32. Start with the prefix and update with the record header, payload and reconstructed source bytes in that order. A zero-length header with method 0 and the final checksum terminates the stream. A short data block must be last. A missing terminator or trailing bytes invalidate a stream.
* With the wire flag set, the prefix and each entire record are separately mapped to V14 with zero padding. This is direct V14 packing. The interleaving guarantee in Quantum Seal V is outside this protocol.
* Fast tiles carry a three-bit width w from 0 through 5, then each value in w bits, low bit first. The final byte has zero padding. The decoder verifies the minimum width. The model version uses the ZMF1 sequential arithmetic coder with previous rank zero at stream start, continued counts and a fresh arithmetic interval per record.

## Limits

The stream accepts inputs longer than the 8 MiB ZMF1 limit. Use a trusted source and ensure you can accommodate the output. The reader checks each record before writing. Once sent down a pipe, earlier output cannot be recalled if a later block fails. Consumers needing whole-file validity must wait for successful completion. There is no random access or recovery after a lost block. These are checks for accidental damage. Anyone can recompute a CRC. No secrecy or authentication is implied.

This experimental format may change. Keep the original data and the matching decoder. No GPU, quantum processor or network service is used. See NOTICE for the V14 table from Shafaet Brady Hussain's AI-assisted Quantum Seal V.
