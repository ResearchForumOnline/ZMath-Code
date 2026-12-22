//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
)

// One continuous stream owns one predictor. Each complete block is 1024
// five-bit ranks, so phase modulo eight is preserved across boundaries.
// Arithmetic intervals finish per block, but the predictor survives.
const (
	flowRanks   = 1024
	flowCompact = flowRanks / 8 * 5
	flowWords   = flowRanks / 8 * 14
	flowHelp    = "zmath funnel flow INPUT -o OUTPUT [--v14] [--wire-v14] [--fold] [--fast] [--reset]\nzmath funnel unflow INPUT -o OUTPUT\nUse - for a binary pipe. Reserve --v14 for complete groups of eight valid V14 words. --wire-v14 wraps every record in V14. --fold codes circular differences. --fast uses 32-rank tiles. --reset clears history at each block for comparison."
)
const (
	flowInput byte = 1 << iota
	flowWire
	flowFold
	flowReset
	flowFast
)

type flowState struct {
	model ringModel
	prev  byte
	flags byte
	crc   uint32
}

func (f *flowState) advance(a, encoded []byte, read bool) ([]byte, error) {
	if f.flags&flowFast != 0 {
		return f.widthBlock(a, encoded, read)
	}
	if f.flags&flowReset != 0 {
		f.model = ringModel{}
		f.prev = 0
	}
	r := ringCoder{hi: ^uint32(0), read: read, buf: encoded}
	if read {
		for i := 0; i < 32; i++ {
			r.val = r.val<<1 | r.take()
		}
	}
	for i := range a {
		r.symbol(&f.model, i, a, f.prev, f.flags&flowFold != 0)
		if r.failed {
			return nil, errFunnel
		}
		f.prev = a[i]
	}
	if read {
		if (r.pos+7)/8 != uint(len(encoded)) {
			return nil, errFunnel
		}
		return a, nil
	}
	r.pending++
	r.settle(r.lo >> 30)
	for i := 0; i < 30; i++ {
		r.push(0)
	}
	return r.buf, nil
}

func flowExpand(b []byte) []byte {
	a := make([]byte, len(b)/5*8)
	for j := 0; j < len(a); j += 8 {
		v := uint64(binary.BigEndian.Uint32(b))<<8 | uint64(b[4])
		group := a[j : j+8]
		group[0], group[1], group[2], group[3] = byte(v>>35), byte(v>>30)&31, byte(v>>25)&31, byte(v>>20)&31
		group[4], group[5], group[6], group[7] = byte(v>>15)&31, byte(v>>10)&31, byte(v>>5)&31, byte(v)&31
		b = b[5:]
	}
	return a
}
func flowProject(a []byte) []byte {
	b := make([]byte, len(a)/8*5)
	for j := 0; j < len(b); j += 5 {
		_ = a[7]
		upper := uint64(a[0])<<15 | uint64(a[1])<<10 | uint64(a[2])<<5 | uint64(a[3])
		lower := uint64(a[4])<<15 | uint64(a[5])<<10 | uint64(a[6])<<5 | uint64(a[7])
		v := upper<<20 | lower
		binary.BigEndian.PutUint32(b[j:], uint32(v>>8))
		b[j+4] = byte(v)
		a = a[8:]
	}
	return b
}
func flowWrite(w io.Writer, b []byte, wire bool) error {
	if wire {
		b = pack14(b)
	}
	n, e := w.Write(b)
	if e == nil && n != len(b) {
		return io.ErrShortWrite
	}
	return e
}
func flowRead(r io.Reader, n int, wire bool) ([]byte, error) {
	return flowReadInto(r, n, wire, nil)
}

