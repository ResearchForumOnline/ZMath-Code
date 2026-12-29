//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"fmt"
	"strings"
)

// In a read-only inner loop such as
//
//	let v = x(j)
//	a += v * w(base0+j)
//	b += v * w(base1+j)
//
// each accumulator has its own strict reduction order. A complete span check
// can replace element checks for the successful prefix. Never speculate through
// callbacks, writable ports, a change of index, or a loop with observable stores.
type nativeDotLane struct {
	base, sum int
}

type nativeDotLoop struct {
	counter, end, step, cost int
	x, weights, xBase        int
	energy, keepLast         bool
	lanes                    []nativeDotLane
}

func (w *headerWriter) floatReader(k int) bool {
	b, ok := w.buffers[k]
	return ok && !b.write && !b.matrix && b.storage == "f32"
}

// Match verified instructions, without assuming that private temporaries are
// dead on exit. If a temporary escapes, leave the last iteration to the
// ordinary emitter so it will restore all the original values.
func (w *headerWriter) dotLoop(f function, pc int) (nativeDotLoop, bool) {
	var no nativeDotLoop
	c := f.Code
	if pc < 0 || pc+11 > len(c) || c[pc].Op != "<" || c[pc+1].Op != "jz" {
		return no, false
	}
	test, leave, index := c[pc], c[pc+1], c[pc+2]
	stop := leave.D
	if stop < pc+11 || stop > len(c) || stop-pc > 8+5*16 ||
		leave.A != test.D || index.Op != "move" || index.A != test.A {
		return no, false
	}
	step, jump := c[stop-2], c[stop-1]
	if step.Op != "advance" || step.D != test.A || step.A != test.A || jump.Op != "jmp" || jump.D != pc {
		return no, false
	}
	d := nativeDotLoop{counter: test.A, end: test.B, step: step.B, weights: -1, xBase: -1}
	// Register aliasing could feed one lane into the next iteration. Permit
	// sharing only among the immutable limit, step and row bases.
	distinct := map[int]bool{}
	protect := func(regs ...int) bool {
		for _, r := range regs {
			if r < 0 || distinct[r] {
				return false
			}
			distinct[r] = true
		}
		return true
	}
	if !protect(test.D, index.D, test.A) {
		return no, false
	}
	pos := pc + 3
	arg := index.D
	if off := c[pos]; off.Op == "+" {
		if off.B != index.D || !protect(off.D) {
			return no, false
		}
		d.xBase = off.A
		arg = off.D
		pos++
	}
	read := c[pos]
	if read.Op != "call" || !w.floatReader(read.A) || len(read.Args) != 1 ||
		read.Args[0] != arg || !protect(read.D) {
		return no, false
	}
	d.x = read.A
	operand := read.D
	pos++
	if bind := c[pos]; bind.Op == "move" {
		if bind.A != read.D || !protect(bind.D) {
			return no, false
		}
		operand = bind.D
		pos++
	}
	// An alternative readout keeps both sum and difference energies. This
	// matches the written computation, including rounding and cancellation.
	// It must never be folded into a dot product.
	if stop-2-pos == 13 {
		energy := c[pos : stop-2]
		off, load, bind := energy[0], energy[1], energy[2]
		if off.Op != "+" || off.B != index.D || load.Op != "call" || !w.floatReader(load.A) ||
			len(load.Args) != 1 || load.Args[0] != off.D || bind.Op != "move" ||
			bind.A != load.D || !protect(off.D, load.D, bind.D) {
			return no, false
		}
		d.weights = load.A
		d.energy = true
		for j, symbol := range []string{"+", "-"} {
			calc, save := energy[3+j*2], energy[4+j*2]
			mul, add, put := energy[7+j*3], energy[8+j*3], energy[9+j*3]
			if calc.Op != symbol || calc.A != operand || calc.B != bind.D ||
				save.Op != "move" || save.A != calc.D || mul.Op != "*" || mul.A != save.D || mul.B != save.D ||
				add.Op != "+" || add.B != mul.D || put.Op != "move" || put.A != add.D || put.D != add.A ||
				!protect(calc.D, save.D, mul.D, add.D, put.D) {
				return no, false
			}
			d.lanes = append(d.lanes, nativeDotLane{base: off.A, sum: put.D})
		}
	} else {
		if count := stop - 2 - pos; count < 5 || count > 5*16 || count%5 != 0 {
			return no, false
		}
		for ; pos < stop-2; pos += 5 {
			off, load, mul, add, put := c[pos], c[pos+1], c[pos+2], c[pos+3], c[pos+4]
			if off.Op != "+" || off.B != index.D || load.Op != "call" || len(load.Args) != 1 ||
				load.Args[0] != off.D || !w.floatReader(load.A) || (d.weights >= 0 && d.weights != load.A) ||
				mul.Op != "*" || mul.A != operand || mul.B != load.D ||
				add.Op != "+" || add.B != mul.D || put.Op != "move" || put.A != add.D || put.D != add.A ||
				!protect(off.D, load.D, mul.D, add.D, put.D) {
				return no, false
			}
			d.weights = load.A
			d.lanes = append(d.lanes, nativeDotLane{base: off.A, sum: put.D})
		}
	}
	if distinct[d.end] || distinct[d.step] || distinct[d.xBase] {
		return no, false
	}
	for _, l := range d.lanes {
		if distinct[l.base] {
			return no, false
		}
	}
	// The loop counter, comparison result and final sums are reconstructed
	// by the optimized path plus the usual exit comparison. All other
	// destinations must stay local. Check every operand, conservatively
	// including literal target numbers. Escaping temporaries keep a scalar
	// last iteration. A false positive only costs one iteration.
	delete(distinct, test.A)
	delete(distinct, test.D)
	for _, l := range d.lanes {
		delete(distinct, l.sum)
	}
	for i, ins := range c {
		if i >= pc && i < stop {
			continue
		}
		if distinct[ins.A] || distinct[ins.B] || distinct[ins.D] {
			d.keepLast = true
			break
		}
		for _, reg := range ins.Args {
			if distinct[reg] {
				d.keepLast = true
				break
			}
		}
		if d.keepLast {
			break
		}
	}
	// Charge every original instruction, including the body of every port.
	d.cost = stop - pc + 1 + len(d.lanes)
	if d.energy {
		d.cost = stop - pc + 2
	}
	return d, true
}

