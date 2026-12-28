// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
)

const version = "0.1.12"

//go:embed examples/*.zm AGENTS.md
var resources embed.FS

func resource(name string) string {
	b, e := resources.ReadFile(name)
	if e != nil {
		panic(e)
	}
	return string(b)
}

type request struct {
	Action   string        `json:"action"`
	Source   string        `json:"source"`
	Language string        `json:"language,omitempty"`
	Entry    string        `json:"entry,omitempty"`
	Args     []json.Number `json:"args,omitempty"`
	Vectors  [][]int64     `json:"vectors,omitempty"`
}
type reply struct {
	OK        bool      `json:"ok"`
	Error     string    `json:"error,omitempty"`
	Line      int       `json:"line,omitempty"`
	Output    string    `json:"output"`
	Value     any       `json:"value"`
	Type      string    `json:"type,omitempty"`
	Fuel      int64     `json:"steps,omitempty"`
	Functions []string  `json:"functions,omitempty"`
	Source    string    `json:"source,omitempty"`
	Word      *wordInfo `json:"word,omitempty"`
}

// Preserve the printable z5 value while allowing hosts to use the signal
// and coordinates directly, without parsing Unicode display text.
type wordInfo struct {
	Payload int64     `json:"payload"`
	Raw14   int64     `json:"raw14"`
	Indices [2]int64  `json:"indices"`
	Symbols [2]string `json:"symbols"`
}

func describeWord(n int64) wordInfo {
	p := phases[n]
	return wordInfo{n, codewords[n], p, [2]string{phaseNames[p[0]], phaseNames[p[1]]}}
}

func negative(err error) reply {
	r := reply{Error: err.Error()}
	switch e := err.(type) {
	case trap:
		r.Line = e.line
	case diagnostic:
		r.Line = e.line
	}
	return r
}
func invoke(p *program, name string, args []string, fuel int64) reply {
	return invokeInputs(p, name, args, nil, fuel)
}
func invokeInputs(p *program, name string, args []string, vectors [][]int64, fuel int64) reply {
	i := p.find(name)
	if i < 0 {
		return negative(fmt.Errorf("function %q not found", name))
	}
	f := &p.Funcs[i]
	if f.Result == "vec" {
		return negative(errors.New("return a scalar to the caller"))
	}
	vals := make([]int64, f.Params)
	s, j := 0, 0
	for k, t := range f.Types[:f.Params] {
		if t == "vec" {
			if j >= len(vectors) {
				return negative(errors.New("provide vectors through the JSON bridge"))
			}
			vals[k] = int64(j)
			j++
			continue
		}
		if s >= len(args) {
			return negative(fmt.Errorf("expected %d arguments", f.Params))
		}
		n, err := argValue(args[s], t)
		if err != nil {
			return negative(fmt.Errorf("argument %d: %w", k+1, err))
		}
		vals[k] = n
		s++
	}
	if s != len(args) || j != len(vectors) {
		return negative(fmt.Errorf("expected %d arguments", f.Params))
	}
	m, v, err := executeWithVectors(p, i, vals, vectors, fuel)
	if err != nil {
		return negative(err)
	}
	r := reply{OK: true, Output: m.out.String(), Type: f.Result, Fuel: fuel - m.fuel}
	if f.Result == "i64" {
		r.Value = v
	} else if f.Result == "f64" {
		r.Value = real64(v)
	}
	if f.Result == "z5" {
		n := decodeWord(v)
		if n < 0 {
			return negative(errors.New("invalid z5 result"))
		}
		w := describeWord(n)
		r.Word = &w
		r.Value = fmt.Sprintf("%05b [%s, %s] %014b", n, w.Symbols[0], w.Symbols[1], v)
	}
	return r
}
func process(q request, fuel int64) reply {
	if len(q.Source) > maxSource || len(q.Args) > maxArity {
		return negative(errors.New("input limit exceeded"))
	}
	if q.Language != "" && q.Language != "zm" {
		switch q.Language {
		case "py", "js", "ts", "cpp", "c", "zq":
		default:
			return negative(errors.New("unsupported source language"))
		}
		var e error
		q.Source, e = translate(q.Source, q.Language)
		if e != nil {
			return negative(e)
		}
	}
	return processZM(q, fuel)
}

// Shared execution path. Browser requests only accept ZMath source.
func processZM(q request, fuel int64) reply {
	if len(q.Source) > maxSource || len(q.Args) > maxArity {
		return negative(errors.New("input limit exceeded"))
	}
	p, e := compile(q.Source, "zm")
	if e != nil {
		return negative(e)
	}
	switch q.Action {
	case "translate":
		return reply{OK: true, Source: q.Source}
	case "check":
		r := reply{OK: true}
		for i := range p.Funcs {
			r.Functions = append(r.Functions, p.Funcs[i].Name)
		}
		return r
	case "run", "":
		if q.Entry == "" {
			q.Entry = "main"
		}
		a := make([]string, len(q.Args))
		for i, x := range q.Args {
			a[i] = x.String()
		}
		return invokeInputs(p, q.Entry, a, q.Vectors, fuel)
	}
	return negative(errors.New("unknown action"))
}
