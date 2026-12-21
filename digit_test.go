//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"math/bits"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestDigitModel(t *testing.T) {
	weights, e := digitWords(digitData)
	if e != nil || len(weights) != 5120 {
		t.Fatal(e)
	}
	if _, e = digitWords(digitData[1:]); e == nil {
		t.Fatal("truncation")
	}
	if _, e = digitWords(digitData + "\x00"); e == nil {
		t.Fatal("extra data")
	}
	for _, index := range []int{0, 1, 15, 16, 253, 511, 3500, 8959} {
		for bit := 0; bit < 8; bit++ {
			changed := []byte(digitData)
			changed[index] ^= 1 << bit
			if _, err := digitWords(string(changed)); err == nil {
				t.Fatal("accepted flipped bit", index, bit)
			}
		}
	}
	checks := 0
	for _, w := range weights {
		for bit := 0; bit < 14; bit++ {
			if decodeWord(w^(1<<bit)) >= 0 {
				t.Fatal("accepted bit change", w, bit)
			}
			checks++
		}
	}
	if checks != 71680 {
		t.Fatal(checks)
	}
	for _, word := range codewords {
		for mask := 1; mask < 16384; mask++ {
			if bits.OnesCount(uint(mask)) <= 5 && decodeWord(word^int64(mask)) >= 0 {
				t.Fatal("valid code after bounded change", word, mask)
			}
		}
	}
	var out bytes.Buffer
	if err := runQ(&out, []string{"digit"}); err != nil || !strings.Contains(out.String(), "Predicted digit 0") || !strings.Contains(out.String(), "10240 V14 products") {
		t.Fatal(out.String(), err)
	}
	for _, v := range [][]string{{"invalid"}, strings.Fields(strings.Repeat("........ ", 8)), strings.Fields(strings.Repeat("..TT.... ", 8))} {
		if runDigit(&out, v) == nil {
			t.Fatal("accepted malformed drawing")
		}
	}
}

// Optional offline check of the exact embedded classifier on the UCI holdout.
// No download occurs here. Provide the published archive explicitly.
func TestOptdigitsHoldout(t *testing.T) {
	path := os.Getenv("ZMATH_DIGITS_ZIP")
	if path == "" {
		t.Skip("set ZMATH_DIGITS_ZIP to run the external holdout")
	}
	data, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != "0d7b054fea010270e9b3f06411c654c5e59547732ad626381980baffe0a23fb0" {
		t.Fatal("unexpected dataset digest")
	}
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		t.Fatal(e)
	}
	test, e := z.Open("optdigits.tes")
	if e != nil {
		t.Fatal(e)
	}
	defer test.Close()
	rows, e := csv.NewReader(test).ReadAll()
	if e != nil || len(rows) != 1797 {
		t.Fatal(e, len(rows))
	}
	p := mustProgram(t, digitSource)
	// Exercise the actual archive transport before the classifier.
	// Keep the independent reference on the original V14 weights.
	archive, e := funnelPack([]byte(digitData))
	if e != nil {
		t.Fatal(e)
	}
	restored, e := funnelUnpack(archive)
	if e != nil || string(restored) != digitData {
		t.Fatal("restored model differs", e)
	}
	original, e := digitWords(digitData)
	if e != nil {
		t.Fatal(e)
	}
	weights, e := digitWords(string(restored))
	if e != nil {
		t.Fatal(e)
	}
	good := 0
	for i, row := range rows {
		if len(row) != 65 {
			t.Fatal(i)
		}
		pixels := make([]int64, 64)
		for j, s := range row[:64] {
			n, e := strconv.Atoi(s)
			if e != nil || n < 0 || n > 16 {
				t.Fatal(i, j, s)
			}
			pixels[j] = codewords[(n-8)&31]
		}
		m, got, err := executeWithVectors(p, p.find("main"), []int64{0, 1}, [][]int64{pixels, weights}, DefaultBudget)
		if err != nil || m.auto.words != 10240 || m.auto.cycles != 2720 {
			t.Fatal(i, err)
		}
		// Independent scalar squared distance with the same tie rule.
		want, best := 10, int64(1<<60)
		for c := 0; c < 80; c++ {
			var dist int64
			for k, x := range pixels {
				d := signed5(decodeWord(x)) - signed5(decodeWord(original[c*64+k]))
				dist += d * d
			}
			if dist < best || dist == best && c%10 < want {
				want, best = c%10, dist
			}
		}
		if int64(want) != got {
			t.Fatal("mismatch", i, got, want)
		}
		if strconv.Itoa(want) == row[64] {
			good++
		}
	}
	t.Logf("Restored model matched all %d reference predictions, %d correct", len(rows), good)
	if good != 1728 {
		t.Fatal(good)
	}
}
