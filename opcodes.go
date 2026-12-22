// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

// This order is part of the bytecode format. Keep it static at startup.
var operations = [...]string{
	"const", "move", "itof", "ftoi", "neg", "inv", "not",
	"bool", "text", "print", "step", "load", "store", "jmp",
	"jnz", "jz", "call", "builtin", "ret", "within", "advance",
	"//", "%", "pymod", "&", "|", "^", "<<",
	">>", "+", "-", "*", "/", "<", ">",
	"==", "!=", "<=", ">=", "zmirror", "z+", "z-",
	"z*", "z&", "z|", "z^", "z==", "z!=",
}

func wordsFor(op string) (uint16, uint16) {
	for n, s := range operations {
		if s == op {
			if n < 31 {
				return uint16(codewords[n]), 0
			}
			return uint16(codewords[31]), uint16(codewords[n-31])
		}
	}
	fail(0, "unmapped instruction %s", op)
	return 0, 0
}
func nameFor(a, b uint16) string {
	if a >= 16384 || b >= 16384 {
		return ""
	}
	k := int(decodeTable[a]) - 1
	if k == 31 {
		j := int(decodeTable[b]) - 1
		if j < 0 {
			return ""
		}
		k += j
	} else if b != 0 {
		return ""
	}
	if k < 0 || k >= len(operations) {
		return ""
	}
	return operations[k]
}
