// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func interactive(t *testing.T, learn bool, lines ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := runShell(strings.NewReader(strings.Join(lines, "\n")+"\n"), &out, learn); err != nil {
		t.Fatal(err)
	}
	return out.String()
}
func TestShellLessons(t *testing.T) {
	got := interactive(t, true, "", "", "", "", "help loops", "help zba", "exit")
	for _, want := range []string{"Lesson 1 of 5", "Lesson 5 of 5", "Result\n5\n", "Result\nHello!", "Result\n42\n", "Result\n0\n1\n2\n", "Result\n30\n", "Zero Boundary Algebra", "Type each line"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	if strings.Contains(got, "Try again") {
		t.Fatal(got)
	}
}

func TestShellDraftRecoveryAndSave(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "test number")
	output := interactive(t, false, "let x = 6", "x * 7", "print(\"Hello\")", "x = x + 3", "x", "1 / 0", "oops",
		"for i in range(3):", "print(i)", "", "if 1:", "print(999)", "cancel", "print(444)", "undo", "learn 2", "done",
		"save \""+name+"\"", "print(22)", "save \""+name+"\"", "reset", "show", "exit")
	for _, msg := range []string{"42\n", "number other than zero", "Check the spelling", "already exists", "draft is empty", "Block cancelled", "Saved "} {
		if !strings.Contains(output, msg) {
			t.Fatalf("missing %q in %s", msg, output)
		}
	}
	p, err := load(name + ".zm")
	if err != nil {
		t.Fatal(err)
	}
	r := invoke(p, "main", nil, DefaultBudget)
	if !r.OK || r.Output != "42\nHello\n9\n0\n1\n2\n" {
		t.Fatalf("saved program %+v", r)
	}
}
func TestShellRecoverAndExit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.txt")
	got := interactive(t, false, "help", "2 + 3", "let stars = 7", "stars * 6", "save "+path,
		"while 1:", "let i = 1", "", "stars + 1", "run", "exit", "print(999)")
	if !strings.Contains(got, "5\n42\n8\n") || strings.Contains(got, "999") || !strings.Contains(got, "ending in .zm") {
		t.Fatal(got)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
