//go:build !js && zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"fmt"
	"os"
	"runtime"
)

// The offline executable accepts only local programs. It shares the loader,
// package verification, VM limits and output handling with zmath run.
func main() {
	args := os.Args[1:]
	if len(args) == 1 && args[0] == "--version" {
		fmt.Println("ZMath Runner", version, runtime.GOOS+"/"+runtime.GOARCH)
		return
	}
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Println("Usage: zmath-run FILE [arguments]\nRuns a local program with the ZMath VM. Use zmath for Studio and compiler tools.")
		return
	}
	p, err := load(args[0])
	if err == nil {
		err = printResult(invoke(p, "main", args[1:], DefaultBudget))
	}
	if err != nil {
		reportError(err)
	}
}

// Imports read verified files already in the project. Online installation
// belongs to the full package manager, never the runner.
func fetchPackageFile(string) ([]byte, error) {
	return nil, fmt.Errorf("use zmath pkg to install packages")
}
