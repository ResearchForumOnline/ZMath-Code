// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
	"unicode"
)

var starters = []string{"website", "app", "chip"}

func starter(name string) bool {
	for _, s := range starters {
		if s == name {
			return true
		}
	}
	return false
}
func defaults(name string) []json.Number {
	if name == "app" {
		return []json.Number{"36", "2"}
	}
	return nil
}
func project(name, src string) (map[string]string, error) {
	if !starter(name) {
		return nil, errors.New("choose website, app or chip")
	}
	p, err := compile(src, "zm")
	if err != nil {
		return nil, err
	}
	data := map[string]string{"main.zm": src, "AGENTS.md": resource("AGENTS.md"), "project.txt": name + "\n",
		"README.md":        "# My ZMath Code " + name + "\n\nOpen this folder in your AI editor. Read AGENTS.md.\n\nRun zmath serve . to start the local editor and preview.\nRun zmath check main.zm to validate changes.\nThe Studio preview keeps edits in memory. Export a ZIP to save them.\n",
		"Open Windows.cmd": "@echo off\r\ncd /d \"%~dp0\"\r\nzmath serve .\r\nif errorlevel 1 pause\r\n",
		"Open.command":     "#!/bin/sh\ncd \"$(dirname \"$0\")\" || exit 1\nexec zmath serve .\n"}
	if name == "website" {
		r := invoke(p, "main", nil, 5000000)
		if !r.OK {
			return nil, errors.New(r.Error)
		}
		data["index.html"] = r.Output
	}
	return data, nil
}

type studioInput struct {
	Model    string
	Repair   bool
	Action   string
	Project  string
	Source   string
	Prompt   string
	Args     []json.Number
	Files    map[string]string
	Top      bool
	Tick     int
	Seed     int
	Controls []uint16
}

var corpus = []string{
	"build a portfolio website personal site webpage landing page blog photo gallery web shop store bakery menu restaurant artist business startup homepage services products showcase band photography html page cv online website brand event contact resume designs travel wedding about news profile advertise company",
	"make an interactive application desktop app tool calculator estimate paint planner budget expense tracker expenses convert price mortgage interest input chart count timer utility form calculate dashboard shopping list todo costs quantity litres habit inventory task notes game quiz invoice money score salary tax converter",
	"simulate a quantum circuit simulator chip gate qubits qubit bell zba binary algebra ai neural classifier network inference machine learning vector lanes multiply matrix perceptron parity experiment xor logic train model physics entanglement hardware cpu quantum math lab",
}

func wordsOf(s string) map[string]bool {
	set := map[string]bool{}
	for _, v := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if len(v) > 3 && strings.HasSuffix(v, "s") {
			v = strings.TrimSuffix(v, "s")
		}
		if len(v) > 2 || v == "ai" {
			set[v] = true
		}
	}
	return set
}

// The built-in starter vocabularies are fixed. Build a read-only
// index once on first use and share it between independent requests.
var starterVocabulary = sync.OnceValue(func() [3]map[string]bool {
	var v [3]map[string]bool
	for i, row := range corpus {
		v[i] = wordsOf(row)
	}
	return v
})

func recommend(p *program, text string) (string, []int64) {
	vocab := starterVocabulary()
	hits := [3]int64{}
	only := [3]int64{}
	for word := range wordsOf(text) {
		total := 0
		for _, set := range vocab {
			if set[word] {
				total++
			}
		}
		for i, set := range vocab {
			if set[word] {
				hits[i]++
				if total == 1 {
					only[i]++
				}
			}
		}
	}
	best := -1
	score := int64(0)
	var scores []int64
	for i := range hits {
		conflict := max(hits[(i+1)%3], hits[(i+2)%3])
		_, v, e := execute(p, p.find("rank"), []int64{min(12, hits[i]), min(12, only[i]), min(12, conflict)}, 10000)
		if e != nil {
			return "", nil
		}
		scores = append(scores, v)
		if v > score {
			best = i
			score = v
		} else if v == score {
			best = -1
		}
	}
	if best < 0 {
		return "", scores
	}
	return starters[best], scores
}

func projectZip(files map[string]string, kind string) ([]byte, error) {
	var buf bytes.Buffer
	zipw := zip.NewWriter(&buf)
	// Repeated saves of the same source must produce byte-identical archives.
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		src := files[name]
		f := &zip.FileHeader{Name: "my-" + kind + "/" + name, Method: zip.Deflate}
		if strings.HasSuffix(name, ".command") {
			f.SetMode(0755)
		} else {
			f.SetMode(0644)
		}
		out, e := zipw.CreateHeader(f)
		if e != nil {
			return nil, e
		}
		if _, e = out.Write([]byte(src)); e != nil {
			return nil, e
		}
	}
	if e := zipw.Close(); e != nil {
		return nil, e
	}
	return buf.Bytes(), nil
}
