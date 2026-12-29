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

func TestRacerSourceAndPorts(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Game with spaces")
	if err := cli([]string{"new", "racer", dir}); err != nil {
		t.Fatal(err)
	}
	if err := cli([]string{"new", "racer", dir}); err == nil {
		t.Fatal("replaced project")
	}
	if err := cli([]string{"native-game", dir, "--check"}); err != nil {
		t.Fatal(err)
	}
	header, starts, err := racerHeader(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"engine.zm", "world.zm", "game.zm", "canvas.zm", "overhead.zm", "hud.zm"} {
		if !strings.Contains(starts, name+" = ") {
			t.Fatal(starts)
		}
	}
	for _, entry := range []string{"zmh_racer_advance_game", "zmh_racer_row_split", "zmh_racer_world", "zmh_racer_hud", "buf_put", "on_span", "zmh_racer_demo_input"} {
		if !bytes.Contains(header, []byte(entry)) {
			t.Fatal(entry)
		}
	}
	// A stale project-side C source is never an input.
	if err = os.WriteFile(filepath.Join(dir, "driver.c"), []byte("#error unused"), 0600); err != nil {
		t.Fatal(err)
	}
	again, _, err := racerHeader(dir)
	if err != nil || !bytes.Equal(header, again) {
		t.Fatal("unrelated file changed native source", err)
	}
	out := filepath.Join(dir, "existing.exe")
	if err = os.WriteFile(out, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = buildRacer([]string{dir, "-o", out}); err == nil {
		t.Fatal("replaced output")
	}
	got, err := os.ReadFile(out)
	if err != nil || string(got) != "keep" {
		t.Fatal("unexpected overwrite", err)
	}
	game := filepath.Join(dir, "game.zm")
	data, err := os.ReadFile(game)
	if err != nil {
		t.Fatal(err)
	}
	data = bytes.Replace(data, []byte("fn advance_game("), []byte("fn removed("), 1)
	if err = os.WriteFile(game, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err = buildRacer([]string{dir, "--check"}); err == nil || !strings.Contains(err.Error(), "advance_game") {
		t.Fatal("missing entry", err)
	}
	if err = os.WriteFile(game, []byte{0xff}, 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err = racerHeader(dir); err == nil {
		t.Fatal("non-UTF-8 source accepted")
	}
}
func TestRacerInputErrors(t *testing.T) {
	for _, args := range [][]string{nil, {"folder"}, {"folder", "--cc", "zig"}, {"folder", "-o", "", "--cc", "zig"}} {
		if buildRacer(args) == nil {
			t.Fatalf("unexpected arguments %v", args)
		}
	}
	if _, _, err := gameCompiler("./project/cc"); err == nil {
		t.Fatal("relative tool path")
	}
	root := t.TempDir()
	if _, _, err := racerHeader(root); err == nil {
		t.Fatal("missing source")
	}
	if err := os.Mkdir(filepath.Join(root, "engine.zm"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := racerHeader(root); err == nil {
		t.Fatal("directory accepted")
	}
	dir := filepath.Join(t.TempDir(), "game")
	if err := newProject([]string{"racer", dir}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "world.zm"), bytes.Repeat([]byte(" "), maxSource), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := racerHeader(dir); err == nil {
		t.Fatal("combined size not bounded")
	}
}

// Each fenced block is exactly the text a player pastes into a new project.
// Keep this walkthrough executable as the template and host API evolve.
func TestRacerWalkthrough(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Catch")
	if err := newProject([]string{"racer", dir}); err != nil {
		t.Fatal(err)
	}
	guide, err := os.ReadFile(filepath.Join(dir, "MAKING-GAMES.md"))
	if err != nil {
		t.Fatal(err)
	}
	sections := strings.Split(strings.ReplaceAll(string(guide), "\r\n", "\n"), "```zm\n")
	if len(sections) != 3 {
		t.Fatal("expected two ZMath examples")
	}
	for i, part := range []struct{ name, fn string }{{"game.zm", "g_race"}, {"world.zm", "world"}} {
		target := filepath.Join(dir, part.name)
		source, err := os.ReadFile(target)
		if err != nil {
			t.Fatal(err)
		}
		prefix, _, found := strings.Cut(strings.ReplaceAll(string(source), "\r\n", "\n"), "fn "+part.fn+"(")
		snippet, _, closed := strings.Cut(sections[i+1], "\n```")
		if !found || !closed {
			t.Fatal("missing exercise block", part)
		}
		if err = os.WriteFile(target, []byte(prefix+snippet+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := racerHeader(dir); err != nil {
		t.Fatal(err)
	}
}

func TestScheduleExamples(t *testing.T) {
	out := filepath.Join(t.TempDir(), "V14 Lab")
	if err := cli([]string{"new", "schedule", out}); err != nil {
		t.Fatal(err)
	}
	if err := cli([]string{"new", "schedule", out}); err == nil {
		t.Fatal("project replaced")
	}
	for _, stem := range []string{"orbit", "policy", "team"} {
		path := filepath.Join(out, stem+".zm")
		if err := cli([]string{"run", path}); err != nil {
			t.Fatal(stem, err)
		}
		text, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		original, err := os.ReadFile(filepath.Join("examples", "schedule", stem+".zm"))
		if err != nil || !bytes.Equal(text, original) {
			t.Fatal(stem, err)
		}
	}
}
