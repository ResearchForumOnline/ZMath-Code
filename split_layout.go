//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
)

var layoutError = errors.New("invalid or damaged ZBP1 archive")

const layoutHelp = "zmath funnel split INPUT -o ARCHIVE [METHOD]\nzmath funnel join ARCHIVE -o OUTPUT\nExperimental. 8 MiB limit. The automatic encoder can also emit ZMF1. Keep the source and this decoder. Use split help for available methods."

var layouts = []string{"compact", "compact-zip", "planes", "tile256", "tile4096", "xor", "delta", "two-low", "lanes4", "lanes8", "delta4", "delta8", "lag-planes", "lag-model", "planes8"}

// Transpose 8 rows of 8 little-endian bits. Each butterfly exchanges a
// different pair of row/column coordinate bits. This is its own inverse.
func transpose8(v uint64) uint64 {
	t := (v ^ (v >> 7)) & 0x00aa00aa00aa00aa
	v ^= t ^ (t << 7)
	t = (v ^ (v >> 14)) & 0x0000cccc0000cccc
	v ^= t ^ (t << 14)
	t = (v ^ (v >> 28)) & 0x00000000f0f0f0f0
	return v ^ t ^ (t << 28)
}

// For kind 3 every trailing word must project exactly. The nine header
// bytes, checksum and any padding are retained literally, even on unusual
// but reversible inputs. Only the normal stream decoder validates meaning.
func layoutInput(raw []byte) ringInput {
	if len(raw) > 9 && string(raw[:5]) == dataHeader && (len(raw)-9)%14 == 0 {
		c, err := unpack14(raw[9:], (len(raw)-9)/14*5)
		if err == nil {
			return ringInput{3, 31, raw[:9], c, flowExpand(c)}
		}
	}
	return splitInput(raw, true)
}
func layoutTile(m byte, count int) int {
	if m == 3 {
		return 256
	}
	if m == 4 {
		return 4096
	}
	return max(8, count)
}

// Unused high bits in five-bit input lanes are zero. The final byte in
// each bit plane is padded with zero bits when needed for an ordinary file.
func layoutPlanes(r []byte, bits int, m byte, inverse bool, n int) ([]byte, error) {
	groups := (n + 7) / 8
	length := groups * bits
	if inverse {
		if len(r) != length {
			return nil, layoutError
		}
	} else if len(r) != n {
		return nil, layoutError
	}
	size := length
	if inverse {
		size = groups * 8
	}
	out := make([]byte, size)
	tile := (layoutTile(m, n) + 7) / 8
	for base := 0; base < groups; base += tile {
		g := min(tile, groups-base)
		for i := 0; i < g; i++ {
			first := (base + i) * 8
			z := base*bits + i
			if inverse {
				v := uint64(0)
				for b := 0; b < bits; b++ {
					v |= uint64(r[z+b*g]) << (8 * b)
				}
				binary.LittleEndian.PutUint64(out[first:], transpose8(v))
			} else {
				var v uint64
				if first+8 <= n {
					v = binary.LittleEndian.Uint64(r[first:])
				} else {
					var t [8]byte
					copy(t[:], r[first:])
					v = binary.LittleEndian.Uint64(t[:])
				}
				v = transpose8(v)
				for b := 0; b < bits; b++ {
					out[z+b*g] = byte(v >> (8 * b))
				}
			}
		}
	}
	if inverse {
		for _, v := range out[n:] {
			if v != 0 {
				return nil, layoutError
			}
		}
		out = out[:n]
	}
	return out, nil
}

