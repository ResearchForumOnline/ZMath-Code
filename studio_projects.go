//go:build !js && !zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
)

type studioExample struct {
	Names []string
	Files map[string]string
}

func studioNames(kind string) []string {
	switch kind {
	case "racer":
		return racerParts
	case "schedule":
		return []string{"team.zm", "policy.zm", "orbit.zm"}
	case "desktop":
		return []string{"main.zm"}
	}
	if nativeStarter(kind) {
		return []string{nativeTemplates[kind].stem + ".zm"}
	}
	if creativeStarter(kind) {
		return []string{creativeStems[kind] + ".zm"}
	}
	return nil
}
func studioKind(kind string) bool { return len(studioNames(kind)) > 0 }

func studioTemplate(kind string) (map[string]string, error) {
	switch kind {
	case "racer":
		return racerProject()
	case "schedule":
		return scheduleProject()
	case "desktop":
		return desktopProject()
	}
	if nativeStarter(kind) {
		return nativeProject(kind)
	}
	return creativeProject(kind)
}

func studioExamples() (map[string]studioExample, error) {
	result := map[string]studioExample{}
	for _, kind := range []string{"racer", "game", "design", "geometry", "schedule", "desktop", "device", "inference", "raster", "views"} {
		files, err := studioTemplate(kind)
		if err != nil {
			return nil, err
		}
		item := studioExample{studioNames(kind), map[string]string{}}
		for _, name := range item.Names {
			if files[name] == "" {
				return nil, fmt.Errorf("missing %s in %s", name, kind)
			}
			item.Files[name] = files[name]
		}
		result[kind] = item
	}
	return result, nil
}

// Keep the original three-way model unchanged for the small WASM playground.
// Desktop Studio has additional, explicit domain intents.
func studioMatch(rank *program, prompt string) string {
	w := wordsOf(prompt)
	// The original scorer intentionally discards digits. Desktop intents
	// include alphanumeric terms such as V14, BF16, Win32 and 3D.
	for _, token := range strings.FieldsFunc(strings.ToLower(prompt), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		w[token] = true
	}
	has := func(keys ...string) bool {
		for _, k := range keys {
			if w[k] {
				return true
			}
		}
		return false
	}
	three := has("3d")
	switch {
	case has("website", "homepage", "portfolio", "webpage", "blog"):
		return "website"
	case has("counter", "calculator", "planner") && has("game", "race"):
		return "app"
	case has("racer", "racing", "race", "aster") || three && has("game"):
		return "racer"
	case has("game", "arcade", "orbit"):
		return "game"
	case has("geometry", "projection", "collision"):
		return "geometry"
	case three && has("design", "model", "editor", "object", "scene", "modelling", "modeling") || has("quarta"):
		return "design"
	case has("scheduler", "scheduling", "schedule"):
		return "schedule"
	case has("pcm", "audio"):
		return "device"
	case has("raster", "rasterizer", "rasteriser"):
		return "raster"
	case has("inference") && has("block", "dense", "v14"):
		return "inference"
	case has("strided", "bfloat16", "bf16"):
		return "views"
	case has("win32", "desktop") && has("drawing", "digit", "panel"):
		return "desktop"
	}
	kind, _ := recommend(rank, prompt)
	return kind
}

func studioFailure(a studioInput, err error) obj {
	n := negative(err)
	// Remove combined-file numbering from an editor diagnostic. A wrapped
	// creative compiler error must still select its original line.
	var compileError diagnostic
	var runtimeFault trap
	if errors.As(err, &compileError) {
		n.Line, n.Error = compileError.line, compileError.why
	} else if errors.As(err, &runtimeFault) {
		n.Line, n.Error = runtimeFault.line, runtimeFault.message
	}
	file := a.Source
	if a.Project == "racer" && n.Line > 0 {
		for i, name := range racerParts {
			file = name
			size := strings.Count(a.Files[name], "\n") + 2
			if n.Line <= size || i == len(racerParts)-1 {
				break
			}
			n.Line -= size
		}
	}
	if n.Line > 0 && file != "" {
		n.Error = fmt.Sprintf("%s:%d · %s", file, n.Line, n.Error)
	}
	return obj{"ok": false, "file": file, "error": n.Error, "line": n.Line}
}

