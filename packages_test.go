// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProjectPackages(t *testing.T) {
	dir := t.TempDir()
	run := func(a ...string) error { return packageCLI(dir, a, new(strings.Builder)) }
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(run("add", "std:stats"))
	must(run("verify"))
	must(run("show", "stats"))
	main := filepath.Join(dir, "main.zm")
	src := "use stats\nfn main() -> i64:\n    return clamp(101,0,100)\n"
	must(os.WriteFile(main, []byte(src), 0600))
	p, e := load(main)
	must(e)
	if r := invoke(p, "main", nil, DefaultBudget); !r.OK || r.Value != int64(100) {
		t.Fatalf("%+v", r)
	}
	lock, e := readLock(dir)
	must(e)
	file := filepath.Join(dir, lock.Packages[0].file())
	must(os.Remove(file))
	if _, e := load(main); e == nil {
		t.Fatal("silently restored package")
	}
	must(run("install"))
	must(run("verify"))
	must(os.WriteFile(file, []byte("fn main() {}"), 0600))
	if _, e := load(main); e == nil || !strings.Contains(e.Error(), "SHA-256") {
		t.Fatal(e)
	}
	if run("verify") == nil || run("install") == nil {
		t.Fatal("tampering missed")
	}
	must(run("remove", "stats"))
	if _, e := load(main); e == nil {
		t.Fatal("missing import")
	}
	for _, bad := range []string{"github:owner/repo@main", "github:..//bad", "http://example.invalid", "std:missing"} {
		if run("add", bad) == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
}
func TestLocalLibraries(t *testing.T) {
	dir, lib := t.TempDir(), t.TempDir()
	run := func(dir string, a ...string) error { return packageCLI(dir, a, new(strings.Builder)) }
	if e := run(lib, "init", "sample"); e != nil {
		t.Fatal(e)
	}
	if e := run(dir, "add", lib); e != nil {
		t.Fatal(e)
	}
	if e := run(lib, "init", "sample"); e == nil {
		t.Fatal("overwrote manifest")
	}
	if e := os.WriteFile(filepath.Join(lib, "lib.zm"), []byte("fn triple(n:i64) -> i64 { return 3*n; }"), 0644); e != nil {
		t.Fatal(e)
	}
	if run(dir, "add", lib) == nil {
		t.Fatal("replaced a pin without update")
	}
	if e := run(dir, "update", lib); e != nil {
		t.Fatal(e)
	}
	if e := run(dir, "add", "std:stats"); e != nil {
		t.Fatal(e)
	}
	text, e := withPackages(dir, "use sample\nuse stats\nfn main() -> i64 {return clamp(triple(7),0,23);}")
	if e != nil {
		t.Fatal(e)
	}
	p, e := compile(text, "zm")
	if e != nil {
		t.Fatal(e)
	}
	if invoke(p, "main", nil, DefaultBudget).Value != int64(21) {
		t.Fatal("wrong answer")
	}
	for _, bad := range []string{"use stats\nuse stats\n", "use ../secret", "use remote"} {
		if _, e := withPackages(dir, bad); e == nil {
			t.Fatal(bad)
		}
	}
	if checkLibrary("print(4)") == nil {
		t.Fatal("package initializer accepted")
	}
	if e := os.WriteFile(filepath.Join(dir, "zmath.lock"), []byte("{}"), 0644); e != nil {
		t.Fatal(e)
	}
	if run(dir, "verify") == nil {
		t.Fatal("malformed lock")
	}
}
