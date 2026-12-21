//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import "fmt"

// Detect absolute symmetric five-tap filters over consecutive bytes.
// Called only for a proven independent map/reduction, after byteLoop has
// checked the complete span of every load. Unknown terms stop inference.
func fiveTap(body []instruction, loads map[int]string, idx, step, sum, result int) string {
	type poly [5]int64
	type value struct {
		v int
		w poly
	}
	addr := map[int]int64{idx: 0}
	lit := map[int]int64{}
	forms := map[int]value{}
	first := map[int]int{}
	for _, q := range body {
		a, oa := forms[q.A]
		b, ob := forms[q.B]
		x, xc := lit[q.A]
		y, yc := lit[q.B]
		off, base := addr[q.A]
		switch q.Op {
		case "const":
			if q.Imm >= -256 && q.Imm <= 256 {
				lit[q.D] = q.Imm
			}
		case "move":
			if base {
				addr[q.D] = off
			}
			if oa {
				forms[q.D] = a
			}
			if xc {
				lit[q.D] = x
			}
		case "load":
			d, ok := addr[q.B]
			if !ok || d < -2 || d > 2 || loads[q.D] == "" {
				return ""
			}
			var w poly
			w[d+2] = 1
			if d == -2 {
				first[q.A] = q.D
			}
			forms[q.D] = value{q.A, w}
		case "neg", "*", "+", "-":
			if q.Op == "+" || q.Op == "-" {
				sign := int64(1)
				if q.Op == "-" {
					sign = -1
				}
				if base && yc {
					addr[q.D] = off + sign*y
				}
				if !oa || !ob || a.v != b.v {
					continue
				}
				for j := range a.w {
					a.w[j] += sign * b.w[j]
				}
			} else {
				if q.Op == "neg" {
					y = -1
					yc = true
				} else if xc && ob {
					a, oa, y, yc = b, true, x, true
				}
				if !oa || !yc {
					continue
				}
				for j := range a.w {
					a.w[j] *= y
				}
			}
			for _, c := range a.w {
				if c < -256 || c > 256 {
					return ""
				}
			}
			forms[q.D] = a
		case "builtin":
			if q.D != result || q.S != "max" {
				continue
			}
			p, ok := forms[q.Args[0]]
			n, other := forms[q.Args[1]]
			if !ok || !other || p.v != n.v {
				return ""
			}
			if p.w[0] < 0 {
				p, n = n, p
			}
			for j := range p.w {
				if p.w[j] != -n.w[j] {
					return ""
				}
			}
			k, m := -p.w[1], p.w[2]
			src, found := first[p.v]
			if !found || k < 1 || k > 16 || m < 0 || 2*k+2+m > 64 || p.w != (poly{1, -k, m, -k, 1}) {
				return ""
			}
			// Leave at least one scalar iteration to set the final temporaries.
			return fmt.Sprintf(`#if defined(ZM_FILTER)
if(r%d==1 && repeat>ZM_FILTER){
    I blocks=(repeat-1)/ZM_FILTER;
    r%d=(I)((U)r%d+zm_filter5(%s,blocks,%d,%d));
    repeat-=blocks*ZM_FILTER; r%d+=blocks*ZM_FILTER;
}
#endif
`, step, sum, sum, loads[src], k, m, idx)
		}
	}
	return ""
}
