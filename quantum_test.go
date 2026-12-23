// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"fmt"
	"math"
	"math/bits"
	"math/cmplx"
	"math/rand"
	rng2 "math/rand/v2"
	"sort"
	"strings"
	"testing"
)

func runCircuitTest(t *testing.T, src string) *machine {
	t.Helper()
	code, e := quantumSource(src)
	if e != nil {
		t.Fatal(src, e)
	}
	p := mustProgram(t, code)
	m, _, e := execute(p, p.find("main"), nil, DefaultBudget)
	if e != nil {
		t.Fatal(src, e)
	}
	return m
}

func TestQWordsAndInverses(t *testing.T) {
	for index, labels := range phases {
		word := fmt.Sprintf("%d", index)
		pair := phaseNames[labels[0]] + " " + phaseNames[labels[1]]
		theta := math.Pi * float64(index*2-31) / 32
		for _, form := range []string{word, pair} {
			m := runCircuitTest(t, "zry 0 "+form+"; probs; v14")
			if cmplx.Abs(m.q[0]-complex(math.Cos(theta/2), 0)) > 1e-14 || cmplx.Abs(m.q[1]-complex(math.Sin(theta/2), 0)) > 1e-14 {
				t.Fatal("angle", index, form, m.q)
			}
			for _, prefix := range []string{"qubits 1", "x 0", "h 0", "h 0; s 0", "bell; t 1"} {
				a := runCircuitTest(t, prefix+"; probs")
				b := runCircuitTest(t, prefix+"; zry 0 "+form+"; mirror 0 "+form+"; probs")
				if len(a.q) != len(b.q) {
					t.Fatal("register")
				}
				for i, x := range a.q {
					if cmplx.Abs(x-b.q[i]) > 1e-14 {
						t.Fatal("inverse", index, prefix, form, i, x, b.q[i])
					}
				}
			}
		}
	}
}

// Exercise both sides of the directory threshold, exact CDF boundaries,
// zero-probability tails and nonuniform dense and sparse inputs.
func TestQIndexedReadout(t *testing.T) {
	for _, width := range []int{2, 5, 9, 12, 14} {
		n := 1 << width
		for kind := 0; kind < 3; kind++ {
			m := &machine{fuel: DefaultBudget, q: make([]complex128, n)}
			cdf := make([]float64, n)
			var total float64
			for i := range m.q {
				v := complex(1, 0)
				if kind == 1 {
					v = complex(float64((i*17)%97)/37, float64(i%13)/21)
				} else if kind == 2 && i != 0 && i != n/2 && i != n-2 {
					v = 0
				}
				m.q[i] = v
				total += norm(v)
				cdf[i] = total
			}
			for _, shots := range []int64{8191, 8192, 100000} {
				seed := uint64(73 + kind)
				rng := rng2.NewPCG(seed, 0x5a4d41544851)
				want := make([]int64, n)
				for j := int64(0); j < shots; j++ {
					u := float64(rng.Uint64()>>11) / (1 << 53) * total
					if u >= total {
						u = math.Nextafter(total, 0)
					}
					want[sort.Search(n, func(i int) bool { return cdf[i] > u })]++
				}
				fuel := m.fuel
				got := m.vector(m.sampleQ(shots, int64(seed)))
				if fuel-m.fuel != int64(2*n)+shots*int64(width+1) {
					t.Fatal("sampling budget")
				}
				for i := range want {
					if want[i] != got[i] {
						t.Fatal(width, kind, shots, i, want[i], got[i])
					}
				}
			}
		}
	}
}

func TestQReadout(t *testing.T) {
	for n := 2; n <= 14; n++ {
		src := fmt.Sprintf("ghz %d; shots 10001; seed 712", n)
		m := runCircuitTest(t, src)
		if len(m.q) != 1<<n || m.gates != int64(n) {
			t.Fatal("width", n)
		}
		h := m.vector(0)
		last := len(h) - 1
		if h[0]+h[last] != 10001 || h[0] < 4600 || h[0] > 5400 {
			t.Fatal(n, h[0], h[last])
		}
		if math.Abs(norm(m.q[0])-0.5) > 1e-14 || m.q[0] != m.q[last] {
			t.Fatal("collapsed", n)
		}
		start := m.fuel
		copy := m.vector(m.sampleQ(10001, 712))
		if start-m.fuel != int64(2*len(h)+10001*bits.Len(uint(len(h)))) {
			t.Fatal("budget")
		}
		for i, v := range h {
			if v != copy[i] {
				t.Fatal("seed", n)
			}
		}
	}
	m := runCircuitTest(t, "bell; cx 0 1; h 0; x 0; swap 0 1; shots 1000000")
	if m.vector(0)[2] != 1000000 {
		t.Fatal("bit convention")
	}
	q := runCircuitTest(t, "rx 0 pi; probs")
	if cmplx.Abs(q.q[1]-complex(0, -1)) > 1e-14 {
		t.Fatal("rx", q.q)
	}
	p := runCircuitTest(t, "h 0; rz 0 pi/3; h 0; probs")
	if math.Abs(norm(p.q[0])-.75) > 1e-14 {
		t.Fatal("phase")
	}
	a := process(request{Action: "run", Language: "zq", Source: "bell; probs"}, DefaultBudget)
	if !a.OK || !strings.Contains(a.Output, "00   0.5") || !strings.Contains(a.Output, "11   0.5") {
		t.Fatal(a)
	}
}

