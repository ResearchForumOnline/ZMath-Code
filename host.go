//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

//go:embed runtime/host/*.tmpl
var hostFiles embed.FS

var hostName = regexp.MustCompile("^[a-zA-Z_][a-zA-Z_0-9]*$")
var kotlinName = regexp.MustCompile("^[A-Z][a-zA-Z_0-9]*$")

// Host modules are self-contained. Only validated names, opcodes, register
// indices and decimal constants enter the template. Never splice source text,
// string literals, comments or absolute paths into another language.
func hostSource(p *program, out string) ([]byte, error) {
	ext := filepath.Ext(out)
	switch ext {
	case ".py", ".mjs", ".kt":
	default:
		return nil, fmt.Errorf("emit-host requires -o MODULE.py, MODULE.mjs or Module.kt")
	}
	name := strings.TrimSuffix(filepath.Base(out), ext)
	if ext == ".kt" && !kotlinName.MatchString(name) {
		return nil, fmt.Errorf("use a Kotlin object name such as ZMathKernel.kt")
	}
	var data strings.Builder
	for _, f := range p.Funcs {
		if !hostName.MatchString(f.Name) {
			return nil, fmt.Errorf("emit-host requires simple ASCII function names")
		}
		if f.Result != "i64" && f.Result != "void" {
			return nil, fmt.Errorf("emit-host: %s returns %s, expected i64 or void", f.Name, f.Result)
		}
		for _, t := range f.Types {
			if t != "i64" {
				return nil, fmt.Errorf("emit-host: %s uses %s, only i64 is supported", f.Name, t)
			}
		}
		fmt.Fprintf(&data, "fn %s %d %d\n", f.Name, f.Params, len(f.Types))
		for _, i := range f.Code {
			op, a, b := i.Op, i.A, i.B
			switch op {
			case "const", "move", "neg", "inv", "not", "bool", "step", "jmp", "jnz", "jz", "call", "ret", "within", "advance",
				"+", "-", "*", "/", "//", "%", "pymod", "<<", ">>", "|", "^", "&", "==", "!=", "<", ">", "<=", ">=":
			case "builtin":
				switch i.S {
				case "min", "max", "assert", "v14", "unv14", "valid14", "recover14", "pack5", "signed5", "popcount", "ctz", "parity64", "pymod":
					op = i.S
					a = i.Args[0]
					if len(i.Args) > 1 {
						b = i.Args[1]
					}
				default:
					return nil, fmt.Errorf("emit-host: %s line %d uses unsupported builtin %s", f.Name, i.Line, i.S)
				}
			default:
				return nil, fmt.Errorf("emit-host: %s line %d uses unsupported %s, use a pure integer function", f.Name, i.Line, op)
			}
			fmt.Fprintf(&data, "%s %d %d %d %d %d", op, i.D, a, b, i.Imm, i.Line)
			if op == "call" || op == "within" {
				for _, v := range i.Args {
					fmt.Fprintf(&data, " %d", v)
				}
			}
			data.WriteByte('\n')
		}
	}
	if data.Len() == 0 || data.Len() > 1024*1024 {
		return nil, fmt.Errorf("emit-host expects 1 byte to 1 MiB of integer instructions")
	}
	code := strings.TrimSuffix(data.String(), "\n")
	parts := make([]string, len(codewords))
	for j, n := range codewords {
		parts[j] = strconv.FormatInt(n, 10)
	}
	words := strings.Join(parts, ",")
	sum := fmt.Sprintf("%x", sha256.Sum256([]byte(words+"\n"+code)))
	if ext == ".kt" {
		// Split string constants below the JVM class-file modified UTF-8 limit.
		fragments := []string{}
		for len(code) > 48000 {
			fragments = append(fragments, code[:48000])
			code = code[48000:]
		}
		fragments = append(fragments, code)
		code = strings.Join(fragments, "\"\"\", \"\"\"")
	}
	tmpl, err := hostFiles.ReadFile("runtime/host/module" + ext + ".tmpl")
	if err != nil {
		return nil, err
	}
	replace := strings.NewReplacer("@WORDS@", words, "@CODE@", code, "@VERSION@", version, "@HASH@", sum, "@OBJECT@", name)
	return []byte(replace.Replace(string(tmpl))), nil
}
