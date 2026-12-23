//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"strings"
)

const (
	ringRaw byte = iota
	ringDeflate
	ringRanks
	ringMiddle
	ringMirror
	ringWalk
	ringAdaptive
	ringAbsolute
	ringSequence
	ringFolded
	ringBridge
	ringCausal
	ringCone
	ringExact
	ringPairs
)

var ringNames = []string{"stored", "deflate", "rank-deflate", "midpoint", "mirror", "delta", "ring", "tree-rank", "sequential", "sequential-fold", "arc", "two-back", "two-sided", "exact-mirrors", "mirror-subsets"}

const funnelLimit = 8 << 20
const frameCost = 18

var errFunnel = errors.New("invalid or damaged ZMF1 archive")

type ringInput struct {
	kind, mask             byte
	prefix, compact, ranks []byte
}

// The word branch only runs for an exact sequence of eight-word
// groups in the published codebook. Arbitrary files remain bytes.
func funnelInput(data []byte) ringInput { return splitInput(data, true) }

func splitInput(data []byte, expand bool) ringInput {
	raw := ringInput{mask: 255, compact: data, ranks: data}
	kind := byte(1)
	prefix := 0
	if len(data) >= 9 && string(data[:5]) == publicHeader {
		prefix = 9
		kind = 2
	}
	if len(data) <= prefix || (len(data)-prefix)%14 != 0 {
		return raw
	}
	v := data[prefix:]
	compact, err := unpack14(v, len(v)/14*5)
	if err != nil {
		return raw
	}
	if !expand {
		return ringInput{kind, 31, data[:prefix], compact, nil}
	}
	ranks := make([]byte, 0, len(v)/14*8)
	var cur uint32
	var k uint
	for _, b := range compact {
		cur = cur<<8 | uint32(b)
		k += 8
		for k >= 5 {
			k -= 5
			ranks = append(ranks, byte(cur>>k)&31)
		}
	}
	return ringInput{kind, 31, data[:prefix], compact, ranks}
}
func ringZip(b []byte) []byte {
	var buf bytes.Buffer
	w, _ := flate.NewWriter(&buf, flate.DefaultCompression)
	_, _ = w.Write(b)
	_ = w.Close()
	return buf.Bytes()
}
func ringUnzip(b []byte, n int) ([]byte, error) {
	in := bytes.NewReader(b)
	r := flate.NewReader(in)
	out, err := readSized(r, n, min(n, 512<<10))
	if r.Close() != nil || err != nil || len(out) != n || in.Len() != 0 {
		return nil, errFunnel
	}
	return out, nil
}
func ringPayload(x ringInput, mode byte) []byte {
	switch mode {
	case ringRaw:
		return x.compact
	case ringPairs:
		return pairEncode(x.ranks)
	case ringExact:
		return exactMirrors(x.ranks)
	case ringDeflate:
		return ringZip(x.compact)
	case ringRanks:
		return ringZip(x.ranks)
	case ringMiddle, ringMirror:
		return ringZip(ringTree(x.ranks, x.mask, mode == ringMirror))
	case ringWalk:
		w := make([]byte, len(x.ranks))
		var prev byte
		for i, b := range x.ranks {
			w[i] = foldDistance(ringDistance(b, prev, x.mask))
			prev = b
		}
		return ringZip(w)
	default:
		p, _ := ringStream(x.ranks, nil, false, mode)
		return p
	}
}
func ringAllowed(kind, mode byte) bool {
	return kind <= 2 && mode <= ringPairs && (kind != 0 || mode <= ringWalk && mode != ringRanks)
}
func ringFrame(raw []byte, x ringInput, mode byte, chosen []byte) []byte {
	b := make([]byte, 0, frameCost+len(x.prefix)+len(chosen))
	b = append(b, "ZMF1"...)
	b = append(b, x.kind, mode)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(raw)))
	b = binary.LittleEndian.AppendUint32(b, crc32.ChecksumIEEE(raw))
	b = append(b, x.prefix...)
	b = append(b, chosen...)
	return binary.LittleEndian.AppendUint32(b, crc32.ChecksumIEEE(b))
}

