// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import "math"

func validTy(t string) bool { return t == "i64" || t == "f64" || t == "vec" || t == "z5" }
func verify(p *program) {
	if len(p.Funcs) == 0 || len(p.Funcs) > maxFns {
		fail(0, "bad function count")
	}
	seen := map[string]bool{}
	total := 0
	for _, f := range p.Funcs {
		total += len(f.Code)
		if total > maxInstructions || len(f.Code) == 0 || len(f.Types) > maxRegs || f.Params < 0 || f.Params > maxArity || f.Params > len(f.Types) {
			fail(0, "invalid function size")
		}
		if !validName(f.Name) || seen[f.Name] || reserved[f.Name] || intrinsic[f.Name] != "" {
			fail(0, "invalid function name")
		}
		seen[f.Name] = true
		if f.Result != "void" && !validTy(f.Result) {
			fail(0, "invalid result type")
		}
		for _, t := range f.Types {
			if !validTy(t) {
				fail(0, "invalid register type")
			}
		}
	}
	for _, f := range p.Funcs {
		for pc := range f.Code {
			i := &f.Code[pc]
			bad := func() { fail(i.Line, "malformed bytecode in %s at %d", f.Name, pc) }
			typ := func(r int) string {
				if r < 0 || r >= len(f.Types) {
					bad()
				}
				return f.Types[r]
			}
			want := func(r int, t string) {
				if t == "void" && r == -1 {
					return
				}
				if typ(r) != t {
					bad()
				}
			}
			dest := func(t string) { want(i.D, t) }
			numeric := func(r int) string {
				t := typ(r)
				if t != "i64" && t != "f64" {
					bad()
				}
				return t
			}
			if nameFor(i.Word, i.Ext) != i.Op {
				bad()
			}
			if i.Line < 1 || i.Line > maxSource+1 || len(i.Args) > maxArity || len(i.S) > 8192 {
				bad()
			}
			if i.Op != "call" && i.Op != "builtin" && i.Op != "within" && len(i.Args) > 0 {
				bad()
			}
			if pc+1 == len(f.Code) && i.Op != "ret" && i.Op != "jmp" {
				bad()
			}
			switch i.Op {
			case "const":
				if numeric(i.D) == "f64" && (math.IsInf(real64(i.Imm), 0) || math.IsNaN(real64(i.Imm))) {
					bad()
				}
			case "move":
				dest(typ(i.A))
			case "itof":
				dest("f64")
				want(i.A, "i64")
			case "ftoi":
				dest("i64")
				want(i.A, "f64")
			case "neg":
				dest(numeric(i.A))
			case "not", "inv", "bool":
				dest("i64")
				want(i.A, "i64")
			case "text":
			case "print":
				if typ(i.A) == "vec" {
					bad()
				}
			case "zmirror":
				dest("z5")
				want(i.A, "z5")
			case "z+", "z-", "z*", "z&", "z|", "z^", "z==", "z!=":
				if i.Op == "z==" || i.Op == "z!=" {
					dest("i64")
				} else {
					dest("z5")
				}
				want(i.A, "z5")
				want(i.B, "z5")
			case "step":
				want(i.A, "i64")
			case "load":
				dest("i64")
				want(i.A, "vec")
				want(i.B, "i64")
			case "store":
				dest("vec")
				want(i.A, "i64")
				want(i.B, "i64")
			case "jmp", "jnz", "jz":
				if i.D < 0 || i.D >= len(f.Code) {
					bad()
				}
				if i.Op != "jmp" {
					want(i.A, "i64")
				}
			case "call":
				if i.A < 0 || i.A >= len(p.Funcs) {
					bad()
				}
				g := &p.Funcs[i.A]
				if len(i.Args) != g.Params {
					bad()
				}
				dest(g.Result)
				for j, r := range i.Args {
					want(r, g.Types[j])
				}
			case "builtin":
				sig := intrinsic[i.S]
				if len(sig) != len(i.Args)+1 {
					bad()
				}
				dest(charType(sig[0]))
				for j, r := range i.Args {
					want(r, charType(sig[j+1]))
				}
			case "ret":
				want(i.A, f.Result)
			case "within":
				if len(i.Args) != 1 {
					bad()
				}
				want(i.Args[0], "i64")
				dest("i64")
				want(i.A, "i64")
				want(i.B, "i64")
			case "advance", "//", "%", "pymod", "&", "|", "^", "<<", ">>":
				dest("i64")
				want(i.A, "i64")
				want(i.B, "i64")
			default:
				if !numericOp(i.Op) {
					bad()
				}
				t := numeric(i.A)
				want(i.B, t)
				if comparison(i.Op) {
					dest("i64")
				} else {
					dest(t)
				}
			}
		}
	}
}