// The plain stream can reuse separate header and payload buffers. Keep
// the two slices disjoint until the checksum has consumed both of them.
func flowReadInto(r io.Reader, n int, wire bool, scratch []byte) ([]byte, error) {
	size := n
	if wire {
		size = (n + 4) / 5 * 14
	}
	if cap(scratch) < size {
		scratch = make([]byte, size)
	}
	b := scratch[:size]
	if _, e := io.ReadFull(r, b); e != nil {
		return nil, errFunnel
	}
	if wire {
		return unpack14(b, n)
	}
	return b, nil
}
func (f *flowState) limit() int {
	if f.flags&flowInput != 0 {
		return flowWords
	}
	return flowCompact
}
func (f *flowState) checksum(header, payload, plain []byte) uint32 {
	for _, p := range [][]byte{header, payload, plain} {
		f.crc = crc32.Update(f.crc, crc32.IEEETable, p)
	}
	return f.crc
}

func encodeFlow(in io.Reader, out io.Writer, flags byte) error {
	if flags >= 32 {
		return errFunnel
	}
	prefix := []byte{'Z', 'M', 'F', '2', flags}
	wire := flags&flowWire != 0
	if err := flowWrite(out, prefix, wire); err != nil {
		return err
	}
	f := flowState{flags: flags, crc: crc32.ChecksumIEEE(prefix)}
	buf := make([]byte, f.limit())
	// A selected coding is never longer than the compact representation.
	// flowWrite consumes this storage before the next record starts.
	storage := make([]byte, 5+flowCompact+4)
	for {
		n, err := io.ReadFull(in, buf)
		if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
			return err
		}
		data := buf[:n]
		var payload []byte
		mode := byte(0)
		if n > 0 {
			if flags&flowInput != 0 {
				if n%14 != 0 {
					return fmt.Errorf("V14 stream ends inside an eight-word group")
				}
				payload, err = unpack14(data, n/14*5)
				if err != nil {
					return err
				}
			} else {
				payload = buf[:(n+4)/5*5]
				clear(payload[n:])
			}
			if flags&(flowFast|flowFold) == flowFast && fullWidthTiles(payload) &&
				(flags&flowInput == 0 || !packedPairsFit(payload, len(payload))) {
				// The same last rank would survive expansion and widthBlock.
				f.prev = payload[len(payload)-1] & 31
			} else {
				a := flowExpand(payload)
				coded, e := f.advance(a, nil, false)
				if e != nil {
					return e
				}
				if len(coded) < len(payload) {
					payload = coded
					mode = 1
				}
				if flags&flowInput != 0 && pairsFit(a, len(payload)) {
					if pairs := pairEncode(a); pairs != nil && len(pairs) < len(payload) {
						payload = pairs
						mode = 2
					}
				}
			}
		}
		header := binary.LittleEndian.AppendUint16(storage[:0], uint16(n))
		header = binary.LittleEndian.AppendUint16(header, uint16(len(payload)))
		header = append(header, mode)
		crc := f.checksum(header, payload, data)
		frame := append(header, payload...)
		frame = binary.LittleEndian.AppendUint32(frame, crc)
		if e := flowWrite(out, frame, wire); e != nil {
			return e
		}
		if n == 0 {
			return nil
		}
	}
}

