// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"math/bits"
	"math/rand"
	"os"
	"testing"
)

func TestMirrorByteIdentity(t *testing.T) {
	for a := int64(0); a < 256; a++ {
		for b := int64(0); b < 256; b++ {
			want := a - b
			if want < 0 {
				want = -want
			}
			if mirrorGap(a, b) != want {
				t.Fatal(a, b, want)
			}
		}
	}
	src, err := os.ReadFile("examples/mirror-bytes.zm")
	if err != nil {
		t.Fatal(err)
	}
	p := mustProgram(t, string(src))
	m, _, err := execute(p, p.find("main"), nil, DefaultBudget)
	if err != nil {
		t.Fatal(err)
	}
	if m.auto.words != 65536*255 || m.auto.cycles != 65536*65 || m.gates != 4 {
		t.Fatal(m.auto, m.gates)
	}
}

func TestByteScheduling(t *testing.T) {
	r := rand.New(rand.NewSource(72119))
	for _, n := range []int64{0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 31, 32, 63, 64, 65, 255, 256, 257, 4095, 4096, 270113, 1 << 20} {
		v := make([]int64, n+7)
		for i := range v {
			v[i] = int64(r.Intn(256))
		}
		for _, delta := range []int64{0, 1, 6} {
			var dot, weight, distance int64
			for i := int64(1); i <= n; i++ {
				x, y := v[i], v[i+delta]
				dot += x * y
				weight += int64(bits.OnesCount8(byte(x)))
				if x < y {
					distance += y - x
				} else {
					distance += x - y
				}
			}
			m := machine{ram: [][]int64{v}, fuel: 3 * n}
			m.mac(0, m.pack(-3), m.pack(5))
			clock, macs, lanes := m.cycles, m.macs, m.lanes
			if m.callBuiltin("dot8", 0, 1, 1+delta, n) != dot || m.callBuiltin("bits8", 0, 1, n) != weight || m.callBuiltin("sad8", 0, 1, 1+delta, n) != distance {
				t.Fatal(n, delta)
			}
			var cycles int64
			if n > 0 {
				cycles = 3 * ((n+3)/4 + 1)
			}
			if m.auto != (vectorEngine{cycles: cycles, byteTerms: 3 * n}) || m.fuel != 0 || m.lanes != lanes || m.cycles != clock || m.macs != macs {
				t.Fatal(n, delta, m.auto)
			}
		}
	}
}

func TestByteLaneErrors(t *testing.T) {
	for _, name := range []string{"dot8", "sad8", "bits8"} {
		for n := int64(1); n < 15; n++ {
			last := 2 * n
			a := []int64{0, 0, n, n}
			if name == "bits8" {
				last = n
				a = []int64{0, 0, n}
			}
			for i := int64(0); i < last; i++ {
				for _, bad := range []int64{-1, 256, 1 << 60, -1 << 63, 1<<63 - 1} {
					v := make([]int64, 2*n)
					v[i] = bad
					m := machine{ram: [][]int64{v}, fuel: n}
					func() {
						defer func() {
							x, ok := recover().(trap)
							if !ok || x.message != "byte out of range" || m.auto != (vectorEngine{}) || m.fuel != 0 {
								t.Fatal(name, n, i, bad, x)
							}
						}()
						m.callBuiltin(name, a...)
					}()
				}
			}
		}
	}
}
