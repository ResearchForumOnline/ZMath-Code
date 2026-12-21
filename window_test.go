//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"strings"
	"testing"
)

const signalTestSource = `fn main(a: vec, total: i64) -> i64:
    for i in range(2,len(a)-2):
        let response = a[i-2]+a[i+2]+6*a[i]-4*(a[i-1]+a[i+1])
        total += max(response,-response)
    return total
`

func checkWindow(t *testing.T, p *program, v []int64, budget int64, fast bool) int64 {
	t.Helper()
	a := &machine{ram: [][]int64{v}, fuel: budget}
	b := &machine{ram: [][]int64{append([]int64{}, v...)}, fuel: budget}
	args := []int64{0, math.MaxInt64 - 91}
	x, e := observed(a, p, p.find("main"), args, nil)
	y, f := observed(b, p, p.find("main"), args, func(*machine, *function, int, []int64) {})
	if x != y || fmt.Sprint(e) != fmt.Sprint(f) || a.fuel != b.fuel || a.line != b.line || a.out.String() != b.out.String() {
		t.Fatalf("n=%d budget=%d (%d,%v,%d,%d) vs (%d,%v,%d,%d)", len(v), budget, x, e, a.fuel, a.line, y, f, b.fuel, b.line)
	}
	if fast && (a.auto.integers == 0 || b.auto.integers != 0) {
		t.Fatalf("n=%d missed fast path (%+v)", len(v), a.auto)
	}
	return budget - a.fuel
}
func TestSignalWindows(t *testing.T) {
	rng := rand.New(rand.NewSource(89191))
	for _, coeff := range [][2]int{{1, 0}, {4, 6}, {5, 12}, {16, 30}, {1, 60}} {
		text := strings.Replace(signalTestSource, "6*a[i]-4*", fmt.Sprintf("%d*a[i]-%d*", coeff[1], coeff[0]), 1)
		p := mustProgram(t, text)
		for _, n := range []int{0, 1, 6, 255, 259, 260, 261, 262, 263, 4097, 7371} {
			v := make([]int64, n)
			for i := range v {
				v[i] = int64(rng.Uint64())
			}
			if n > 256 {
				v[0] = math.MinInt64
				clear(v[1:5])
			}
			cost := checkWindow(t, p, v, DefaultBudget, n >= 260)
			for _, b := range []int64{0, 16, cost / 2, cost - 47, cost - 10, cost - 1, cost, cost + 1} {
				if b >= 0 {
					checkWindow(t, p, v, b, false)
				}
			}
		}
	}
}
func TestSignalRejections(t *testing.T) {
	v := make([]int64, 4100)
	for i := range v {
		v[i] = int64(i%43 - 18)
	}
	for _, pair := range [][2]string{
		{"i+2", "i+3"}, {"2,len(a)-2", "9223372036854775807,-9000"}, {"i-2", "i-3"}, {"len(a)-2", "len(a)+1"},
		{"6*a[i]", "88*a[i]"}, {"-response", "-response+1"},
		{"i+1", "i-1"}, {"i-1", "total"}, {"-4*", "-total*"},
		{"total +=", "total = total*3+"}, {"len(a)-2)", "len(a)-2,2)"},
		{"total +=", "print(i)\n        total +="},
	} {
		p := mustProgram(t, strings.Replace(signalTestSource, pair[0], pair[1], 1))
		a := &machine{ram: [][]int64{v}, fuel: DefaultBudget}
		_, _ = observed(a, p, p.find("main"), []int64{0, 2}, nil)
		if a.auto.integers != 0 {
			t.Fatal(pair)
		}
		checkWindow(t, p, v, DefaultBudget, false)
	}
}
func TestOriginalSignalProgram(t *testing.T) {
	src, err := os.ReadFile("bench/general/task.zm")
	if err != nil {
		t.Fatal(err)
	}
	p := mustProgram(t, string(src))
	v := make([]int64, 500003)
	var expected int64
	for i := range v {
		v[i] = int64((i*i + i/39) % 256)
		if i >= 4 {
			d := v[i-4] - 4*v[i-3] + 6*v[i-2] - 4*v[i-1] + v[i]
			expected += max(d, -d)
		}
	}
	m, got, err := executeWithVectors(p, p.find("main"), []int64{0, 4}, [][]int64{v}, DefaultBudget)
	if err != nil || got != expected || m.auto.integers != 2*((int64(len(v))-5)&^3) {
		t.Fatalf("%v got %d expected %d %+v", err, got, expected, m.auto)
	}
}
