//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestEveryPackedWord(t *testing.T) {
	var b [7]byte
	for slot := 0; slot < 4; slot++ {
		shift := 14 * slot
		for w := uint64(0); w < 1<<14; w++ {
			z := expand20(0)&^(uint64(16383)<<shift) | w<<shift
			save56(b[:], z)
			code := project20(load56(b[:]))
			idx := decodeWord(int64(w))
			if load56(b[:]) != z || (code >= 1<<20) != (idx < 0) || idx >= 0 && code != uint32(idx)<<(slot*5) {
				t.Fatal(slot, w, idx, code)
			}
		}
	}
	for x := uint64(0); x < 1<<20; x++ {
		if project20(expand20(x)) != uint32(x) {
			t.Fatal(x)
		}
	}
}
func TestWireAgreement(t *testing.T) {
	rng := rand.New(rand.NewSource(9717))
	for n := 0; n < 260; n++ {
		raw := make([]byte, n)
		rng.Read(raw)
		want := make([]byte, (n+4)/5*14)
		for i := 0; i < len(want)*8/14; i++ {
			var index byte
			for j := 0; j < 5; j++ {
				k := 5*i + j
				index <<= 1
				if k/8 < n {
					index |= raw[k/8] >> (7 - k%8) & 1
				}
			}
			for j := 0; j < 14; j++ {
				k := 14*i + j
				want[k/8] |= byte(codewords[index]>>(13-j)&1) << (7 - k%8)
			}
		}
		if !bytes.Equal(want, pack14(raw)) {
			t.Fatal("wire order", n)
		}
		got, e := unpack14(want, n)
		if e != nil || !bytes.Equal(got, raw) {
			t.Fatal(n, e)
		}
		if n%5 != 0 {
			bad := pack14(append(raw, 1))
			if _, e = unpack14(bad, n); e == nil {
				t.Fatal("accepted nonzero padding", n)
			}
		}
	}
}
