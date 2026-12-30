//go:build !js && !zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// The native build reads exactly six flat ZMath files. The C adapter comes
// from the installed compiler, never the game folder or a project script.
//
//go:embed examples/racer/* examples/schedule/*
var racerFiles embed.FS

var racerParts = []string{"engine.zm", "game.zm", "canvas.zm", "world.zm", "overhead.zm", "hud.zm"}

func scheduleProject() (map[string]string, error) {
	files := map[string]string{"AGENTS.md": resource("AGENTS.md")}
	for _, name := range []string{"LICENSE", "NOTICE"} {
		b, e := desktopFiles.ReadFile(name)
		if e != nil {
			return nil, e
		}
		files[name] = string(b)
	}
	for _, name := range []string{"team.zm", "policy.zm", "orbit.zm", "README.md"} {
		b, e := racerFiles.ReadFile("examples/schedule/" + name)
		if e != nil {
			return nil, e
		}
		files[name] = string(b)
	}
	return files, nil
}

func racerProject() (map[string]string, error) {
	files := map[string]string{"AGENTS.md": resource("AGENTS.md")}
	for _, name := range []string{"LICENSE", "NOTICE"} {
		b, e := desktopFiles.ReadFile(name)
		if e != nil {
			return nil, e
		}
		files[name] = string(b)
	}
	for _, name := range append(append([]string{}, racerParts...), "README.md", "MAKING-GAMES.md") {
		b, e := racerFiles.ReadFile("examples/racer/" + name)
		if e != nil {
			return nil, e
		}
		files[name] = string(b)
	}
	return files, nil
}

// Return line starts for translating compiler and host diagnostics back to
// the original files. Blank lines between files make final newlines optional.
func racerHeader(folder string) ([]byte, string, error) {
	dir, err := os.OpenRoot(folder)
	if err != nil {
		return nil, "", err
	}
	defer dir.Close()
	files := map[string]string{}
	for _, name := range racerParts {
		text, err := creativeRead(dir, name, maxSource)
		if err != nil {
			return nil, "", err
		}
		files[name] = text
	}
	game, where, err := racerSource(files)
	if err != nil {
		return nil, where, err
	}
	return game.header, where, nil
}

// Verify the host bindings and compile the VM program from one identical snapshot.
type compiledRacer struct {
	p      *program
	header []byte
}

func racerSource(files map[string]string) (*compiledRacer, string, error) {
	var code, where strings.Builder
	line := 1
	for _, name := range racerParts {
		text, ok := files[name]
		if !ok {
			return nil, "", fmt.Errorf("missing %s", name)
		}
		text = strings.ReplaceAll(text, "\r\n", "\n")
		if code.Len()+len(text)+2 > maxSource {
			return nil, "", errors.New("combined game exceeds the source size limit")
		}
		if code.Len() != 0 {
			where.WriteString(", ")
		}
		fmt.Fprintf(&where, "%s = %d", name, line)
		code.WriteString(text)
		code.WriteString("\n\n")
		line += strings.Count(text, "\n") + 2
	}
	p, err := compile(code.String(), "zm")
	if err != nil {
		return nil, where.String(), err
	}
	required := []struct{ name, params, result string }{
		{"put", "i64,i64", "void"},
		{"span", "i64,i64,i64,i64", "void"},
		{"advance_game", "vec,i64", "i64"},
		{"demo_input", "vec", "i64"},
		{"row_split", "vec", "i64"},
		{"world", "i64,i64,vec", "i64"},
		{"hud", "i64,i64,vec", "i64"},
	}
	for _, want := range required {
		index := p.find(want.name)
		if index >= 0 {
			f := p.Funcs[index]
			if f.Result == want.result && strings.Join(f.Types[:f.Params], ",") == want.params {
				continue
			}
		}
		return nil, where.String(), fmt.Errorf("native game requires %s(%s) returning %s", want.name, want.params, want.result)
	}
	h, err := headerSource(p, "racer.h", []string{"put:i64", "span"})
	if err != nil {
		return nil, where.String(), err
	}
	return &compiledRacer{p, h}, where.String(), nil
}