func TestQErrors(t *testing.T) {
	for _, s := range []string{"", "unknown 0", "qubits 15", "qubits 0", "qubits 1;h 1", "x -1", "x 14", "x 1;qubits 3", "cx 1 1", "x 0;shots 0", "rx 0 nan", "ry 0 -inf", "ry 0 pi/0", "rz 1 0)", "ry 1", "cz 0", "zry 0 32", "mirror 0 -1", "zry 0 −0 −0", "zry 0 0;seed -1", "shots 1000001", "bell; shots 2; probs", "h 0; probs; seed 17", "ghz 6;v14", "bell;shots 8;shots 4", "qubits 1;ghz 3", "v14", "ghz 1", "h 0; probs x"} {
		if _, e := quantumSource(s); e == nil {
			t.Fatalf("accepted %q", s)
		}
	}
	for _, s := range []string{"let v=qsample(2,0)", "qinit(1);let v=qsample(0,0)", "qinit(1);let v=qsample(1000001,0)"} {
		a := process(request{Action: "run", Source: "fn main(){" + s + ";}"}, DefaultBudget)
		if a.OK {
			t.Fatal("accepted", s)
		}
	}
	a := process(request{Action: "run", Language: "zq", Source: "qubits 14;shots 1000000"}, 100000)
	if a.OK || !strings.Contains(a.Error, "budget") {
		t.Fatal("low budget", a)
	}
}

// Independent, dense row-by-column matrix propagation on small registers.
// Compare complex amplitudes, including every relative phase.
func TestQCircuitReference(t *testing.T) {
	rng := rand.New(rand.NewSource(99235))
	for trial := 0; trial < 128; trial++ {
		n := 2 + rng.Intn(3)
		size := 1 << n
		v := make([]complex128, size)
		v[0] = 1
		src := fmt.Sprintf("qubits %d\n", n)
		for step := 0; step < 18; step++ {
			wire := rng.Intn(n)
			other := (wire + 1 + rng.Intn(n-1)) % n
			a, b := 1<<wire, 1<<other
			gate := []string{"x", "z", "h", "ry", "rz", "rx", "cx", "cz", "swap"}[rng.Intn(9)]
			const half = .375
			c, s := complex(math.Cos(half), 0), complex(math.Sin(half), 0)
			mat := [4]complex128{1, 0, 0, 1}
			switch gate {
			case "x":
				mat = [4]complex128{0, 1, 1, 0}
			case "z":
				mat[3] = -1
			case "h":
				h := complex(1/math.Sqrt2, 0)
				mat = [4]complex128{h, h, h, -h}
			case "ry":
				mat = [4]complex128{c, -s, s, c}
			case "rz":
				mat[0], mat[3] = c-1i*s, c+1i*s
			case "rx":
				mat = [4]complex128{c, -1i * s, -1i * s, c}
			}
			src += fmt.Sprintf("%s %d", gate, wire)
			switch gate {
			case "ry", "rz", "rx":
				src += " 0.75"
			case "cx", "cz", "swap":
				src += fmt.Sprintf(" %d", other)
			}
			src += "\n"
			out := make([]complex128, size)
			for row := range out {
				for col, x := range v {
					to, factor := col, complex(1, 0)
					switch gate {
					case "swap":
						if (col&a == 0) != (col&b == 0) {
							to ^= a | b
						}
					case "cx":
						if col&a != 0 {
							to ^= b
						}
					case "cz":
						if col&a != 0 && col&b != 0 {
							factor = -1
						}
					default:
						if (col &^ a) != (row &^ a) {
							continue
						}
						to = row
						factor = mat[2*((row>>wire)&1)+((col>>wire)&1)]
					}
					if row == to {
						out[row] += factor * x
					}
				}
			}
			v = out
		}
		actual := runCircuitTest(t, src+"probs")
		for i, x := range v {
			if cmplx.Abs(actual.q[i]-x) > 1e-12 {
				t.Fatal(trial, i, x, actual.q[i], src)
			}
		}
	}
}

// Compare every bin against a linear inverse-CDF walk. The sparse
// shortcut must preserve the exact seeded samples of the full method.
func TestQSamplingReference(t *testing.T) {
	for width := 1; width <= 14; width++ {
		n := 1 << width
		for _, active := range []int{1, 2, 3, 7, 32} {
			if active > n {
				continue
			}
			for seed := 0; seed < 11; seed++ {
				const shots = 32761
				m := &machine{fuel: DefaultBudget}
				m.resetQ(int64(width))
				m.q[0] = 0
				for j := 0; j < active; j++ {
					m.q[(n-1+5*j+seed)%n] = complex(float64(j+1)/13, float64(j-seed)/17)
				}
				var indices []int
				var cdf []float64
				sum := 0.0
				for i, v := range m.q {
					if v != 0 {
						sum += real(v)*real(v) + imag(v)*imag(v)
						cdf = append(cdf, sum)
						indices = append(indices, i)
					}
				}
				counts := make([]int64, n)
				rng := rng2.NewPCG(uint64(seed), 0x5a4d41544851)
				for j := 0; j < shots; j++ {
					u := float64(rng.Uint64()>>11) / (1 << 53) * sum
					k := 0
					for k+1 < len(indices) && u >= cdf[k] {
						k++
					}
					counts[indices[k]]++
				}
				got := m.vector(m.sampleQ(shots, int64(seed)))
				for i, w := range counts {
					if w != got[i] {
						t.Fatal(width, active, seed, i, w, got[i])
					}
				}
			}
		}
	}
}