func (w *headerWriter) dotPrefix(p *program, d nativeDotLoop) {
	ix, end, step := regC(d.counter), regC(d.end), regC(d.step)
	x := "ports->buf_" + p.Funcs[d.x].Name
	weights := "ports->buf_" + p.Funcs[d.weights].Name
	kind := "dot"
	if d.energy {
		kind = "paired energy"
	}
	tail := 0
	if d.keepLast {
		tail = 1
	}
	w.line("    /* Checked f32 %s prefix with %d accumulators. Scalar tail %d. */", kind, len(d.lanes), tail)
	w.line("    if (%s==0 && %s==1 && %s>1 && depth<63 && ports &&", ix, step, end)
	w.line("        %s-%d <= s->fuel/%d &&", end, tail, d.cost)
	w.line("        %s.data && %s.len<=SIZE_MAX/sizeof(float) && (uint64_t)%s<=%s.len &&", x, x, end, x)
	w.line("        %s.data && %s.len<=SIZE_MAX/sizeof(float) && (uint64_t)%s<=%s.len", weights, weights, end, weights)
	first := "k"
	if d.xBase >= 0 {
		first = "(size_t)" + regC(d.xBase) + "+k"
		w.line("        && (uint64_t)%s<=%s.len-(size_t)%s", regC(d.xBase), x, end)
	}
	for i, l := range d.lanes {
		if d.energy && i > 0 {
			break
		}
		// Subtract only after proving the full width fits. No wrapping sum.
		w.line("        && (uint64_t)%s<=%s.len-(size_t)%s", regC(l.base), weights, end)
	}
	w.line("    ) {")
	w.line("        const size_t n=(size_t)(%s-%d);", end, tail)
	checks := make([]string, len(d.lanes))
	for i, l := range d.lanes {
		w.line("        double a%d=%s;", i, regC(l.sum))
		checks[i] = fmt.Sprintf("isfinite(a%d)", i)
	}
	w.line("        for(size_t k=0;k<n;++k){")
	w.line("            const double v=(double)%s.data[%s];", x, first)
	if d.energy {
		w.line("            const double w=(double)%s.data[(size_t)%s+k];", weights, regC(d.lanes[0].base))
		w.line("            const double plus=v+w, minus=v-w;")
		w.line("            a0+=plus*plus;")
		w.line("            a1+=minus*minus;")
	} else {
		for i, l := range d.lanes {
			w.line("            a%d+=v*(double)%s.data[(size_t)%s+k];", i, weights, regC(l.base))
		}
	}
	w.line("        }")
	// A non-finite input, product, or sum cannot become finite after more
	// additions under the required precise IEEE mode. On failure replay the
	// original loop with all its original register, line and fuel checks.
	w.line("        if (%s) {", strings.Join(checks, " && "))
	for i, l := range d.lanes {
		w.line("            %s=a%d;", regC(l.sum), i)
	}
	w.line("            %s=(int64_t)n;", ix)
	w.line("            s->fuel-=(int64_t)n*%d;", d.cost)
	w.line("        }")
	w.line("    }")
}
