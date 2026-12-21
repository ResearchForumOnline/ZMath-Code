//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

// The byte ABI exposes the return value and any failure, never the
// fuel left on a successful return. For a loop helper used exactly once,
// as the last operation of the entry, we can pass fuel by value. Including
// the return in the caller's basic block is essential: it must already be
// charged. Reject any second use, non-entry call or branch into the return.
func terminalByteLoops(p *program, entry int) map[int]bool {
	ends := map[int]bool{}
	seen := map[int]bool{}
	for f, g := range p.Funcs {
		if f == entry {
			continue
		}
		for _, op := range g.Code {
			if op.Op == "call" && op.A == entry {
				return nil
			}
		}
	}
	for f, g := range p.Funcs {
		targets := map[int]bool{}
		for _, q := range g.Code {
			switch q.Op {
			case "jmp", "jz", "jnz":
				targets[q.D] = true
			}
		}
		for pc, op := range g.Code {
			if op.Op != "call" {
				continue
			}
			k := op.A
			if seen[k] {
				delete(ends, k)
				continue
			}
			seen[k] = true
			if f != entry || k < 0 || k >= entry || op.D < 0 || pc+1 >= len(g.Code) || targets[pc+1] {
				continue
			}
			ret := g.Code[pc+1]
			callee := p.Funcs[k]
			if ret.Op != "ret" || ret.A != op.D || callee.Params != 1 || callee.Types[0] != "vec" ||
				callee.Result != "i64" || len(callee.Code) < 40 {
				continue
			}
			for j, q := range callee.Code {
				if q.Op == "jmp" && q.D < j {
					ends[k] = true
					break
				}
			}
		}
	}
	return ends
}