func gameCompiler(given string) (string, bool, error) {
	choices := []string{"zig", "cc", "clang", "gcc"}
	if given != "" {
		if !filepath.IsAbs(given) && given != "zig" && given != "cc" && given != "clang" && given != "gcc" {
			return "", false, errors.New("--cc needs an absolute path to a trusted C compiler, or zig, cc, clang or gcc on PATH")
		}
		choices = []string{given}
	}
	for _, choice := range choices {
		path, err := exec.LookPath(choice)
		if err != nil || !filepath.IsAbs(path) {
			continue
		}
		base := strings.ToLower(filepath.Base(path))
		if runtime.GOOS == "windows" && !strings.HasSuffix(base, ".exe") {
			continue
		}
		return path, base == "zig" || base == "zig.exe", nil
	}
	return "", false, errors.New("native game builds need a local C17 compiler. Put Zig on PATH or use --cc with its absolute executable path")
}

func buildRacer(a []string) error {
	usage := errors.New("use zmath native-game FOLDER --check or zmath native-game FOLDER -o NEW-FILE [--cc COMPILER]")
	validate := len(a) == 2 && a[1] == "--check"
	if !validate && ((len(a) != 3 && len(a) != 5) || a[1] != "-o" || a[2] == "" || (len(a) == 5 && (a[3] != "--cc" || a[4] == ""))) {
		return usage
	}
	h, where, err := racerHeader(a[0])
	if where != "" {
		fmt.Println("Combined ZMath line starts:", where)
	}
	if err != nil {
		return err
	}
	if validate {
		fmt.Println("Native game source and ports checked.")
		return nil
	}
	out := a[2]
	if runtime.GOOS == "windows" && !strings.EqualFold(filepath.Ext(out), ".exe") {
		return errors.New("choose an .exe output on Windows")
	}
	if _, err = os.Lstat(out); !os.IsNotExist(err) {
		return errors.New("choose an unused output path")
	}
	cc := ""
	if len(a) == 5 {
		cc = a[4]
	}
	return compileRacer(context.Background(), h, cc, out)
}

func compileRacer(ctx context.Context, h []byte, cc, out string) error {
	compiler, zig, err := gameCompiler(cc)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "zmath-game-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	if err = writeNew(filepath.Join(dir, "racer.h"), h, 0600); err != nil {
		return err
	}
	for _, name := range []string{"driver.c", "glow.h", "arms.h"} {
		driver, err := racerFiles.ReadFile("examples/racer/" + name)
		if err != nil {
			return err
		}
		if err = writeNew(filepath.Join(dir, name), driver, 0600); err != nil {
			return err
		}
	}
	output := "racer"
	if runtime.GOOS == "windows" {
		output += ".exe"
	}
	args := []string{"-std=c17", "-O2", "-fno-fast-math", "-ffp-contract=off", "driver.c", "-o", output}
	if zig {
		args = append([]string{"cc"}, args...)
	}
	if runtime.GOOS == "windows" {
		args = append(args, "-lgdi32", "-luser32", "-mwindows")
	}
	if runtime.GOOS != "windows" {
		args = append(args, "-lm")
	}
	timeout, cancel := context.WithTimeout(ctx, 12*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(timeout, compiler, args...)
	cmd.Dir = dir
	cmd.Env = toolEnvironment(false)
	if log, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if timeout.Err() != nil {
			return errors.New("native game build timed out after twelve minutes")
		}
		return fmt.Errorf("native game build: %v\n%s", err, log[:min(len(log), 4096)])
	}
	data, err := readPath(filepath.Join(dir, output), 64<<20)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return errors.New("native game compiler returned an empty file")
	}
	if err = writeNew(out, data, 0700); err != nil {
		return err
	}
	fmt.Printf("Built %s. Use --frame for a replay or --glow for spiral lighting. The original racer also supports --check.\n", out)
	return nil
}
