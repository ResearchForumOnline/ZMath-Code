// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"math/bits"
	"os"
	"strconv"
	"strings"
	"testing"
)

// Independent coordinates and the published table. Neither expected
// scores nor the oracle for decoding depend on the runtime lookup tables.
func TestDirectionGeometry(t *testing.T) {
	labels := []string{"−0", "−-0", "0", "+.0", "+0", "++0"}
	axes := [6][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
	index := map[string]int{}
	for i, name := range labels {
		index[name] = i
	}
	dot := func(a, b int) int64 {
		var sum int
		for i, v := range axes[a] {
			sum += v * axes[b][i]
		}
		return int64(sum)
	}
	for i, a := range labels {
		for j, b := range labels {
			src := fmt.Sprintf("fn main() -> i64 { return phasedot(%q,%q); }", a, b)
			r := process(request{Source: src}, DefaultBudget)
			if !r.OK || r.Value != dot(i, j) {
				t.Fatal(src, r)
			}
			q := runCircuitTest(t, "orient 0 "+a+"; barrier; unorient 0 "+b+"; probs")
			if math.Abs(norm(q.q[0])-norm(q.q[1])-float64(dot(i, j))) > 1e-13 {
				t.Fatal("orientation", a, b, q.q)
			}
		}
	}
	f, err := os.Open("data/vocabulary.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil || len(rows) != 33 || rows[0][9] != "V14" {
		t.Fatal("vocabulary", err)
	}
	var words [32]int64
	var coords [32][2]int
	m := &machine{fuel: DefaultBudget}
	for i, row := range rows[1:] {
		a, ok1 := index[row[2]]
		b, ok2 := index[row[3]]
		w, err := strconv.ParseInt(row[9], 2, 64)
		if err != nil || !ok1 || !ok2 || row[0] != strconv.Itoa(i) || m.pair(int64(a), int64(b)) != w {
			t.Fatal("bad pair", row)
		}
		words[i], coords[i] = w, [2]int{a, b}
	}
	var left, right []int64
	var total int64
	for i, x := range words {
		for mask := int64(0); mask < 8; mask++ {
			r := m.zreflect(x, mask)
			for slot, d := range coords[i] {
				want := axes[d]
				for k := range want {
					if mask&(1<<k) != 0 {
						want[k] = -want[k]
					}
				}
				if axes[coords[m.decode(r)][slot]] != want {
					t.Fatal(i, mask, slot)
				}
			}
		}
		for j, y := range words {
			want := dot(coords[i][0], coords[j][0]) + dot(coords[i][1], coords[j][1])
			if m.zinner(x, y) != want {
				t.Fatal(i, j, want)
			}
			if (i+3*j)%5 != 0 {
				left = append(left, x)
				right = append(right, y)
				total += want
			}
		}
	}
	src := "fn main(a:vec,b:vec) -> i64 { return zalign(a,b); }"
	r := process(request{Source: src, Vectors: [][]int64{left, right}}, DefaultBudget)
	if !r.OK || r.Value != total {
		t.Fatal("align", r, total)
	}
	r = process(request{Source: resource("examples/geometry.zm")}, 5000000)
	if !r.OK || !strings.Contains(r.Output, "8192") {
		t.Fatal(r)
	}

	recoverable := 0
	for x := int64(0); x < 16384; x++ {
		want := int64(-1)
		for i, w := range words {
			if bits.OnesCount16(uint16(x^w)) <= 2 {
				if want != -1 {
					t.Fatal("ambiguous decoding", x)
				}
				want = int64(i)
			}
		}
		if got := recover14(x); got != want {
			t.Fatal("recover14", x, got, want)
		}
		if want >= 0 {
			recoverable++
		}
	}
	if recoverable != 3392 || recover14(-1) != -1 || recover14(words[1]|1<<48) != -1 {
		t.Fatal("recovery bounds", recoverable)
	}
}

func TestDirectionErrors(t *testing.T) {
	for _, expr := range []string{
		"phasedot(-1,2)", "phasedot(0,6)", "phasedot(99,99)", "phasedot(\"?\",0)",
		"zinner(1,2)", "zreflect(z5(2),8)", "zreflect(z5(31),-1)",
		"pair(0,0)", "pair(1,1)", "pair(2,2)", "pair(3,3)", "pair(-1,3)", "pair(2,6)",
		"zalign(zeros(1),zeros(2))", "zalign(zeros(1),zeros(1))", "from14(raw14(z5(1)) ^ 1)",
	} {
		r := process(request{Source: "fn main(){print(" + expr + ");}"}, DefaultBudget)
		if r.OK || r.Line != 1 {
			t.Fatal(expr, r)
		}
	}
	for _, expr := range []string{"zalign(zeros(0),zeros(0))", "phasedot(\"-0\",\"--0\")+1"} {
		r := process(request{Source: "fn main() -> i64 {return " + expr + ";}"}, DefaultBudget)
		if !r.OK || r.Value != int64(0) {
			t.Fatal(expr, r)
		}
	}
}

func TestCircuitExport(t *testing.T) {
	src := "qubits 3; orient 0 -0; barrier; unorient 1 0; cx 0 2; shots 100000; seed 8; v14"
	got, err := circuitSource(src, true)
	want := "version 3.0\nqubit[3] q\nbit[3] b\nRy(1.5707963267948966) q[0]\nbarrier q\nRx(1.5707963267948966) q[1]\nH q[2]\nCZ q[0], q[2]\nH q[2]\nb = measure q\n"
	if err != nil || got != want {
		t.Fatal(err, got)
	}
	for i, p := range phases {
		names := phaseNames[p[0]] + " " + phaseNames[p[1]]
		src := "zry 0 " + names + "; mirror 0 " + strconv.Itoa(i)
		out, err := circuitSource(src, true)
		angle := math.Pi * float64(2*i-31) / 32
		want := fmt.Sprintf("Ry(%v) q[0]\nRy(%v) q[0]\n", angle, -angle)
		if err != nil || !strings.Contains(out, want) {
			t.Fatal(i, err, out, want)
		}
	}
	for _, src := range []string{"barrier", "h 0; barrier 0", "orient 0", "unorient 0 5", "orient 1 unknown", "zry 1 -0 -0", "qubits 1; cx 0 1", "ry 0 0)", "h 0; probs; shots 1000"} {
		for _, cq := range []bool{false, true} {
			if _, err := circuitSource(src, cq); err == nil {
				t.Fatal(src, cq)
			}
		}
	}
}
