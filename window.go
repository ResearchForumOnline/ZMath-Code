// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

// A plan describes a verified single-source sum of absolute responses.
// Register numbers come from data flow. The same proof is used once at
// compile time by native and on demand by the ordinary VM.
type windowPlan struct {
	idx, limit, step, source, sum int
	cost, k, center               int64
}

func planWindow(f *function, pc int) (windowPlan, bool) {
	code := f.Code
	if pc < 0 || pc+8 >= len(code) {
		return windowPlan{}, false
	}
	test, branch := code[pc], code[pc+1]
	end := branch.D
	if test.Op != "<" || f.Types[test.A] != "i64" || branch.Op != "jz" || branch.A != test.D || end <= pc+8 || end >= len(code) || end-pc > 96 {
		return windowPlan{}, false
	}
	idx, limit := test.A, test.B
	back, inc := code[end-1], code[end-2]
	if back.Op != "jmp" || back.D != pc || inc.Op != "advance" || inc.D != idx || inc.A != idx {
		return windowPlan{}, false
	}
	move, add, abs := code[end-3], code[end-4], code[end-5]
	if move.Op != "move" || move.A != add.D || add.Op != "+" || add.A != move.D || add.B != abs.D || abs.Op != "builtin" || abs.S != "max" {
		return windowPlan{}, false
	}
	sum := move.D
	reserved := map[int]bool{idx: true, limit: true, inc.B: true, test.D: true, sum: true}
	if len(reserved) != 5 || reserved[add.D] || f.Types[sum] != "i64" {
		return windowPlan{}, false
	}

	// No register in the linear expression may carry state between
	// iterations. Its only external operands are the index and one vector.
	known := map[int]bool{idx: true}
	loads := map[int]string{}
	source := -1
	for _, op := range code[pc:end] {
		if nameFor(op.Word, op.Ext) != op.Op {
			return windowPlan{}, false
		}
	}
	body := code[pc+2 : end-4]
	for j, q := range body {
		if reserved[q.D] || known[q.D] || q.D == add.D || q.D < 0 || f.Types[q.D] != "i64" {
			return windowPlan{}, false
		}
		switch q.Op {
		case "const":
		case "move", "neg":
			if !known[q.A] {
				return windowPlan{}, false
			}
		case "+", "-", "*":
			if !known[q.A] || !known[q.B] {
				return windowPlan{}, false
			}
		case "load":
			if !known[q.B] || (source >= 0 && source != q.A) {
				return windowPlan{}, false
			}
			source = q.A
			loads[q.D] = "vector"
		case "builtin":
			if j != len(body)-1 || len(q.Args) != 2 || !known[q.Args[0]] || !known[q.Args[1]] {
				return windowPlan{}, false
			}
		default:
			return windowPlan{}, false
		}
		known[q.D] = true
	}
	if source < 0 {
		return windowPlan{}, false
	}
	_, k, c, ok := recognizeFilter(body, loads, idx, abs.D)
	if !ok {
		return windowPlan{}, false
	}
	return windowPlan{idx, limit, inc.B, source, sum, int64(end - pc), k, c}, true
}

// The VM has charged its successful test. Skipping n complete iterations
// charges the last test in its place. Observers always see the scalar code.
func (m *machine) window(f *function, pc int, reg []int64) {
	p, ok := planWindow(f, pc)
	if !ok {
		return
	}
	v, n := m.filterSpan(reg[p.source], reg[p.idx], reg[p.limit], reg[p.step], p.cost)
	if n > 0 {
		reg[p.sum] += m.auto.filter(v, p.k, p.center)
		reg[p.idx] += n
	}
}
