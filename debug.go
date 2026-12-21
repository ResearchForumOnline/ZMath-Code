//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

const debugGuide = `ZMath source debugger | zmath debug main.zm [arguments]

  step       Stop at the next line, including inside a called function
  next       Run to the next line in this function or its caller
  out        Run until the current function returns
  break 6    Pause when line 6 is reached
  clear 6    Remove a breakpoint, or use clear to remove all
  continue   Run to a breakpoint or the end
  locals     Show parameters and live variables
  print x    Inspect a variable, including a preview of a vector
  stack      Show who called the current function
  list       Show nearby source
  quit       Stop without running any more code

Use zmath profile main.zm [arguments] to count instructions by source line.
`

type debugFrame struct {
	fn       *function
	pc, line int
}
type session struct {
	in                 *bufio.Scanner
	out                io.Writer
	lines              []string
	symbols            debugSymbols
	frames             []debugFrame
	breaks, executable map[int]bool
	depth, printed     int
	quit               bool
}

func valueText(m *machine, ty string, x int64) string {
	switch ty {
	case "z5":
		v := decodeWord(x)
		return fmt.Sprintf("%05b [%s, %s] %014b", v, phaseNames[phases[v][0]], phaseNames[phases[v][1]], x)
	case "f64":
		return strconv.FormatFloat(real64(x), 'g', -1, 64)
	case "vec":
		a := m.vector(x)
		if len(a) > 10 {
			return fmt.Sprintf("%v ... (%d items)", a[:10], len(a))
		}
		return fmt.Sprint(a)
	}
	return strconv.FormatInt(x, 10)
}
func (d *session) flush(m *machine) {
	if n := m.out.Len(); n > d.printed {
		fmt.Fprint(d.out, m.out.String()[d.printed:])
		d.printed = n
	}
}
func (d *session) variables(m *machine, f *function, pc int, reg []int64, only string) {
	live := map[string]int{}
	for _, b := range d.symbols[f] {
		if pc >= b.from && pc < b.until && (only == "" || b.name == only) {
			live[b.name] = b.reg
		}
	}
	var names []string
	for name := range live {
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) == 0 {
		fmt.Fprintln(d.out, "No matching live variables.")
	}
	for _, name := range names {
		r := live[name]
		fmt.Fprintf(d.out, "%s (%s) = %s\n", name, f.Types[r], valueText(m, f.Types[r], reg[r]))
	}
}
func (d *session) watch(m *machine, f *function, pc int, reg []int64) {
	depth, line := m.depth, m.line
	current := debugFrame{f, pc, line}
	if len(d.frames) < depth {
		d.frames = append(d.frames, current)
	} else {
		old := d.frames[depth-1]
		d.frames = d.frames[:depth]
		d.frames[depth-1] = current
		if old.fn == f && old.line == line && pc > old.pc {
			return
		}
	}
	if !d.breaks[line] && depth > d.depth {
		return
	}
	d.flush(m)
	text := ""
	if line > 0 && line <= len(d.lines) {
		text = d.lines[line-1]
	}
	fmt.Fprintf(d.out, "%s | line %d | %s\n", f.Name, line, strings.TrimSpace(text))
	for {
		fmt.Fprint(d.out, "debug> ")
		if !d.in.Scan() {
			d.quit = true
			m.stop("debug input closed")
		}
		a := strings.Fields(d.in.Text())
		if len(a) == 0 {
			a = []string{"next"}
		}
		switch a[0] {
		case "quit", "q":
			d.quit = true
			m.stop("stopped by user")
		case "next", "n":
			d.depth = depth
			return
		case "step", "s":
			d.depth = 257
			return
		case "out", "finish":
			d.depth = depth - 1
			return
		case "continue", "c":
			d.depth = 0
			return
		case "help", "?":
			fmt.Fprint(d.out, debugGuide)
		case "stack", "bt":
			for i := depth - 1; i >= 0; i-- {
				v := d.frames[i]
				fmt.Fprintf(d.out, "#%d %s line %d\n", depth-1-i, v.fn.Name, v.line)
			}
		case "locals", "l":
			d.variables(m, f, pc, reg, "")
		case "print", "p":
			if len(a) != 2 {
				fmt.Fprintln(d.out, "Use print NAME")
			} else {
				d.variables(m, f, pc, reg, a[1])
			}
		case "list":
			for k := max(1, line-3); k <= min(len(d.lines), line+3); k++ {
				fmt.Fprintf(d.out, "%4d  %s\n", k, d.lines[k-1])
			}
		case "break", "b", "clear":
			if a[0] == "clear" && len(a) == 1 {
				clear(d.breaks)
				fmt.Fprintln(d.out, "Cleared all breakpoints.")
				continue
			}
			n := 0
			if len(a) == 2 {
				n, _ = strconv.Atoi(a[1])
			}
			if !d.executable[n] {
				fmt.Fprintln(d.out, "Choose an executable line number.")
				continue
			}
			if a[0] == "clear" {
				delete(d.breaks, n)
				fmt.Fprintln(d.out, "Cleared line", n)
			} else {
				d.breaks[n] = true
				fmt.Fprintln(d.out, "Breakpoint at line", n)
			}
		default:
			fmt.Fprintln(d.out, "Type help to see commands.")
		}
	}
}

