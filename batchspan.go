//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"fmt"
	"strings"
)

// Hoist a series of constant-width dot products sharing their left-hand
// side. The right inputs are base + small nonnegative constant. Inputs,
// base, and the left offset must stay invariant in this straight-line region.
// Modular wrap may make some otherwise invalid offsets individually valid,
// so preserve a full fallback for every unproven case.
func groupProducts(code []instruction, start map[int]bool, lines []string) {
	type value struct {
		base   int
		offset int64
		pc     int
	}
	expr := map[int]value{}
	last := map[int]int{}
	for i, q := range code {
		if start[i] {
			clear(expr)
			clear(last)
		}
		get := func(k int) value {
			if a, ok := expr[k]; ok && (a.base < 0 || last[a.base] <= a.pc) {
				return a
			}
			return value{k, 0, i}
		}
		if q.Op == "builtin" && q.S == "dot8" && strings.Contains(lines[i], "=zm_dot8(") {
			v, a := q.Args[0], q.Args[1]
			b, w := get(q.Args[2]), get(q.Args[3])
			if w.base < 0 && w.offset > 0 && w.offset <= 4096 && b.base >= 0 && b.offset >= 0 && b.offset <= maxCells && q.D != b.base && q.D != a && q.D != v {
				width, span := w.offset, b.offset+w.offset
				group := []int{i}
				displacements := []int64{b.offset}
				constants := map[int]int64{}
				offsets := map[int]int64{}
				for j := i + 1; j < len(code) && j < i+192 && !start[j]; j++ {
					k := code[j]
					if k.D == b.base || k.D == a || k.D == v || k.D < 0 {
						break
					}
					add := false
					var off int64
					if k.Op == "+" && k.A == b.base {
						off, add = constants[k.B]
					}
					if k.Op == "builtin" && k.S == "dot8" {
						off, ok := offsets[k.Args[2]]
						if k.Args[0] != v || k.Args[1] != a || !ok || off < 0 || off > maxCells || constants[k.Args[3]] != width {
							break
						}
						span = max(span, off+width)
						group = append(group, j)
						displacements = append(displacements, off)
					} else if k.Op != "const" && k.Op != "move" && k.Op != "+" && k.Op != "*" && k.Op != "-" {
						break
					}
					delete(constants, k.D)
					delete(offsets, k.D)
					if k.Op == "const" {
						constants[k.D] = k.Imm
					}
					if add {
						offsets[k.D] = off
					}
				}
				if len(group) > 1 {
					end := group[len(group)-1]
					original := strings.Join(lines[i:end+1], "")
					for _, k := range group {
						lines[k] = strings.Replace(lines[k], "=zm_dot8(ZM_PASS ", "=zm_dot8_core(", 1)
					}
					// Only contiguous groups whose complete spans have already
					// been proven may use the four-output horizontal reduction.
					for g := 0; width == 64 && g+3 < len(group); g += 4 {
						off := displacements[g]
						if displacements[g+1] != off+64 || displacements[g+2] != off+128 || displacements[g+3] != off+192 {
							continue
						}
						for l := 0; l < 4; l++ {
							k := group[g+l]
							lines[k] = fmt.Sprintf("r%d=quad%d.x[%d];\n", code[k].D, g, l)
						}
						k := group[g]
						lines[k] = fmt.Sprintf("zm_quartet quad%d=zm_four(r%d,r%d,r%d+%d);\n", g, v, a, b.base, off) + lines[k]
					}
					fast := strings.Join(lines[i:end+1], "")
					clear(lines[i : end+1])
					cost := width * int64(len(group))
					lines[i] = fmt.Sprintf("/* Shared dot spans */\nif(budget>=%d && zm_span(r%d,(U)r%d,%d) && zm_span(r%d,(U)r%d,%d)){\ncharge(%d);\n%s}else{\n%s}\n", cost, v, a, width-1, v, b.base, span-1, cost, fast, original)
					// Stop here. Earlier analyses must not cross a rewritten region.
					return
				}
			}
		}
		val := value{q.D, 0, i}
		if q.Op == "const" {
			val = value{-1, q.Imm, i}
		}
		if q.Op == "+" {
			rhs := get(q.B)
			if rhs.base < 0 && q.A != q.D {
				val = value{q.A, rhs.offset, i}
			}
		}
		delete(expr, q.D)
		if val.base != q.D {
			expr[q.D] = val
		}
		last[q.D] = i + 1
	}
}
