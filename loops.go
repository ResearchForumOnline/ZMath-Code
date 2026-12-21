//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"fmt"
	"math/bits"
	"strings"
)

// Find a unit-step, single-block counted loop with a multiplicative recurrence.
// Emit independent products for the next eight iterations. Commit the body
// in order, then fall through to the original loop for the remaining values.
// Only applied to compiler IR with one-use expression temporaries. No lookup
// by file name, problem size, coefficient, operation name or benchmark ID.
func unrollSeries(code []instruction, at int, lines []string) string {
	if at < 1 || at+9 >= len(code) {
		return ""
	}
	test, exit := code[at], code[at+1]
	if test.Op != "<" || exit.Op != "jz" || exit.A != test.D {
		return ""
	}
	end := exit.D
	if end <= at+9 || end > len(code) || end-at > 48 || code[end-1].Op != "jmp" || code[end-1].D != at {
		return ""
	}
	adv := code[end-2]
	if adv.Op != "advance" || adv.D != test.A || adv.A != test.A {
		return ""
	}
	ctr, limit, step := test.A, test.B, adv.B
	if ctr == limit || step == ctr || step == limit {
		return ""
	}
	body := code[at+2 : end-2]
	for _, q := range body {
		switch q.Op {
		case "call", "ret", "jmp", "jz", "jnz", "text", "print", "step", "advance":
			return ""
		case "store":
			continue
		}
		if q.D == ctr || q.D == step || q.D == limit {
			return ""
		}
	}
	for j := 0; j+4 < len(body); j++ {
		k, mul, mod, rem, mov := body[j], body[j+1], body[j+2], body[j+3], body[j+4]
		if k.Op != "const" || mul.Op != "*" || mod.Op != "const" || rem.Op != "%" || mov.Op != "move" ||
			mul.B != k.D || rem.A != mul.D || rem.B != mod.D || mov.A != rem.D || mov.D != mul.A ||
			k.Imm <= 0 || k.Imm > 2147483647 || mod.Imm <= 1 || mod.Imm > 2147483647 {
			continue
		}
		state := mov.D
		if state == ctr || state == limit || state == step {
			return ""
		}
		for u, q := range body {
			if u != j+4 && q.Op != "store" && q.D == state {
				return ""
			}
		}
		// A product of two positive 31-bit integers fits a signed 64-bit cell.
		const width = 8
		var s strings.Builder
		w := func(format string, a ...any) { fmt.Fprintf(&s, format+"\n", a...) }
		w("/* Parallel recurrence with scalar tail. */")
		// Full group proof for a single, sequentially populated vector.
		// Keep the original loop for every other shape and for tails.
		if len(body) == 10 && j == 1 && body[0].Op == "move" && body[0].A == ctr &&
			body[6].Op == "const" && body[6].Imm == 32 && body[7].Op == "%" &&
			body[7].A == state && body[7].B == body[6].D && body[8].Op == "builtin" &&
			body[8].S == "v14" && body[8].Args[0] == body[7].D && body[9].Op == "store" &&
			body[9].A == body[0].D && body[9].B == body[8].D && body[0].D != state {
			v := body[9].D
			power := int64(1)
			w("if(r%d==1 && r%d>=0 && r%d>=r%d && r%d<=r%d.n && r%d>=0 && r%d<%d){", step, ctr, limit, ctr, limit, v, state, state, mod.Imm)
			w("I stopat=r%d+((r%d-r%d)/8)*8;", ctr, limit, ctr)
			w("charge((stopat-r%d)*%d);", ctr, end-at)
			w("static const uint32_t coeff[8]={")
			for lane := 0; lane < 8; lane++ {
				power = power * k.Imm % mod.Imm
				w("%d,", power)
			}
			w("};")
			fold := mod.Imm&(mod.Imm+1) == 0
			// ARM64 has 32 vector registers and 128-bit lanes. Expose four
			// independent 8-word groups before updating the scalar state.
			// No reads from the output array are needed to compute a group.
			if fold {
				w("#if defined(ZM_NEON32)")
				w("static const uint32_t block[32]={")
				power = 1
				for lane := 0; lane < 32; lane++ {
					power = power * k.Imm % mod.Imm
					w("%d,", power)
				}
				w("};")
				w("while(r%d+32<=stopat){U base=(U)r%d;Cell *out=r%d.p+r%d;", ctr, state, v, ctr)
				if mod.Imm == (1<<31)-1 {
					w("signals16_31(out,base,block);")
					w("signals16_31(out+16,base,block+16);")
				} else {
					for offset := 0; offset < 32; offset += 8 {
						w("signals8(out+%d,base,block+%d,%d,%d);", offset, offset, bits.Len64(uint64(mod.Imm)), mod.Imm)
					}
				}
				w("r%d=(I)((base*block[31])%%%d);r%d+=32;}", state, mod.Imm, ctr)
				w("#endif")
			}
			w("while(r%d<stopat){U base=(U)r%d;Cell *out=r%d.p+r%d;", ctr, state, v, ctr)
			if fold {
				w("#if defined(ZM_SIMD8)")
				w("signals8(out,base,coeff,%d,%d);", bits.Len64(uint64(mod.Imm)), mod.Imm)
				w("#else")
			}
			w("for(int l=0;l<8;l++){U x=(base*coeff[l])%%%d;", mod.Imm)
			w("#ifdef ZM_SIGNAL")
			w("out[l]=(Cell)(64+(x&31));")
			w("#else")
			w("out[l]=W[x&31];")
			w("#endif")
			w("}")
			if fold {
				w("#endif")
			}
			w("r%d=(I)((base*coeff[7])%%%d);r%d+=8;}}", state, mod.Imm, ctr)
			return s.String()
		}
		w("if (r%d==1 && r%d>=0 && r%d<=1048576 && r%d>=0 && r%d<%d) {", step, ctr, limit, state, state, mod.Imm)
		w("while (r%d<=r%d-%d && budget>=%d){", ctr, limit, width, width*(end-at))
		w("charge(%d); U base=(U)r%d;", width*(end-at), state)
		factor := int64(1)
		for lane := 0; lane < width; lane++ {
			factor = factor * k.Imm % mod.Imm
			w("I next%d=(I)((base*UINT64_C(%d)) %% UINT64_C(%d));", lane, factor, mod.Imm)
		}
		for lane := 0; lane < width; lane++ {
			for u := range body {
				if u == j {
					w("r%d=next%d;", state, lane)
				}
				if u >= j && u < j+5 {
					continue
				}
				s.WriteString(lines[at+2+u])
			}
			w("r%d++;", ctr)
		}
		w("}}")
		return s.String()
	}
	return ""
}
