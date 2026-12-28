//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIndexedUpdateUsesOldValueAndOneIndex(t *testing.T) {
	p := mustProgram(t, `fn next_cell(a: vec) -> i64:
    a[1] += 1
    return a[1] - 1
fn replace(a: vec) -> i64:
    a[0] = 1000
    return 4
fn main() -> i64:
    let a = zeros(2)
    a[0] = 16
    a[next_cell(a)] += replace(a)
    assert(a[1] == 1)
    assert(a[0] == 20)
    a[0] -= 3
    a[0] *= -5
    a[0] /= 2
    a[0] %= 8
    return a[0]
`)
	_, v, err := execute(p, 2, nil, 10000)
	if err != nil || v != -2 {
		t.Fatal(v, err)
	}
	for _, bad := range []string{"a[0] /= 0", "a[0] %= 0", "a[-1] += 3", "a[1] *= 5"} {
		p := mustProgram(t, "fn main():\n    let a = zeros(1)\n    "+bad+"\n")
		if _, _, err := execute(p, 0, nil, 1000); err == nil {
			t.Error("accepted", bad)
		}
	}
	for _, bad := range []string{"a[0] += 1.25", "a[0] -= a", "a[0.5] *= 2"} {
		if _, err := compile("fn main():\n    let a = zeros(1)\n    "+bad+"\n", "zm"); err == nil {
			t.Error("accepted", bad)
		}
	}
	if _, err := translate("def main(a):\n    a[0] += 2\n", "py"); err == nil || !strings.Contains(err.Error(), "indexed compound assignment") {
		t.Fatal("foreign dialect", err)
	}
}

func TestHostOutput(t *testing.T) {
	const src = "# private comment stays in source\nfn main(a: i64) -> i64:\n    return unv14(v14(a))\n"
	p := mustProgram(t, src)
	for _, name := range []string{"score.py", "score.mjs", "Score.kt", "score.go", "score.h", "score.js", "score.cjs"} {
		data, err := hostSource(p, name)
		if err != nil || bytes.Contains(data, []byte("private comment")) || bytes.Contains(data, []byte("@CODE@")) || !bytes.Contains(data, []byte("ZMath Code "+version)) {
			t.Fatal(name, err)
		}
		dir := t.TempDir()
		file, out := filepath.Join(dir, "score.zm"), filepath.Join(dir, name)
		if err := os.WriteFile(file, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
		args := []string{file, "-o", out}
		if err := compileFile("emit-host", args); err != nil {
			t.Fatal(err)
		}
		if err := compileFile("emit-host", args); err == nil {
			t.Fatal("overwrote", out)
		}
		actual, err := os.ReadFile(out)
		if err != nil || !bytes.Equal(data, actual) {
			t.Fatal("changed generated output", err)
		}
	}
	for _, bad := range []string{"", "mod.jsx", "not-valid.kt", "small.kt", "A B.kt", "Kernel.java", "A.kt.kt"} {
		if _, err := hostSource(p, bad); err == nil {
			t.Error("accepted", bad)
		}
	}
	for _, bad := range []string{
		"fn main():\n    print(42)\n",
		"fn main(a: f64) -> f64:\n    return a\n",
		"fn main(a: vec) -> i64:\n    a[0] = 4\n    return len(a)\n",
		"fn main() -> i64:\n    let a = zeros(2)\n    return len(a)\n",
		"fn bad(a: vec):\n    a[0] += 1\nfn main(v: vec):\n    bad(v)\n",
		"fn main(a: i64) -> i64:\n    return mirror(a)\n",
		"fn main():\n    clear()\n",
	} {
		if _, err := hostSource(mustProgram(t, bad), "s.py"); err == nil {
			t.Fatal("accepted", bad)
		}
	}
	p.Funcs[0].Name = "invalid\nprogram"
	if _, err := hostSource(p, "m.mjs"); err == nil {
		t.Fatal("invalid identifier")
	}
	if _, err := hostSource(&program{}, "m.mjs"); err == nil {
		t.Fatal("empty program")
	}
}

func TestHostVectorReductions(t *testing.T) {
	plain := mustProgram(t, "fn main(a: vec) -> i64:\n    return len(a)\n")
	dot := mustProgram(t, "fn main(a: vec, b: vec) -> i64:\n    return dot(a, b) + zdot(a, b)\n")
	for _, name := range []string{"score.py", "score.mjs", "Score.kt", "score.go"} {
		for p, want := range map[*program]bool{plain: false, dot: true} {
			data, err := hostSource(p, name)
			if err != nil || bytes.Contains(data, []byte("@DOT@")) ||
				bytes.Contains(data, []byte("requires equal lengths")) != want {
				t.Fatalf("unexpected reduction handler in %s (want %t): %v", name, want, err)
			}
		}
	}
}
