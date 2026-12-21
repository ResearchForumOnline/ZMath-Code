//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"fmt"
	"math/bits"
)

// The observable values of a zero-filled vector that only receives V14
// words and one fixed, reversible bit toggle belong to a set of 66 states.
// The representation is private to the emitted program, never a file format.
// Entries 0 and 32 encode an unwritten zero and its toggled counterpart.
// Entries 64..95 and 96..127 encode the 32 codewords and their toggles.
// Prove the invariant over all stores. Any other producer disables the pass.
func signalCells(p *program) (int64, []map[int]string) {
	out := make([]map[int]string, len(p.Funcs))
	var mask int64
	stores := 0
	for j, f := range p.Funcs {
		out[j] = map[int]string{}
		for pc, i := range f.Code {
			if i.Op == "builtin" && i.S == "zhist" {
				return 0, nil
			}
			if i.Op != "store" {
				continue
			}
			if pc == 0 {
				return 0, nil
			}
			stores++
			prev := f.Code[pc-1]
			if prev.D != i.B {
				return 0, nil
			}
			if prev.Op == "builtin" && prev.S == "v14" {
				out[j][pc] = fmt.Sprintf("tagged(r%d)", prev.Args[0])
				continue
			}
			if pc < 3 || prev.Op != "^" {
				return 0, nil
			}
			arg, lit := f.Code[pc-3], f.Code[pc-2]
			if arg.Op != "load" || lit.Op != "const" || lit.D != prev.B || arg.D != prev.A ||
				lit.Imm <= 0 || lit.Imm >= 16384 || bits.OnesCount64(uint64(lit.Imm)) != 1 {
				return 0, nil
			}
			if mask != 0 && mask != lit.Imm {
				return 0, nil
			}
			mask = lit.Imm
			out[j][pc] = fmt.Sprintf("(*cell(r%d,r%d)^32)", arg.A, arg.B)
		}
	}
	if stores == 0 {
		return 0, nil
	}
	if mask == 0 {
		mask = 1
	}
	return mask, out
}
