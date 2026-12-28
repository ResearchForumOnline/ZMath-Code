//go:build !js && !zmath_runner

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestV14StudioGallery(t *testing.T) {
	w, err := createWorkspace("", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	source := resource("examples/signed.zm")
	entry, err := json.Marshal(map[string]string{"signed": source})
	if err != nil || !bytes.Contains(w.home, entry[1:len(entry)-1]) ||
		!bytes.Contains(w.home, []byte(`<option value="signed">`)) {
		t.Fatal("missing signed V14 example in Studio")
	}
	for _, edit := range []struct{ before, after, want string }{
		{"weight = 5", "weight = -16", "3 x weight = -48"},
		{"weight = 5", "weight = 15", "3 x weight = 45"},
		{"raw = 3629", "raw = 3628", "Invalid V14 word 3628"},
	} {
		program := mustProgram(t, strings.Replace(source, edit.before, edit.after, 1))
		if r := invoke(program, "main", nil, DefaultBudget); !r.OK || !strings.Contains(r.Output, edit.want) {
			t.Fatal(edit, r)
		}
	}
}

func TestV14CLI(t *testing.T) {
	query := func(expectOK bool, args ...string) obj {
		t.Helper()
		var out bytes.Buffer
		err := v14CLI(append(args, "--json"), &out)
		var result obj
		if (err == nil) != expectOK || json.Unmarshal(out.Bytes(), &result) != nil || result["ok"] != expectOK {
			t.Fatalf("%v gave %q, %v", args, out.String(), err)
		}
		if !expectOK && (result["error"] == nil || result["output"] != nil) {
			t.Fatalf("unsafe failure for %v: %v", args, result)
		}
		return result
	}
	for x := -16; x <= 15; x++ {
		a, b := codewords[x&31], codewords[x+16]
		enc := query(true, "encode", strconv.Itoa(x))
		for tag, raw := range map[string]int64{twos5Tag: a, offset16Tag: b} {
			descriptor := enc[tag].(obj)
			if descriptor["raw14"] != float64(raw) || descriptor["bits"] != fmt.Sprintf("0b%014b", raw) {
				t.Fatal(x, tag, enc)
			}
			other, to := b, offset16Tag
			if tag == offset16Tag {
				other, to = a, twos5Tag
			}
			converted := query(true, "convert", tag, strconv.FormatInt(raw, 10))
			if converted["value"] != float64(x) || converted["to"] != to ||
				converted["output"].(obj)["raw14"] != float64(other) {
				t.Fatal(x, tag, converted)
			}
		}
		read := query(true, "inspect", fmt.Sprintf("0b%014b", a))
		if read[twos5Tag] != float64(x) || read[offset16Tag] != float64((x&31)-16) ||
			read["payload"] != float64(x&31) || read["exchanged"].(obj)["raw14"] != float64(b) {
			t.Fatal(x, read)
		}
	}
	for _, args := range [][]string{
		{}, {"encode", "-17"}, {"encode", "16"}, {"encode", "0b00101"}, {"encode", "1+2"},
		{"inspect", "0"}, {"inspect", "3628"}, {"inspect", "0b1"}, {"inspect", "0b000101101110011"},
		{"inspect", "0b0001011011100x"}, {"inspect", "-1"}, {"inspect", "16384"},
		{"convert", "automatic", "3629"}, {"convert", "zchip-offset16", "0"},
		{"convert", "7257"}, {"convert", "zmath-twos5", "7257", "extra"}, {"source"},
	} {
		query(false, args...)
	}
	var output bytes.Buffer
	if err := v14CLI([]string{"inspect", "3629"}, &output); err != nil ||
		!strings.Contains(output.String(), "zmath-twos5 reads 0") ||
		!strings.Contains(output.String(), "zchip-offset16 reads -16") {
		t.Fatal(output.String(), err)
	}
}

func TestV14SelfCheckAndExport(t *testing.T) {
	if err := v14CLI([]string{"check"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if checkVocabulary(strings.Replace(v14Vocabulary, "00111000101101", "00111000101100", 1)) == nil ||
		checkVocabulary("invalid") == nil {
		t.Fatal("broken vocabulary passed")
	}
	var out bytes.Buffer
	if err := v14CLI([]string{"source"}, &out); err != nil {
		t.Fatal(err)
	}
	p := mustProgram(t, out.String())
	if r := invoke(p, "main", nil, DefaultBudget); !r.OK || r.Value != int64(32) {
		t.Fatal(r)
	}
}

func TestV14BundledPackageAndMixedDot(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		if err := packageCLI(dir, args, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	run("add", "std:zchip_signed")
	lock, err := readLock(dir)
	if err != nil || len(lock.Packages) != 1 || lock.Packages[0].Origin != "std:zchip_signed" {
		t.Fatal(lock, err)
	}
	if err := os.Remove(filepath.Join(dir, lock.Packages[0].file())); err != nil {
		t.Fatal(err)
	}
	run("install")
	run("verify")
	source, err := withPackages(dir, "use zchip_signed\nfn main(x: vec, w: vec) -> i64:\n    return zchip_dot(x, w)\n")
	if err != nil {
		t.Fatal(err)
	}
	p := mustProgram(t, source)
	xs, ws := make([]int64, 0, 1024), make([]int64, 0, 1024)
	var sum int64
	for x := -16; x < 16; x++ {
		for w := -16; w < 16; w++ {
			xs = append(xs, codewords[x&31])
			ws = append(ws, codewords[w+16])
			sum += int64(x * w)
			r := invokeInputs(p, "main", nil, [][]int64{xs, ws}, DefaultBudget)
			if !r.OK || r.Value != sum || ws[len(ws)-1] != codewords[w+16] {
				t.Fatal(x, w, r)
			}
		}
	}
	for _, inputs := range [][][]int64{{{0}, {3629}}, {{3629}, {0}}, {{3629}, {3629, 7257}}} {
		if r := invokeInputs(p, "main", nil, inputs, DefaultBudget); r.OK {
			t.Fatal("invalid vectors accepted", inputs)
		}
	}
	for _, raw := range []string{"-17", "16"} {
		if r := invoke(p, "pack_offset16", []string{raw}, DefaultBudget); r.OK {
			t.Fatal("out-of-range input accepted", raw)
		}
	}
}
