//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestSplitSafety(t *testing.T) {
	// A plausible first segment followed by a change of distribution.
	data := make([]byte, 100003)
	rng := rand.New(rand.NewPCG(8133, 772))
	for i := 16384; i < len(data); i++ {
		data[i] = byte(rng.Uint32())
	}
	for _, x := range [][]byte{nil, []byte{0, 1}, pack14(data), encodeStream(data), data, make([]byte, funnelLimit)} {
		b, e := layoutPack(x, "rapid")
		a, u := layoutUnpack(b)
		if e != nil || u != nil || !bytes.Equal(x, a) || len(b) > frameCost+len(x) {
			t.Fatal("rapid", len(x), e, u)
		}
	}
	dir := t.TempDir()
	first, second, third := filepath.Join(dir, "in"), filepath.Join(dir, "arc"), filepath.Join(dir, "out")
	if err := os.WriteFile(first, data, 0600); err != nil {
		t.Fatal(err)
	}
	for _, op := range [][]string{{"split", first, "-o", second, "rapid"}, {"join", second, "-o", third}} {
		if e := funnelCLI(op, io.Discard); e != nil {
			t.Fatal(e)
		}
		if e := funnelCLI(op, io.Discard); e == nil {
			t.Fatal("overwrite")
		}
	}
	for _, p := range []string{first, third} {
		b, e := os.ReadFile(p)
		if e != nil || !bytes.Equal(b, data) {
			t.Fatal(p)
		}
	}
	if _, e := layoutPack([]byte("a"), "lag-model"); e == nil {
		t.Fatal("rank mode on bytes")
	}
	if _, e := layoutPack(data, "unknown"); e == nil {
		t.Fatal("unknown mode")
	}
}

func TestLayoutReplay(t *testing.T) {
	root := os.Getenv("LAYOUT_REPLAY")
	if root == "" {
		t.Skip("set LAYOUT_REPLAY for the complete offline comparison")
	}
	ref, e := os.Open(filepath.Join(root, "layout-times.csv"))
	if e != nil {
		t.Fatal(e)
	}
	defer ref.Close()
	rows, e := csv.NewReader(ref).ReadAll()
	if e != nil {
		t.Fatal(e)
	}
	size := map[string]string{}
	for _, r := range rows[1:] {
		size[r[0]+"/"+r[1]] = r[4]
	}
	n := 0
	for _, g := range layoutCorpus(t, root) {
		kind := layoutInput(g.data).kind
		for _, m := range layoutControls(kind == 1) {
			if kind == 0 && (m.name == "two-low" || m.name == "lag-model") {
				continue
			}
			b, e := m.encode(g.data)
			if e != nil {
				t.Fatal(e)
			}
			a, e := m.decode(b)
			if e != nil || !bytes.Equal(a, g.data) || strconv.Itoa(len(b)) != size[g.name+"/"+m.name] {
				t.Fatal("mismatch", g.name, m.name, len(b), e)
			}
			n++
		}
		b, err := layoutPack(g.data, "rapid")
		a, e := layoutUnpack(b)
		if err != nil || e != nil || !bytes.Equal(a, g.data) || len(b) > len(g.data)+frameCost {
			t.Fatal("rapid", g.name)
		}
		t.Log(g.name, "rapid", layouts[b[5]], len(b))
	}
	if n != 337 || len(size) != n {
		t.Fatal("missing comparisons")
	}
	t.Log("Replayed all", n, "stored sizes and checked all rapid archives")
}

func TestTransferTiming(t *testing.T) {
	root := os.Getenv("TRANSFER_OUT")
	if root == "" {
		t.Skip("set TRANSFER_OUT for fresh timings")
	}
	f, e := os.OpenFile(filepath.Join(root, "movement.csv"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	fmt.Fprintln(f, "input,trial,method,mode,source,archive,encode_ns,decode_ns")
	rng := rand.New(rand.NewPCG(277319, 15121))
	for _, g := range layoutCorpus(t, root) {
		var options []string
		switch g.name {
		case "weave":
			options = []string{"pack", "lag-planes", "lag-model", "rapid"}
		case "bytes8":
			options = []string{"pack", "lag-planes", "rapid"}
		case "stream":
			options = []string{"deflate", "compact-zip", "rapid"}
		case "fan":
			options = []string{"deflate", "lanes8", "rapid"}
		default:
			continue
		}
		for j := -1; j < 15; j++ {
			for _, k := range rng.Perm(len(options)) {
				method := options[k]
				enc := func(b []byte) ([]byte, error) { return layoutPack(b, method) }
				if method == "pack" {
					enc = funnelPack
				}
				if method == "deflate" {
					enc = layoutControls(false)[0].encode
				}
				t0 := layoutNano()
				b, err := enc(g.data)
				t1 := layoutNano()
				a, e := layoutUnpack(b)
				t2 := layoutNano()
				if err != nil || e != nil || !bytes.Equal(a, g.data) {
					t.Fatal(err, e)
				}
				modes := layouts
				if string(b[:4]) == "ZMF1" {
					modes = ringNames
				}
				if j >= 0 {
					fmt.Fprintf(f, "%s,%d,%s,%s,%d,%d,%d,%d\n", g.name, j, method, modes[b[5]], len(g.data), len(b), t1-t0, t2-t1)
				}
			}
		}
	}
}
