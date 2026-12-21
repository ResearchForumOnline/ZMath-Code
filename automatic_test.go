//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"math"
	"math/rand"
	"strings"
	"testing"
)

func TestAutomaticLaneScheduling(t *testing.T) {
	rng := rand.New(rand.NewSource(123098))
	m := &machine{fuel: DefaultBudget}
	m.mac(2, m.pack(-7), m.pack(9))
	m.mac(2, m.pack(4), m.pack(-3))
	m.mac(0, m.pack(5), m.pack(-8))
	ready, issue, lanes, clock, macs := m.ready, m.issue, m.lanes, m.cycles, m.macs
	var counters vectorEngine
	for n := 0; n <= 1030; n++ {
		x, y := make([]int64, n), make([]int64, n)
		for _, packed := range []bool{false, true} {
			var want int64
			for i := range x {
				a, b := int64(rng.Uint64()), int64(rng.Uint64())
				if packed {
					a, b = int64(rng.Intn(32))-16, int64(rng.Intn(32))-16
					x[i], y[i] = m.pack(a), m.pack(b)
				} else {
					x[i], y[i] = a, b
				}
				want += a * b
			}
			m.ram = [][]int64{x, y}
			start := m.fuel
			fn := "dot"
			if packed {
				fn = "zdot"
				counters.words += int64(n)
			} else {
				counters.integers += int64(n)
			}
			if n > 0 {
				counters.cycles += int64((n-1)/4 + 2)
			}
			if got := m.callBuiltin(fn, 0, 1); got != want || m.fuel != start-int64(n) || m.auto != counters {
				t.Fatalf("%s length %d got %d want %d counters %+v", fn, n, got, want, m.auto)
			}
		}
	}
	if m.ready != ready || m.issue != issue || m.lanes != lanes || m.cycles != clock || m.macs != macs || m.sync() != 3 {
		t.Fatal("automatic work touched the explicit bank")
	}
	x := make([]int64, maxCells)
	for i := range x {
		x[i] = m.pack(-16)
	}
	m.ram = [][]int64{x}
	if m.callBuiltin("zdot", 0, 0) != 256*maxCells {
		t.Fatal("saturated a valid sum")
	}
	x[maxCells-1] = m.pack(15)
	if m.callBuiltin("zdot", 0, 0) != 256*maxCells-31 {
		t.Fatal("ignored a changed word")
	}
}

func v14Product(x, y int64) (value int32, bad uint64) {
	defer func() {
		if err := recover(); err != nil {
			if tr, ok := err.(trap); !ok || tr.message != "invalid V14 word" {
				panic(err)
			}
			bad = 1
		}
	}()
	m := machine{}
	return m.laneProduct(x, y), 0
}

func TestAutomaticV14AllWords(t *testing.T) {
	var seen [16384]bool
	for i, x := range codewords {
		seen[x] = true
		for j, y := range codewords {
			p, bad := v14Product(x, y)
			a, b := int32(i), int32(j)
			if i >= 16 {
				a -= 32
			}
			if j >= 16 {
				b -= 32
			}
			if p != a*b || bad != 0 {
				t.Fatal(i, j, p, bad)
			}
		}
	}
	for i, ok := range seen {
		_, b := v14Product(codewords[1], int64(i))
		_, a := v14Product(int64(i), codewords[1])
		if (a == 0) != ok || (b == 0) != ok {
			t.Fatal("validity", i, a, b)
		}
	}
	for bit := 14; bit < 64; bit++ {
		for _, x := range codewords {
			_, bad := v14Product(x|(int64(1)<<bit), x)
			if bad == 0 {
				t.Fatal("accepted high bit", bit, x)
			}
		}
	}
}

func checkedVector(m *machine, x, y []int64, words bool) (err error) {
	defer runtimeError(&err)
	m.vectorDot(x, y, words)
	return
}

