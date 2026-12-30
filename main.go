//go:build !js && !zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const help = "ZMath Code " + version + `
Start here
  zmath shell                          Type code one line at a time
  zmath q shell                        Code a quantum circuit one gate at a time
  zmath q                              Try automatic V14 lanes and two simulated qubits
  zmath learn                          Take five tiny lessons in the terminal
  zmath guide                          Print a quick guide for beginners
  zmath help TOPIC                     Try help shell, help ssh or help projects

Start a project
  zmath studio [--no-open]             Open the project editor on this computer
  zmath studio --cc ABSOLUTE_PATH      Allow local Aster builds with a trusted C17 compiler
  zmath lab [FILE.html]                Make an interactive six-symbol diagram
  zmath demo symbols                   Test mirrors and V14 error detection
  zmath demo geometry                  Test directions, reflections and sequence scores
  zmath demo signed                    Compare ZMath and ZChip readings of one V14 word
  zmath demo                           Run the chip example
  zmath new website|app|chip [folder]  Create a project with AI instructions
  zmath new game|design [folder]       Make a playable game or a 3D model editor
  zmath new schedule [folder]          Try V14 scheduling and four-arm light tiles
  zmath new racer [folder]             Make Aster Run, an editable native 3D game
  zmath native-game FOLDER --check     Check a native game and its ZMath ports
  zmath native-game FOLDER -o FILE     Compile with local Zig or C17 [--cc PATH]
  zmath new geometry [folder]          Adapt fixed-point camera and collision math
  zmath play FOLDER [--no-open]        Preview a trusted game or design. Reload to rebuild
  zmath bundle FOLDER -o FILE.html     Build an offline game or design from .zm
  zmath new desktop [folder]           Native Windows UI and offline V14 model
  zmath new device|raster|inference|views [folder]  Native ZMath source, header and tests
  zmath serve [folder] [--no-open]     Edit project sources without changing the folder
  zmath preview FILE [--no-open]       View .zm, .html or a site folder on loopback

Use the language
  zmath lsp                            Start a language server for your editor
  zmath debug FILE [ARG ...]           Step through source and inspect values
  zmath profile FILE [ARG ...]         Count executed VM instructions by line
  zmath pkg                            Add, pin and verify function libraries
  zmath check FILE                     Check source or bytecode
  zmath run FILE [ARG ...]             Run source, translated code or a build
  zmath ssh HOST FILE.zm [ARG ...]     Run on a trusted server via OpenSSH
  zmath call FILE FUNCTION [ARG ...]   Call a numeric function
  zmath funnel --help                 Pack and restore files or V14 models locally
  zmath build FILE [-o OUT] [--seal]   Compile V14 bytecode, optionally encrypted
  zmath native FILE [-o OUT]           Make a standalone executable with Go 1.24+
  zmath fast FILE [-o OUT]             Compile an integer kernel via C17 and -O3
  zmath emit-c FILE [-o OUT.c]         Export standalone C17 for numeric kernels
  zmath emit-host FILE -o MODULE       Embed .py, .mjs, .js, .cjs, .kt, .go or .h modules
  zmath emit-host FILE -o meter.h --bind read,draw   Bind explicit callbacks in C17 or C++11
  zmath emit-host FILE -o audio.h --bind pcm:i16    Map a bounded typed buffer to a function
  zmath emit-host FILE -o image.h --bind pixel:u32:2d  Bind rows with a stride in elements
  zmath emit-cqasm FILE.zq [-o OUT.cq] Export cQASM 3.0 with terminal measurements
  zmath emit-bytes FILE [-o OUT.c]     Export a read-only C17 byte-buffer function
  zmath import FILE [-o OUT]           Import a supported Python, JS, TS, C or C++ subset
  zmath web FILE [-o OUT]              Export a standalone, local HTML page
  zmath word 0..31                     Display a word and its ZBA mirror
  zmath v14                            Inspect, encode, convert or check signed V14 words
  zmath encode FILE OUT.z14            Store arbitrary bytes in packed V14 words
  zmath decode IN.z14 OUT              Verify the V14 stream and recover the bytes
  zmath inspect FILE                   Show actual instruction words and labels
  zmath keys                           Show key locations only

