//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import "fmt"

// signTriple recognizes H(z XOR H(x XOR y)), where H(t)=t>>63.
// H distributes over XOR and H(H(t))=H(t) even for arbitrary 64-bit
// inputs. The result is H(z XOR x) XOR H(y). Keep intermediate writes
// and the original charges. Only straight-line loop bodies qualify.
func signTriple(body []instruction, at int) (string, bool) {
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
		return "", false
	}
	outer := origin(body[at].A, at)
	if outer < 0 || body[outer].Op != "^" {
		return "", false
	}
	z, t := body[outer].A, body[outer].B
	h := origin(t, outer)
	if !sign(h) {
		z, t = t, z
		h = origin(t, outer)
	}
	if !sign(h) || !stable(z, outer) {
		return "", false
	}
	inner := origin(body[h].A, h)
	if inner < 0 || body[inner].Op != "^" {
		return "", false
	}
	x, y := body[inner].A, body[inner].B
	if !stable(x, inner) || !stable(y, inner) {
		return "", false
	}
	return fmt.Sprintf("r%d=((r%d^r%d)>>63)^(r%d>>63);\n", body[at].D, z, x, y), true
}
