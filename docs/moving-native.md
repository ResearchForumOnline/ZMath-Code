# Carry a rank between chunks

The development compiler accepts `zfold5(v, first, count, seed)` and `zunfold5(v, first, count, seed)` on mutable vectors. See [the runnable example](../examples/native-funnel.zm). Both calls transform exactly `count` V14 words in place, starting at `first`. Both return the last original rank as an integer in 0 through 31. An empty span returns the seed. Pass the previous result to continue a stream. Save the original seed separately to start decoding.

For current rank x and previous rank p the signed difference is `d=((x-p+16)&31)-16`. The output rank is `(d<<1)^(d>>63)`. The inverse adds `(z>>1)^-(z&1)` to p modulo 32. A half turn encodes as −16. The runtime computes four differences at a time and restores four values using two additions with shifts of 16 and 32 bits. Four partial sums plus the seed stay below 156. The scalar tail covers the last one to three words.

A negative length, any out-of-range span or seed, insufficient fuel or an invalid input word traps before the first write. The two passes cost two fuel units per word plus instruction charges. All aliases see the result. The VM, standalone Go and C17 paths support this operation. The read-only byte interface rejects both calls. Older compilers do not understand these two new built-ins. The portable scalar [example](../examples/moving-funnel.zm) gives the same equations.

This stage preserves the number of words. Space savings require a subsequent coding step. The ZMF2 command provides framing and compression. The signed mask carry in the byte compiler uses a separate XOR identity and only when the compiler proves the state invariant. Neither method requires quantum hardware.
