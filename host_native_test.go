//go:build !js && !zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeHostOutputs(t *testing.T) {
	p := mustProgram(t, "# private notes\nfn sample(x: i64) -> f64:\n    return f64(x)\nfn main() -> f64:\n    return sqrt(sample(16))\n")
	h, e := headerSource(p, "Meter.h", []string{"sample"})
	if e != nil {
		t.Fatal(e)
	}
	for _, want := range []string{"zmh_Meter_main(", "int (*on_sample)(void *, int64_t, double *);", "ZMH_CALLBACK", "ZMH_BUDGET", "ZMH_ARITHMETIC", "sqrt(", "ZMath Code " + version} {
		if !bytes.Contains(h, []byte(want)) {
			t.Error(want)
		}
	}
	for _, bad := range []string{"private notes", "@PHASES@", "@WORDS@", "@RANKS@", "exit(", "abort(", "system(", "fopen(", "malloc("} {
		if bytes.Contains(h, []byte(bad)) {
			t.Error(bad)
		}
	}
	for _, bad := range [][]string{{"unknown"}, {"sample", "sample"}, {""}, {"int*"}} {
		if _, e := headerSource(p, "Meter.h", bad); e == nil {
			t.Fatal(bad)
		}
	}
	for _, bad := range []string{"2bad.h", "_private.h", "a b.h", "a__b.h", "z\nbad.h"} {
		if _, e := hostSource(p, bad); e == nil {
			t.Fatal(bad)
		}
	}
	for _, bad := range []string{"fn main():\n    print(1)\n", "fn main():\n    qinit(2)\n", "fn main() -> vec:\n    return zeros(1)\n"} {
		if _, e := hostSource(mustProgram(t, bad), "Meter.h"); e == nil {
			t.Fatal(bad)
		}
	}
	p.Funcs[1].Code[0].D = 8192
	if _, e := hostSource(p, "Meter.h"); e == nil {
		t.Fatal("invalid register")
	}
}

func TestDesktopProject(t *testing.T) {
	files, e := desktopProject()
	if e != nil {
		t.Fatal(e)
	}
	src := files["main.zm"]
	p := mustProgram(t, src)
	if !strings.Contains(src, "2*zdot(image,weights)") {
		t.Error("missing model")
	}
	if strings.Count(files["weights.h"], ",") < 5120 {
		t.Error("missing centers")
	}
	if r := invoke(p, "main", nil, 1000000); !r.OK || r.Value != int64(1) {
		t.Fatal(r)
	}
	raw, err := digitWords(digitData)
	if err != nil {
		t.Fatal(err)
	}
	r := invokeInputs(p, "prediction", nil, [][]int64{raw}, 1000000)
	if !r.OK || r.Value != int64(0) {
		t.Fatal(r)
	}
	d := t.TempDir()
	path := filepath.Join(d, "digit lab")
	if err := newProject([]string{"desktop", path}); err != nil {
		t.Fatal(err)
	}
	if err := newProject([]string{"desktop", path}); err == nil {
		t.Fatal("reused existing folder")
	}
	srcPath := filepath.Join(path, "main.zm")
	out := filepath.Join(d, "panel.h")
	params := []string{srcPath, "-o", out, "--bind", "ink,put_ink,device,draw"}
	if err := compileFile("emit-host", params); err != nil {
		t.Fatal(err)
	}
	h, e := os.ReadFile(out)
	if e != nil || string(h) != files["panel.h"] {
		t.Fatal("inconsistent header", e)
	}
	if e := compileFile("emit-host", params); e == nil {
		t.Fatal("overwrote a header")
	}
	params[2] = filepath.Join(d, "panel.mjs")
	if e := compileFile("emit-host", params); e == nil {
		t.Fatal("accepted binding outside C")
	}
}

func TestBrowserScript(t *testing.T) {
	p := mustProgram(t, "fn main(x: i64) -> i64:\n    return x+1\n")
	var prev []byte
	for _, name := range []string{"panel.js", "panel.cjs"} {
		b, e := hostSource(p, name)
		if e != nil || bytes.Contains(b, []byte("export function")) || !bytes.Contains(b, []byte("ZMath_panel")) || !bytes.Contains(b, []byte("module.exports = api")) {
			t.Fatal(name, e)
		}
		if prev != nil && !bytes.Equal(b, prev) {
			t.Fatal("different loaders")
		}
		prev = b
	}
	if _, e := hostSource(p, "invalid-name.js"); e == nil {
		t.Fatal("invalid name")
	}
}