// Select by complete stored size, never by deleting a residual. The
// plain DEFLATE and stored routes also compete for an entire V14 file.
func funnelPack(data []byte) ([]byte, error) {
	if len(data) > funnelLimit {
		return nil, errors.New("funnel input exceeds 8 MiB")
	}
	x := funnelInput(data)
	selected, best, mode := x, x.compact, ringRaw
	if x.kind != 0 {
		b := ringZip(data)
		if len(b) < len(best)+len(selected.prefix) {
			selected, best, mode = ringInput{mask: 255, compact: data, ranks: data}, b, ringDeflate
		}
	}
	for m := ringDeflate; m <= ringPairs; m++ {
		if !ringAllowed(x.kind, m) {
			continue
		}
		b := ringPayload(x, m)
		if (m == ringExact || m == ringPairs) && b == nil {
			continue
		}
		if len(b)+len(x.prefix) < len(best)+len(selected.prefix) {
			selected, best, mode = x, b, m
		}
	}
	return ringFrame(data, selected, mode, best), nil
}
func funnelUnpack(data []byte) ([]byte, error) {
	if len(data) < frameCost || len(data) > funnelLimit+frameCost || string(data[:4]) != "ZMF1" {
		return nil, errFunnel
	}
	le := binary.LittleEndian
	end := len(data) - 4
	if le.Uint32(data[end:]) != crc32.ChecksumIEEE(data[:end]) {
		return nil, errFunnel
	}
	kind, mode := data[4], data[5]
	n := int(le.Uint32(data[6:10]))
	if !ringAllowed(kind, mode) || n < 0 || n > funnelLimit {
		return nil, errFunnel
	}
	prefix := 0
	if kind == 2 {
		prefix = 9
		if end < 14+prefix || string(data[14:19]) != publicHeader {
			return nil, errFunnel
		}
	}
	compact, count, mask := n, n, byte(255)
	if kind != 0 {
		if n <= prefix || (n-prefix)%14 != 0 {
			return nil, errFunnel
		}
		compact = (n - prefix) / 14 * 5
		count = (n - prefix) / 14 * 8
		mask = 31
	}
	body := data[14+prefix : end]
	var vals []byte
	var err error
	switch mode {
	case ringRaw:
		if len(body) != compact {
			return nil, errFunnel
		}
		if kind == 0 {
			vals = bytes.Clone(body)
		} else {
			vals = body
		}
	case ringDeflate:
		vals, err = ringUnzip(body, compact)
	case ringPairs:
		vals, err = pairDecode(body, count)
	case ringExact:
		vals, err = expandMirrors(body, count)
	case ringRanks, ringMiddle, ringMirror, ringWalk:
		vals, err = ringUnzip(body, count)
		if err != nil {
			return nil, errFunnel
		}
		if kind != 0 {
			for _, val := range vals {
				if val > 31 {
					return nil, errFunnel
				}
			}
		}
		if mode == ringWalk {
			var prev byte
			for i, z := range vals {
				prev = (prev + byte(unfoldDistance(z))) & mask
				vals[i] = prev
			}
		} else if mode != ringRanks {
			vals = ringExpand(vals, mask, mode == ringMirror)
		}
	default:
		var ok bool
		vals, ok = ringStream(make([]byte, count), body, true, mode)
		if !ok {
			return nil, errFunnel
		}
	}
	if err != nil {
		return nil, errFunnel
	}
	if kind != 0 {
		if mode <= ringDeflate {
			vals = pack14(vals)
		} else {
			// Every non-byte input has a multiple of eight ranks.
			out := make([]byte, n-prefix)
			for i := 0; i < len(out); i += 7 {
				v := uint64(codewords[vals[0]])<<42 | uint64(codewords[vals[1]])<<28 | uint64(codewords[vals[2]])<<14 | uint64(codewords[vals[3]])
				save56(out[i:], v)
				vals = vals[4:]
			}
			vals = out
		}
		if prefix > 0 {
			vals = append(bytes.Clone(data[14:14+prefix]), vals...)
		}
	}
	if len(vals) != n || crc32.ChecksumIEEE(vals) != le.Uint32(data[10:14]) {
		return nil, errFunnel
	}
	return vals, nil
}

const funnelHelp = "zmath funnel pack INPUT -o ARCHIVE.zmf\nzmath funnel quick INPUT -o ARCHIVE.zmf\nzmath funnel unpack ARCHIVE.zmf -o OUTPUT\nExperimental lossless archive for bytes and packed V14 groups. 8 MiB limit. Keeps the input and refuses to overwrite an output. Checksums detect accidental corruption. This is not encryption.\n\n" + flowHelp + "\n\n" + layoutHelp

func funnelCLI(a []string, out io.Writer) error {
	if len(a) > 0 && (a[0] == "split" || a[0] == "join") {
		return layoutCLI(a, out)
	}
	if len(a) > 0 && (a[0] == "flow" || a[0] == "unflow") {
		return flowCLI(a, out)
	}
	if len(a) == 0 || len(a) == 1 && (a[0] == "--help" || a[0] == "help") {
		fmt.Fprintln(out, funnelHelp)
		return nil
	}
	if len(a) != 4 || (a[0] != "pack" && a[0] != "quick" && a[0] != "unpack") || a[2] != "-o" || strings.TrimSpace(a[3]) == "" || a[3] == "-" {
		return errors.New(funnelHelp)
	}
	data, err := readPath(a[1], funnelLimit+frameCost)
	if err != nil {
		return err
	}
	var b []byte
	frame := data
	if a[0] != "unpack" {
		if a[0] == "quick" {
			b, err = funnelQuick(data)
		} else {
			b, err = funnelPack(data)
		}
		frame = b
		if err == nil {
			round, e := funnelUnpack(b)
			if e != nil || !bytes.Equal(data, round) {
				return errors.New("funnel round trip failed")
			}
		}
	} else {
		b, err = funnelUnpack(data)
	}
	if err != nil {
		return err
	}
	if err = writeNew(a[3], b, os.FileMode(0600)); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s | %s | %d to %d bytes\n", a[0], ringNames[frame[5]], len(data), len(b))
	return nil
}
