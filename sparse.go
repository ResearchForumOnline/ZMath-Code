//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import "fmt"

// Short leaf-like transforms occur in inner loops. At most one call in
// each inline body prevents exponential expansion of the call graph.
func inlineByteHelper(body []instruction) bool {
	if len(body) > 24 {
		return false
	}
	calls := 0
	for i, op := range body {
		switch op.Op {
		case "call":
			calls++
		case "jmp", "jz", "jnz":
			if op.D <= i {
				return false
			}
		}
	}
	return calls <= 1
}

// sparseSum optimizes "for i in range(...): if a[i]==c: s+=fn(a,i+offset)".
// The read-only ABI forbids stores and output in all callees. Every matching
// position is visited in order. Calls retain their own checks. Charge nine
// instructions per iteration, five more per hit and the usual final test.
// Nonconstant, negative, non-unit, incomplete and unproved spans use normal IR.
func sparseSum(code []instruction, pc int) string {
	if pc < 1 || pc+14 >= len(code) {
		return ""
	}
	b := code[pc : pc+14]
	for j, name := range []string{"<", "jz", "move", "load", "const", "==", "jz", "const", "+", "call", "+", "move", "advance", "jmp"} {
		if b[j].Op != name {
			return ""
		}
	}
	idx, lim, step, vec, acc := b[0].A, b[0].B, b[12].B, b[3].A, b[11].D
	args := b[9].Args
	if b[1].A != b[0].D || b[1].D != pc+14 || b[2].A != idx || b[3].B != b[2].D ||
		b[5].A != b[3].D || b[5].B != b[4].D || b[6].A != b[5].D || b[6].D != pc+12 ||
		b[8].A != b[2].D || b[8].B != b[7].D || len(args) != 2 || args[0] != vec || args[1] != b[8].D ||
		b[10].A != acc || b[10].B != b[9].D || b[11].A != b[10].D || b[12].A != idx ||
		b[12].D != idx || b[13].D != pc || b[4].Imm < 0 || b[4].Imm > 255 {
		return ""
	}
	// Only the induction register and the accumulator may be loop-carried.
	seen := map[int]bool{}
	for _, v := range []int{idx, lim, step, vec, acc, b[0].D, b[2].D, b[3].D, b[4].D, b[5].D, b[7].D, b[8].D, b[9].D, b[10].D} {
		if v < 0 || seen[v] {
			return ""
		}
		seen[v] = true
	}
	return fmt.Sprintf(`
/* Sparse read-only sum. The last iteration stays scalar. */
if(r%[1]d==1 && r%[2]d>=0 && r%[3]d<=r%[4]d.n && r%[3]d>r%[2]d){
    while(r%[3]d-r%[2]d>64){
        I sz=(r%[3]d-r%[2]d-1)&~(I)63;
        if(sz>1024)sz=1024;
        if(budget<sz*14)break;
        uint16_t where[1024]; I hits=0;
        charge(sz*9);
        for(I k=0;k<sz;k+=64){
            U bits=(U)zm_compare_span(r%[4]d,r%[2]d+k,%[5]d,64,0);
            I n=zm_popcount((I)bits);
            where[hits]=(uint16_t)(k+zm_ctz((I)bits));
            bits&=bits-1;
            where[hits+1]=(uint16_t)(k+zm_ctz((I)bits));
            if(n>2){
                bits&=bits-1;
                for(I h=2;h<n;h++){
                    where[hits+h]=(uint16_t)(k+zm_ctz((I)bits));
                    bits&=bits-1;
                }
            }
            hits+=n;
        }
        charge(hits*5);
        for(I k=0;k<hits;k++){
            I pos=(I)((U)r%[2]d+where[k]+UINT64_C(%[6]d));
            I z=f%[7]d(remaining,r%[4]d,pos);
            r%[8]d=(I)((U)r%[8]d+(U)z);
        }
        r%[2]d+=sz;
    }
}
`, step, idx, lim, vec, b[4].Imm, uint64(b[7].Imm), b[9].A, acc)
}
