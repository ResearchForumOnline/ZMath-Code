//go:build !js && !zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"strings"
	"testing"
)

func TestBufferPorts(t *testing.T) {
	p := mustProgram(t, "fn sample(i: i64) -> i64:\n    return i\nfn put(i: i64, x: f64):\n    assert(i >= 0)\nfn mix(i: i64) -> f64:\n    return f64(i)\n")
	for _, bad := range []string{"sample:", "sample:u64", "sample:f32", "sample:raw*", "put:i32", "mix:u8", "mix:f32:f32", "bad:double", "put:f64,put", "sample,sample:i16"} {
		if _, err := headerSource(p, "Demo.h", strings.Split(bad, ",")); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	for _, typ := range []string{"u8", "i8", "i16", "i32", "i64"} {
		for _, r := range []string{"f32", "f64"} {
			h, err := headerSource(p, "Demo.h", []string{"sample:" + typ, "put:" + r, "mix"})
			if err != nil {
				t.Fatal(err)
			}
			for _, part := range []string{"buf_sample;", "buf_put;", "on_mix)", "ZMH_INDEX", "SIZE_MAX/sizeof("} {
				if !strings.Contains(string(h), part) {
					t.Fatal(part)
				}
			}
		}
	}
}

func TestMatrixPorts(t *testing.T) {
	p := mustProgram(t, "fn read2(i: i64, j: i64) -> f64:\n    return 0.0\nfn word(i: i64) -> z5:\n    return z5(0)\nfn put(i: i64, j: i64, x: f64):\n    assert(i >= 0)\nfn raw(i: i64) -> i64:\n    return i\n")
	for _, good := range []string{"read2:f16:2d", "read2:bf16:2d", "read2:f32:2d", "read2:f64:2d", "put:f32:2d", "put:f64:2d", "word:v14", "raw:u16", "raw:u32"} {
		if _, err := headerSource(p, "Check.h", []string{good}); err != nil {
			t.Error(good, err)
		}
	}
	for _, bad := range []string{"put:f16:2d", "put:bf16:2d", "word:v14:2d", "word:u16", "raw:v14", "read2:f16", "read2:f16:2d:2d", "put:f32", "read2:f32:3d", "put:u16:2d"} {
		if _, err := headerSource(p, "Check.h", []string{bad}); err == nil {
			t.Error("accepted", bad)
		}
	}
}
