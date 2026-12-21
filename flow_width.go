//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import "math/bits"

// Fast moving funnel. A tile is at most 32 successive ranks. Store
// its bit width, then the ranks or folded distances in that width.
// Predictor state crosses tiles and frames, including stored frames.
func (f *flowState) widthBlock(a, encoded []byte, read bool) ([]byte, error) {
	if f.flags&flowReset != 0 {
		f.prev = 0
	}
	s := pairBits{data: encoded}
	if !read {
		s.data = make([]byte, 0, len(a)*5/8+16)
	}
	fold := f.flags&flowFold != 0
	for pos := 0; pos < len(a); pos += 32 {
		tile := a[pos:min(pos+32, len(a))]
		if read {
			w := int(s.get(3))
			if w > 5 || s.bad {
				return nil, errFunnel
			}
			var used byte
			for j := range tile {
				v := byte(s.get(w))
				used |= v
				if fold {
					v = (f.prev + byte(unfoldDistance(v))) & 31
				}
				f.prev = v
				tile[j] = v
			}
			if s.bad || bits.Len8(used) != w {
				return nil, errFunnel
			}
		} else {
			var used byte
			var z [32]byte
			for i, x := range tile {
				v := x
				if fold {
					v = foldDistance(ringDistance(x, f.prev, 31))
				}
				z[i] = v
				used |= v
				f.prev = x
			}
			w := bits.Len8(used)
			s.put(uint64(w), 3)
			if w > 0 {
				for _, x := range z[:len(tile)] {
					s.put(uint64(x), w)
				}
			}
		}
	}
	if read {
		if (s.pos+7)/8 != len(s.data) || s.get((-s.pos)&7) != 0 || s.bad {
			return nil, errFunnel
		}
		return a, nil
	}
	return s.data, nil
}
