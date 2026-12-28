# Exchange signed V14 words with ZChip

Use the [ZMath bridge](../examples/zchip_signed/lib.zm) when a signed value crosses between ZMath Code and the offset encoding used by ZChip Auto and Server. Both sides represent integers from −16 through 15. They use the same [32 V14 words](../data/vocabulary.csv) in different orders.

| Convention tag | Encoding for signed value `x` | Raw word for −16 | Raw word for −1 | Raw word for 0 | Raw word for 1 | Raw word for 15 |
|---|---|---:|---:|---:|---:|---:|
| `zmath-twos5` | `pack5(x)` or `v14(x & 31)` | 15882 | 12753 | 3629 | 7257 | 502 |
| `zchip-offset16` | `v14(x + 16)` | 3629 | 502 | 15882 | 9114 | 12753 |

**Keep the convention tag with the data.** For example, raw word `3629` means zero under `zmath-twos5` and −16 under `zchip-offset16`. A valid word alone cannot tell you its convention. The caller supplies this information and chooses the direction.

## Try the signed readings

Open **ZChip signed V14** in the Studio or browser gallery. The [example](../examples/signed.zm) runs entirely on your device. Set `weight` to a signed value, then change `raw` to inspect a separate word. A valid word shows its two signed readings. An invalid word is reported without repair.

On desktop, run the following from the folder containing the compiler. PowerShell users can prefix each command with `.\`.

~~~sh
zmath demo signed
zmath v14 check
zmath v14 encode 5
zmath v14 inspect 0b00010110111001 --json
zmath v14 convert zmath-twos5 1465
zmath v14 convert zchip-offset16 12382
zmath v14 source
~~~

`zmath v14 check` checks the embedded vocabulary, every possible 14-bit input, all 1,024 signed products on a simulated lane and two mixed dot products. The last command prints the standalone ZMath program. Encode, inspect, convert and check accept a trailing `--json`. A failed command returns a nonzero status and JSON mode reports `"ok": false`.

To use the bundled library in a desktop project, run `zmath pkg add std:zchip_signed` and then `zmath pkg verify`. The same package can be restored offline with `zmath pkg install`. Place the following program in the directory with the project's lock file. The result is −23.

~~~text
use zchip_signed

fn main() -> i64:
    let inputs = zeros(2)
    let weights = zeros(2)
    inputs[0] = pack5(3)
    inputs[1] = pack5(-4)
    weights[0] = pack_offset16(-5)
    weights[1] = pack_offset16(2)
    return zchip_dot(inputs, weights)
~~~

`pack_offset16` rejects values outside −16 through 15. `signed_offset16` reads a primary ZChip word and fails on an invalid word. `zchip_dot` takes ZMath inputs and ZChip weights of equal length, allocates a temporary converted weight vector and leaves both originals intact. For repeated calls with the same weights, convert the weights once with `from_offset16`, validate the result and use `zdot` on the two ZMath vectors.

## Convert one word

Run these commands from the ZMath Code source checkout. The first two convert the signed value 1 there and back. The third checks the invalid raw word zero.

~~~sh
zmath check examples/zchip_signed/lib.zm
zmath call examples/zchip_signed/lib.zm to_offset16 7257
zmath call examples/zchip_signed/lib.zm from_offset16 9114
zmath call examples/zchip_signed/lib.zm to_offset16 0
~~~

The three calls return `9114`, `7257` and `-1`. Both functions take one **raw V14 word** as an `i64` and return a raw word or the error sentinel `-1`. Check for that sentinel before decoding. The signed value −1 has its own valid encoding in each convention.

The conversion validates the input, decodes the five-bit payload, changes its high bit and re-encodes it. Flipping a bit in the raw 14-bit signal would corrupt it. Invalid inputs are rejected even when a recovery algorithm could guess a nearby word. This library leaves unsigned payloads, file formats and existing compiled programs unchanged.

## Import the local package

In a new desktop project next to the `ZMath-Code` checkout, pin its local source and verify the lock. Adjust the relative path if your checkout is elsewhere.

~~~sh
zmath pkg list
zmath pkg add ../ZMath-Code/examples/zchip_signed
zmath pkg verify
~~~

Save this as `main.zm` in the project and run `zmath run main.zm`. Expect `-7`.

~~~text
use zchip_signed

fn main():
    let outgoing = to_offset16(pack5(-7))
    assert(outgoing == v14(9))
    let incoming = from_offset16(outgoing)
    assert(incoming != -1)
    print(signed5(incoming))
~~~

Convert incoming `zchip-offset16` words before passing them to `signed5`, `mac` or `zdot`. Apply the bridge only once at a convention change. Converting twice restores the original bits, which can hide a misplaced conversion.

## Verify the contract

Run `go test -run '^TestZChipSigned' .` from the checkout with the repository's Go dependencies available. The tests compare both functions against the published vocabulary in source and bytecode. They cover all 32 valid words, all 16,352 other 14-bit patterns and out-of-range integers. A local package test checks all 1,024 ordered signed products through both `mac` and `zdot`. These are offline checks of the word convention and simulated arithmetic.
