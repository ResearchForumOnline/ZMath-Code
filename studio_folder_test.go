//go:build !js && !zmath_runner

package main

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLegacyStudioFolder(t *testing.T) {
	const host = "127.0.0.1:51290"
	src, err := studioExamples()
	if err != nil {
		t.Fatal(err)
	}
	write := func(dir, name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for kind, example := range src {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			files, err := studioTemplate(kind)
			if err != nil {
				t.Fatal(err)
			}
			for name, value := range files {
				if name != "project.txt" {
					write(dir, name, value)
				}
			}
			write(dir, example.Names[0], files[example.Names[0]]+"\n# My edited project\n")
			write(dir, "README.md", "custom script placeholder")
			write(dir, "index.html", "<script>custom script placeholder</script>")
			w, err := createWorkspace(dir, host)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(w.home, []byte("\"folder\":\""+kind+"\"")) || !bytes.Contains(w.home, []byte("# My edited project")) || bytes.Contains(w.home, []byte("custom script placeholder")) {
				t.Fatalf("wrong template or unexpected local assets for %s", kind)
			}
			if _, err := os.Stat(filepath.Join(dir, "project.txt")); !os.IsNotExist(err) {
				t.Fatal("Studio must not modify this folder")
			}
			write(dir, "project.txt", "\ufeff"+kind+"\r\n")
			if _, err := createWorkspace(dir, host); err != nil {
				t.Fatal(err)
			}
			write(dir, "project.txt", "bogus")
			if _, err := createWorkspace(dir, host); err == nil {
				t.Fatal("bad marker ignored")
			}
		})
	}
	dir := t.TempDir()
	write(dir, "main.zm", "fn ???")
	if _, err := createWorkspace(dir, host); err == nil || !strings.Contains(err.Error(), "project.txt") {
		t.Fatal("never guess a lone main.zm")
	}
	for _, kind := range []string{"racer", "schedule"} {
		for n, v := range src[kind].Files {
			write(dir, n, v)
		}
	}
	if _, err := createWorkspace(dir, host); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatal("ambiguous project should request a marker", err)
	}
	write(dir, "project.txt", "schedule")
	if _, err := createWorkspace(dir, host); err != nil {
		t.Fatal(err)
	}
	write(dir, "team.zm", string([]byte{0xc3}))
	if _, err := createWorkspace(dir, host); err == nil {
		t.Fatal("invalid UTF-8")
	}
}

func TestStudioSourceOnly(t *testing.T) {
	w := &workspace{}
	examples, err := studioExamples()
	if err != nil {
		t.Fatal(err)
	}
	for kind, item := range examples {
		a := studioInput{Action: "sources", Project: kind, Source: item.Names[0], Files: item.Files}
		a.Files[a.Source] = "fn ???\n# Unsaved edit\n"
		out := httptest.NewRecorder()
		if err := w.handleProject(context.Background(), out, a); err != nil {
			t.Fatal(kind, err)
		}
		zr, err := zip.NewReader(bytes.NewReader(out.Body.Bytes()), int64(out.Body.Len()))
		if err != nil || len(zr.File) != len(item.Names) {
			t.Fatal(kind, err)
		}
		for _, f := range zr.File {
			name, ok := strings.CutPrefix(f.Name, "my-"+kind+"/")
			if !ok || !strings.HasSuffix(name, ".zm") {
				t.Fatal("support file in sources export", f.Name)
			}
			fd, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(fd)
			fd.Close()
			if err != nil || a.Files[name] != string(data) {
				t.Fatal(f.Name, "source not preserved")
			}
		}
		a.Files["../notes.md"] = "not a source"
		if err := w.handleProject(context.Background(), httptest.NewRecorder(), a); err == nil {
			t.Fatal("extra file accepted")
		}
	}
}