func decodeFlow(in io.Reader, out io.Writer) error {
	prefix, err := flowRead(in, 5, false)
	if err != nil {
		return err
	}
	wire := string(prefix[:4]) != "ZMF2"
	if wire {
		tail, e := flowRead(in, 9, false)
		if e != nil {
			return e
		}
		prefix, err = unpack14(append(prefix, tail...), 5)
		if err != nil {
			return err
		}
	}
	if string(prefix[:4]) != "ZMF2" || prefix[4] >= 32 || wire != (prefix[4]&flowWire != 0) {
		return errFunnel
	}
	f := flowState{flags: prefix[4], crc: crc32.ChecksumIEEE(prefix)}
	short := false
	var head [14]byte
	var scratch [flowCompact + 4]byte
	for {
		h, e := flowReadInto(in, 5, wire, head[:])
		if e != nil {
			return e
		}
		n, m, mode := int(binary.LittleEndian.Uint16(h)), int(binary.LittleEndian.Uint16(h[2:])), h[4]
		if n > f.limit() || m > flowCompact || mode > 2 || (short && n != 0) {
			return errFunnel
		}
		extra, e := flowReadInto(in, m+4, wire, scratch[:])
		if e != nil {
			return e
		}
		want := binary.LittleEndian.Uint32(extra[m:])
		payload := extra[:m]
		if n == 0 {
			if m != 0 || mode != 0 || want != f.checksum(h, nil, nil) {
				return errFunnel
			}
			var after [1]byte
			if _, e = io.ReadFull(in, after[:]); e != io.EOF {
				return errFunnel
			}
			return nil
		}
		short = n < f.limit()
		size := (n + 4) / 5 * 5
		if f.flags&flowInput != 0 {
			if n%14 != 0 {
				return errFunnel
			}
			size = n / 14 * 5
		}
		if m == 0 || m > size || (mode == 0) != (m == size) {
			return errFunnel
		}
		count := size / 5 * 8
		var compact []byte
		if mode == 1 {
			a, e := f.advance(make([]byte, count), payload, true)
			if e != nil {
				return e
			}
			compact = flowProject(a)
		} else {
			var a []byte
			if mode == 2 {
				if f.flags&flowInput == 0 {
					return errFunnel
				}
				a, e = pairDecode(payload, count)
				if e != nil {
					return e
				}
				compact = flowProject(a)
			} else {
				compact = payload
				if f.flags&flowFast == 0 {
					a = flowExpand(payload)
				}
			}
			// In width mode only the final five bits carry between frames.
			// This also holds when folded distances resume after stored data.
			if f.flags&flowFast != 0 {
				f.prev = compact[len(compact)-1] & 31
			} else if _, e = f.advance(a, nil, false); e != nil {
				return e
			}
		}
		raw := compact
		if f.flags&flowInput != 0 {
			raw = pack14(compact)
		} else {
			for _, v := range compact[n:] {
				if v != 0 {
					return errFunnel
				}
			}
			raw = compact[:n]
		}
		if len(raw) != n || want != f.checksum(h, payload, raw) {
			return errFunnel
		}
		if e = flowWrite(out, raw, false); e != nil {
			return e
		}
	}
}

func flowCLI(a []string, out io.Writer) (err error) {
	if len(a) < 4 || a[2] != "-o" || a[1] == "" || a[3] == "" {
		return fmt.Errorf("%s", flowHelp)
	}
	enc := a[0] == "flow"
	flags := byte(0)
	for _, arg := range a[4:] {
		bit := map[string]byte{"--v14": flowInput, "--wire-v14": flowWire, "--fold": flowFold, "--reset": flowReset, "--fast": flowFast}[arg]
		if !enc || bit == 0 || flags&bit != 0 {
			return fmt.Errorf("%s", flowHelp)
		}
		flags |= bit
	}
	in := os.Stdin
	if a[1] != "-" {
		in, err = os.Open(a[1])
		if err != nil {
			return err
		}
		defer in.Close()
	}
	// Group file syscalls, keeping pipes responsive at frame boundaries.
	// Do not read ahead from stdin or buffer writes to the caller's stdout.
	var reader io.Reader = in
	if a[1] != "-" {
		if info, e := in.Stat(); e == nil && info.Mode().IsRegular() {
			reader = bufio.NewReaderSize(in, 64<<10)
		}
	}
	if a[3] != "-" {
		file, e := os.OpenFile(a[3], os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
		if e != nil {
			return e
		}
		buffer := bufio.NewWriterSize(file, 64<<10)
		out = buffer
		defer func() {
			if err == nil {
				err = buffer.Flush()
			}
			if err == nil {
				err = file.Sync()
			}
			original, _ := file.Stat()
			if e := file.Close(); err == nil {
				err = e
			}
			if err != nil && original != nil {
				if now, e := os.Lstat(a[3]); e == nil && os.SameFile(original, now) {
					_ = os.Remove(a[3])
				}
			}
		}()
	}
	if enc {
		return encodeFlow(reader, out, flags)
	}
	return decodeFlow(reader, out)
}