// Split a group of eight ranks into two low bits and three high bits.
// Both streams are themselves bit-packed. Only complete V14 groups use it.
func twoLow(data []byte, inverse bool) []byte {
	groups := len(data) / 8
	if inverse {
		groups = len(data) / 5
	}
	at := groups * 2
	if inverse {
		out := make([]byte, groups*8)
		for i := 0; i < groups; i++ {
			lo := binary.LittleEndian.Uint16(data[2*i:])
			j := at + 3*i
			hi := uint32(data[j]) | uint32(data[j+1])<<8 | uint32(data[j+2])<<16
			for k := 0; k < 8; k++ {
				out[8*i+k] = byte(lo>>(2*k))&3 | byte(hi>>(3*k))<<2&28
			}
		}
		return out
	}
	out := make([]byte, groups*5)
	for i := 0; i < groups; i++ {
		var lo uint16
		var hi uint32
		for k := 0; k < 8; k++ {
			v := data[8*i+k]
			lo |= uint16(v&3) << (2 * k)
			hi |= uint32(v>>2) << (3 * k)
		}
		binary.LittleEndian.PutUint16(out[2*i:], lo)
		j := at + 3*i
		out[j], out[j+1], out[j+2] = byte(hi), byte(hi>>8), byte(hi>>16)
	}
	return out
}

// Move interleaved channels together. A differenced mode predicts a
// channel from its previous value and starts each channel at zero.
func layoutLanes(src []byte, width int, delta, inverse bool, mask byte) []byte {
	a := make([]byte, len(src))
	pos := 0
	for j := 0; j < width; j++ {
		prev := byte(0)
		for i := j; i < len(src); i += width {
			if inverse {
				v := src[pos]
				if delta {
					v = (v + prev) & mask
					prev = v
				}
				a[i] = v
			} else {
				v := src[i]
				if delta {
					v = (v - prev) & mask
					prev = src[i]
				}
				a[pos] = v
			}
			pos++
		}
	}
	return a
}

func layoutTransform(x ringInput, m byte) []byte {
	if m <= 1 {
		return x.compact
	}
	if m == 7 {
		return twoLow(x.ranks, false)
	}
	width := 8
	if x.kind != 0 {
		width = 5
	}
	r := x.ranks
	if m == 5 || m == 6 {
		r = make([]byte, len(x.ranks))
		prev := byte(0)
		for i, v := range x.ranks {
			if m == 5 {
				r[i] = v ^ prev
			} else {
				r[i] = (v - prev) & x.mask
			}
			prev = v
		}
	} else if m >= 8 {
		r = layoutLanes(r, 4+4*int(m%2), m >= 10, false, x.mask)
		if x.kind != 0 {
			return flowProject(r)
		}
		return r
	}
	b, _ := layoutPlanes(r, width, m, false, len(r))
	return b
}

// A predictable stride is chosen once from a fixed prefix. All candidates
// are scored on the very same positions. Ties favour shorter distances.
func layoutLag(data []byte, mask byte) int {
	end := min(4160, len(data))
	best, low := 1, 1<<30
	for h := 1; h <= 64; h++ {
		total := 0
		for i := 64; i < end; i++ {
			d := (data[i] - data[i-h]) & mask
			total += int(min(d, (-d)&mask))
		}
		if total < low {
			best, low = h, total
		}
	}
	return best
}

func layoutPayload(x ringInput, m byte) []byte {
	if m == 12 || m == 13 || m == 14 {
		width := 8
		if x.kind != 0 {
			width = 5
		}
		if m == 14 {
			r := layoutLanes(x.ranks, 8, false, false, x.mask)
			b, _ := layoutPlanes(r, width, m, false, len(r))
			return ringZip(b)
		}
		lag := layoutLag(x.ranks, x.mask)
		if m == 13 {
			r := layoutLanes(x.ranks, lag, false, false, x.mask)
			payload := ringPayload(ringInput{mask: 31, ranks: r}, ringFolded)
			return append([]byte{byte(lag)}, payload...)
		}
		r := make([]byte, len(x.ranks))
		for i, v := range x.ranks {
			prev := byte(0)
			if i >= lag {
				prev = x.ranks[i-lag]
			}
			r[i] = foldDistance(ringDistance(v, prev, x.mask))
		}
		b, _ := layoutPlanes(r, width, m, false, len(r))
		return append([]byte{byte(lag)}, ringZip(b)...)
	}
	b := layoutTransform(x, m)
	if m == 0 {
		return b
	}
	return ringZip(b)
}
func layoutFrame(raw []byte, x ringInput, m byte, payload []byte) []byte {
	f := ringFrame(raw, x, m, payload)
	copy(f, "ZBP1")
	binary.LittleEndian.PutUint32(f[len(f)-4:], crc32.ChecksumIEEE(f[:len(f)-4]))
	return f
}

