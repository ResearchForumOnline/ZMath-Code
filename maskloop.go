//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"fmt"
	"strings"
)

// maskLoop versions a straight-line loop of fixed-size comparisons. A single
// checked slice covers each group. Prove the address, shift and literal for
// every intrinsic. No assumptions about delimiter meanings or quote state.
func maskLoop(code []instruction, pc int, lines []string, start map[int]bool) string {
	if pc+6 >= len(code) || code[pc].Op != "within" {
		return ""
	}
	t, exit := code[pc], code[pc+1]
	end := exit.D
	if exit.Op != "jz" || exit.A != t.D || end <= pc+5 || end > len(code) || end-pc > 192 ||
		code[end-1].Op != "jmp" || code[end-1].D != pc {
		return ""
	}
	idx, limit, step := t.A, t.B, t.Args[0]
	inc := code[end-2]
	if inc.Op != "advance" || inc.A != idx || inc.D != idx || inc.B != step || idx == limit || step == idx || limit == step {
		return ""
	}
	type match struct {
		offset  int
		literal int64
	}
	constants := map[int]int64{}
	offsets := map[int]int{idx: 0}
	matches := map[int]match{}
	vec, span, cost := -1, 0, end-pc
	body := append([]string{}, lines[pc+2:end-2]...)
	// Keep each assignment intact. Let the C optimizer discard dead
	// comparisons only when the intermediate results are unobservable.
	uses := map[int]int{}
	for _, q := range code[pc+2 : end-2] {
		uses[q.A]++
		uses[q.B]++
		for _, r := range q.Args {
			uses[r]++
		}
	}
	for j, q := range code[pc+2 : end-2] {
		if q.D < 0 || q.D == idx || q.D == limit || q.D == step || q.D == t.D {
			return ""
		}
		off, affine := offsets[q.A]
		n, known := constants[q.B]
		l, one := matches[q.A]
		r, two := matches[q.B]
		delete(offsets, q.D)
		delete(constants, q.D)
		delete(matches, q.D)
		switch q.Op {
		case "move":
			if affine {
				offsets[q.D] = off
			}
		case "const":
			constants[q.D] = q.Imm
		case "+":
			if affine && known && n >= 0 && n <= 4096 && off+int(n) <= 4096 {
				offsets[q.D] = off + int(n)
			}
		case "-", "*", "&", "^", "neg", "inv":
		case ">>", "<<":
			if !known || n < 0 || n > 63 {
				return ""
			}
		case "|":
			if one && two && uses[q.A] == 1 && uses[q.B] == 1 && l.offset == r.offset {
				body[j] = fmt.Sprintf("r%d=zm_either(r%d.p+r%d+%d,%d,%d);\n", q.D, vec, idx, l.offset, l.literal, r.literal)
			}
		case "builtin":
			switch q.S {
			case "eqmask":
				a := q.Args
				if vec < 0 {
					vec = a[0]
				}
				start, ok := offsets[a[1]]
				lit, constant := constants[a[2]]
				if vec != a[0] || !ok || !constant || lit < 0 || lit > 255 || constants[a[3]] != 64 {
					return ""
				}
				span = max(span, start+64)
				cost += 64
				matches[q.D] = match{start, lit}
				body[j] = fmt.Sprintf("r%d=zm_compare_span(r%d,r%d+%d,%d,64,0);\n", q.D, vec, idx, start, lit)
			case "parity64", "popcount", "ctz":
			default:
				return ""
			}
		default:
			return ""
		}
	}
	if vec < 0 {
		return ""
	}
	for _, q := range code[pc+2 : end-2] {
		if q.D == vec {
			return ""
		}
	}
	if end < len(code) && wholeBlocks(code, pc, start, vec) == span {
		pair := pairMaskCounts(code[pc+2:end-2], body)
		carry := prefixCarry(code[pc+2:end-2], body, rangeEntry(code, pc, start, vec))
		if carry {
			localPrefix(code[pc+2:end-2], body)
		}
		// Interleave independent loads and polynomial prefixes across
		// several complete blocks. Cap the expansion on large bodies.
		width := 2
		if end-pc <= 64 && span <= 256 {
			width = 4
		}
		armWidth := min(3, width)
		if pair {
			// A combined count already consumes two 64-byte masks.
			// Keep two iterations in flight without cloning the body four times.
			armWidth = min(2, width)
		}
		avxWidth, wideWidth := width, min(width, 3)
		if pair && carry {
			// The body already contains independent prefix work. A single
			// copy needs no peeled whole-block loop or modulus at entry.
			// Leave the partial slice to the original checked code.
			armWidth, avxWidth, wideWidth = 1, 1, 1
		} else if carry && width == 4 {
			avxWidth = 5
		}
		return fmt.Sprintf(`/* Grouped mask spans. Complete mask blocks. */
{
    I chunks=r%[1]d.n/%[2]d;
    charge(2+chunks*%[3]d);
#if defined(__clang__) && defined(__aarch64__) && defined(__ARM_NEON)
#pragma clang loop unroll_count(%[9]d)
#elif defined(__clang__) && defined(__AVX2__) && !defined(__AVX512BW__)
#pragma clang loop unroll_count(%[10]d)
#elif defined(__clang__) && defined(__AVX2__)
#pragma clang loop unroll_count(%[8]d)
#endif
    for(I k=0;k<chunks;k++){
        r%[4]d=1;
%[5]s        r%[6]d+=%[2]d;
    }
    r%[4]d=0;
    goto L%[7]d;
}
`, vec, span, cost, t.D, strings.Join(body, ""), idx, end, wideWidth, armWidth, avxWidth)
	}
	return fmt.Sprintf(`/* Grouped mask spans. Checked scalar handling of partial blocks. */
if(r%[1]d==%[2]d && r%[3]d>=0 && r%[3]d<r%[4]d && r%[4]d<=r%[5]d.n){
    I chunks=(r%[4]d-r%[3]d)/%[2]d;
    charge(chunks*%[6]d);
#if defined(__clang__) && defined(__AVX2__)
#pragma clang loop unroll_count(2)
#endif
    for(I k=0;k<chunks;k++){
        r%[7]d=1;
%[8]s        r%[3]d+=%[2]d;
    }
}
`, step, span, idx, limit, vec, cost, t.D, strings.Join(body, ""))
}

// Combine two 64-bit counts when their source values are still available.
// Preserve all intermediate results. Sixteen bytes contribute at most 128
// bits to this horizontal sum, so an unsigned byte is sufficient.
func pairMaskCounts(block []instruction, lines []string) bool {
	live := map[int]int{}
	paired := false
	for j, q := range block {
		if q.Op == "+" {
			a, ok := live[q.A]
			b, other := live[q.B]
			if ok && other {
				lines[j] = fmt.Sprintf("#if defined(__aarch64__) && defined(__ARM_NEON)\nr%d=(I)vaddvq_u8(vcntq_u8(vreinterpretq_u8_u64(vcombine_u64(vcreate_u64((U)r%d),vcreate_u64((U)r%d)))));\n#else\n%s#endif\n", q.D, a, b, lines[j])
				paired = true
			}
		}
		for d, x := range live {
			if q.D == d || q.D == x {
				delete(live, d)
			}
		}
		if q.Op == "builtin" && q.S == "popcount" && len(q.Args) == 1 && q.D != q.Args[0] {
			live[q.D] = q.Args[0]
		}
	}
	return paired
}
