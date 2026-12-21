//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import "math/bits"

// Work modulo a power of two. The negative half-turn owns the tie.
// Distances 0,-1,+1,-2,... become 0,1,2,3,... . Reflection of a
// five-bit index is 31-index. No sign or phase is discarded.
func ringDistance(y, x, mask byte) int {
	half := (int(mask) + 1) / 2
	return ((int(y) - int(x) + half) & int(mask)) - half
}
func foldDistance(d int) byte   { return byte((d << 1) ^ (d >> 31)) }
func unfoldDistance(z byte) int { return int(z>>1) ^ -int(z&1) }
func ringHalf(n int) int {
	if n < 2 {
		return 0
	}
	return 1 << (bits.Len(uint(n-1)) - 1)
}

// Collapse adjacent pairs, then pairs of survivors. Stride doubles at
// each step. An unpaired survivor just continues up. Store details
// from the end so the inverse can expand in breadth-first order.
func ringTree(x []byte, mask byte, mirror bool) []byte {
	a := append([]byte(nil), x...)
	out := make([]byte, len(a))
	if len(a) == 0 {
		return out
	}
	end := len(a)
	for h := 1; h < len(a); h *= 2 {
		end -= (len(a) + h - 1) / (2 * h)
		j := end
		for i := h; i < len(a); i += 2 * h {
			y := a[i]
			if mirror {
				y ^= mask
			}
			d := ringDistance(y, a[i-h], mask)
			if !mirror {
				a[i-h] = (a[i-h] + byte(d>>1)) & mask
			}
			out[j] = foldDistance(d)
			j++
		}
	}
	out[0] = a[0]
	return out
}
func ringExpand(x []byte, mask byte, mirror bool) []byte {
	a := make([]byte, len(x))
	if len(x) == 0 {
		return a
	}
	a[0] = x[0]
	j := 1
	for h := ringHalf(len(x)); h > 0; h /= 2 {
		for i := h; i < len(a); i += 2 * h {
			d := unfoldDistance(x[j])
			j++
			if !mirror {
				a[i-h] = (a[i-h] - byte(d>>1)) & mask
			}
			a[i] = (a[i-h] + byte(d)) & mask
			if mirror {
				a[i] ^= mask
			}
		}
	}
	return a
}

// The archive stores only the narrowing interval's bitstream. Both
// endpoints learn the same counts in the same order. Model zero is
// the coarse distribution. Model one conditions on the angular parent,
// model two also conditions on phase within eight consecutive positions.
type ringCounts [2]uint16

func (p *ringCounts) learn(bit byte) {
	p[bit]++
	if p[0]+p[1] >= 8192 {
		p[0] = (p[0] + 1) / 2
		p[1] = (p[1] + 1) / 2
	}
}

type ringModel struct {
	coarse [32]ringCounts
	parent [32][32]ringCounts
	phase  [8][32][32]ringCounts
}
type ringCoder struct {
	lo, hi, val  uint32
	pending, pos uint
	buf          []byte
	read, failed bool
}

func (r *ringCoder) take() uint32 {
	i := r.pos
	r.pos++
	if i/8 >= uint(len(r.buf)) {
		r.failed = true
		return 0
	}
	return uint32(r.buf[i/8]>>(7-i%8)) & 1
}
func (r *ringCoder) push(b uint32) {
	if r.pos%8 == 0 {
		r.buf = append(r.buf, 0)
	}
	r.buf[r.pos/8] |= byte(b << (7 - r.pos%8))
	r.pos++
}
func (r *ringCoder) settle(b uint32) {
	r.push(b)
	for r.pending > 0 {
		r.push(b ^ 1)
		r.pending--
	}
}

