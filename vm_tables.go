// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import "sync"

// Hot VM instruction and product lookups. Standalone programs use
// precomputed tables written by the compiler instead.
var decodeTable = func() (a [1 << 14]uint8) {
	for i, w := range codewords {
		a[w] = uint8(i + 1)
	}
	return
}()

func decodeWord(n int64) int64 {
	if n < 0 || n >= 1<<14 {
		return -1
	}
	return int64(decodeTable[n]) - 1
}

// Set bit five on valid entries. The low five bits are a signed
// value biased by 16, so a single AND checks both words, including
// encoded zero. Unused entries (including unused phase pairs) stay 0.
// Allocate only for a nonempty V14 vector product. A process that
// runs scalar code or handles files does not touch these 16 KiB.
// OnceValue also publishes the completed table to concurrent VMs.
var productLanes = sync.OnceValue(func() *[1 << 14]uint8 {
	table := new([1 << 14]uint8)
	for i, w := range codewords {
		table[w] = uint8(48 + signed5(int64(i)))
	}
	return table
})
