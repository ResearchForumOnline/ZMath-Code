// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"math"
	"strconv"
	"strings"
)

const maxRegs = 4096
const maxInstructions = 120000

type instruction struct {
	Op        string
	Word, Ext uint16
	D, A, B   int
	Imm       int64
	S         string
	Args      []int
	Line      int
}
type function struct {
	Name, Result string
	Params       int
	Types        []string
	Code         []instruction
}
type program struct{ Funcs []function }

func (p *program) find(name string) int {
	for i := range p.Funcs {
		if p.Funcs[i].Name == name {
			return i
		}
	}
	return -1
}

type loopState struct{ breaks, next []int }

// Source-only scope data. It is never serialized into executable artifacts.
type localBinding struct {
	name             string
	reg, from, until int
}
type debugSymbols map[*function][]localBinding
type builder struct {
	symbols debugSymbols
	marks   []map[int]int
	p       *program
	f       *function
	scopes  []map[string]int
	loops   []*loopState
	line    int
	dialect string
}

func compile(src, lang string) (p *program, err error) {
	tree, err := parse(src, lang)
	if err != nil {
		return nil, err
	}
	return lower(tree, lang)
}
func lower(tree *tree, lang string) (*program, error) { return lowerWithSymbols(tree, lang, nil) }
func lowerWithSymbols(tree *tree, lang string, symbols debugSymbols) (p *program, err error) {
	defer catch(&err)
	p = &program{}
	if len(tree.fns) > maxFns {
		fail(0, "too many functions")
	}
	for _, f := range tree.fns {
		if p.find(f.s) >= 0 || intrinsic[f.s] != "" || reserved[f.s] {
			fail(f.line, "duplicate or reserved function %q", f.s)
		}
		fn := function{Name: f.s, Result: f.result, Params: len(f.args)}
		for _, a := range f.args {
			if a.typ == "void" {
				fail(f.line, "parameter cannot be void")
			}
			fn.Types = append(fn.Types, a.typ)
		}
		p.Funcs = append(p.Funcs, fn)
	}
	total := 0
	for i, f := range tree.fns {
		b := &builder{symbols: symbols, p: p, f: &p.Funcs[i], line: f.line, dialect: lang}
		b.open()
		for j, a := range f.args {
			b.define(a.name, j)
		}
		term := b.block(f.body, false)
		if !term {
			if f.result != "void" {
				fail(f.line, "%s must return %s on all paths", f.s, f.result)
			}
			b.emit(instruction{Op: "ret", A: -1})
		}
		b.close()
		total += len(b.f.Code)
		if total > maxInstructions {
			fail(f.line, "program too large")
		}
	}
	verify(p)
	return
}

var reserved = map[string]bool{"let": true, "var": true, "fn": true, "def": true, "return": true, "if": true, "else": true, "elif": true, "while": true, "for": true, "print": true, "println": true, "true": true, "false": true, "True": true, "False": true, "pi": true, "continue": true, "break": true, "and": true, "or": true, "not": true, "pass": true, "function": true}

