//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"strings"
	"testing"
)

func TestCheckedPayload(t *testing.T) {
	z := instruction{Op: "builtin", S: "z5", D: 3, Args: []int{0}}
	for _, tc := range []struct {
		code  []instruction
		start int
		ok    bool
	}{
		{[]instruction{z}, 0, true},
		{[]instruction{z, {D: 1}}, 0, true},
		{[]instruction{z, {D: 0}}, 0, false},
		{[]instruction{z, {D: 3}}, 0, false},
		{[]instruction{z, {D: 1}}, 1, false},
		{[]instruction{z, {D: 1}}, 2, false},
	} {
		x, ok := checkedPayload(tc.code, map[int]bool{tc.start: true}, len(tc.code), 3)
		if ok != tc.ok || (ok && x != 0) {
			t.Fatal(tc, x, ok)
		}
	}
	p := mustProgram(t, "fn main(v:vec,n:i64)->i64 {return zinner(z5(v[0]),z5(v[1]));}")
	for flag, want := range map[string]string{"0": "=inner5(r", "1": "=zinner(r"} {
		t.Setenv("ZMATH_SCALAR", flag)
		c, err := cSource(p, true)
		if err != nil || !strings.Contains(string(c), want) || strings.Count(string(c), "=word(r") < 2 {
			t.Fatal(flag, err)
		}
	}
}