// Explicit modes always build a complete frame, including expansions, so
// experimental comparisons cannot quietly replace a losing method.
func layoutPack(raw []byte, method string) ([]byte, error) {
	if len(raw) > funnelLimit {
		return nil, errors.New("split limit is 8 MiB")
	}
	x := layoutInput(raw)
	if method == "rapid" {
		return layoutRapid(raw, x), nil
	}
	if method != "auto" {
		for i, s := range layouts {
			if method == s && ((i != 7 && i != 13) || x.kind != 0) {
				return layoutFrame(raw, x, byte(i), layoutPayload(x, byte(i))), nil
			}
		}
		return nil, errors.New("unavailable split method for this input")
	}
	best, err := funnelPack(raw)
	if err != nil {
		return nil, err
	}
	for i := range layouts {
		if i <= 1 && x.kind != 3 || (i == 7 || i == 13) && x.kind == 0 {
			continue
		}
		b := layoutPayload(x, byte(i))
		if len(b)+frameCost+len(x.prefix) < len(best) {
			best = layoutFrame(raw, x, byte(i), b)
		}
	}
	return best, nil
}

// Score only a prefix to avoid paying for every full-size encoder.
// Predictions can miss a change of distribution. Check against storing the
// exact compact bytes before returning, even if the prefix was promising.
func layoutRapid(data []byte, x ringInput) []byte {
	s := x
	const budget = 16384
	subset := len(x.ranks) > budget
	if subset {
		s.ranks = s.ranks[:budget]
		if s.kind == 0 {
			s.compact = s.ranks
		} else {
			s.compact = x.compact[:budget/8*5]
		}
	}
	mode, chosen := byte(0), s.compact
	for _, m := range []byte{1, 9, 12} {
		if m != 1 && (x.kind == 3 || len(s.ranks) < 64) {
			continue
		}
		payload := layoutPayload(s, m)
		if len(payload) < len(chosen) {
			mode, chosen = m, payload
		}
	}
	if subset {
		chosen = layoutPayload(x, mode)
		if len(chosen) >= len(x.compact) {
			mode, chosen = 0, x.compact
		}
	}
	return layoutFrame(data, x, mode, chosen)
}

