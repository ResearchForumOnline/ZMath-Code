//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import "fmt"

type rangeFact struct {
	kind byte
	n    int64
}

// Only straight-line facts reaching the fallthrough immediately before
// a loop header are usable. 'n' denotes len(v) minus a constant margin.
func rangeEntry(code []instruction, pc int, start map[int]bool, v int) map[int]rangeFact {
	first := pc - 1
	for first > 0 && !start[first] {
		first--
	}
	known := map[int]rangeFact{}
	for _, q := range code[first:pc] {
		a, b := known[q.A], known[q.B]
		if q.Op == "step" {
			continue
		}
		if q.D == v {
			clear(known)
			continue
		}
		delete(known, q.D)
		switch q.Op {
		case "const":
			known[q.D] = rangeFact{'c', q.Imm}
		case "move":
			known[q.D] = a
		case "builtin":
			if q.S == "len" && q.Args[0] == v {
				known[q.D] = rangeFact{'n', 0}
			}
		case "-":
			if a == (rangeFact{'n', 0}) && b.kind == 'c' && b.n >= 0 && b.n <= maxCells {
				known[q.D] = rangeFact{'n', b.n}
			}
		case "/", "//":
			if a == (rangeFact{'n', 0}) && b.kind == 'c' && b.n > 0 && b.n <= maxCells {
				known[q.D] = rangeFact{'q', b.n}
			}
		case "*":
			if a.kind == 'q' && b.kind == 'c' && b.n == a.n {
				known[q.D] = rangeFact{'b', a.n}
			}
		}
	}
	return known
}

// wholeBlocks proves a zero-based walk to len(v)/width*width, with stride
// width. The emitted loop precedes the header label. Only the immediate
// fallthrough may take it. Jumps to the header retain the original checks.
func wholeBlocks(code []instruction, pc int, start map[int]bool, v int) int {
	if pc <= 0 || pc >= len(code) || code[pc].Op != "within" {
		return 0
	}
	known := rangeEntry(code, pc, start, v)
	t := code[pc]
	end := known[t.B]
	if known[t.A] != (rangeFact{'c', 0}) || end.kind != 'b' || known[t.Args[0]] != (rangeFact{'c', end.n}) {
		return 0
	}
	return int(end.n)
}

// A complete outer walk over a rectangular product. rowEnergy proves
// consecutive right spans and that only the squared sum escapes the row
// body. Here both sets of rows fit wholly in each tile, even when input
// ends in a partial tile. The original final false tests still cost two
// instructions each. Every operation left in the fast path is total.
func tileLoop(code []instruction, pc int, start map[int]bool) string {
	inner := pc + 10
	if inner+13 >= len(code) || code[pc].Op != "within" || code[pc+1].Op != "jz" {
		return ""
	}
	outer, exit := code[pc], code[pc+1]
	end := exit.D
	if end <= inner+13 || end >= len(code) || exit.A != outer.D || code[end-1].Op != "jmp" || code[end-1].D != pc ||
		code[inner+1].D != end-2 || rowEnergy(code, inner) == "" {
		return ""
	}
	idx, step := outer.A, outer.Args[0]
	inc := code[end-2]
	if inc.Op != "advance" || inc.D != idx || inc.A != idx || inc.B != step {
		return ""
	}
	setup := code[pc+2 : inner]
	row := code[inner]
	if setup[0].Op != "move" || setup[0].A != idx || setup[0].D != code[inner+3].A ||
		setup[7].Op != "step" || setup[7].A != row.Args[0] {
		return ""
	}
	for i, dst := range []int{row.A, row.B, row.Args[0]} {
		l, r := setup[1+i*2], setup[2+i*2]
		if l.Op != "const" || r.Op != "move" || r.A != l.D || r.D != dst {
			return ""
		}
	}
	bound := setup[3].Imm
	if setup[1].Imm != 0 || bound < 1 || bound > maxCells || setup[5].Imm != 64 {
		return ""
	}
	rows := (int(bound) + 63) / 64
	cols := (end - 2 - inner - 7) / 8
	vec, sum := code[inner+8].Args[0], code[inner+12].D
	right := int(code[inner+5].Imm)
	width := wholeBlocks(code, pc, start, vec)
	if 64*rows > width || right+cols*64 > width {
		return ""
	}
	// Reject aliases with outer control registers or live setup results.
	stable := map[int]bool{}
	for _, r := range []int{outer.D, idx, outer.B, step, vec, sum} {
		if r < 0 || stable[r] {
			return ""
		}
		stable[r] = true
	}
	locals := map[int]bool{}
	for j, q := range code[pc+2 : end-2] {
		if q.Op == "step" || q.Op == "jz" || q.Op == "jmp" || q.Op == "advance" {
			continue
		}
		if q.D == sum && j >= 8+5 && (j-8-5)%8 == 7 {
			continue
		}
		if q.D < 0 || stable[q.D] || locals[q.D] {
			return ""
		}
		locals[q.D] = true
	}
	for j, q := range code {
		if j >= pc && j < end {
			continue
		}
		if (q.Op != "call" && locals[q.A]) || locals[q.B] {
			return ""
		}
		for _, r := range q.Args {
			if locals[r] {
				return ""
			}
		}
	}
	cost := 14 + rows*(end-2-inner+64*cols)
	return fmt.Sprintf(`/* Complete energy tiles. */
{
    I tiles=r%[1]d.n/%[2]d;
    charge(2+tiles*%[3]d);
    for(I k=0;k<tiles;k++){
        I base=k*%[2]d;
        r%[4]d=(I)((U)r%[4]d+zm_energy(r%[1]d,base,base+%[5]d,%[6]d,%[7]d));
    }
    r%[8]d=tiles*%[2]d;
    r%[9]d=0;
    goto L%[10]d;
}
`, vec, width, cost, sum, right, rows, cols, idx, outer.D, end)
}
