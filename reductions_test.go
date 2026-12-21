// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"strings"
	"testing"
)

func TestCheckedReductions(t *testing.T) {
	for _, test := range []struct {
		call string
		want int64
		bad  bool
	}{
		{"dot8(a,0,2,2)", 257, false},
		{"sad8(a,0,2,2)", 255, false},
		{"bits8(a,0,4)", 11, false},
		{"bits8(a,4,0)", 0, false},
		{"parity64(3)", 1, false},
		{"parity64(1)", -1, false},
		{"dot8(a,0,3,2)", 0, true},
		{"dot8(a,0,0,-1)", 0, true},
		{"bits8(a,0,9223372036854775807)", 0, true},
		{"sad8(a,-1,0,0)", 0, true},
	} {
		p, e := compile("fn main(a:vec)->i64 {return "+test.call+";}", "zm")
		if e != nil {
			t.Fatal(e)
		}
		r := invokeInputs(p, "main", nil, [][]int64{{1, 2, 255, 1}}, DefaultBudget)
		if r.OK == test.bad || r.OK && r.Value != test.want {
			t.Fatalf("%s: %+v", test.call, r)
		}
	}
	p, e := compile("fn main(a:vec)->i64 {return bits8(a,0,len(a));}", "zm")
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range []int64{256, -1} {
		if invokeInputs(p, "main", nil, [][]int64{{v}}, DefaultBudget).OK {
			t.Fatal("non-byte accepted")
		}
	}
}
func TestDotGrouping(t *testing.T) {
	for _, q := range []struct {
		mid   string
		group bool
	}{
		{"", true}, {"i+=1;", false}, {"i=2;", false},
	} {
		p, e := compile("fn main(a:vec,i:i64)->i64 { let z=0; let x=dot8(a,z,i+1,3);"+q.mid+" return x+dot8(a,z,i+2,3); }", "zm")
		if e != nil {
			t.Fatal(e)
		}
		b, e := cSource(p, true)
		if e != nil {
			t.Fatal(e)
		}
		// An independently materialized first offset is required for grouping.
		if q.group != strings.Contains(string(b), "Shared dot spans") {
			t.Fatal("unexpected grouping", q)
		}
	}
}