// The high bit is stable when endpoints agree. If a shrinking range
// straddles the halfway mark within the middle two quarters, remove
// the common middle interval and defer its carry.
func (r *ringCoder) step(p uint32, b byte) byte {
	// Integer smoothing can round a rare symbol to zero. Always
	// reserve at least one frequency unit for either continuation.
	p = max(uint32(1), min(uint32(65535), p))
	cut := r.lo + uint32(((uint64(r.hi-r.lo)+1)*uint64(p))>>16)
	if r.read {
		b = 0
		if r.val >= cut {
			b = 1
		}
	}
	if b == 0 {
		r.hi = cut - 1
	} else {
		r.lo = cut
	}
	const half = uint32(1) << 31
	const quarter = half >> 1
	for {
		if (r.lo^r.hi)&half == 0 {
			if !r.read {
				r.settle(r.lo >> 31)
			}
		} else if r.lo&quarter != 0 && r.hi&quarter == 0 {
			r.lo -= quarter
			r.hi -= quarter
			if r.read {
				r.val -= quarter
			} else {
				r.pending++
			}
		} else {
			break
		}
		r.lo <<= 1
		r.hi = r.hi<<1 | 1
		if r.read {
			r.val = r.val<<1 | r.take()
		}
	}
	return b
}
func blend(p ringCounts, back uint32) uint32 {
	return (uint32(p[0])*65536 + back*8) / (uint32(p[0]+p[1]) + 8)
}
func (r *ringCoder) symbol(m *ringModel, i int, a []byte, ref byte, fold bool) {
	// Encode the radius followed by its side. With folding disabled
	// this is a matched arithmetic-coding control on the original rank.
	z := a[i]
	if fold {
		z = foldDistance(ringDistance(z, ref, 31))
	}
	v := 1
	for j := 4; j >= 0; j-- {
		g := &m.coarse[v]
		l := &m.parent[ref][v]
		s := &m.phase[i&7][ref][v]
		p := ((2*uint32(g[0]) + 1) << 15) / (uint32(g[0]+g[1]) + 1)
		b := r.step(blend(*s, blend(*l, p)), (z>>j)&1)
		g.learn(b)
		l.learn(b)
		s.learn(b)
		v = v*2 + int(b)
	}
	if r.read {
		z = byte(v - 32)
		if fold {
			z = (ref + byte(unfoldDistance(z))) & 31
		}
		a[i] = z
	}
}

// Conditioning on both boundaries costs no transmitted model. In
// the cone order the right neighbour already exists on the coarser
// ring. The causal control uses the two previous ranks instead.
type ringSides struct {
	left, right ringModel
	pair        [32][32][32]ringCounts
}

func (r *ringCoder) between(m *ringSides, i int, a []byte, left, right byte) {
	v := 1
	for j := 4; j >= 0; j-- {
		g := &m.left.coarse[v]
		l, q := &m.left.parent[left][v], &m.right.parent[right][v]
		ls, qs := &m.left.phase[i&7][left][v], &m.right.phase[i&7][right][v]
		joint := &m.pair[left][right][v]
		back := ((2*uint32(g[0]) + 1) << 15) / (uint32(g[0]+g[1]) + 1)
		p := (blend(*ls, blend(*l, back)) + blend(*qs, blend(*q, back))) / 2
		b := r.step(blend(*joint, p), (a[i]>>j)&1)
		g.learn(b)
		l.learn(b)
		q.learn(b)
		ls.learn(b)
		qs.learn(b)
		joint.learn(b)
		v = 2*v + int(b)
	}
	if r.read {
		a[i] = byte(v - 32)
	}
}
func (r *ringCoder) sides(a []byte, mode byte) {
	m := new(ringSides)
	r.between(m, 0, a, 0, 0)
	if mode == ringCausal {
		for i := 1; i < len(a) && !r.failed; i++ {
			r.between(m, i, a, a[i-1], a[max(i-2, 0)])
		}
	} else {
		for h := ringHalf(len(a)); h > 0; h /= 2 {
			for i := h; i < len(a) && !r.failed; i += 2 * h {
				right := a[i-h]
				if i+h < len(a) {
					right = a[i+h]
				}
				r.between(m, i, a, a[i-h], right)
			}
		}
	}
}