func (b *builder) open() {
	b.scopes = append(b.scopes, map[string]int{})
	if b.symbols != nil {
		b.marks = append(b.marks, map[int]int{})
	}
}
func (b *builder) close() {
	j := len(b.scopes) - 1
	if b.symbols != nil {
		for _, n := range b.marks[j] {
			b.symbols[b.f][n].until = b.pc()
		}
		b.marks = b.marks[:j]
	}
	b.scopes = b.scopes[:j]
}
func (b *builder) lookup(n string) int {
	for j := len(b.scopes) - 1; j >= 0; j-- {
		if r, ok := b.scopes[j][n]; ok {
			return r
		}
	}
	return -1
}
func (b *builder) define(n string, r int) {
	scope := b.scopes[len(b.scopes)-1]
	if _, exists := scope[n]; exists || reserved[n] {
		fail(b.line, "duplicate or reserved variable %s", n)
	}
	scope[n] = r
	if b.symbols != nil {
		b.marks[len(b.marks)-1][r] = len(b.symbols[b.f])
		b.symbols[b.f] = append(b.symbols[b.f], localBinding{n, r, b.pc(), 0})
	}
}
func (b *builder) reg(ty string) int {
	if ty == "void" {
		return -1
	}
	if len(b.f.Types) >= maxRegs {
		fail(b.line, "too many values in one function")
	}
	b.f.Types = append(b.f.Types, ty)
	return len(b.f.Types) - 1
}
func (b *builder) ty(r int) string {
	if r < 0 {
		return "void"
	}
	return b.f.Types[r]
}
func (b *builder) want(r int, ty string) int {
	if b.ty(r) != ty {
		fail(b.line, "expected %s, got %s", ty, b.ty(r))
	}
	return r
}
func (b *builder) emit(i instruction) int {
	i.Line = b.line
	i.Word, i.Ext = wordsFor(i.Op)
	b.f.Code = append(b.f.Code, i)
	return len(b.f.Code) - 1
}
func (b *builder) pc() int     { return len(b.f.Code) }
func (b *builder) patch(n int) { b.f.Code[n].D = b.pc() }
func (b *builder) op(op string, t string, a, c int) int {
	d := b.reg(t)
	b.emit(instruction{Op: op, D: d, A: a, B: c})
	return d
}
func (b *builder) constant(n int64, t string) int {
	r := b.reg(t)
	b.emit(instruction{Op: "const", D: r, Imm: n})
	return r
}
func (b *builder) cast(r int, t string) int {
	if b.ty(r) == "i64" && t == "f64" {
		return b.op("itof", t, r, 0)
	}
	return b.want(r, t)
}
func (b *builder) value(e *expr) int {
	r := b.expression(e)
	if r < 0 {
		fail(e.line, "void expression has no value")
	}
	return r
}
func charType(c byte) string {
	switch c {
	case 'w':
		return "z5"
	case 'i':
		return "i64"
	case 'v':
		return "vec"
	case 'f':
		return "f64"
	case '-':
		return "void"
	}
	return "?"
}
func (b *builder) expression(e *expr) int {
	switch e.op {
	case "num":
		s := e.s
		if strings.ContainsAny(s, ".Ee") && !strings.HasPrefix(s, "0x") {
			f, err := strconv.ParseFloat(s, 64)
			if err != nil || math.IsInf(f, 0) {
				fail(e.line, "bad finite float %s", s)
			}
			return b.constant(asBits(f), "f64")
		}
		if len(s) > 1 && s[0] == '0' && s[1] != 'x' && s[1] != 'b' {
			fail(e.line, "decimal integers may not have a leading zero")
		}
		v, err := strconv.ParseInt(s, 0, 64)
		if err != nil {
			fail(e.line, "bad i64 literal %s", s)
		}
		return b.constant(v, "i64")
	case "name":
		if e.s == "pi" {
			return b.constant(asBits(math.Pi), "f64")
		}
		r := b.lookup(e.s)
		if r < 0 {
			fail(e.line, "unknown name %q", e.s)
		}
		return r
	case "str":
		fail(e.line, "strings are print literals only")
	case "unary":
		if e.s == "-" && e.args[0].op == "num" && e.args[0].s == "9223372036854775808" {
			return b.constant(math.MinInt64, "i64")
		}
		a := b.value(e.args[0])
		if b.ty(a) == "vec" {
			fail(e.line, "expected a number")
		}
		if b.ty(a) == "z5" {
			if e.s == "~" {
				return b.op("zmirror", "z5", a, 0)
			}
			fail(e.line, "z5 unary operator must be ~")
		}
		switch e.s {
		case "+":
			return a
		case "-":
			return b.op("neg", b.ty(a), a, 0)
		case "~":
			return b.op("inv", "i64", b.want(a, "i64"), 0)
		case "!", "not":
			return b.op("not", "i64", b.want(a, "i64"), 0)
		}
	case "index":
		a := b.want(b.value(e.args[0]), "vec")
		c := b.want(b.value(e.args[1]), "i64")
		return b.op("load", "i64", a, c)
	case "binary":
		a := b.value(e.args[0])
		op := e.s
		if op == "and" || op == "&&" || op == "or" || op == "||" {
			both := op == "and" || op == "&&"
			b.want(a, "i64")
			r := b.constant(truth(!both), "i64")
			jump := "jnz"
			if both {
				jump = "jz"
			}
			pc := b.emit(instruction{Op: jump, A: a})
			c := b.want(b.value(e.args[1]), "i64")
			b.emit(instruction{Op: "bool", D: r, A: c})
			b.patch(pc)
			return r
		}
		c := b.value(e.args[1])
		if b.ty(a) == "z5" || b.ty(c) == "z5" {
			b.want(a, "z5")
			b.want(c, "z5")
			switch op {
			case "+", "-", "*", "&", "|", "^":
				return b.op("z"+op, "z5", a, c)
			case "==", "!=":
				return b.op("z"+op, "i64", a, c)
			}
			fail(e.line, "unsupported operator %s on z5 values", op)
		}
		if b.ty(a) == "vec" || b.ty(c) == "vec" {
			fail(e.line, "numeric operands required")
		}
		ty := "i64"
		if b.ty(a) == "f64" || b.ty(c) == "f64" || (b.dialect == "py" || b.dialect == "js" || b.dialect == "ts") && op == "/" {
			if !numericOp(op) {
				fail(e.line, "operator %s requires integers", op)
			}
			a = b.cast(a, "f64")
			c = b.cast(c, "f64")
			ty = "f64"
		}
		if op == "%" && b.dialect == "py" {
			op = "pymod"
		}
		if comparison(op) {
			ty = "i64"
		}
		return b.op(op, ty, a, c)
	case "call":
		name := e.s
		if (name == "pair" || name == "phasedot") && len(e.args) == 2 {
			for i, part := range e.args {
				if part.op != "str" {
					continue
				}
				phase := part.literal
				index := phaseIndex(phase)
				if index < 0 {
					fail(part.line, "unknown ZBA symbol %q", phase)
				}
				e.args[i] = node(token{s: strconv.Itoa(index), line: part.line}, "num")
			}
		}
		if name == "float" {
			name = "f64"
		}
		if name == "int" {
			name = "i64"
		}
		if (name == "f64" || name == "i64") && len(e.args) == 1 {
			a := b.value(e.args[0])
			if b.ty(a) == name {
				return a
			}
			if name == "f64" {
				return b.cast(a, "f64")
			}
			return b.op("ftoi", "i64", b.want(a, "f64"), 0)
		}
		idx := b.p.find(name)
		sig := intrinsic[name]
		var result string
		var types []string
		if idx >= 0 {
			f := &b.p.Funcs[idx]
			types = f.Types[:f.Params]
			result = f.Result
		} else if sig != "" {
			result = charType(sig[0])
			for i := 1; i < len(sig); i++ {
				types = append(types, charType(sig[i]))
			}
		} else {
			fail(e.line, "unknown function %q", e.s)
		}
		if len(types) != len(e.args) {
			fail(e.line, "%s takes %d arguments, got %d", name, len(types), len(e.args))
		}
		args := make([]int, len(types))
		for j, t := range types {
			args[j] = b.cast(b.value(e.args[j]), t)
		}
		d := b.reg(result)
		if idx < 0 {
			b.emit(instruction{Op: "builtin", D: d, S: name, Args: args})
		} else {
			b.emit(instruction{Op: "call", D: d, A: idx, Args: args})
		}
		return d
	}
	fail(e.line, "invalid expression")
	return -1
}
func numericOp(op string) bool {
	return op == "+" || op == "-" || op == "*" || op == "/" || comparison(op)
}
func comparison(op string) bool {
	switch op {
	case "<", "<=", ">", ">=", "==", "!=":
		return true
	}
	return false
}
func (b *builder) block(stmts []*stmt, scope bool) bool {
	if scope {
		b.open()
		defer b.close()
	}
	done := false
	for _, s := range stmts {
		if done {
			fail(s.line, "unreachable statement")
		}
		done = b.statement(s)
	}
	return done
}
func (b *builder) statement(s *stmt) bool {
	b.line = s.line
	switch s.op {
	case "let":
		r := b.value(s.args[0])
		t := s.typ
		if t == "" {
			t = b.ty(r)
		}
		a := b.cast(r, t)
		d := b.op("move", t, a, 0)
		b.define(s.name, d)
	case "set":
		lhs, rhs := s.args[0], s.args[1]
		if lhs.op == "index" {
			v := b.want(b.value(lhs.args[0]), "vec")
			i := b.want(b.value(lhs.args[1]), "i64")
			old := -1
			if s.name != "" {
				// Read the cell before the RHS can write to the same vector.
				old = b.op("load", "i64", v, i)
			}
			a := b.want(b.value(rhs), "i64")
			if old >= 0 {
				a = b.op(s.name, "i64", old, a)
			}
			b.emit(instruction{Op: "store", D: v, A: i, B: a})
			break
		}
		d := b.lookup(lhs.s)
		a := b.value(rhs)
		if d < 0 {
			if b.dialect == "cpp" || b.dialect == "c" || b.dialect == "js" {
				fail(lhs.line, "undeclared variable %s", lhs.s)
			}
			d = b.reg(b.ty(a))
			b.define(lhs.s, d)
		}
		a = b.cast(a, b.ty(d))
		b.emit(instruction{Op: "move", D: d, A: a})
	case "eval":
		b.expression(s.args[0])
	case "print", "emit":
		for i, a := range s.args {
			if i > 0 && s.op == "print" {
				b.emit(instruction{Op: "text", S: " "})
			}
			if a.op == "str" {
				b.emit(instruction{Op: "text", S: a.literal})
			} else {
				r := b.value(a)
				if b.ty(r) == "vec" {
					fail(s.line, "print individual vector elements")
				}
				b.emit(instruction{Op: "print", A: r})
			}
		}
		if s.op == "print" {
			b.emit(instruction{Op: "text", S: "\n"})
		}
	case "return":
		a := -1
		if len(s.args) > 0 {
			a = b.value(s.args[0])
		}
		a = b.cast(a, b.f.Result)
		b.emit(instruction{Op: "ret", A: a})
		return true
	case "if":
		a := b.want(b.value(s.args[0]), "i64")
		no := b.emit(instruction{Op: "jz", A: a})
		then := b.block(s.body, true)
		if len(s.other) == 0 {
			b.patch(no)
			break
		}
		end := -1
		if !then {
			end = b.emit(instruction{Op: "jmp"})
		}
		b.patch(no)
		alt := b.block(s.other, true)
		if end >= 0 {
			b.patch(end)
		}
		return then && alt
	case "while", "for", "cfor":
		b.open()
		l := &loopState{}
		b.loops = append(b.loops, l)
		var ctr, limit, step int
		if s.op != "while" {
			read := func(e *expr) int { return b.op("move", "i64", b.want(b.value(e), "i64"), 0) }
			if len(s.args) == 1 {
				ctr = b.constant(0, "i64")
				limit = read(s.args[0])
			} else {
				ctr = read(s.args[0])
				if s.op == "for" {
					limit = read(s.args[1])
				}
			}
			if len(s.args) == 3 {
				step = read(s.args[2])
				b.emit(instruction{Op: "step", A: step})
			} else {
				step = b.constant(1, "i64")
			}
			if s.op == "cfor" {
				b.define(s.name, ctr)
			}
		}
		start := b.pc()
		var cond int
		switch s.op {
		case "while":
			cond = b.want(b.value(s.args[0]), "i64")
		case "cfor":
			bound := b.want(b.value(s.args[1]), "i64")
			cond = b.op("<", "i64", ctr, bound)
		default:
			if len(s.args) == 3 {
				cond = b.reg("i64")
				b.emit(instruction{Op: "within", D: cond, A: ctr, B: limit, Args: []int{step}})
			} else {
				cond = b.op("<", "i64", ctr, limit)
			}
		}
		done := b.emit(instruction{Op: "jz", A: cond})
		if s.op == "for" {
			b.define(s.name, b.op("move", "i64", ctr, 0))
		}
		b.block(s.body, true)
		b.line = s.line
		for _, at := range l.next {
			b.patch(at)
		}
		if s.op != "while" {
			b.emit(instruction{Op: "advance", D: ctr, A: ctr, B: step})
		}
		b.emit(instruction{Op: "jmp", D: start})
		b.patch(done)
		for _, at := range l.breaks {
			b.patch(at)
		}
		b.loops = b.loops[:len(b.loops)-1]
		b.close()
	case "continue", "break":
		if len(b.loops) == 0 {
			fail(s.line, "%s outside loop", s.op)
		}
		l := b.loops[len(b.loops)-1]
		pc := b.emit(instruction{Op: "jmp"})
		if s.op == "break" {
			l.breaks = append(l.breaks, pc)
		} else {
			l.next = append(l.next, pc)
		}
		return true
	case "pass":
	default:
		fail(s.line, "unknown statement")
	}
	return false
}
