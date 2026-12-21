// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

// window runs after the first successful integer test has been charged.
// Only a side-effect free loop with a single reduction is eligible. Leave
// one or more iterations in the VM so every temporary has its final value.
// On any uncertainty, including low fuel, resume at the ordinary branch.
func (m *machine) window(f *function, pc int, reg []int64) {
	code := f.Code
	if pc+8 >= len(code) {
		return
	}
	test, branch := code[pc], code[pc+1]
	end := branch.D
	if test.Op != "<" || branch.Op != "jz" || branch.A != test.D || end <= pc+8 || end >= len(code) || end-pc > 96 {
		return
	}
	idx, limit := test.A, test.B
	begin, stop := reg[idx], reg[limit]
	if begin < 2 || begin >= stop || stop > maxCells || stop-begin < 256 {
		return
	}
	n := (stop - begin - 1) &^ 3
	cost := n * int64(end-pc)
	if m.fuel < cost {
		return
	}
	back, inc := code[end-1], code[end-2]
	if back.Op != "jmp" || back.D != pc || inc.Op != "advance" || inc.D != idx || inc.A != idx || reg[inc.B] != 1 {
		return
	}
	move, add, abs := code[end-3], code[end-4], code[end-5]
	if move.Op != "move" || move.A != add.D || add.Op != "+" || add.A != move.D || add.B != abs.D || abs.Op != "builtin" || abs.S != "max" {
		return
	}
	sum := move.D
	reserved := map[int]bool{idx: true, limit: true, inc.B: true, test.D: true, sum: true}
	if len(reserved) != 5 || reserved[add.D] || f.Types[sum] != "i64" {
		return
	}

	// No register in the linear expression may carry state between
	// iterations. Its only external operands are the index and one vector.
	known := map[int]bool{idx: true}
	loads := map[int]string{}
	source := -1
	for _, op := range code[pc:end] {
		if nameFor(op.Word, op.Ext) != op.Op {
			return
		}
	}
	body := code[pc+2 : end-4]
	for j, q := range body {
		if reserved[q.D] || known[q.D] || q.D == add.D || q.D < 0 || f.Types[q.D] != "i64" {
			return
		}
		switch q.Op {
		case "const":
		case "move", "neg":
			if !known[q.A] {
				return
			}
		case "+", "-", "*":
			if !known[q.A] || !known[q.B] {
				return
			}
		case "load":
			if !known[q.B] || (source >= 0 && source != q.A) {
				return
			}
			source = q.A
			loads[q.D] = "vector"
		case "builtin":
			if j != len(body)-1 || len(q.Args) != 2 || !known[q.Args[0]] || !known[q.Args[1]] {
				return
			}
		default:
			return
		}
		known[q.D] = true
	}
	if source < 0 || reg[source] < 0 || reg[source] >= int64(len(m.ram)) {
		return
	}
	v := m.ram[reg[source]]
	if stop+2 > int64(len(v)) {
		return
	}
	_, k, c, ok := recognizeFilter(body, loads, idx, abs.D)
	if !ok {
		return
	}

	// The next scalar body uses precisely the registers left here.
	// The extra comparison at that point replaces the first comparison
	// of the skipped span, so the total cost is n complete iterations.
	m.charge(cost)
	reg[sum] += m.auto.filter(v[begin-2:begin+n+2], k, c)
	reg[idx] += n
}

// Exact modular i64 arithmetic. In particular, -MinInt64 remains MinInt64,
// just as it does for the source expression max(d,-d).
func response(a, b, c, d, e, k, center int64) int64 {
	r := a + e + center*c - k*(b+d)
	return max(r, -r)
}

func (e *vectorEngine) filter(v []int64, k, center int64) int64 {
	var a, b, c, d int64
	for i := 0; i+7 < len(v); i += 4 {
		w := v[i : i+8]
		a += response(w[0], w[1], w[2], w[3], w[4], k, center)
		b += response(w[1], w[2], w[3], w[4], w[5], k, center)
		c += response(w[2], w[3], w[4], w[5], w[6], k, center)
		d += response(w[3], w[4], w[5], w[6], w[7], k, center)
	}
	// Two multiplies per output, four lanes per issue group.
	e.retire(2*(len(v)-4), false)
	return a + b + c + d
}
