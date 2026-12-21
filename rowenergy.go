//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import "fmt"

// rowEnergy recognizes a row walk summing squares of dot products against
// consecutive 64-byte vectors. The row count, starts, accumulator and
// column count are independent. No dependence on function names or data.
func rowEnergy(code []instruction, pc int) string {
	if pc+13 >= len(code) || code[pc].Op != "within" {
		return ""
	}
	t, exit := code[pc], code[pc+1]
	end := exit.D
	if exit.Op != "jz" || exit.A != t.D || end <= pc+7 || end > len(code) || end-pc > 192 ||
		code[end-1].Op != "jmp" || code[end-1].D != pc {
		return ""
	}
	idx, limit, step := t.A, t.B, t.Args[0]
	inc := code[end-2]
	if inc.Op != "advance" || inc.A != idx || inc.D != idx || inc.B != step {
		return ""
	}
	body := code[pc+2 : end-2]
	if len(body) < 19 || (len(body)-3)%8 != 0 || body[0].Op != "move" || body[0].A != idx ||
		body[1].Op != "+" || body[1].B != body[0].D || body[2].Op != "move" || body[2].A != body[1].D {
		return ""
	}
	base, row := body[1].A, body[2].D
	body = body[3:]
	cols := len(body) / 8
	first := body[0].Imm
	if first < 0 || first > maxCells || body[3].Op != "builtin" || body[3].S != "dot8" {
		return ""
	}
	v, sum := body[3].Args[0], body[7].D
	stable := map[int]bool{}
	for _, r := range []int{idx, limit, step, t.D, base, v, sum} {
		if r < 0 || stable[r] {
			return ""
		}
		stable[r] = true
	}
	temps := map[int]bool{}
	for k, q := range code[pc+2 : end-2] {
		if k >= 3 && (k-3)%8 == 7 {
			continue
		}
		if q.D < 0 || stable[q.D] || temps[q.D] {
			return ""
		}
		temps[q.D] = true
	}
	for j := 0; j < cols; j++ {
		s := body[j*8:]
		if s[0].Op != "const" || s[0].Imm != first+int64(j)*64 ||
			s[1].Op != "+" || s[1].A != base || s[1].B != s[0].D ||
			s[2].Op != "const" || s[2].Imm != 64 || s[3].Op != "builtin" || s[3].S != "dot8" ||
			s[4].Op != "move" || s[4].A != s[3].D ||
			s[5].Op != "*" || s[5].A != s[4].D || s[5].B != s[4].D ||
			s[6].Op != "+" || s[6].A != sum || s[6].B != s[5].D ||
			s[7].Op != "move" || s[7].D != sum || s[7].A != s[6].D {
			return ""
		}
		args := s[3].Args
		if args[0] != v || args[1] != row || args[2] != s[1].D || args[3] != s[2].D {
			return ""
		}
	}
	// The array expressions all feed only the sum. Refuse any observable
	// loop-local result (including reuse by an enclosing loop).
	for j, q := range code {
		if j >= pc && j < end {
			continue
		}
		if (q.Op != "call" && temps[q.A]) || temps[q.B] {
			return ""
		}
		for _, r := range q.Args {
			if temps[r] {
				return ""
			}
		}
	}
	// The maximum rows is 16384. Keep the original loop for unproved
	// spans or fuel and for the final false test, which still charges.
	return fmt.Sprintf(`/* Tiled row energy. */
if(r%[1]d==64 && r%[2]d>=0 && r%[2]d<r%[3]d && r%[3]d<=1048576){
    I rows=(r%[3]d-r%[2]d+63)/64;
    U left=(U)r%[4]d+(U)r%[2]d, right=(U)r%[4]d+%[5]d;
    if(budget>=rows*%[6]d && zm_span(r%[7]d,left,64*rows-1) && zm_span(r%[7]d,right,%[8]d)){
        charge(rows*%[6]d);
        r%[9]d=(I)((U)r%[9]d+zm_energy(r%[7]d,left,right,rows,%[10]d));
        r%[2]d+=64*rows;
    }
}
`, step, idx, limit, base, first, end-pc+cols*64, v, cols*64-1, sum, cols)
}
