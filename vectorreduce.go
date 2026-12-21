//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"fmt"
	"strings"
)

// Lift a straight-line map ending in sum += value, optionally followed by
// best = max(best,sum). Nothing here depends on a task, file, data size,
// coefficient or window width. Require a single definition for every temporary,
// no additional loop-carried dependencies, and at least one scalar tail
// iteration to restore every observable temporary. byteLoop checks all addresses
// and charges all iterations before entering either version.
func vectorReduction(body []instruction, loads map[int]string, idx, step int, unit bool) string {
	if len(body) < 5 {
		return ""
	}
	n := len(body)
	defs := map[int]int{}
	for i, q := range body {
		if _, ok := defs[q.D]; ok || q.D < 0 {
			return ""
		}
		defs[q.D] = i
	}
	peak := -1
	if test, mv := body[n-2], body[n-1]; test.Op == "builtin" && test.S == "max" && mv.Op == "move" && mv.A == test.D && test.Args[0] == mv.D {
		if test.Args[1] != body[n-3].D {
			return ""
		}
		peak = mv.D
		n -= 2
	}
	add, set := body[n-2], body[n-1]
	if add.Op != "+" || set.Op != "move" || set.A != add.D || set.D != add.A {
		return ""
	}
	sum := set.D
	// A register with a prior-iteration value other than the reductions is
	// unsupported. Reads of invariant outer registers are safe.
	for i, q := range body[:n-2] {
		check := func(r int) bool { j, ok := defs[r]; return !ok || j < i }
		switch q.Op {
		case "const":
		case "builtin":
			for _, r := range q.Args {
				if !check(r) {
					return ""
				}
			}
		case "move", "neg", "not", "bool", "inv":
			if !check(q.A) {
				return ""
			}
		default:
			if !check(q.A) || !check(q.B) {
				return ""
			}
		}
	}
	// Vectorize a byte sum or a 16-bit input prefix scan. Range propagation
	// below uses conservative absolute maxima and falls back on any unknown.
	typ, maxLane := "zm_short", int64(32767)
	if peak >= 0 {
		typ, maxLane = "zm_int", 2147483647
	}
	var lane strings.Builder
	capAt := map[int]int64{}
	for _, q := range body[:n-2] {
		d := q.D
		a, b := q.A, q.B
		if q.Op == "builtin" && (q.S == "min" || q.S == "max") {
			a, b = q.Args[0], q.Args[1]
		}
		x, ax := capAt[a]
		y, by := capAt[b]
		var e string
		var bound int64
		switch q.Op {
		case "const":
			if q.Imm < -maxLane || q.Imm > maxLane {
				continue
			}
			bound = max(q.Imm, -q.Imm)
			e = fmt.Sprintf("(%s)(%d)", typ, q.Imm)
		case "move", "neg":
			if !ax {
				continue
			}
			bound = x
			e = fmt.Sprintf("v%d", a)
			if q.Op == "neg" {
				e = "-" + e
			}
		case "load":
			if peak >= 0 || loads[d] == "" {
				return ""
			}
			e = "zm_octet_lanes(" + loads[d] + ")"
			bound = 255
		case "builtin":
			if q.S == "u16le" {
				if peak < 0 || loads[d] == "" {
					return ""
				}
				e = "zm_word_lanes(" + loads[d] + ")"
				bound = 65535
			} else if (q.S == "max" || q.S == "min") && ax && by {
				e = fmt.Sprintf("__builtin_elementwise_%s(v%d,v%d)", q.S, a, b)
				bound = max(x, y)
			} else {
				continue
			}
		case "+", "-", "*", "==", "!=":
			if !ax || !by {
				continue
			}
			e = fmt.Sprintf("(v%d%s v%d)", a, q.Op, b)
			bound = x + y
			if q.Op == "*" {
				bound = x * y
			}
			if q.Op == "==" || q.Op == "!=" {
				bound = 1
				e = "-" + e
			}
		default:
			continue
		}
		if bound > maxLane {
			continue
		}
		fmt.Fprintf(&lane, "%s v%d=%s;\n", typ, d, e)
		capAt[d] = bound
	}
	limit, ok := capAt[add.B]
	if !ok || limit == 0 {
		return ""
	}
	var out strings.Builder
	w := func(s string, args ...any) { fmt.Fprintf(&out, s+"\n", args...) }
	if peak < 0 {
		out.WriteString(fiveTap(body[:n-2], loads, idx, step, sum, add.B))
	}
	filtered := out.Len() > 0
	if filtered {
		w("#if defined(ZM_VECTOR) && !defined(ZM_FILTER)")
	} else {
		w("#ifdef ZM_VECTOR")
	}
	if peak < 0 {
		// The complete horizontal sum including every lane fits int32.
		w("if(r%d==1 && repeat>ZM_S && repeat<=%d){", step, 2147483647/limit)
		w("zm_sum local={0};")
		w("#pragma clang loop unroll_count(4)")
		w("while(repeat>ZM_S){")
		out.WriteString(lane.String())
		w("local+=__builtin_convertvector(v%d,zm_sum);", add.B)
		w("repeat-=ZM_S;r%d+=ZM_S;}", idx)
		w("r%d=(I)((U)r%d+(U)__builtin_reduce_add(local));}", sum, sum)
	} else {
		// Up to half the signed 32-bit range is reserved for the carry.
		group := min(int64(4096), 1073741823/limit)
		if group < 8 {
			return ""
		}
		w("if(r%d==2){", step)
		w("while(repeat>ZM_N && r%d>=-1073741824 && r%d<=1073741823){", sum, sum)
		w("I groups=(repeat-1)/ZM_N;if(groups>%d/ZM_N)groups=%d/ZM_N;", group, group)
		w("zm_int carry=(zm_int)((int32_t)r%d), high=(zm_int)INT32_MIN;", sum)
		w("repeat-=groups*ZM_N;")
		w("for(I group=0;group<groups;group++){")
		out.WriteString(lane.String())
		w("zm_int values=carry+zm_prefix(v%d);", add.B)
		w("high=__builtin_elementwise_max(high,values);")
		w("carry=(zm_int)values[ZM_N-1]; r%d+=2*ZM_N;}", idx)
		w("r%d=carry[0];I mx=__builtin_reduce_max(high);if(mx>r%d)r%d=mx;", sum, peak, peak)
		w("}}")
	}
	w("#endif")
	if filtered && unit {
		// A proved step of one leaves at most one filter width.
		// Avoid emitting a second vector loop for that suffix.
		w("#if defined(ZM_FILTER) && defined(__clang__)")
		w("#pragma clang loop vectorize(disable) interleave(disable) unroll(disable)")
		w("#endif")
	}
	return out.String()
}
