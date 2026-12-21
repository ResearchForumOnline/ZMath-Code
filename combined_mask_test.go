//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"strings"
	"testing"
)

func TestCombineOnlyLiveMaskCounts(t *testing.T) {
	op := func(d, src int) instruction { return instruction{Op: "builtin", S: "popcount", D: d, Args: []int{src}} }
	for _, tc := range []struct {
		dst, second int
		want        bool
	}{
		{7, 4, true}, {2, 4, false}, {1, 4, false}, {3, 4, true}, {7, 3, false}, {7, 1, true}, {1, 1, false},
	} {
		block := []instruction{op(1, 2), {Op: "move", D: tc.dst, A: 5}, op(3, tc.second), {Op: "+", A: 1, B: 3, D: 7}}
		lines := []string{"", "", "", "original;\n"}
		got := pairMaskCounts(block, lines)
		if got != tc.want || strings.Contains(lines[3], "vaddvq_u8") != tc.want || !strings.Contains(lines[3], "original;") {
			t.Fatalf("case %+v, got %s", tc, lines[3])
		}
	}
}