Connect an AI
  zmath studio --key                   Enter a temporary OpenAI key privately
  zmath models                         List OpenAI models and indicative rates
  zmath ask [options] "task"           Draft, check and test code via OpenAI (paid)
  zmath ask --help                     Choose starter, source, model or repair
  zmath ai                             Print working instructions
  zmath spec                           Discover types and built-ins as JSON
  zmath bridge                         One JSON request per line on standard input
  zmath mcp                            Local Model Context Protocol server
  zmath version                        Print version and platform

No cloud account is required. Sealed builds require both original keys.
`

func exportArgs(a []string) (string, bool, error) {
	out := ""
	seal := false
	for len(a) > 0 {
		if a[0] == "-o" && len(a) > 1 && out == "" {
			out = a[1]
			a = a[2:]
		} else if a[0] == "--seal" && !seal {
			seal = true
			a = a[1:]
		} else {
			return "", false, fmt.Errorf("unknown or incomplete option %q", a[0])
		}
	}
	return out, seal, nil
}
func compileFile(cmd string, a []string) error {
	path := a[0]
	var bindings []string
	if cmd == "emit-host" && len(a) >= 3 && a[len(a)-2] == "--bind" {
		bindings = strings.Split(a[len(a)-1], ",")
		a = a[:len(a)-2]
	}
	out, seal, err := exportArgs(a[1:])
	if err != nil {
		return err
	}
	if cmd != "build" && seal {
		return errors.New("only V14 bytecode builds can be sealed")
	}
	if cmd == "emit-cqasm" {
		if dialect(path) != "zq" || (out != "" && !strings.HasSuffix(out, ".cq")) {
			return errors.New("use a .zq circuit and an optional new .cq file")
		}
		data, err := readPath(path, maxSource)
		if err != nil {
			return err
		}
		cq, err := circuitSource(string(data), true)
		if err != nil {
			return err
		}
		if out == "" {
			_, err = fmt.Print(cq)
			return err
		}
		return writeNew(out, []byte(cq), 0644)
	}
	if cmd == "import" {
		s, e := readPath(path, maxSource)
		if e != nil {
			return e
		}
		t, e := translate(string(s), dialect(path))
		if e != nil {
			return e
		}
		if out == "" {
			fmt.Print(t)
			return nil
		}
		return writeNew(out, []byte(t), 0644)
	}
	if strings.HasSuffix(path, ".zms") || strings.HasSuffix(path, ".zmb") {
		return errors.New("build from source")
	}
	p, e := load(path)
	if e != nil {
		return e
	}
	stem := strings.TrimSuffix(path, filepath.Ext(path))
	if cmd == "emit-host" {
		var data []byte
		if bindings != nil {
			if filepath.Ext(out) != ".h" {
				return errors.New("--bind requires a native .h output")
			}
			data, err = headerSource(p, out, bindings)
		} else {
			data, err = hostSource(p, out)
		}
		if err != nil {
			return err
		}
		return writeNew(out, data, 0644)
	}
	if cmd == "emit-bytes" {
		if out == "" {
			out = stem + ".c"
		}
		if !strings.HasSuffix(out, ".c") {
			return fmt.Errorf("use a new .c output")
		}
		src, err := cSource(p, true)
		if err != nil {
			return err
		}
		if err := writeNew(out, src, 0644); err != nil {
			return err
		}
		fmt.Println("Built", out)
		return nil
	}
	if cmd == "fast" || cmd == "emit-c" {
		if out == "" {
			out = stem + ".fast"
			if cmd == "emit-c" {
				out = stem + ".c"
			} else if runtime.GOOS == "windows" {
				out += ".exe"
			}
		}
		if e = cBuild(p, out, cmd == "emit-c"); e != nil {
			return e
		}
		fmt.Println("Built", out)
		return nil
	}
	if cmd == "native" {
		if out == "" {
			out = stem
			if runtime.GOOS == "windows" {
				out += ".exe"
			}
		}
		if e = native(p, out); e != nil {
			return e
		}
		fmt.Println("Native executable", out)
		return nil
	}
	if cmd == "web" {
		if out == "" {
			out = stem + ".html"
		}
		return exportSite(p, out)
	}
	ext := ".zmb"
	if seal {
		ext = ".zms"
	}
	if out == "" {
		out = stem + ext
	}
	if !strings.EqualFold(filepath.Ext(out), ext) {
		return fmt.Errorf("use %s for this build", ext)
	}
	if _, e = os.Lstat(out); !os.IsNotExist(e) {
		return fmt.Errorf("choose an unused output path")
	}
	var k *keys
	if seal {
		pair, e := keyFiles(true)
		if e != nil {
			return e
		}
		k = &pair
	}
	b, e := artifact(p, k)
	if e != nil {
		return e
	}
	if e = writeNew(out, b, 0600); e != nil {
		return e
	}
	fmt.Printf("Built %s (%d bytes)\n", out, len(b))
	if seal {
		fmt.Println("Back up both keys separately. To see their paths use zmath keys. Source files remain unencrypted.")
	}
	return nil
}
func cli(a []string) error {
	if len(a) == 0 {
		return studio("", true)
	}
	cmd := a[0]
	a = a[1:]
	switch cmd {
	case "lab":
		out := "zmath-symbols.html"
		if len(a) > 1 {
			return errors.New("use zmath lab [new-file.html]")
		}
		if len(a) == 1 {
			out = a[0]
		}
		p, e := compile(resource("examples/mirrors.zm"), "zm")
		if e != nil {
			return e
		}
		if e = exportSite(p, out); e != nil {
			return e
		}
		fmt.Println("Open", out, "in your browser to explore the six symbols.")
		return nil
	case "lsp":
		if len(a) != 0 {
			return errors.New("use zmath lsp on standard input and output")
		}
		return languageServer(os.Stdin, os.Stdout)
	case "debug", "profile":
		return debugCLI(cmd, a, os.Stdin, os.Stdout)
	case "pkg":
		return packageCLI(".", a, os.Stdout)
	case "v14":
		return v14CLI(a, os.Stdout)
	case "funnel":
		return funnelCLI(a, os.Stdout)
	case "q":
		if len(a) == 1 && a[0] == "shell" {
			return circuitShell(os.Stdin, os.Stdout)
		}
		if len(a) == 2 && a[0] == "run" && strings.EqualFold(filepath.Ext(a[1]), ".zq") {
			return cli([]string{"run", a[1]})
		}
		if len(a) == 1 && strings.EqualFold(filepath.Ext(a[0]), ".zq") {
			return cli([]string{"run", a[0]})
		}
		return runQ(os.Stdout, a)
	case "shell", "repl", "learn":
		if len(a) > 0 {
			return fmt.Errorf("use zmath %s with no other words, then type help", cmd)
		}
		return runShell(os.Stdin, os.Stdout, cmd == "learn")
	case "guide":
		fmt.Print(quickStart)
		return nil
	case "models":
		showModels()
		return nil
	case "ssh":
		return sshCLI(a)
	case "ask":
		return askCLI(a)
	case "-h", "help", "--help":
		if len(a) > 0 {
			fmt.Print(helpTopic(a[0]))
			return nil
		}
		fmt.Print(help)
		return nil
	case "-v", "version", "--version":
		fmt.Println("ZMath Code", version, runtime.GOOS+"/"+runtime.GOARCH)
		return nil
	case "ai":
		fmt.Println(resource("AGENTS.md"))
		return nil
	case "spec":
		var words [32]wordInfo
		for i := range words {
			words[i] = describeWord(int64(i))
		}
		return json.NewEncoder(os.Stdout).Encode(obj{
			"version": version, "builtins": intrinsic, "signature": "result followed by parameters",
			"native_game": obj{"version": 1, "window": "windows", "headless": true, "glow": true},
			"native_host": obj{"v14le": true, "f32_dot_prefix": true, "f32_paired_energy": true},
			"types":       obj{"i": "i64", "f": "f64", "v": "vec", "w": "z5", "-": "void"},
			"examples":    []string{"website", "app", "chip", "desktop", "device", "raster", "inference", "views", "game", "design", "geometry", "racer", "schedule"}, "instructions": resource("AGENTS.md"),
			"v14": obj{"symbols": phaseNames, "directions": []string{"+X", "-X", "+Y", "-Y", "+Z", "-Z"}, "words": words,
				"signed": obj{"conventions": []string{twos5Tag, offset16Tag}, "min": -16, "max": 15, "package": "std:zchip_signed"}},
		})
	case "bridge", "mcp":
		return bridge(os.Stdin, os.Stdout, cmd == "mcp")
	case "studio":
		return startStudio("", a)
	case "serve":
		path := "."
		if len(a) > 0 && !strings.HasPrefix(a[0], "--") {
			path = a[0]
			a = a[1:]
		}
		return startStudio(path, a)
	case "demo":
		n := "chip"
		if len(a) > 0 {
			n = a[0]
		}
		switch n {
		case "hello", "chip", "website", "bell", "app", "symbols", "geometry", "signed":
		default:
			return errors.New("choose hello, chip, bell, website, app, symbols, geometry or signed")
		}
		return printResult(process(request{Source: resource("examples/" + n + ".zm"), Args: defaults(n)}, DefaultBudget))
	case "keys":
		x, y, e := locations()
		if e == nil {
			fmt.Println(x)
			fmt.Println(y)
		}
		return e
	}
	if len(a) < 1 {
		return fmt.Errorf("%s needs an input. See zmath help", cmd)
	}
	switch cmd {
	case "native-game":
		return buildRacer(a)
	case "play":
		return playCreative(a)
	case "bundle":
		return bundleCreative(a)
	case "new":
		return newProject(a)
	case "preview":
		return preview(a)
	case "word":
		i, e := strconv.Atoi(a[0])
		if e != nil || i < 0 || i > 31 {
			return errors.New("choose a number from 0 to 31")
		}
		m := machine{}
		m.callBuiltin("showword", codewords[i])
		m.callBuiltin("showword", codewords[i^31])
		fmt.Print(m.out.String())
		return nil
	case "encode", "decode":
		return streamFile(cmd, a)
	case "inspect":
		p, e := load(a[0])
		if e != nil {
			return e
		}
		for _, f := range p.Funcs {
			fmt.Println(f.Name, "->", f.Result)
			for i, op := range f.Code {
				fmt.Printf("  %04d  %-9s", i, op.Op)
				for _, w := range []uint16{op.Word, op.Ext} {
					if w != 0 {
						n := decodeWord(int64(w))
						pair := phases[n]
						fmt.Printf("  %014b  %05b  (%s, %s)", w, n, phaseNames[pair[0]], phaseNames[pair[1]])
					}
				}
				fmt.Println()
			}
		}
		return nil
	case "run", "check", "call":
		p, e := load(a[0])
		if e != nil {
			return e
		}
		if cmd == "check" {
			fmt.Println("OK", len(p.Funcs), "function(s)")
			return nil
		}
		entry := "main"
		a = a[1:]
		if cmd == "call" {
			if len(a) < 1 {
				return errors.New("supply a function name")
			}
			entry = a[0]
			a = a[1:]
		}
		return printResult(invoke(p, entry, a, DefaultBudget))
	case "build", "native", "web", "import", "fast", "emit-c", "emit-host", "emit-bytes", "emit-cqasm":
		return compileFile(cmd, a)
	}
	return fmt.Errorf("unknown command %q. Try zmath help", cmd)
}
func entryPoint() {
	if e := cli(os.Args[1:]); e != nil {
		reportError(e)
	}
}