func observed(m *machine, p *program, index int, args []int64, o vmObserver) (v int64, err error) {
	defer runtimeError(&err)
	v = interpretObserved(m, p, index, args, o)
	return
}
func debugCLI(cmd string, a []string, input io.Reader, w io.Writer) error {
	if len(a) == 0 || a[0] == "--help" {
		fmt.Fprint(w, debugGuide)
		return nil
	}
	if !strings.HasSuffix(strings.ToLower(a[0]), ".zm") {
		return errors.New("choose a .zm source file")
	}
	src, e := source(a[0])
	if e != nil {
		return e
	}
	tree, e := parse(src, "zm")
	if e != nil {
		return e
	}
	symbols := debugSymbols{}
	p, e := lowerWithSymbols(tree, "zm", symbols)
	if e != nil {
		return e
	}
	ix := p.find("main")
	if ix < 0 {
		return errors.New("missing main")
	}
	f := &p.Funcs[ix]
	args, e := arguments(a[1:], f.Types[:f.Params])
	if e != nil {
		return e
	}
	if f.Result == "vec" {
		return errors.New("return a scalar from main")
	}
	m := &machine{fuel: DefaultBudget}
	s := &session{in: bufio.NewScanner(input), out: w, lines: strings.Split(src, "\n"), symbols: symbols, depth: 257, breaks: map[int]bool{}, executable: map[int]bool{}}
	for _, g := range p.Funcs {
		for _, op := range g.Code {
			s.executable[op.Line] = true
		}
	}
	type place struct {
		name string
		line int
	}
	counts := map[place]int{}
	hook := s.watch
	if cmd == "profile" {
		hook = func(m *machine, g *function, pc int, r []int64) { counts[place{g.Name, m.line}]++ }
	} else {
		fmt.Fprintln(w, "Paused before execution. Type help or press Enter for next.")
	}
	v, e := observed(m, p, ix, args, hook)
	if s.quit {
		return s.in.Err()
	}
	s.flush(m)
	if e != nil {
		return e
	}
	if f.Result != "void" {
		fmt.Fprintln(w, "Result", valueText(m, f.Result, v))
	}
	if cmd == "profile" {
		var keys []place
		for k := range counts {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			x, y := keys[i], keys[j]
			if counts[x] != counts[y] {
				return counts[x] > counts[y]
			}
			if x.line != y.line {
				return x.line < y.line
			}
			return x.name < y.name
		})
		if m.auto.byteTerms != 0 {
			fmt.Fprintf(w, "Automatic byte reductions | %d terms\n", m.auto.byteTerms)
		}
		if m.auto.cycles != 0 {
			fmt.Fprintf(w, "Automatic four-lane simulation | %d V14 products | %d integer products | %d modeled cycles\n", m.auto.words, m.auto.integers, m.auto.cycles)
		}
		if m.gates != 0 || m.macs != 0 {
			fmt.Fprintf(w, "Explicit simulation | %d MACs | %d quantum gates\n", m.macs, m.gates)
		}
		fmt.Fprintln(w, "VM instructions | function | source line")
		for _, k := range keys {
			fmt.Fprintln(w, counts[k], k.name, k.line)
		}
	}
	return nil
}