func TestAutomaticBadInputs(t *testing.T) {
	for n := 1; n <= 17; n++ {
		x, y := make([]int64, n), make([]int64, n)
		for i := range x {
			x[i] = codewords[4]
			y[i] = codewords[16]
		}
		for j := range x {
			for _, side := range [][]int64{x, y} {
				old := side[j]
				for _, v := range []int64{0, -1, codewords[4] + 16384, math.MinInt64, math.MaxInt64} {
					side[j] = v
					m := &machine{fuel: int64(n)}
					e := checkedVector(m, x, y, true)
					if e == nil || e.Error() != "invalid V14 word" || m.fuel != 0 || m.auto != (vectorEngine{}) {
						t.Fatal(e, m.auto)
					}
				}
				side[j] = old
			}
		}
		for _, w := range []bool{false, true} {
			m := &machine{fuel: int64(n - 1)}
			if e := checkedVector(m, x, y, w); e == nil || e.Error() != "execution budget exceeded" {
				t.Fatal(e)
			}
			if e := checkedVector(m, x, y[:n-1], w); e == nil || !strings.Contains(e.Error(), "equal lengths") {
				t.Fatal(e)
			}
			if m.auto != (vectorEngine{}) || m.fuel != int64(n-1) {
				t.Fatal("incorrect budget or counters")
			}
		}
	}
}

func TestAutomaticQControl(t *testing.T) {
	// Every ordered distinct control/target pair. Use arbitrary complex
	// amplitudes to detect wrong permutations even on unnormalized input.
	m := &machine{fuel: DefaultBudget}
	for n := int64(2); n <= 14; n++ {
		m.resetQ(n)
		expected := make([]complex128, len(m.q))
		for a := int64(0); a < n; a++ {
			for b := int64(0); b < n; b++ {
				if a == b {
					continue
				}
				for _, name := range []string{"cx", "cz"} {
					for i := range m.q {
						m.q[i] = complex(float64(i+7), float64(i-3))
					}
					for i, x := range m.q {
						if i&(1<<a) != 0 {
							if name == "cx" {
								x = m.q[i^(1<<b)]
							} else if i&(1<<b) != 0 {
								x = -x
							}
						}
						expected[i] = x
					}
					before, count := m.fuel, m.gates
					m.gate(name, []int64{a, b})
					if m.fuel != before-int64(len(m.q)) || m.gates != count+1 {
						t.Fatal("gate cost")
					}
					for i, x := range expected {
						if m.q[i] != x {
							t.Fatal(name, n, a, b, i)
						}
					}
				}
			}
		}
	}
	for _, n := range []int64{4, 2, 14, 1, 8, 5} {
		m.resetQ(n)
		if len(m.q) != 1<<n || m.q[0] != 1 {
			t.Fatal("initial state")
		}
		for i, x := range m.q {
			if i > 0 && x != 0 {
				t.Fatal("stale amplitude")
			}
		}
		m.gate("h", []int64{n - 1})
		if math.Abs(norm(m.q[0])-.5) > 1e-15 || m.q[0] != m.q[1<<(n-1)] {
			t.Fatal("upper state")
		}
	}
}

func TestQCommand(t *testing.T) {
	var out bytes.Buffer
	for _, a := range [][]string{nil, {"1", "0"}, {"1", "1"}, {"0", "1"}, {"0", "0"}, {"--code"}, {"--help"}} {
		out.Reset()
		if err := runQ(&out, a); err != nil {
			t.Fatal(a, err)
		}
		if strings.Contains(out.String(), "\\"+"n") {
			t.Fatal("literal newline escape")
		}
		if len(a) == 2 && !strings.Contains(out.String(), "4 V14 products | 2 modeled cycles | 3 simulated gates") {
			t.Fatal(out.String())
		}
		if len(a) == 0 && !strings.Contains(out.String(), "16 V14 products | 8 modeled cycles | 12 simulated gates") {
			t.Fatal(out.String())
		}
	}
	for _, a := range [][]string{{"0", "2"}, {"1"}, {"-1", "0"}, {"1", "0", "1"}} {
		if e := runQ(&out, a); e == nil {
			t.Fatal("bad arguments", a)
		}
	}
	out.Reset()
	if e := runShell(strings.NewReader("let q = 7\n:q 1 0\nq + 1\nshow\nexit\n"), &out, false); e != nil || !strings.Contains(out.String(), "1 XOR 0 = 1") || !strings.Contains(out.String(), "zmath> 8") || strings.Contains(out.String(), "    :q") {
		t.Fatal(e, out.String())
	}
}
