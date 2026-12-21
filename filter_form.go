// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

// Detect absolute symmetric five-tap filters over consecutive integer samples.
// Called only for an independent map/reduction after the caller has
// identified each valid load. Runtime bounds remain the caller's job.
func recognizeFilter(body []instruction, loads map[int]string, idx, result int) (int, int64, int64, bool) {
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
				return 0, 0, 0, false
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
					return 0, 0, 0, false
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
				return 0, 0, 0, false
			}
			if p.w[0] < 0 {
				p, n = n, p
			}
			for j := range p.w {
				if p.w[j] != -n.w[j] {
					return 0, 0, 0, false
				}
			}
			k, m := -p.w[1], p.w[2]
			src, found := first[p.v]
			if !found || k < 1 || k > 16 || m < 0 || 2*k+2+m > 64 || p.w != (poly{1, -k, m, -k, 1}) {
				return 0, 0, 0, false
			}
			return src, k, m, true
		}
	}
	return 0, 0, 0, false
}
