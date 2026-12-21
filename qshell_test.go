//go:build !js

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCircuitShell(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "first circuit.zq")
	var out bytes.Buffer
	input := "h 0\ncx 0 1\nshots 100\nbad 1\nsave " + dest + "\nundo\nprobs\nsave " + dest + "\ncode\nrun\nreset\ndigit\nexit\n"
	if e := circuitShell(strings.NewReader(input), &out); e != nil {
		t.Fatal(e)
	}
	p, e := os.ReadFile(dest)
	if e != nil || string(p) != "h 0\ncx 0 1\nshots 100\n" {
		t.Fatal(string(p), e)
	}
	for _, s := range []string{"Draft unchanged", "Simulated shots 100", "fn main():", "11   0.5", "Could not save", "Predicted digit 0"} {
		if !strings.Contains(out.String(), s) {
			t.Fatal(s, out.String())
		}
	}
}
