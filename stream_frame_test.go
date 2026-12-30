//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"testing"
)

// Build a reference frame bit by bit independently of the optimized packer.
// The checksum starts immediately after the input, before any zero padding.
func bitwisePublicFrame(data []byte) []byte {
	sum := sha256.Sum256(data)
	input := append(bytes.Clone(data), sum[:]...)
	frame := []byte{'Z', '1', '4', 'D', 1}
	frame = binary.BigEndian.AppendUint32(frame, uint32(len(data)))
	for start := 0; start < len(input); start += 5 {
		var block [5]byte
		copy(block[:], input[start:])
		var output [14]byte
		for row := 0; row < 8; row++ {
			index := 0
			for j := 0; j < 5; j++ {
				k := row*5 + j
				index = index*2 + int(block[k/8]>>(7-k%8)&1)
			}
			v := codewords[index]
			for j := 0; j < 14; j++ {
				k := row*14 + j
				output[k/8] |= byte((v>>(13-j))&1) << (7 - k%8)
			}
		}
		frame = append(frame, output[:]...)
	}
	return frame
}

func TestPublicFrameBoundaries(t *testing.T) {
	r := rand.New(rand.NewSource(346591))
	for n := 0; n <= 513; n++ {
		storage := make([]byte, n+40)
		r.Read(storage)
		before := bytes.Clone(storage)
		got := encodeStream(storage[:n])
		if !bytes.Equal(storage, before) {
			t.Fatalf("changed input or spare capacity at %d", n)
		}
		if !bytes.Equal(got, bitwisePublicFrame(storage[:n])) {
			t.Fatalf("changed framing at %d", n)
		}
		decoded, err := decodeStream(got)
		if err != nil || !bytes.Equal(decoded, storage[:n]) {
			t.Fatalf("round trip at %d: %v", n, err)
		}
	}
}

func TestPublicFrameAllCodes(t *testing.T) {
	// Every 10-bit pair of V14 indexes, at each of the four pair positions.
	for pair := uint64(0); pair < 1024; pair++ {
		for pos := 0; pos < 4; pos++ {
			var buf [8]byte
			binary.BigEndian.PutUint64(buf[:], pair<<(pos*10))
			input := buf[3:]
			if !bytes.Equal(encodeStream(input), bitwisePublicFrame(input)) {
				t.Fatalf("pair %d at %d", pair, pos)
			}
		}
	}
}

func TestPublicFrameDamage(t *testing.T) {
	for n := 0; n < 5; n++ {
		data := bytes.Repeat([]byte{0xcc}, n)
		valid := encodeStream(data)
		for i := range valid {
			bad := bytes.Clone(valid)
			bad[i] ^= 1
			if _, err := decodeStream(bad); err == nil {
				t.Fatalf("accepted corruption at %d/%d", n, i)
			}
		}
		if _, err := decodeStream(valid[:len(valid)-1]); err == nil {
			t.Fatalf("accepted partial group at %d", n)
		}
		if _, err := decodeStream(append(valid, 0)); err == nil {
			t.Fatalf("accepted extra byte at %d", n)
		}
	}
}

func BenchmarkPublicFrameEncode(b *testing.B) {
	for _, n := range []int{128, 64 << 10, 1 << 20, maxRaw} {
		b.Run(fmt.Sprintf("size-%d", n), func(b *testing.B) {
			data := make([]byte, n)
			rand.New(rand.NewSource(811)).Read(data)
			b.ReportAllocs()
			b.SetBytes(int64(n))
			for b.Loop() {
				encodeStream(data)
			}
		})
	}
}
