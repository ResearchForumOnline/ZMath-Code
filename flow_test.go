//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"testing/iotest"
)

func TestFlowAllProfiles(t *testing.T) {
	rng := rand.New(rand.NewSource(34031))
	for flags := byte(0); flags < 32; flags++ {
		for _, n := range []int{0, 1, 2, 3, 4, 5, 13, 14, 15, 79, 80, 81, 639, 640, 641, 1279, 1280, 1281, 1925, 8593} {
			src := make([]byte, n)
			rng.Read(src)
			if n > 1280 {
				clear(src[640:1280])
			}
			if flags&flowInput != 0 {
				src = pack14(src)
			}
			var b, got bytes.Buffer
			if e := encodeFlow(iotest.OneByteReader(bytes.NewReader(src)), &b, flags); e != nil {
				t.Fatal(n, flags, e)
			}
			if flags&flowWire != 0 {
				if b.Len()%14 != 0 {
					t.Fatal("unaligned wire")
				}
				if _, e := unpack14(b.Bytes(), b.Len()/14*5); e != nil {
					t.Fatal(e)
				}
			}
			if e := decodeFlow(iotest.HalfReader(bytes.NewReader(b.Bytes())), &got); e != nil || !bytes.Equal(src, got.Bytes()) {
				t.Fatal(n, flags, e)
			}
			if e := decodeFlow(bytes.NewReader(append(b.Bytes(), 1)), io.Discard); e == nil {
				t.Fatal("trailing", n)
			}
		}
	}
}
func TestFlowDamage(t *testing.T) {
	for _, flags := range []byte{0, flowInput, flowWire, flowWire | flowInput | flowFold, flowFast | flowFold, flowFast | flowWire | flowInput} {
		var b bytes.Buffer
		raw := []byte(digitData)[:112]
		if e := encodeFlow(bytes.NewReader(raw), &b, flags); e != nil {
			t.Fatal(e)
		}
		buf := b.Bytes()
		for i := range buf {
			if e := decodeFlow(bytes.NewReader(buf[:i]), io.Discard); e == nil {
				t.Fatal("truncated", i)
			}
			for bit := byte(1); bit != 0; bit <<= 1 {
				buf[i] ^= bit
				if e := decodeFlow(bytes.NewReader(buf), io.Discard); e == nil {
					t.Fatal("bit flip", i, bit)
				}
				buf[i] ^= bit
			}
		}
	}
	for _, raw := range [][]byte{{0}, make([]byte, 14), []byte(digitData)[:flowWords+1]} {
		if e := encodeFlow(bytes.NewReader(raw), io.Discard, flowInput); e == nil {
			t.Fatal("invalid group")
		}
	}
}

type flowGate struct {
	src   []byte
	dst   *bytes.Buffer
	t     *testing.T
	calls int
}

func (g *flowGate) Read(p []byte) (int, error) {
	if g.calls > 0 && g.dst.Len() <= 14 {
		g.t.Fatal("data withheld until EOF")
	}
	g.calls++
	if len(g.src) == 0 {
		return 0, io.EOF
	}
	n := copy(p, g.src)
	g.src = g.src[n:]
	return n, nil
}
func TestMovingBeforeEnd(t *testing.T) {
	// First data frame and first reconstructed block appear before EOF.
	raw := bytes.Repeat([]byte(digitData), 4)
	var b, d bytes.Buffer
	g := flowGate{src: raw, dst: &b, t: t}
	if e := encodeFlow(&g, &b, flowInput|flowWire); e != nil || g.calls < 21 {
		t.Fatal(e)
	}
	f := b.Bytes()
	// Read the length of the first outer record and stop at its end.
	h, e := unpack14(f[14:28], 5)
	if e != nil {
		t.Fatal(e)
	}
	m := int(h[2]) + 256*int(h[3])
	end := 28 + (m+4+4)/5*14
	if e := decodeFlow(bytes.NewReader(f[:end]), &d); e == nil || !bytes.Equal(d.Bytes(), raw[:flowWords]) {
		t.Fatal("partial decode")
	}
	var orig bytes.Buffer
	if e := decodeFlow(bytes.NewReader(f), &orig); e != nil || !bytes.Equal(orig.Bytes(), raw) {
		t.Fatal(e)
	}
}
func TestSubsetFlowAndCleanup(t *testing.T) {
	dir := t.TempDir()
	x := make([]byte, flowRanks)
	rng := rand.New(rand.NewSource(1625))
	for i := 0; i < len(x); i += 2 {
		x[i] = byte(rng.Intn(32))
		x[i+1] = 31 - x[i]
	}
	data := pack14(flowProject(x))
	data = append(data, []byte(digitData)...)
	var b, d bytes.Buffer
	if e := encodeFlow(bytes.NewReader(data), &b, flowInput); e != nil || b.Bytes()[9] != 2 {
		t.Fatal("subset", e)
	}
	if e := decodeFlow(&b, &d); e != nil || !bytes.Equal(data, d.Bytes()) {
		t.Fatal("mixed", e)
	}
	f := filepath.Join(dir, "raw")
	p := filepath.Join(dir, "stream")
	if e := os.WriteFile(f, data, 0600); e != nil {
		t.Fatal(e)
	}
	if e := funnelCLI([]string{"flow", f, "-o", p, "--v14"}, io.Discard); e != nil {
		t.Fatal(e)
	}
	if e := funnelCLI([]string{"flow", f, "-o", p}, io.Discard); e == nil {
		t.Fatal("overwrite")
	}
	if e := funnelCLI([]string{"unflow", p, "-o", "-"}, io.Discard); e != nil {
		t.Fatal(e)
	}
	if e := funnelCLI([]string{"unflow", f, "-o", p + "2"}, io.Discard); e == nil {
		t.Fatal("corrupt")
	}
	if _, e := os.Stat(p + "2"); !os.IsNotExist(e) {
		t.Fatal("left invalid output")
	}
}
