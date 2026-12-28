//go:build !js && !zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestNativeTemplates(t *testing.T) {
	for name, cfg := range nativeTemplates {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "my project")
			if err := newProject([]string{name, dir}); err != nil {
				t.Fatal(err)
			}
			if err := newProject([]string{name, dir}); err == nil {
				t.Fatal("replaced project")
			}
			for _, file := range append([]string{"README.md", cfg.stem + ".zm", "check.c", "LICENSE", "NOTICE", "AGENTS.md"}, cfg.extra...) {
				if b, err := os.ReadFile(filepath.Join(dir, file)); err != nil || len(b) == 0 {
					t.Fatal(file, err)
				}
			}
			dst := filepath.Join(t.TempDir(), cfg.stem+".h")
			if err := compileFile("emit-host", []string{filepath.Join(dir, cfg.stem+".zm"), "-o", dst, "--bind", cfg.ports}); err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(dst)
			if err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(filepath.Join(dir, cfg.stem+".h"))
			if err != nil || !bytes.Equal(got, want) {
				t.Fatal("embedded header differs", err)
			}
		})
	}
	if _, err := nativeProject("../device"); err == nil {
		t.Fatal("invalid template name")
	}
}
