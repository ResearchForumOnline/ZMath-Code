//go:build !js && !zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"strings"
	"testing"
)

func TestNativePackedV14(t *testing.T) {
	p := mustProgram(t, "fn packed(i: i64) -> z5:\n    return z5(0)\nfn raw(i: i64) -> i64:\n    return 0\nfn put(i: i64, v: z5):\n    assert(i>=0)\nfn two(i: i64,j: i64) -> z5:\n    return z5(0)\n")
	for _, port := range []string{"packed:v14le:2d", "put:v14le", "raw:v14le", "two:v14le:2d", "two:v14le"} {
		if _, err := headerSource(p, "Read.h", []string{port}); err == nil {
			t.Fatal("unexpected packed port", port)
		}
	}
	h, err := headerSource(p, "Read.h", []string{"packed:v14le"})
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"const uint8_t *data;", "r0<0", "r0/4>n/7", "n-group<off", "zmi_rank(word)<0", "ZMH_V14"} {
		if !strings.Contains(string(h), fragment) {
			t.Fatal(fragment)
		}
	}
}
