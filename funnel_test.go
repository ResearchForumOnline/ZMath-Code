//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestRingInverses(t *testing.T) {
	for _, mask := range []byte{31, 255} {
		for l := 0; l <= int(mask); l++ {
			for r := 0; r <= int(mask); r++ {
				p := []byte{byte(l), byte(r)}
				for _, mirror := range []bool{false, true} {
					if !bytes.Equal(p, ringExpand(ringTree(p, mask, mirror), mask, mirror)) {
						t.Fatal(l, r, mask, mirror)
					}
				}
			}
		}
	}
	rng := rand.New(rand.NewSource(34853))
	for n := 0; n <= 520; n++ {
		x := make([]byte, n)
		rng.Read(x)
		for _, mask := range []byte{255, 31} {
			for i := range x {
				x[i] &= mask
			}
			for _, mirror := range []bool{true, false} {
				if !bytes.Equal(x, ringExpand(ringTree(x, mask, mirror), mask, mirror)) {
					t.Fatal(n, mask, mirror)
				}
			}
		}
		if n%7 == 0 {
			for mode := ringAdaptive; mode <= ringCone; mode++ {
				payload, ok := ringStream(x, nil, false, mode)
				y, ok2 := ringStream(make([]byte, n), payload, true, mode)
				if !ok || !ok2 || !bytes.Equal(x, y) {
					t.Fatal(n, mode)
				}
				if _, ok = ringStream(make([]byte, n), payload[:len(payload)-1], true, mode); ok {
					t.Fatal("accepted truncation")
				}
			}
		}
	}
}
func TestFunnelModes(t *testing.T) {
	rng := rand.New(rand.NewSource(3941))
	data := make([]byte, 509)
	rng.Read(data)
	damaged := []byte(digitData)
	damaged[0] ^= 1
	if funnelInput(damaged).kind != 0 {
		t.Fatal("changed word normalized")
	}
	public := append(append([]byte(publicHeader), 0, 0, 0, 5), pack14([]byte("hello"))...)
	for _, raw := range [][]byte{nil, []byte("a"), data, bytes.Repeat([]byte{31}, 101), []byte(digitData), damaged, public, pack14(data), bytes.Repeat(pack14([]byte{0, 0, 0, 0, 0}), 4300)} {
		x := funnelInput(raw)
		best, err := funnelPack(raw)
		if err != nil || len(best) > len(raw)+frameCost {
			t.Fatal(len(raw), err)
		}
		plain, err := funnelUnpack(best)
		if err != nil || !bytes.Equal(plain, raw) {
			t.Fatal("best", len(raw), err)
		}
		for m := ringRaw; m <= ringCone; m++ {
			if !ringAllowed(x.kind, m) {
				continue
			}
			b := ringFrame(raw, x, m, ringPayload(x, m))
			if len(best) > len(b) {
				t.Fatal("selection", len(raw), m)
			}
			y, err := funnelUnpack(b)
			if err != nil || !bytes.Equal(y, raw) {
				t.Fatal("mode", len(raw), m, err)
			}
		}
	}
}
func TestFunnelDamage(t *testing.T) {
	b, e := funnelPack([]byte(digitData))
	if e != nil {
		t.Fatal(e)
	}
	for n := 0; n < len(b); n++ {
		if _, e = funnelUnpack(b[:n]); e == nil {
			t.Fatal("short", n)
		}
		for bit := byte(1); bit != 0; bit <<= 1 {
			b[n] ^= bit
			if _, e = funnelUnpack(b); e == nil {
				t.Fatal("changed", n, bit)
			}
			b[n] ^= bit
		}
	}
	for _, bad := range [][]byte{append(bytes.Clone(b), 0), bytes.Clone(b)} {
		if len(bad) == len(b) {
			bad[4] = 255
		}
		fixOuterCRC(bad)
		if _, e = funnelUnpack(bad); e == nil {
			t.Fatal("bad frame")
		}
	}
	for _, off := range []int{5, 9, 10} {
		bad := bytes.Clone(b)
		bad[off] ^= 255
		fixOuterCRC(bad)
		if _, e = funnelUnpack(bad); e == nil {
			t.Fatal(off)
		}
	}
	t.Log("checked all single-bit changes and truncations on", len(b), "stored bytes")
}
func fixOuterCRC(p []byte) {
	binary.LittleEndian.PutUint32(p[len(p)-4:], crc32.ChecksumIEEE(p[:len(p)-4]))
}
func TestFunnelCLI(t *testing.T) {
	d := t.TempDir()
	a, b, c := filepath.Join(d, "raw"), filepath.Join(d, "arc"), filepath.Join(d, "out")
	if e := os.WriteFile(a, []byte(digitData), 0600); e != nil {
		t.Fatal(e)
	}
	for _, args := range [][]string{{"pack", a, "-o", b}, {"unpack", b, "-o", c}} {
		if e := funnelCLI(args, io.Discard); e != nil {
			t.Fatal(e)
		}
		if e := funnelCLI(args, io.Discard); e == nil {
			t.Fatal("overwrote a file")
		}
	}
	raw, e := os.ReadFile(c)
	if e != nil || string(raw) != digitData {
		t.Fatal(e)
	}
}

func TestExactMirrors(t *testing.T) {
	rng := rand.New(rand.NewSource(7317))
	for n := 1; n < 84; n++ {
		for step := 2; step <= 128; step *= 2 {
			a := make([]byte, step*n)
			for i := 0; i < len(a); i += step {
				a[i] = byte(rng.Intn(32))
			}
			for h := step / 2; h > 0; h /= 2 {
				for i := h; i < len(a); i += 2 * h {
					a[i] = 31 - a[i-h]
				}
			}
			b := exactMirrors(a)
			if len(b) > (5*n+7)/8 {
				t.Fatal(n, step, "size")
			}
			got, err := expandMirrors(b, len(a))
			if err != nil || !bytes.Equal(got, a) {
				t.Fatal(n, step, err)
			}
			a[len(a)-1] ^= 1
			if exactMirrors(a) != nil {
				t.Fatal("accepted a broken mirror")
			}
		}
	}
	if _, err := expandMirrors([]byte{1}, 8); err == nil {
		t.Fatal("nonzero pad")
	}
	if _, err := expandMirrors([]byte{0, 0, 0, 0}, 8); err == nil {
		t.Fatal("invalid height")
	}
}
