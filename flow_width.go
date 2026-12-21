//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"encoding/binary"
	"math/bits"
)

// Fast tiles always use groups of eight ranks in a stream. Pack a
// whole group at the current bit offset. Eight w-bit ranks advance
// exactly w bytes even when the preceding header ended mid-byte.
func (s *pairBits) putGroup(v uint64, w int) {
	pos := s.pos >> 3
	if pos+8 > cap(s.data) {
		s.put(v, 8*w)
		return
	}
	p := s.data[:cap(s.data)][pos : pos+8]
	offset := s.pos & 7
	prior := uint64(p[0]) & ((1 << offset) - 1)
	binary.LittleEndian.PutUint64(p, prior|v<<offset)
	s.pos += 8 * w
	s.data = s.data[:(s.pos+7)>>3]
}
func (s *pairBits) getGroup(w int) uint64 {
	pos := s.pos >> 3
	if s.bad || pos+8 > len(s.data) {
		return s.get(8 * w)
	}
	v := binary.LittleEndian.Uint64(s.data[pos:]) >> (s.pos & 7)
	s.pos += 8 * w
	return v
}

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
			mask := byte((1 << w) - 1)
			for j := 0; j < len(tile); {
				m := min(8, len(tile)-j)
				var block uint64
				if m == 8 {
					block = s.getGroup(w)
				} else {
					block = s.get(m * w)
				}
				for k := 0; k < m; k++ {
					v := byte(block) & mask
					block >>= w
					used |= v
					if fold {
						v = (f.prev + byte(unfoldDistance(v))) & 31
					}
					f.prev = v
					tile[j+k] = v
				}
				j += m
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
				j := 0
				for ; j+8 <= len(tile); j += 8 {
					p := z[j : j+8]
					x := uint64(p[0]) | uint64(p[1])<<w
					y := uint64(p[2]) | uint64(p[3])<<w
					t := uint64(p[4]) | uint64(p[5])<<w
					u := uint64(p[6]) | uint64(p[7])<<w
					s.putGroup(x|y<<(2*w)|(t|u<<(2*w))<<(4*w), w)
				}
				for _, x := range z[j:len(tile)] {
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

// Each group of eight 5-bit ranks occupies five bytes, big endian.
// If any high rank bit in every tile is set, each tile needs all five
// bits plus its header. Such a frame cannot beat the stored bytes.
// A false result always defers to the exact encoder.
func fullWidthTiles(b []byte) bool {
	const top = uint32(1<<31 | 1<<26 | 1<<21 | 1<<16 | 1<<11 | 1<<6 | 1<<1)
	if len(b) == 0 || len(b)%5 != 0 {
		return false
	}
	for len(b) >= 20 {
		x := binary.BigEndian.Uint32(b) | binary.BigEndian.Uint32(b[5:]) |
			binary.BigEndian.Uint32(b[10:]) | binary.BigEndian.Uint32(b[15:])
		if x&top == 0 && (b[4]|b[9]|b[14]|b[19])&16 == 0 {
			return false
		}
		b = b[20:]
	}
	if len(b) == 0 {
		return true
	}
	for ; len(b) > 0; b = b[5:] {
		if binary.BigEndian.Uint32(b)&top != 0 || b[4]&16 != 0 {
			return true
		}
	}
	return false
}
