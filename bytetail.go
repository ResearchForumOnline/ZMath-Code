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

// compactByteEntry identifies short dispatchers whose expensive walks
// already live in separate functions. Size hints must stay off loops,
// unclassified callees and user code doing work inside the entry.
func compactByteEntry(code []instruction, ends map[int]bool) bool {
	if len(ends) < 2 || len(code) > 128 {
		return false
	}
	tails := 0
	for pc, op := range code {
		switch op.Op {
		case "call":
			if !ends[op.A] {
				return false
			}
			tails++
		case "jmp", "jz", "jnz":
			if op.D <= pc {
				return false
			}
		case "builtin":
			switch op.S {
			case "len", "bits8", "sad8":
			default:
				return false
			}
		case "load", "store", "within", "advance":
			return false
		}
	}
	return tails >= 2
}
