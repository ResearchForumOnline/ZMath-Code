//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"io"
	"math/rand"
	"testing"
)

func TestPackedWidths(t *testing.T) {
	if fullWidthTiles(nil) || fullWidthTiles(make([]byte, 6)) {
		t.Fatal("incomplete group")
	}
	// Only the high bit of each rank may force width five. Exercise
	// every bit location, including a final tile of one to three groups.
	for m := 5; m <= 20; m += 5 {
		for bit := 0; bit < 8*m; bit++ {
			b := make([]byte, m)
			b[bit/8] = byte(128 >> (bit % 8))
			if fullWidthTiles(b) != (bit%5 == 0) {
				t.Fatal("bit", m, bit)
			}
		}
	}
	r := rand.New(rand.NewSource(83217))
	for n := 5; n <= flowCompact; n += 5 {
		for k := 0; k < 32; k++ {
			b := make([]byte, n)
			r.Read(b)
			if k%2 == 0 {
				pos := 20 * r.Intn((n+19)/20)
				clear(b[pos:min(pos+20, n)])
			}
			ranks := flowExpand(b)
			want := true
			for pos := 0; pos < len(ranks); pos += 32 {
				var mask byte
				for _, x := range ranks[pos:min(pos+32, len(ranks))] {
					mask |= x
				}
				if mask < 16 {
					want = false
				}
			}
			if fullWidthTiles(b) != want {
				t.Fatalf("n=%d case=%d", n, k)
			}
			if want {
				f := flowState{flags: flowFast}
				encoded, err := f.widthBlock(ranks, nil, false)
				if err != nil || len(encoded) <= len(b) || f.prev != b[n-1]&31 {
					t.Fatalf("full width proof failed n=%d case=%d", n, k)
				}
			}
		}
	}
}

func TestFastStoredFollowedByFold(t *testing.T) {
	// Start with a stored frame whose last rank is 31. The next frame
	// compresses to a narrow tile and needs that exact previous value.
	b := make([]byte, flowCompact)
	rand.New(rand.NewSource(32)).Read(b)
	b[len(b)-1] |= 31
	input := append(b, bytes.Repeat([]byte{255}, flowCompact+5)...)
	for _, flags := range []byte{flowFast, flowFast | flowFold, flowFast | flowFold | flowReset} {
		var data, got bytes.Buffer
		if err := encodeFlow(bytes.NewReader(input), &data, flags); err != nil {
			t.Fatal(err)
		}
		if data.Bytes()[9] != 0 {
			t.Fatal("first frame must be stored", flags)
		}
		if flags&flowFold != 0 && data.Bytes()[9+flowCompact+9] != 1 {
			t.Fatal("second frame must be coded", flags)
		}
		if err := decodeFlow(&data, &got); err != nil || !bytes.Equal(got.Bytes(), input) {
			t.Fatal(flags, err)
		}
	}
}

func BenchmarkFastStream(b *testing.B) {
	raw := make([]byte, 1<<20)
	rand.New(rand.NewSource(83217)).Read(raw)
	var stored bytes.Buffer
	if err := encodeFlow(bytes.NewReader(raw), &stored, flowFast); err != nil {
		b.Fatal(err)
	}
	for _, mode := range []string{"pack", "restore"} {
		b.Run(mode, func(b *testing.B) {
			b.SetBytes(int64(len(raw)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				var err error
				if mode == "pack" {
					err = encodeFlow(bytes.NewReader(raw), io.Discard, flowFast)
				} else {
					err = decodeFlow(bytes.NewReader(stored.Bytes()), io.Discard)
				}
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestPackedPairBudget(t *testing.T) {
	r := rand.New(rand.NewSource(52017))
	// Every pair of ranks in all four positions, including cross-byte
	// neighbours. Fill the remaining ranks with perfect mirrors.
	for pos := 0; pos < 4; pos++ {
		for code := 0; code < 1024; code++ {
			a := []byte{0, 31, 7, 24, 31, 0, 16, 15}
			a[2*pos], a[2*pos+1] = byte(code>>5), byte(code&31)
			b := flowProject(a)
			for limit := 1; limit <= 6; limit++ {
				if packedPairsFit(b, limit) != pairsFit(a, limit) {
					t.Fatal(code, pos, limit)
				}
			}
		}
	}
	for count := 8; count <= flowRanks; count += 8 {
		for pct := 0; pct <= 100; pct += 5 {
			a := make([]byte, count)
			for j := 0; j < count; j += 2 {
				a[j] = byte(r.Intn(32))
				a[j+1] = a[j] ^ 31
				if r.Intn(100) < pct {
					a[j+1] ^= byte(1 + r.Intn(31))
				}
			}
			b := flowProject(a)
			size := len(pairEncode(a))
			for _, limit := range []int{len(b), len(b)/2 + 1, size, size + 1, size + 2} {
				if limit > 0 && packedPairsFit(b, limit) != pairsFit(a, limit) {
					t.Fatal(count, pct, limit)
				}
			}
		}
	}
}
