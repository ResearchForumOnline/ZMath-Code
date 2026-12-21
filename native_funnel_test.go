//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"math/rand"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestPackedRankScan(t *testing.T) {
	// All 32^4 groups. Shifting all ranks together changes the seed
	// but not the differences. Rotate the seed and check all singletons.
	m := &machine{fuel: 1 << 33}
	v := m.vector(m.alloc(6))
	v[0], v[5] = -1, 16384
	for sample := 0; sample < 1<<20; sample++ {
		seed := int64((sample*7 + sample/32) & 31)
		prev := seed
		var expected [4]int64
		for i := 0; i < 4; i++ {
			x := int64((sample >> (5 * i)) & 31)
			v[1+i] = codewords[x]
			d := ((x - prev + 16) & 31) - 16
			expected[i] = codewords[(d<<1)^(d>>63)]
			prev = x
		}
		if m.ringWords(0, 1, 4, seed, false) != prev || !slices.Equal(v[1:5], expected[:]) {
			t.Fatal("fold", sample)
		}
		if m.ringWords(0, 1, 4, seed, true) != prev {
			t.Fatal("unfold", sample)
		}
		for i := 0; i < 4; i++ {
			if v[1+i] != codewords[(sample>>(5*i))&31] {
				t.Fatal("rank", sample, i)
			}
		}
		if v[0] != -1 || v[5] != 16384 {
			t.Fatal("guard overwrite")
		}
	}
	for prev := int64(0); prev < 32; prev++ {
		if m.ringWords(0, 6, 0, prev, true) != prev {
			t.Fatal("empty")
		}
		for x := int64(0); x < 32; x++ {
			v[1] = codewords[x]
			d := ((x - prev + 16) & 31) - 16
			if m.callBuiltin("zfold5", 0, 1, 1, prev) != x || v[1] != codewords[(d<<1)^(d>>63)] {
				t.Fatal(prev, x)
			}
			if m.callBuiltin("zunfold5", 0, 1, 1, prev) != x || v[1] != codewords[x] {
				t.Fatal(prev, x)
			}
		}
	}
}
func TestRankTrapsAreAtomic(t *testing.T) {
	for _, inverse := range []bool{true, false} {
		for _, q := range [][4]int64{{0, 5, -1, 10}, {0, 5, 32, 10}, {-1, 1, 0, 10}, {1, 5, 1, 10}, {1, 1 << 62, 2, 10}, {1, -1, 0, 10}, {0, 5, 0, 9}, {0, 6, 0, 12}} {
			m := &machine{fuel: q[3], ram: [][]int64{{codewords[0], codewords[1], codewords[2], codewords[3], codewords[4], -1}}}
			before := slices.Clone(m.ram[0])
			func() {
				defer func() {
					if _, ok := recover().(trap); !ok {
						t.Fatal("expected trap", q)
					}
				}()
				m.ringWords(0, q[0], q[1], q[2], inverse)
			}()
			if !slices.Equal(before, m.ram[0]) {
				t.Fatal("partial mutation", q)
			}
		}
	}
}
func TestRankCompiler(t *testing.T) {
	src, e := os.ReadFile("examples/native-funnel.zm")
	if e != nil {
		t.Fatal(e)
	}
	p := mustProgram(t, string(src))
	q, e := decodeIR(encodeIR(p))
	if e != nil {
		t.Fatal(e)
	}
	m, _, e := execute(q, q.find("main"), nil, DefaultBudget)
	if e != nil || !strings.Contains(m.out.String(), "8193") {
		t.Fatal(e)
	}
	for _, name := range []string{"zfold5", "zunfold5"} {
		p := mustProgram(t, "fn main(a: vec, n: i64) -> i64:\n    return "+name+"(a,0,n,0)\n")
		if _, e := cSource(p, true); e == nil {
			t.Fatal("mutable byte input", name)
		}
	}
}
func TestPairBoundAndTileBytes(t *testing.T) {
	rng := rand.New(rand.NewSource(41565))
	for n := 1; n <= 1024; n++ {
		v := make([]byte, n)
		for i := range v {
			v[i] = byte(rng.Intn(32))
			if i%2 == 1 && rng.Intn(16) < n%16 {
				v[i] = 31 ^ v[i-1]
			}
		}
		if n%2 == 0 {
			length := len(pairEncode(v))
			for l := length - 1; l <= length+1; l++ {
				if pairsFit(v, l) != (length < l) {
					t.Fatal("pair bound", n, l)
				}
			}
		}
		for _, fold := range []byte{0, flowFold} {
			f := flowState{flags: fold, prev: 13}
			prior := f
			want := pairBits{}
			for j := 0; j < n; j += 32 {
				var values []byte
				width := 0
				for _, x := range v[j:min(j+32, n)] {
					z := x
					if fold != 0 {
						z = foldDistance(ringDistance(x, prior.prev, 31))
					}
					for int(z) >= 1<<width {
						width++
					}
					values = append(values, z)
					prior.prev = x
				}
				want.put(uint64(width), 3)
				for _, z := range values {
					want.put(uint64(z), width)
				}
			}
			got, e := f.widthBlock(v, nil, false)
			if e != nil || !bytes.Equal(got, want.data) || f.prev != prior.prev {
				t.Fatal("tile bytes", fold, n, e)
			}
			f.prev = 13
			recovered, e := f.widthBlock(make([]byte, n), got, true)
			if e != nil || !bytes.Equal(recovered, v) || f.prev != prior.prev {
				t.Fatal("tile read", fold, n, e)
			}
		}
	}
}
func TestPrefixCarryGuard(t *testing.T) {
	ops := []instruction{{Op: "^", D: 4, A: 1, B: 2}, {Op: "move", D: 5, A: 4}, {Op: "const", D: 6, Imm: 63}, {Op: ">>", D: 7, A: 5, B: 6}, {Op: "^", D: 8, A: 3, B: 7}, {Op: "move", D: 9, A: 8}, {Op: ">>", D: 10, A: 9, B: 6}, {Op: "move", D: 2, A: 10}}
	entry := map[int]rangeFact{2: {'c', 0}}
	lines := make([]string, len(ops))
	if !prefixCarry(ops, lines, entry) || !strings.Contains(lines[4], "r1>>63") || !strings.Contains(lines[6], "r3^r1") {
		t.Fatal(lines)
	}
	for _, init := range []rangeFact{{'c', 1}, {'n', 0}, {'c', -2}, {}} {
		if prefixCarry(ops, lines, map[int]rangeFact{2: init}) {
			t.Fatal(init)
		}
	}
	for _, r := range []int{1, 2, 3, 6, 9} {
		x := slices.Concat(ops[:6], []instruction{{Op: "const", D: r, Imm: 40}}, ops[6:])
		if prefixCarry(x, make([]string, len(x)), entry) {
			t.Fatal("clobber", r)
		}
	}
}
