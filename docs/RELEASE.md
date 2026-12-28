# ZMath Code 0.1.9

A signed V14 weight now travels between ZMath and ZChip with an explicit convention. The two use the same 32 words in different orders. For example, `3629` means zero in ZMath and −16 in ZChip. This release leaves the original word table and file formats unchanged.

## Try it

Extract the complete archive and open a terminal inside it. On Windows, use `.\zmath.exe` in place of `./zmath`.

~~~sh
./zmath version
./zmath demo signed
./zmath v14 check
./zmath v14 inspect 3629 --json
./zmath v14 encode 5
./zmath v14 convert zmath-twos5 1465
./zmath v14 convert zchip-offset16 12382
~~~

The last two commands exchange the same signed weight, 5, in opposite directions. Keep the source convention with your data. A raw word alone cannot identify it. The converter rejects invalid patterns and values outside the signed range of −16 to 15.

## Changes

- Choose **ZChip signed V14** in the Studio or browser gallery. Edit the example to compare readings, check a word and try a simulated multiply. This example works without a network connection once the playground is loaded.
- Run `zmath v14 check` to test all 16,384 patterns and all 1,024 signed products. Run `zmath v14 source` to read the ZMath program. The desktop CLI supports JSON results and reports both conventions in `zmath spec`.
- Run `zmath pkg add std:zchip_signed` inside a desktop project to pin the bundled library offline. The library adds strict offset conversion and a mixed dot product for ZMath inputs and ZChip weights. See the [signed V14 guide](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.9/docs/ZCHIP-SIGNED.md).
- Try `zmsigned` in the optional VS Code extension to show both encodings inside a function.
- The macOS and Linux installer recognizes links from 0.1.8 and earlier 0.1.x releases. The desktop archives include both sample package manifests.

Use `zmath run` on every platform. The Windows x64 archive contains only the main executable. Extract it to a fresh directory and leave older runners separate. Other builds include the optional runner. Studio and the local compiler work offline. See PRIVACY.md for optional AI features.

Copyright 2026 Shafaet Brady Hussain. See NOTICE and LICENSE for attribution, third-party components and AI assistance.
