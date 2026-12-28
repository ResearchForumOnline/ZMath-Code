# Project a padded input matrix

Use one row of IEEE binary16 activations, one row of V14 weights and a bfloat16 scale to compute a dot product. The test reuses the input without removing padding. It checks that a row cannot read its neighbour, even when the two rows are contiguous in memory.

Run these commands from the example folder. A project created with `zmath new views` already has the generated header, so skip the first command in that case.

~~~sh
zmath emit-host views.zm -o views.h --bind "activation:f16:2d,scale:bf16,weight:v14:2d,save:v14:2d,pixel:u32:2d,code:u16:2d,put_code:u16:2d"
cc -std=c17 -O2 -ffp-contract=off check.c -o check -lm
./check
~~~

Use `zig cc` for a Zig toolchain or `c++ -x c++ -std=c++11` in place of `cc -std=c17`. On Windows use `check.exe`. Expected projections are 2.5 and 5.5. The unbound VM uses a different four-element fixture. With `zmath run views.zm` it returns 5.

For each 2D buffer supply a valid typed data pointer, accessible element count, rows, columns and row stride in elements. The last row needs no trailing padding. One-dimensional ports take just a pointer and a count. Convert bytes to native-order 16-bit words before calling the example. A V14 word is stored in one uint16_t with both high bits clear. The signed convention here is pack5. The demo also checks unsigned 16-bit and 32-bit writes.
