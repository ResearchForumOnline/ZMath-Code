//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import "encoding/binary"

// Four 14-bit words are exactly seven bytes. The two 32-bit windows
// share byte 3. The read and write never cross the end of the group.
func load56(b []byte) uint64 {
	_ = b[6]
	return uint64(binary.BigEndian.Uint32(b))<<24 | uint64(binary.BigEndian.Uint32(b[3:]))
}
func save56(b []byte, x uint64) {
	_ = b[6]
	binary.BigEndian.PutUint32(b, uint32(x>>24))
	binary.BigEndian.PutUint32(b[3:], uint32(x))
}
func expand20(x uint64) uint64 {
	return uint64(codewords[(x>>15)&31])<<42 |
		uint64(codewords[(x>>10)&31])<<28 |
		uint64(codewords[(x>>5)&31])<<14 |
		uint64(codewords[x&31])
}

// An unused slot maps to 0 in decodeTable. Subtracting one in uint32
// makes bit 31 a rejection flag. A valid rank occupies only five bits.
func project20(w uint64) uint32 {
	a := uint32(decodeTable[w>>42&16383]) - 1
	b := uint32(decodeTable[w>>28&16383]) - 1
	c := uint32(decodeTable[w>>14&16383]) - 1
	d := uint32(decodeTable[w&16383]) - 1
	return a<<15 | b<<10 | c<<5 | d
}
