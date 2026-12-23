// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"math"
	"math/rand/v2"
	"slices"
	"sort"
	"testing"
)

func TestSplitSampler(t *testing.T) {
	const domain = 1 << 53
	const width = 14
	const step = domain >> width
	const tag = 0x5a4d41544851
	rng := rand.New(rand.NewPCG(88406, 190784))
	runs := 0
	for _, n := range []int{4, 8, 32, 128, 512, 2048, 8192, 16384} {
		for typ := 0; typ < 9; typ++ {
			c := make([]float64, n)
			for i := range c {
				switch typ {
				case 0:
					c[i] = float64(i+1) / float64(n)
				case 1:
					c[i] = math.Nextafter(float64(i+1)/float64(n), 0)
				case 2:
					c[i] = math.Nextafter(float64(i+1)/float64(n), 2)
				case 3:
					c[i] = float64((i + 1) / 4)
				case 4:
					c[i] = float64((i+1)*3) * math.SmallestNonzeroFloat64
				case 5:
					c[i] = math.MaxFloat64 * (float64(i+1) / float64(n))
				case 6:
					if i+1 >= n/2 {
						c[i] = 1
					}
				case 7:
					c[i] = float64(rng.Uint64()>>11) / domain
				case 8:
					c[i] = float64(rng.Uint64()>>11) / domain
					if i%2 == 0 {
						c[i] = 0
					}
				}
			}
			sort.Float64s(c)
			total := c[n-1]
			if total <= 0 {
				t.Fatal("bad test")
			}
			seed := rng.Uint64()
			r := rand.NewPCG(seed, tag)
			shots := int64(32769)
			a, b := make([]int64, n), make([]int64, n)
			sampleSplit(c, a, rand.NewPCG(seed, tag), shots, total)
			for range shots {
				val := float64(r.Uint64()>>11) * (1.0 / domain) * total
				if val >= total {
					val = math.Nextafter(total, 0)
				}
				b[sort.Search(n, func(k int) bool { return c[k] > val })]++
			}
			if !slices.Equal(a, b) {
				t.Fatal("different bin", n, typ)
			}
			// Explicitly check both attainable extremes of every direct interval.
			for k := uint64(0); k < 1<<width; k++ {
				start := float64(k*step) * (1.0 / domain) * total
				end := float64((k+1)*step-1) * (1.0 / domain) * total
				if start >= total {
					start = math.Nextafter(total, 0)
				}
				first := sort.Search(n, func(i int) bool { return c[i] > start })
				if end < c[first] && (first != 0 && end < c[first-1] || end < start) {
					t.Fatal("corner", n, typ, k)
				}
			}
			runs++
		}
	}
	t.Log(runs, "cumulative tables checked")
}
