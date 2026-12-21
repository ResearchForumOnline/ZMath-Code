//go:build !js

package main

import (
	"fmt"
	"math/bits"
	"strings"
)

func usesPairDecode(p *program) bool {
	for _, f := range p.Funcs {
		for _, op := range f.Code {
			if op.Op == "builtin" && op.S == "decimal_pair" {
				return true
			}
		}
	}
	return false
}

// Index by separator locations. Right-align each field into three digit
// slots plus a zero. 0x80 pads with zero. Index 8 marks an invalid layout.
func pairShuffleTable() string {
	var buf strings.Builder
	buf.WriteString("#define ZM_PAIR_TABLE 1\nstatic const uint8_t zm_order[256][8]={\n")
	for mask := 0; mask < 256; mask++ {
		pos := [8]int{128, 128, 128, 128, 128, 128, 128, 128}
		first := bits.TrailingZeros8(uint8(mask))
		second := bits.TrailingZeros8(uint8(mask & (mask - 1)))
		if first >= 1 && first <= 3 && second < 8 && second-first >= 2 && second-first <= 4 {
			for k := 0; k < first; k++ {
				pos[3-first+k] = k
			}
			for k := first + 1; k < second; k++ {
				pos[7-second+k] = k
			}
		} else {
			pos[0] = 8
		}
		fmt.Fprintf(&buf, "{%d,%d,%d,%d,%d,%d,%d,%d},\n", pos[0], pos[1], pos[2], pos[3], pos[4], pos[5], pos[6], pos[7])
	}
	buf.WriteString("};\n")
	return buf.String()
}
