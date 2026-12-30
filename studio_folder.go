//go:build !js && !zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// Early desktop and creative exports did not include a project.txt marker.
// Require a complete, unambiguous signature. Never scan arbitrary paths or
// load companion scripts, adapters or headers from the user's folder.
func studioFolderKind(dir *os.Root, projects map[string]studioExample) (string, error) {
	marker, err := creativeRead(dir, "project.txt", 32)
	if err == nil {
		kind := strings.TrimSpace(marker)
		if starter(kind) || studioKind(kind) {
			return kind, nil
		}
		return "", errors.New("invalid project.txt")
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	kind := ""
	for candidate, example := range projects {
		names := example.Names
		switch {
		case candidate == "desktop":
			names = []string{"main.zm", "window.c", "weights.h"}
		case nativeStarter(candidate):
			names = []string{names[0], nativeTemplates[candidate].stem + ".h"}
		case creativeStarter(candidate):
			names = []string{names[0], "play.json"}
		}
		complete := true
		for _, name := range names {
			if st, err := dir.Lstat(name); err != nil || !st.Mode().IsRegular() {
				complete = false
				break
			}
		}
		if !complete {
			continue
		}
		if kind != "" {
			return "", errors.New("ambiguous Studio folder. Set project.txt to the desired starter name")
		}
		kind = candidate
	}
	if kind == "" {
		return "", errors.New("no complete Studio project detected. Open the project folder or set project.txt to its starter name")
	}
	return kind, nil
}

func loadStudioFolder(path string, projects map[string]studioExample, samples map[string]string) (string, error) {
	dir, err := os.OpenRoot(path)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	kind, err := studioFolderKind(dir, projects)
	if err != nil {
		return "", err
	}
	if project, ok := projects[kind]; ok {
		remaining := maxSource
		for _, name := range project.Names {
			text, err := creativeRead(dir, name, remaining)
			if err != nil {
				return "", err
			}
			remaining -= len(text)
			project.Files[name] = text
		}
	} else {
		text, err := creativeRead(dir, "main.zm", maxSource)
		if err != nil {
			return "", err
		}
		samples[kind] = text
	}
	return kind, nil
}

// On a customised project, a source-only ZIP allows users to retain their own
// companion files. Input names and sizes have been checked by the caller.
func sendStudioZip(o http.ResponseWriter, a studioInput, files map[string]string) error {
	data, err := projectZip(files, a.Project)
	if err != nil {
		return err
	}
	name := "my-" + a.Project
	if a.Action == "sources" {
		name += "-sources"
	}
	o.Header().Set("Content-Type", "application/zip")
	o.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.zip", name))
	_, err = o.Write(data)
	return err
}
