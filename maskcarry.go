//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import "fmt"

// signTriple recognizes H(z XOR H(x XOR y)), where H(t)=t>>63.
// H distributes over XOR and H(H(t))=H(t) even for arbitrary 64-bit
// inputs. The result is H(z XOR x) XOR H(y). Keep intermediate writes
// and the original charges. Only straight-line loop bodies qualify.
type signFlow struct {
	outer, z, x, y int
}

func traceSign(body []instruction, at int) (signFlow, bool) {
	// Locate a reaching definition, following register copies at the
	// position of each copy. An outside definition is unknown.
	origin := func(r, before int) int {
		for j := before - 1; j >= 0; j-- {
			if body[j].D != r {
				continue
			}
			if body[j].Op != "move" {
				return j
			}
			r = body[j].A
		}
		return -1
	}
	sign := func(j int) bool {
		if j < 0 || body[j].Op != ">>" {
			return false
		}
		k := origin(body[j].B, j)
		return k >= 0 && body[k].Op == "const" && body[k].Imm == 63
	}
	stable := func(r, from int) bool {
		// Include the consuming instruction itself in case of aliasing.
		for j := from; j < at; j++ {
			if body[j].D == r {
				return false
			}
		}
		return true
	}
	if !sign(at) {
		return signFlow{}, false
	}
	outer := origin(body[at].A, at)
	if outer < 0 || body[outer].Op != "^" {
		return signFlow{}, false
	}
	z, t := body[outer].A, body[outer].B
	h := origin(t, outer)
	if !sign(h) {
		z, t = t, z
		h = origin(t, outer)
	}
	if !sign(h) || !stable(z, outer) {
		return signFlow{}, false
	}
	inner := origin(body[h].A, h)
	if inner < 0 || body[inner].Op != "^" {
		return signFlow{}, false
	}
	x, y := body[inner].A, body[inner].B
	if !stable(x, inner) || !stable(y, inner) {
		return signFlow{}, false
	}
	return signFlow{outer, z, x, y}, true
}

func signTriple(body []instruction, at int) (string, bool) {
	t, ok := traceSign(body, at)
	if !ok {
		return "", false
	}
	return fmt.Sprintf("r%d=((r%d^r%d)>>63)^(r%d>>63);\n", body[at].D, t.z, t.x, t.y), true
}

// A sign mask s is its own sign expansion. On a complete-block walk
// prove s=0 or -1 on entry, unchanged until a final s=H(z^H(x^s)).
// Then the two local prefixes are independent of the incoming carry.
// Keep all user-visible values and charges. Never assume a CSV alphabet.
func prefixCarry(block []instruction, lines []string, entry map[int]rangeFact) bool {
	n := len(block)
	if n < 3 || block[n-1].Op != "move" || block[n-1].A != block[n-2].D {
		return false
	}
	state := block[n-1].D
	init := entry[state]
	if init.kind != 'c' || (init.n != 0 && init.n != -1) {
		return false
	}
	for _, op := range block[:n-1] {
		if op.D == state {
			return false
		}
	}
	t, ok := traceSign(block, n-2)
	if !ok {
		return false
	}
	if t.x == state {
		t.x, t.y = t.y, t.x
	}
	if t.y != state {
		return false
	}
	// traceSign proves z is live from outer to the final shift, and
	// proves x is live from the earlier XOR through that same point.
	// All targets can advance the carry from the two local sign bits.
	lines[n-2] = fmt.Sprintf("r%d=((r%d^r%d)>>63)^r%d;\n", block[n-2].D, t.z, t.x, state)
	return true
}

// Apply only after prefixCarry proved the entry value and all register
// lifetimes. For a sign mask s, z XOR H(x XOR s) = (z XOR H(x)) XOR s.
// The two local prefixes can then be calculated before s is available.
func localPrefix(block []instruction, lines []string) {
	n := len(block)
	t, ok := traceSign(block, n-2)
	if !ok {
		return
	}
	state := block[n-1].D
	if t.x == state {
		t.x, t.y = t.y, t.x
	}
	if t.y != state {
		return
	}
	lines[t.outer] = fmt.Sprintf("r%d=(r%d^(r%d>>63))^r%d;\n", block[t.outer].D, t.z, t.x, state)
}
