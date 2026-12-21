//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

func TestPairSubsets(t *testing.T) {
	check := func(a []byte) {
		t.Helper()
		b := pairEncode(a)
		got, err := pairDecode(b, len(a))
		if err != nil || !bytes.Equal(got, a) {
			t.Fatal(len(a), err)
		}
		if _, err := pairDecode(b[:len(b)-1], len(a)); err == nil {
			t.Fatal("accepted truncated subset")
		}
		if _, err := pairDecode(append(b, 0), len(a)); err == nil {
			t.Fatal("accepted trailing subset")
		}
	}
	for n := 1; n <= 14; n++ {
		a := make([]byte, 2*n)
		for mask := 0; mask < 1<<n; mask++ {
			for j := 0; j < n; j++ {
				a[j*2] = byte((j + mask) & 31)
				a[j*2+1] = a[j*2] ^ 31 ^ byte((mask>>j)&1)
			}
			check(a)
		}
	}
	rng := rand.New(rand.NewSource(2395))
	for n := 1; n <= 141; n++ {
		for k := 0; k <= n; k++ {
			a := make([]byte, 2*n)
			for i, j := range rng.Perm(n) {
				x := byte(rng.Intn(32))
				a[2*j], a[2*j+1] = x, x^31
				if i < k {
					a[2*j+1] ^= byte(1 + rng.Intn(31))
				}
			}
			check(a)
		}
	}
	// Corrupt counts, impossible colex ranks, redundant changes and padding.
	for _, b := range [][]byte{{64, 0}, {32, 31}, {0, 1}, {0, 0}} {
		if _, err := pairDecode(b, 2); err == nil {
			t.Fatal(b)
		}
	}
	var s pairBits
	s.put(0, 15)
	s.put(1, 2)
	s.put(3, 2)
	s.put(0, 5)
	if _, err := pairDecode(s.data, 6); err == nil {
		t.Fatal("outside rank")
	}
	if pairEncode([]byte{0, 32}) != nil || pairEncode([]byte{1}) != nil {
		t.Fatal("bad input")
	}
}
func TestFastFunnel(t *testing.T) {
	rng := rand.New(rand.NewSource(974))
	path := t.TempDir()
	for j, data := range [][]byte{nil, []byte("abc"), []byte(digitData), append([]byte(publicHeader+"0000"), []byte(digitData)...)} {
		for _, fast := range []bool{true, false} {
			var b []byte
			var err error
			if fast {
				b, err = funnelQuick(data)
			} else {
				b, err = funnelPack(data)
			}
			if err != nil || len(b) > len(data)+frameCost {
				t.Fatal(err)
			}
			y, e := funnelUnpack(b)
			if e != nil || !bytes.Equal(data, y) {
				t.Fatal(j, fast, e)
			}
		}
		f := filepath.Join(path, fmt.Sprint(j))
		if e := os.WriteFile(f, data, 0600); e != nil {
			t.Fatal(e)
		}
		if e := funnelCLI([]string{"quick", f, "-o", f + ".zmf"}, io.Discard); e != nil {
			t.Fatal(e)
		}
		if e := funnelCLI([]string{"quick", f, "-o", f + ".zmf"}, io.Discard); e == nil {
			t.Fatal("overwrote")
		}
	}
	a := make([]byte, 32768)
	for j := 0; j < len(a); j += 2 {
		a[j] = byte(rng.Intn(32))
		a[j+1] = 31 - a[j]
		if j%102 == 0 {
			a[j+1] ^= 1
		}
	}
	raw := make([]byte, len(a)/4*7)
	for i := 0; i < len(a); i += 4 {
		var x uint64
		for _, v := range a[i : i+4] {
			x = x<<14 | uint64(codewords[v])
		}
		save56(raw[i/4*7:], x)
	}
	// Periodic exceptions can favour DEFLATE. Select the smaller frame.
	x := funnelInput(raw)
	frame := ringFrame(raw, x, ringPairs, pairEncode(x.ranks))
	b, e := funnelPack(raw)
	if e != nil || len(b) > len(frame) {
		t.Fatal("near mirrors", e)
	}
	for _, buf := range [][]byte{frame, b} {
		if y, e := funnelUnpack(buf); e != nil || !bytes.Equal(raw, y) {
			t.Fatal(e)
		}
	}
	if _, err := funnelQuick(make([]byte, funnelLimit+1)); err == nil {
		t.Fatal("large input")
	}
}
func TestBoundedReads(t *testing.T) {
	for _, n := range []int{0, 1, 510, 511, 512, 513, 65535} {
		in := bytes.Repeat([]byte{42}, n)
		for _, limit := range []int{max(0, n-1), n, n + 1} {
			for _, hint := range []int{0, 1, n / 2, n, 2 * n} {
				x, e := readSized(iotest.HalfReader(bytes.NewReader(in)), limit, hint)
				if (e != nil) != (limit < n) || (e == nil && !bytes.Equal(x, in)) {
					t.Fatal(n, limit, hint, e)
				}
			}
		}
	}
	if _, e := readSized(iotest.ErrReader(io.ErrUnexpectedEOF), 5, 3); e != io.ErrUnexpectedEOF {
		t.Fatal(e)
	}
}
func readVarCheck(b []byte) (got int64, err error) {
	defer catch(&err)
	r := byteReader(b)
	got = r.integer()
	if len(r) > 0 {
		fail(0, "trailing integer")
	}
	return
}
func TestCanonicalVarints(t *testing.T) {
	rng := rand.New(rand.NewSource(916))
	for j := 0; j < 40000; j++ {
		n := int64(rng.Uint64())
		if j < 20000 {
			n = int64(j - 10000)
		}
		x := binary.AppendVarint(nil, n)
		if v, e := readVarCheck(x); e != nil || v != n {
			t.Fatal(n, e)
		}
		x[len(x)-1] |= 128
		if _, e := readVarCheck(append(x, 0)); e == nil {
			t.Fatal("overlong", n)
		}
	}
	for _, x := range [][]byte{nil, {128}, bytes.Repeat([]byte{255}, 11)} {
		if _, e := readVarCheck(x); e == nil {
			t.Fatal("truncated")
		}
	}
}
func TestSignComposition(t *testing.T) {
	rng := rand.New(rand.NewSource(9243))
	for j := 0; j < 100000; j++ {
		x, y, z := int64(rng.Uint64()), int64(rng.Uint64()), int64(rng.Uint64())
		if (z^((x^y)>>63))>>63 != ((z^x)>>63)^(y>>63) {
			t.Fatal(x, y, z)
		}
	}
	code := []instruction{{Op: "^", D: 4, A: 1, B: 2}, {Op: "move", D: 5, A: 4}, {Op: "const", D: 6, Imm: 63}, {Op: ">>", D: 7, A: 5, B: 6}, {Op: "^", D: 8, A: 3, B: 7}, {Op: "move", D: 9, A: 8}, {Op: ">>", D: 2, A: 9, B: 6}}
	if s, ok := signTriple(code, 6); !ok || !strings.Contains(s, "r3^r1") {
		t.Fatal(s)
	}
	for _, r := range []int{1, 2, 3, 6, 9} {
		x := append([]instruction{}, code[:6]...)
		x = append(x, instruction{Op: "const", D: r, Imm: 62}, code[6])
		if s, ok := signTriple(x, 7); ok {
			t.Fatal("redefined", r, s)
		}
	}
	code[2].Imm = 62
	if _, ok := signTriple(code, 6); ok {
		t.Fatal("wrong shift")
	}
}
