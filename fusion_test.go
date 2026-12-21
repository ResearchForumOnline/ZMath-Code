//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"os"
	"strings"
	"testing"
)

func TestByteLoopSelection(t *testing.T) {
	t.Setenv("ZMATH_SCALAR", "")
	src, e := os.ReadFile("bench/general/task.zm")
	if e != nil {
		t.Fatal(e)
	}
	for _, q := range []struct {
		find, repl, marker string
		want               bool
	}{
		{"", "", "Tiled row energy.", true},
		{"", "", "Complete energy tiles.", true},
		{"", "", "Complete mask blocks.", true},
		{"0,len(a)/1024", "1,len(a)/1024", "Complete energy tiles.", false},
		{"*1024,1024", "*1024,512", "Complete energy tiles.", false},
		{"1024*1024,1024", "960*960,960", "Complete energy tiles.", false},
		{"0,512,64", "0,1025,64", "Complete energy tiles.", false},
		{"0,512,64", "0,511,64", "Complete energy tiles.", true},
		{"base+896", "base+895", "Complete energy tiles.", false},
		{"len(a)/128", "len(a)/64", "Complete mask blocks.", false},
		{"0,stop,128", "0,stop,64", "Complete mask blocks.", false},
		{"stop = len(a)/128*128", "stop = len(a)", "Complete mask blocks.", false},
		{"", "", "Grouped mask spans.", true},
		{"", "", "zm_filter5(r", true},
		{"", "", "defined(ZM_FILTER) && defined(__clang__)", true},
		{"range(2,len(a)-2)", "range(2,len(a)-2,2)", "defined(ZM_FILTER) && defined(__clang__)", false},
		{"", "", "Proven unit-stride window.", true},
		{"", "", "Checked window start.", true},
		{"range(stop,len(a))", "range(stop,len(a),2)", "Checked window start.", false},
		{"range(stop,len(a))", "range(stop,len(a)+1)", "Checked window start.", false},
		{"c = a[i]", "c = a[i+1]", "Checked window start.", false},
		{"c = a[i]", "c = a[i-3]", ">=3){ /* Checked window start.", true},
		{"c = a[i]", "c = u16le(a,i)", "Checked window start.", false},
		{"range(2,len(a)-2)", "range(1,len(a)-2)", "Proven unit-stride window.", false},
		{"range(2,len(a)-2)", "range(2,len(a)-1)", "Proven unit-stride window.", false},
		{"range(2,len(a)-2)", "range(2,len(a)-2,2)", "Proven unit-stride window.", false},
		{"len(a)/128*128", "(len(a)-1)/128*128", "Complete mask blocks.", false},
		{"6*a[i]", "7*a[i]", "zm_filter5(r", true},
		{"6*a[i]", "80*a[i]", "zm_filter5(r", false},
		{"a[i+2]", "a[i+1]", "zm_filter5(r", false},
		{"c2*c2", "c1*c2", "Tiled row energy.", false},
		{"base+896", "base+895", "Tiled row energy.", false},
		{"a,i,10,64", "a,i,10,32", "Grouped mask spans.", false},
		{"q1 ^ (mask0 >> 63)", "q1 ^ (mask0 >> inside)", "Grouped mask spans.", false},
	} {
		s := strings.Replace(string(src), q.find, q.repl, 1)
		if q.find != "" && s == string(src) {
			t.Fatalf("stale input %q", q.find)
		}
		p, e := compile(s, "zm")
		if e != nil {
			t.Fatal(e)
		}
		out, e := cSource(p, true)
		if e != nil {
			t.Fatal(e)
		}
		if strings.Contains(string(out), q.marker) != q.want {
			t.Errorf("%q -> %q: expected %q = %v", q.find, q.repl, q.marker, q.want)
		}
	}
}
