//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"encoding/binary"
	"errors"
	"math/bits"
	"sync"
)

// Only the optional pair codec pays to initialize this table. The largest
// entry C(64,32) is below 2^61. Each rank is zero-based in colex order.
var pairCombinations = sync.OnceValue(func() *[65][65]uint64 {
	c := new([65][65]uint64)
	for n := 0; n <= 64; n++ {
		c[n][0], c[n][n] = 1, 1
		for k := 1; k < n; k++ {
			c[n][k] = c[n-1][k-1] + c[n-1][k]
		}
	}
	return c
})

type pairBits struct {
	data []byte
	pos  int
	bad  bool
}

// Each field uses its low bits first. Never read a byte beyond the frame.
func (s *pairBits) put(x uint64, n int) {
	for n > 0 {
		offset := s.pos & 7
		if offset == 0 {
			s.data = append(s.data, 0)
		}
		take := min(n, 8-offset)
		s.data[s.pos>>3] |= byte(x&((1<<take)-1)) << offset
		s.pos += take
		x >>= take
		n -= take
	}
}
func (s *pairBits) get(n int) uint64 {
	if s.bad || s.pos+n > len(s.data)*8 {
		s.bad = true
		return 0
	}
	var x uint64
	for j := 0; j < n; {
		offset := s.pos & 7
		take := min(n-j, 8-offset)
		x |= uint64((s.data[s.pos>>3]>>offset)&byte((1<<take)-1)) << j
		j += take
		s.pos += take
	}
	return x
}

// On validated ranks, compute the exact number of pair bits before
// encoding. Remaining pairs need at least five bits each. Stop when
// this lower bound cannot beat the current whole-byte frame, even if
// every remaining pair is a perfect mirror. Ties keep the old frame.
func pairsFit(a []byte, limit int) bool {
	if len(a) == 0 || len(a)%2 != 0 || limit <= 0 {
		return false
	}
	used := len(a) / 2 * 5
	budget := (limit - 1) * 8
	if used > budget {
		return false
	}
	c := pairCombinations()
	for len(a) > 0 {
		n := min(64, len(a)/2)
		k := 0
		for j := 0; j < n; j++ {
			if a[2*j]^a[2*j+1] != 31 {
				k++
			}
		}
		used += bits.Len(uint(n)) + bits.Len64(c[n][k]-1) + 5*k
		if used > budget {
			return false
		}
		a = a[2*n:]
	}
	return true
}

// First ranks are free. The mismatches form a k-subset with colex rank
// sum C(position[j],j+1). Store the actual second rank at each mismatch.
func pairEncode(a []byte) []byte {
	if len(a) == 0 || len(a)%2 != 0 {
		return nil
	}
	c := pairCombinations()
	s := pairBits{data: make([]byte, 0, (len(a)*5+7)/8)}
	for len(a) > 0 {
		n := min(64, len(a)/2)
		var rank uint64
		var changed [64]byte
		k := 0
		for j := 0; j < n; j++ {
			x, y := a[2*j], a[2*j+1]
			if x|y > 31 {
				return nil
			}
			s.put(uint64(x), 5)
			if x^y != 31 {
				changed[k] = y
				k++
				rank += c[j][k]
			}
		}
		s.put(uint64(k), bits.Len(uint(n)))
		s.put(rank, bits.Len64(c[n][k]-1))
		for _, y := range changed[:k] {
			s.put(uint64(y), 5)
		}
		a = a[n*2:]
	}
	return s.data
}

func pairDecode(b []byte, count int) ([]byte, error) {
	if count <= 0 || count > funnelLimit || count%2 != 0 || len(b)*8 < count/2*5 {
		return nil, errFunnel
	}
	c := pairCombinations()
	a := make([]byte, count)
	s := pairBits{data: b}
	for base := 0; base < count; {
		n := min(64, (count-base)/2)
		for j := 0; j < n; j++ {
			x := byte(s.get(5))
			a[base+2*j], a[base+2*j+1] = x, x^31
		}
		k := int(s.get(bits.Len(uint(n))))
		if s.bad || k > n {
			return nil, errFunnel
		}
		ways := c[n][k]
		rank := s.get(bits.Len64(ways - 1))
		if s.bad || rank >= ways {
			return nil, errFunnel
		}
		var pos [64]int
		p := n - 1
		for j := k; j > 0; j-- {
			// C(j-1,j)=0 ensures the scan terminates, including k=n.
			for p >= j && c[p][j] > rank {
				p--
			}
			rank -= c[p][j]
			pos[j-1] = base + 2*p + 1
			p--
		}
		for _, i := range pos[:k] {
			v := byte(s.get(5))
			if s.bad || a[i] == v {
				return nil, errFunnel
			}
			a[i] = v
		}
		base += n * 2
	}
	if (s.pos+7)/8 != len(b) || s.get((-s.pos)&7) != 0 || s.bad {
		return nil, errFunnel
	}
	return a, nil
}

// Quick mode makes no entropy-model search. Keep a valid rank stream if
// available, otherwise store plain bytes. Use the same verification on write.
func funnelQuick(data []byte) ([]byte, error) {
	if len(data) > funnelLimit {
		return nil, errors.New("funnel input exceeds 8 MiB")
	}
	x := splitInput(data, false)
	return ringFrame(data, x, ringRaw, x.compact), nil
}

// packedPairsFit applies the same cost bound to groups of eight 5-bit
// ranks, before allocating an expanded block. Adjacent mirrors differ
// in all five bits. Mark the first bit of each all-ones difference and
// count the four independent pairs per group. A partial final group is
// never valid here. Use the regular path if the shape is unfamiliar.
func packedPairsFit(b []byte, limit int) bool {
	if len(b) == 0 || len(b)%5 != 0 || len(b) > flowCompact || limit <= 0 {
		return true
	}
	used, budget := len(b)*4, (limit-1)*8
	if used > budget {
		return false
	}
	c := pairCombinations()
	for len(b) > 0 {
		n := min(16, len(b)/5)
		missing := 4 * n
		for i := 0; i < n; i++ {
			x := uint64(binary.BigEndian.Uint32(b))<<8 | uint64(b[4])
			d := x ^ (x >> 5)
			two := d & (d >> 1)
			hit := two & (two >> 2) & (d >> 4)
			missing -= bits.OnesCount32(uint32(hit) & 0x40100401)
			b = b[5:]
		}
		pairs := 4 * n
		used += bits.Len(uint(pairs)) + bits.Len64(c[pairs][missing]-1) + 5*missing
		if used > budget {
			return false
		}
	}
	return true
}
