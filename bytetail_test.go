//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"os"
	"strings"
	"testing"
)

func TestTerminalByteSelection(t *testing.T) {
	raw, err := os.ReadFile("bench/general/task.zm")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		expr     string
		accepted bool
	}{
		{"matrix(a)", true},
		{"matrix(a)+task", false},
		{"matrix(a)+matrix(a)", false},
		{"max(matrix(a),1)", false},
	} {
		p, e := compile(strings.Replace(string(raw), "return matrix(a)", "return "+tc.expr, 1), "zm")
		if e != nil {
			t.Fatal(e)
		}
		t.Setenv("ZMATH_SCALAR", "")
		src, e := cSource(p, true)
		if e != nil {
			t.Fatal(e)
		}
		if actual := strings.Contains(string(src), "=zm_end0("); actual != tc.accepted {
			t.Errorf("terminal classification %s got %v", tc.expr, actual)
		}
		if !strings.Contains(string(src), "=zm_end2(") {
			t.Errorf("unrelated terminal lost for %s", tc.expr)
		}
		t.Setenv("ZMATH_SCALAR", "1")
		slow, e := cSource(p, true)
		if e != nil || strings.Contains(string(slow), "zm_end0(") {
			t.Errorf("unexpected terminal in scalar mode for %s", tc.expr)
		}
	}
}