func execute(p *program, index int, args []int64, fuel int64) (m *machine, result int64, err error) {
	return executeWithVectors(p, index, args, nil, fuel)
}
func executeWithVectors(p *program, index int, args []int64, vectors [][]int64, fuel int64) (m *machine, result int64, err error) {
	defer runtimeError(&err)
	m = &machine{fuel: fuel}
	for _, v := range vectors {
		idx := m.alloc(int64(len(v)))
		copy(m.vector(idx), v)
	}
	if index < 0 || index >= len(p.Funcs) || len(args) != p.Funcs[index].Params {
		m.stop("invalid function or argument count")
	}
	// Reserve at most one pass over the entry function's literal output.
	// Branches and repeated calls still use the normal checked write path.
	if code := p.Funcs[index].Code; len(code) >= 4 {
		hint := 0
		for i := range code {
			if code[i].Op == "text" {
				hint += len(code[i].S)
			}
			if hint >= maxOutput {
				hint = maxOutput
				break
			}
		}
		if hint >= 1024 {
			m.out.Grow(hint)
		}
	}
	result = interpret(m, p, index, args)
	return
}

type vmObserver func(*machine, *function, int, []int64)

func interpret(m *machine, p *program, index int, args []int64) int64 {
	return interpretObserved(m, p, index, args, nil)
}
func interpretObserved(m *machine, p *program, index int, args []int64, watch vmObserver) int64 {
	m.enter()
	f := &p.Funcs[index]
	var reg []int64
	if m.registers != nil && watch == nil {
		// enter has checked the recursion limit. Keep each caller's values
		// intact, even for recursive calls to the same function.
		slot := &m.registers[m.depth-1]
		if cap(*slot) < len(f.Types) {
			*slot = make([]int64, len(f.Types))
		}
		reg = (*slot)[:len(f.Types)]
		clear(reg)
	} else {
		reg = make([]int64, len(f.Types))
	}
	copy(reg, args)
	var params [maxArity]int64
	lastWindow := -1
	for pc := 0; ; pc++ {
		i := &f.Code[pc]
		m.line = i.Line
		if watch != nil {
			watch(m, f, pc, reg)
		}
		m.charge(1)
		d, a, b := i.D, i.A, i.B
		op := nameFor(i.Word, i.Ext)
		if op == "" {
			m.stop("invalid V14 instruction")
		}
		switch op {
		case "zmirror":
			reg[d] = m.zmirror(reg[a])
		case "z+", "z-", "z*", "z&", "z|", "z^", "z==", "z!=":
			reg[d] = m.zalu(op, reg[a], reg[b])
		case "const":
			reg[d] = i.Imm
		case "move":
			reg[d] = reg[a]
		case "itof":
			reg[d] = asBits(float64(reg[a]))
		case "ftoi":
			reg[d] = m.callBuiltin("i64", reg[a])
		case "neg":
			if f.Types[d] == "i64" {
				reg[d] = -reg[a]
			} else {
				reg[d] = asBits(-real64(reg[a]))
			}
		case "inv":
			reg[d] = ^reg[a]
		case "not":
			reg[d] = truth(reg[a] == 0)
		case "bool":
			reg[d] = truth(reg[a] != 0)
		case "text":
			m.write(i.S)
		case "print":
			m.num(reg[a], f.Types[a])
		case "step":
			if reg[a] == 0 {
				m.stop("range step cannot be zero")
			}
		case "load":
			reg[d] = *m.cell(reg[a], reg[b])
		case "store":
			*m.cell(reg[d], reg[a]) = reg[b]
		case "jmp":
			pc = d - 1
		case "jnz":
			if reg[a] != 0 {
				pc = d - 1
			}
		case "jz":
			if reg[a] == 0 {
				pc = d - 1
			}
		case "call", "builtin":
			// The verifier has checked these signatures. Avoid copying
			// operands through the variadic dispatcher in word loops.
			if op == "builtin" {
				switch i.S {
				case "pair":
					reg[d] = m.pair(reg[i.Args[0]], reg[i.Args[1]])
					continue
				case "z5", "v14":
					reg[d] = m.word(reg[i.Args[0]])
					continue
				case "value5", "unv14":
					reg[d] = m.decode(reg[i.Args[0]])
					continue
				case "first", "second":
					reg[d] = phases[m.decode(reg[i.Args[0]])][truth(i.S == "second")]
					continue
				}
			}
			for j, r := range i.Args {
				params[j] = reg[r]
			}
			var v int64
			if op == "call" {
				if m.port != nil && m.port(a, [4]int64(params[:4])) {
					continue
				}
				v = interpretObserved(m, p, a, params[:len(i.Args)], watch)
			} else {
				v = m.callBuiltin(i.S, params[:len(i.Args)]...)
			}
			if d >= 0 {
				reg[d] = v
			}
		case "ret":
			m.depth--
			if a < 0 {
				return 0
			}
			return reg[a]
		case "within":
			reg[d] = within(reg[a], reg[b], reg[i.Args[0]])
		case "advance":
			reg[d] = m.advance(reg[a], reg[b])
		default:
			x, y := reg[a], reg[b]
			if f.Types[a] == "f64" {
				u, v := real64(x), real64(y)
				switch op {
				case "+":
					reg[d] = m.finite(u + v)
				case "-":
					reg[d] = m.finite(u - v)
				case "*":
					reg[d] = m.finite(u * v)
				case "/":
					reg[d] = m.finite(u / v)
				case "<":
					reg[d] = truth(u < v)
				case ">":
					reg[d] = truth(u > v)
				case "==":
					reg[d] = truth(u == v)
				case "!=":
					reg[d] = truth(u != v)
				case ">=":
					reg[d] = truth(u >= v)
				case "<=":
					reg[d] = truth(u <= v)
				}
				continue
			}
			switch op {
			case "+":
				reg[d] = x + y
			case "-":
				reg[d] = x - y
			case "*":
				reg[d] = x * y
			case "/":
				reg[d] = m.idiv(x, y)
			case "//":
				reg[d] = m.floor(x, y)
			case "%":
				reg[d] = m.rem(x, y)
			case "pymod":
				reg[d] = x - m.floor(x, y)*y
			case "<<":
				reg[d] = x << m.shift(y)
			case ">>":
				reg[d] = x >> m.shift(y)
			case "|":
				reg[d] = x | y
			case "^":
				reg[d] = x ^ y
			case "&":
				reg[d] = x & y
			case "<":
				reg[d] = truth(x < y)
				// Try once per long run. Observers visit every instruction.
				if watch == nil && lastWindow != pc && x >= 2 && x < y && y <= maxCells && y-x >= 256 {
					lastWindow = pc
					m.window(f, pc, reg)
				}
			case ">":
				reg[d] = truth(x > y)
			case "==":
				reg[d] = truth(x == y)
			case "!=":
				reg[d] = truth(x != y)
			case ">=":
				reg[d] = truth(x >= y)
			case "<=":
				reg[d] = truth(x <= y)
			}
		}
	}
}
