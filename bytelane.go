//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"fmt"
	"strings"
)

// byteLoop versions a read-only, straight-line range. It proves an entire
// span before running a loop without per-element branches. Any uncertain
// span goes through the ordinary checked code in its original error order.
// Registers and affine offsets have the language's modular i64 semantics.
func byteLoop(code []instruction, at int, lines []string) string {
	if at < 1 || at+6 >= len(code) {
		return ""
	}
	test, exit := code[at], code[at+1]
	if (test.Op != "<" && test.Op != "within") || exit.Op != "jz" || exit.A != test.D {
		return ""
	}
	end := exit.D
	if end <= at+5 || end > len(code) || end-at > 192 || code[end-1].Op != "jmp" || code[end-1].D != at {
		return ""
	}
	advance := code[end-2]
	idx, limit, step := test.A, test.B, advance.B
	if advance.Op != "advance" || advance.D != idx || advance.A != idx ||
		idx == limit || idx == step || limit == step || (test.Op == "within" && test.Args[0] != step) {
		return ""
	}
	body := code[at+2 : end-2]
	changed := map[int]bool{idx: true, test.D: true}
	for _, op := range body {
		switch op.Op {
		case "move", "const", "load", "+", "-", "*", "<", "<=", ">", ">=", "==", "!=", "&", "|", "^", "neg", "not", "inv", "bool":
		case "builtin":
			if op.S != "min" && op.S != "max" && op.S != "len" && op.S != "u16le" {
				return ""
			}
		default:
			return ""
		}
		if op.D == idx || op.D == limit || op.D == step || op.D == test.D {
			return ""
		}
		changed[op.D] = true
	}
	// Track only an invariant expression or counter + invariant. Once a
	// value depends on an input byte or loop-carried state it is unknown.
	type expr struct {
		affine bool
		base   string
	}
	defs := map[int]expr{idx: {true, "0"}}
	lookup := func(k int) expr {
		if e, ok := defs[k]; ok {
			return e
		}
		if !changed[k] {
			return expr{false, fmt.Sprintf("(U)r%d", k)}
		}
		return expr{}
	}
	var guards []string
	var bodyC strings.Builder
	loads := map[int]string{}
	for i, op := range body {
		a, b := lookup(op.A), lookup(op.B)
		var result expr
		switch op.Op {
		case "move":
			result = a
		case "const":
			result.base = fmt.Sprintf("UINT64_C(%d)", uint64(op.Imm))
		case "+", "-":
			if a.base != "" && b.base != "" && (!b.affine || (!a.affine && op.Op == "+")) && len(a.base)+len(b.base) < 256 {
				result = expr{a.affine || b.affine, "(" + a.base + op.Op + b.base + ")"}
			}
		case "load", "builtin":
			v, off, extra := op.A, op.B, 0
			if op.Op == "builtin" {
				if op.S != "u16le" {
					break
				}
				v, off, extra = op.Args[0], op.Args[1], 1
				b = lookup(off)
			}
			if changed[v] || !b.affine || b.base == "" {
				return ""
			}
			// The first offset may wrap to a valid index. The maximum span is
			// below 2^20, and the guard checks before adding the last delta.
			guards = append(guards, fmt.Sprintf("zm_span(r%d,(U)r%d+%s,delta+%d)", v, idx, b.base, extra))
			loads[op.D] = fmt.Sprintf("r%d.p+((U)r%d+%s)", v, idx, b.base)
			if extra == 0 {
				fmt.Fprintf(&bodyC, "r%d=r%d.p[(U)r%d];\n", op.D, v, off)
			} else {
				fmt.Fprintf(&bodyC, "r%d=r%d.p[(U)r%d]+256*r%d.p[(U)r%d+1];\n", op.D, v, off, v, off)
			}
		}
		defs[op.D] = result
		if op.Op != "load" && !(op.Op == "builtin" && op.S == "u16le") {
			bodyC.WriteString(lines[at+2+i])
		}
	}
	if len(guards) == 0 {
		return ""
	}
	var out strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&out, f+"\n", a...) }
	w("/* Checked byte spans with exact fuel. */")
	w("if(r%d>0 && r%d<=1048576 && r%d>=0 && r%d>r%d && r%d<=1048576){", step, step, idx, limit, idx, limit)
	w("I repeat=1+(r%d-r%d-1)/r%d;", limit, idx, step)
	w("U delta=(U)((repeat-1)*r%d);", step)
	w("if(%s){", strings.Join(guards, " && "))
	// After the span checks this region is a total, read-only expression.
	// Bytes already fit u16le. Arithmetic is modular and the final
	// increment cannot exceed 2*maxCells. Only fuel exhaustion can fail.
	// Include the last false test when a direct exit label is available.
	if end < len(code) {
		w("charge(2+repeat*%d);", end-at)
	} else {
		w("charge(repeat*%d);", end-at)
	}
	out.WriteString(vectorReduction(body, loads, idx, step))
	w("for(I it=0;it<repeat;it++){")
	w("r%d=1;", test.D)
	out.WriteString(bodyC.String())
	w("r%d+=r%d;", idx, step)
	w("}")
	if end < len(code) {
		w("r%d=0; goto L%d;", test.D, end)
	}
	w("}}")
	return out.String()
}