func layoutUnpack(f []byte) ([]byte, error) {
	if len(f) >= 4 && string(f[:4]) == "ZMF1" {
		return funnelUnpack(f)
	}
	if len(f) < frameCost || len(f) > 2*funnelLimit+frameCost || string(f[:4]) != "ZBP1" {
		return nil, layoutError
	}
	le := binary.LittleEndian
	stop := len(f) - 4
	if crc32.ChecksumIEEE(f[:stop]) != le.Uint32(f[stop:]) {
		return nil, layoutError
	}
	k, m := f[4], f[5]
	n := int(le.Uint32(f[6:10]))
	if k > 3 || int(m) >= len(layouts) || n < 0 || n > funnelLimit || (m == 7 || m == 13) && k == 0 {
		return nil, layoutError
	}
	prefix := 0
	if k >= 2 {
		prefix = 9
		expected := publicHeader
		if k == 3 {
			expected = dataHeader
		}
		if stop < 23 || string(f[14:19]) != expected {
			return nil, layoutError
		}
	}
	count, compact, width, mask := n, n, 8, byte(255)
	if k != 0 {
		if n <= prefix || (n-prefix)%14 != 0 {
			return nil, layoutError
		}
		count = (n - prefix) / 14 * 8
		compact = count / 8 * 5
		width = 5
		mask = 31
	}
	length := compact
	if m >= 2 && m <= 6 || m == 12 || m == 14 {
		length = (count + 7) / 8 * width
	}
	b := f[14+prefix : stop]
	var err error
	lag := 0
	if m == 12 || m == 13 {
		if len(b) < 1 || b[0] < 1 || b[0] > 64 {
			return nil, layoutError
		}
		lag = int(b[0])
		b = b[1:]
	}
	if m != 0 && m != 13 {
		b, err = ringUnzip(b, length)
	}
	if err != nil || (m != 13 && len(b) != length) {
		return nil, layoutError
	}
	if m >= 2 {
		switch {
		case m == 13:
			r, ok := ringStream(make([]byte, count), b, true, ringFolded)
			if !ok {
				return nil, layoutError
			}
			b = layoutLanes(r, lag, false, true, mask)
		case m == 12 || m == 14:
			b, err = layoutPlanes(b, width, m, true, count)
			if err != nil {
				return nil, err
			}
			if m == 14 {
				b = layoutLanes(b, 8, false, true, mask)
			} else {
				for i, v := range b {
					prev := byte(0)
					if i >= lag {
						prev = b[i-lag]
					}
					b[i] = (prev + byte(unfoldDistance(v))) & mask
				}
			}
		case m == 7:
			b = twoLow(b, true)
		case m >= 8:
			if k != 0 {
				b = flowExpand(b)
			}
			b = layoutLanes(b, 4+4*int(m%2), m >= 10, true, mask)
		default:
			b, err = layoutPlanes(b, width, m, true, count)
			if err != nil {
				return nil, err
			}
			if m == 5 || m == 6 {
				prev := byte(0)
				for i, v := range b {
					if m == 5 {
						v ^= prev
					} else {
						v = (v + prev) & mask
					}
					b[i] = v
					prev = v
				}
			}
		}
		if k != 0 {
			b = flowProject(b)
		}
	}
	if k != 0 {
		b = pack14(b)
	}
	if prefix > 0 {
		b = append(bytes.Clone(f[14:23]), b...)
	}
	if len(b) != n || crc32.ChecksumIEEE(b) != le.Uint32(f[10:14]) {
		return nil, layoutError
	}
	if m == 0 && k == 0 {
		b = bytes.Clone(b)
	}
	return b, nil
}
func layoutCLI(a []string, out io.Writer) error {
	if len(a) == 1 || len(a) == 2 && (a[1] == "help" || a[1] == "--help") {
		fmt.Fprintln(out, layoutHelp)
		fmt.Fprintln(out, "Methods", append([]string{"auto", "rapid"}, layouts...))
		return nil
	}
	if len(a) < 4 || len(a) > 5 || len(a) == 5 && a[0] != "split" || a[2] != "-o" || a[3] == "" || a[3] == "-" {
		return errors.New(layoutHelp)
	}
	raw, err := readPath(a[1], 2*funnelLimit+frameCost)
	if err != nil {
		return err
	}
	var result []byte
	frame := raw
	if a[0] == "join" {
		result, err = layoutUnpack(raw)
	} else {
		method := "auto"
		if len(a) == 5 {
			method = a[4]
		}
		result, err = layoutPack(raw, method)
		if err == nil {
			round, e := layoutUnpack(result)
			if e != nil || !bytes.Equal(raw, round) {
				return errors.New("split round trip failed")
			}
		}
		frame = result
	}
	if err != nil {
		return err
	}
	if err = writeNew(a[3], result, os.FileMode(0600)); err != nil {
		return err
	}
	mode := layouts
	if string(frame[:4]) == "ZMF1" {
		mode = ringNames
	}
	fmt.Fprintf(out, "%s | %s | %s | %d to %d bytes\n", a[0], frame[:4], mode[frame[5]], len(raw), len(result))
	return nil
}