// Process the root, then right children of successively smaller arcs.
// The left anchor is already known at each fork. Absolute and sequential
// modes provide controls with the same precision and adaptive counts.
func ringStream(a, encoded []byte, read bool, mode byte) ([]byte, bool) {
	r := ringCoder{hi: ^uint32(0), read: read, buf: encoded}
	var m ringModel
	if read {
		for i := 0; i < 32; i++ {
			r.val = r.val<<1 | r.take()
		}
	}
	if len(a) > 0 && (mode == ringCone || mode == ringCausal) {
		r.sides(a, mode)
	} else if len(a) > 0 {
		r.symbol(&m, 0, a, 0, false)
		if mode == ringSequence || mode == ringFolded {
			for i := 1; i < len(a); i++ {
				r.symbol(&m, i, a, a[i-1], mode == ringFolded)
				if r.failed {
					return nil, false
				}
			}
		} else {
			for h := ringHalf(len(a)); h > 0; h /= 2 {
				for i := h; i < len(a); i += 2 * h {
					ref := a[i-h]
					// Both neighbours on the previous ring are known.
					// Predict an interior point halfway along the short arc.
					if mode == ringBridge && i+h < len(a) {
						ref = (ref + byte(ringDistance(a[i+h], ref, 31)>>1)) & 31
					}
					r.symbol(&m, i, a, ref, mode == ringAdaptive || mode == ringBridge)
					if r.failed {
						return nil, false
					}
				}
			}
		}
	}
	if read {
		if r.failed || (r.pos+7)/8 != uint(len(encoded)) {
			return nil, false
		}
		return a, true
	}
	r.pending++
	r.settle(r.lo >> 30)
	// Complete a 32-bit decoder window. These bits are included in sizes.
	for i := 0; i < 30; i++ {
		r.push(0)
	}
	return r.buf, true
}

// Exact mirror chains have no detail bits. At every complete level
// keep one 5-bit rank per pair, checking all pairs before halving.
// The original count and payload size determine the level uniquely
// because ceil(5*n/8) strictly decreases when an even n is halved.
func exactMirrors(a []byte) []byte {
	n := len(a)
	if n < 2 {
		return nil
	}
	stride := 1
	for n > 1 && n%2 == 0 {
		ok := true
		for i := 0; i < len(a); i += stride * 2 {
			if a[i]^a[i+stride] != 31 {
				ok = false
				break
			}
		}
		if !ok {
			break
		}
		stride *= 2
		n /= 2
	}
	if stride == 1 {
		return nil
	}
	b := make([]byte, (5*n+7)/8)
	for i := 0; i < n; i++ {
		k := 5 * i
		v := uint16(a[i*stride]) << (11 - (k & 7))
		b[k/8] |= byte(v >> 8)
		if k&7 > 3 {
			b[k/8+1] |= byte(v)
		}
	}
	return b
}
func expandMirrors(b []byte, count int) ([]byte, error) {
	if count < 2 || len(b) == 0 {
		return nil, errFunnel
	}
	n := count
	for n > 1 && n%2 == 0 {
		n /= 2
		if (5*n+7)/8 == len(b) {
			break
		}
	}
	if n >= count || (5*n+7)/8 != len(b) || b[len(b)-1]&byte((1<<uint(len(b)*8-5*n))-1) != 0 {
		return nil, errFunnel
	}
	a := make([]byte, count)
	step := count / n
	for i := 0; i < n; i++ {
		k := 5 * i
		v := uint16(b[k/8]) << 8
		if k&7 > 3 {
			v |= uint16(b[k/8+1])
		}
		a[i*step] = byte(v>>(11-(k&7))) & 31
	}
	for h := step / 2; h > 0; h /= 2 {
		for i := h; i < count; i += 2 * h {
			a[i] = a[i-h] ^ 31
		}
	}
	return a, nil
}
