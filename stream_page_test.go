//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math/rand"
	"testing"
	"testing/iotest"
)

type cappedReader struct {
	io.Reader
	max int
}

func (r *cappedReader) Read(b []byte) (int, error) {
	if len(b) > r.max {
		r.max = len(b)
	}
	return r.Reader.Read(b)
}

func TestPageReads(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 4, 20447, 20448, 20449, 40927, 40928, 40929, 81921, 327647, 327648, 327649, 1 << 20, maxRaw} {
		data := make([]byte, n)
		rand.New(rand.NewSource(int64(n))).Read(data)
		encoded := encodeStream(data)
		in := &cappedReader{Reader: iotest.HalfReader(bytes.NewReader(encoded))}
		got, e := readDataStream(in)
		if e != nil || !bytes.Equal(got, data) {
			t.Fatalf("short reads at %d: %v", n, e)
		}
		if in.max > 14*65536 {
			t.Fatalf("oversized read %d", in.max)
		}
		for _, cut := range []int{0, 8, 9, len(encoded) - 1} {
			if _, e = readDataStream(bytes.NewReader(encoded[:cut])); e == nil {
				t.Fatalf("truncated frame at %d/%d", n, cut)
			}
		}
		got, e = readDataStream(iotest.DataErrReader(bytes.NewReader(encoded)))
		if e != nil || !bytes.Equal(got, data) {
			t.Fatalf("last data and EOF at %d: %v", n, e)
		}
	}
}

func TestPageReadFailures(t *testing.T) {
	payload := make([]byte, 64000)
	encoded := encodeStream(payload)
	failure := errors.New("source fault")
	for _, at := range []int{0, 8, 9, len(encoded) - 1, len(encoded)} {
		input := io.MultiReader(bytes.NewReader(encoded[:at]), iotest.ErrReader(failure))
		if got, e := readDataStream(input); !errors.Is(e, failure) || got != nil {
			t.Fatalf("lost read error at %d: %v", at, e)
		}
	}
	long := bytes.Clone(encoded[:9])
	binary.BigEndian.PutUint32(long[5:], maxRaw+1)
	if _, e := readDataStream(bytes.NewReader(long)); e == nil {
		t.Fatal("accepted oversized declaration")
	}
	for _, i := range []int{9, 57352, len(encoded) - 1} {
		invalid := bytes.Clone(encoded)
		invalid[i] ^= 128
		if bytesOut, e := readDataStream(bytes.NewReader(invalid)); e == nil || bytesOut != nil {
			t.Fatalf("failure to reject at %d", i)
		}
	}
	// Change the terminal padding to another valid codeword. The checksum
	// still covers exactly the same input, so the padding check must reject it.
	invalid := encodeStream(nil)
	end := len(invalid)
	binary.BigEndian.PutUint16(invalid[end-2:], binary.BigEndian.Uint16(invalid[end-2:])&0xc000|uint16(codewords[1]))
	if _, e := readDataStream(bytes.NewReader(invalid)); e == nil || e.Error() != "invalid V14 padding" {
		t.Fatalf("nonzero padding: %v", e)
	}
}
