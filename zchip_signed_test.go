//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"encoding/csv"
	"io"
	"math"
	"os"
	"strconv"
	"testing"
)

const signedBridgePath = "examples/zchip_signed"

func TestZChipSignedWords(t *testing.T) {
	// Build the oracle from the published vocabulary, independently of the
	// VM's sign conversion, valid-word table and packing implementations.
	f, err := os.Open("data/vocabulary.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil || len(rows) != 33 || len(rows[0]) <= 9 || rows[0][9] != "V14" {
		t.Fatal("vocabulary", err)
	}
	var words [32]int64
	for i, row := range rows[1:] {
		w, err := strconv.ParseInt(row[9], 2, 15)
		if err != nil || row[0] != strconv.Itoa(i) {
			t.Fatal("vocabulary row", i, err)
		}
		words[i] = w
	}
	want := make(map[int64]int64)
	for x := -16; x <= 15; x++ {
		twos, offset := words[x&31], words[x+16]
		want[twos] = offset
		want[offset] = twos
	}
	if len(want) != 32 {
		t.Fatal("expected 32 distinct V14 words")
	}
	_, src, err := getLibrary(signedBridgePath)
	if err != nil {
		t.Fatal(err)
	}
	p := mustProgram(t, string(src))
	data, err := artifact(p, nil)
	if err != nil {
		t.Fatal(err)
	}
	compiled, err := loadArtifact(data, nil)
	if err != nil {
		t.Fatal(err)
	}
	for label, program := range map[string]*program{"source": p, "bytecode": compiled} {
		t.Run(label, func(t *testing.T) {
			check := func(raw int64) {
				target, valid := want[raw]
				if !valid {
					target = -1
				}
				for _, entry := range []string{"to_offset16", "from_offset16"} {
					r := invoke(program, entry, []string{strconv.FormatInt(raw, 10)}, DefaultBudget)
					if !r.OK || r.Value != target || r.Output != "" {
						t.Fatalf("%s(%d) want %d, got %+v", entry, raw, target, r)
					}
				}
			}
			for raw := int64(0); raw < 1<<14; raw++ {
				check(raw)
			}
			for _, raw := range []int64{math.MinInt64, -1, 1 << 14, words[0] | (1 << 14), math.MaxInt64} {
				check(raw)
			}
		})
	}
}

func TestZChipSignedPackage(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"add", signedBridgePath}, {"verify"}} {
		if err := packageCLI(dir, args, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	src, err := withPackages(dir, `use zchip_signed
fn main():
    let a = zeros(1)
    let b = zeros(1)
    for i in range(32):
        let x = i - 16
        assert(to_offset16(pack5(x)) == v14(i))
        a[0] = from_offset16(v14(i))
        assert(a[0] == pack5(x))
        assert(signed5(a[0]) == x)
        for j in range(32):
            b[0] = from_offset16(v14(j))
            let product = x * (j - 16)
            clear()
            mac(0, a[0], b[0])
            sync()
            assert(lane(0) == product)
            assert(zdot(a, b) == product)
`)
	if err != nil {
		t.Fatal(err)
	}
	if r := invoke(mustProgram(t, src), "main", nil, DefaultBudget); !r.OK {
		t.Fatal(r)
	}
}