// The only inputs from the editor are a fixed list of ZMath files. HTML, JS,
// headers, compiler arguments and adapter sources always come from this build.
func (w *workspace) handleProject(ctx context.Context, o http.ResponseWriter, a studioInput) error {
	names := studioNames(a.Project)
	if len(names) == 0 || len(a.Files) != len(names) {
		return errors.New("expected all project sources")
	}
	total := 0
	for _, name := range names {
		text, ok := a.Files[name]
		total += len(text)
		if !ok || total > maxSource || strings.ContainsRune(text, 0) {
			return fmt.Errorf("missing, invalid or oversized %s", name)
		}
	}
	if _, ok := a.Files[a.Source]; !ok {
		return errors.New("choose a project file")
	}
	switch a.Action {
	case "sources":
		return sendStudioZip(o, a, a.Files)
	case "run", "check", "download":
	case "build":
		if a.Project != "racer" || w.compiler == "" {
			return errors.New("start Studio with --cc and a trusted absolute compiler path to build")
		}
	default:
		return errors.New("invalid project action")
	}
	// Do not regenerate and copy the entire stock project on each frame.
	files := a.Files
	if a.Project != "racer" || a.Action == "download" {
		template, err := studioTemplate(a.Project)
		if err != nil {
			return err
		}
		for k, v := range a.Files {
			template[k] = v
		}
		template["project.txt"] = a.Project + "\n"
		files = template
	}
	result := obj{"ok": true, "checked": len(names)}
	switch {
	case a.Project == "racer":
		game, err := w.racer.prepare(files)
		if err != nil {
			return err
		}
		if a.Action == "build" {
			select {
			case w.building <- struct{}{}:
				defer func() { <-w.building }()
			default:
				return errors.New("one build is already in progress")
			}
			dir, err := os.MkdirTemp("", "zmath-export-*")
			if err != nil {
				return err
			}
			defer os.RemoveAll(dir)
			name := "Aster"
			if runtime.GOOS == "windows" {
				name += ".exe"
			}
			path := filepath.Join(dir, name)
			if err := compileRacer(ctx, game.header, w.compiler, path); err != nil {
				return err
			}
			data, err := readPath(path, 64<<20)
			if err != nil {
				return err
			}
			o.Header().Set("Content-Type", "application/octet-stream")
			o.Header().Set("Content-Disposition", "attachment; filename="+name)
			_, err = o.Write(data)
			return err
		}
		if a.Action == "run" {
			frame, err := game.preview(ctx, a)
			if err != nil {
				return err
			}
			result["image"] = frame.PNG
			result["flight"] = frame.Flight
		}
	case creativeStarter(a.Project):
		stem := creativeStems[a.Project]
		src, err := compileCreative(stem+".zm", files[stem+".zm"])
		if err != nil {
			return err
		}
		files[stem+".js"] = src
		if a.Action == "run" {
			page, err := bundleSources(func(key string, limit int) (string, error) {
				value, ok := files[key]
				if !ok || len(value) > limit {
					return "", fmt.Errorf("invalid asset %s", key)
				}
				return value, nil
			})
			if err != nil {
				return err
			}
			result["page"] = string(page)
		}
	case a.Project == "schedule":
		for _, name := range names {
			if _, err := compile(files[name], "zm"); err != nil {
				n := negative(err)
				return json.NewEncoder(o).Encode(obj{"ok": false, "file": name, "line": n.Line, "error": name + ": " + err.Error()})
			}
		}
		if a.Action == "run" {
			return json.NewEncoder(o).Encode(process(request{Action: "run", Source: files[a.Source]}, 5000000))
		}
	default:
		cfg := nativeTemplates[a.Project]
		if a.Project == "desktop" {
			cfg = nativeTemplate{"panel", "ink,put_ink,device,draw", nil}
		}
		p, err := compile(files[names[0]], "zm")
		if err != nil {
			return err
		}
		name := cfg.stem + ".h"
		h, err := headerSource(p, name, strings.Split(cfg.ports, ","))
		if err != nil {
			return err
		}
		files[name] = string(h)
		result["output"] = fmt.Sprintf("Generated %s from %s.\n\n%s", name, names[0], files["README.md"])
	}
	if a.Action == "download" {
		return sendStudioZip(o, a, files)
	}
	return json.NewEncoder(o).Encode(result)
}
