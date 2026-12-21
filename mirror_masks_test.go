// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"math/rand"
	"testing"
)

func TestMirrorMatching(t *testing.T) {
	rng := rand.New(rand.NewSource(1029721))
	for n := 0; n <= 64; n++ {
		for base := 0; base < 16; base++ {
			for _, lit := range []int64{-1, 0, 1, 10, 255, 256, -1 << 63, 1<<63 - 1} {
				v := make([]int64, base+129)
				for i := range v {
					v[i] = int64(rng.Uint64())
					switch rng.Intn(4) {
					case 0:
						v[i] = lit
					case 1:
						v[i] = lit ^ (-1 << 63)
					}
				}
				for _, delta := range []int{0, 1, 64} {
					var eq, diff uint64
					for i := 0; i < n; i++ {
						if v[base+i] == lit {
							eq |= 1 << uint(i)
						}
						if v[base+i] != v[base+delta+i] {
							diff |= 1 << uint(i)
						}
					}
					m := machine{ram: [][]int64{v}, fuel: 2 * int64(n)}
					a := m.callBuiltin("eqmask", 0, int64(base), lit, int64(n))
					b := m.callBuiltin("diffmask", 0, int64(base), int64(base+delta), int64(n))
					var cycles int64
					if n > 0 {
						cycles = 2 * (int64((n+3)/4) + 1)
					}
					if uint64(a) != eq || uint64(b) != diff || m.fuel != 0 || m.auto.byteTerms != 2*int64(n) || m.auto.cycles != cycles {
						t.Fatal(n, base, lit, delta, a, b, eq, diff, m.auto)
					}
				}
			}
		}
	}
}
