//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/csv"
	"fmt"
	"hash/crc32"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestLayoutProof(t *testing.T) {
	for i := range 64 {
		if transpose8(1<<i) != 1<<(8*(i%8)+i/8) {
			t.Fatal("permutation", i)
		}
	}
	rng := rand.New(rand.NewPCG(1307, 179))
	count := 0
	for _, n := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 13, 14, 15, 23, 24, 127, 255, 256, 257, 1023, 4095, 4096, 4097, 65537} {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.Uint32())
		}
		for _, d := range [][]byte{b, pack14(b), encodeStream(b), append([]byte(publicHeader+"\x01\x02\x03\x04"), pack14(b)...)} {
			kind := layoutInput(d).kind
			for _, method := range layouts {
				if kind == 0 && (method == "two-low" || method == "lag-model") {
					continue
				}
				f, err := layoutPack(d, method)
				if err != nil {
					t.Fatal(n, kind, method, err)
				}
				e, err := layoutUnpack(f)
				if err != nil || !bytes.Equal(e, d) {
					t.Fatal("inverse", n, kind, method, err)
				}
				count++
				for _, cut := range []int{0, 5, 11, len(f) - 1} {
					a := bytes.Clone(f)
					a[cut] ^= 8
					if _, err := layoutUnpack(a); err == nil {
						t.Fatal("damage", method, cut)
					}
				}
				if _, err := layoutUnpack(f[:len(f)-1]); err == nil {
					t.Fatal("truncation")
				}
			}
		}
	}
	// A frame checksum alone must not substitute for structural validation.
	fix := func(b []byte) []byte {
		binary.LittleEndian.PutUint32(b[len(b)-4:], crc32.ChecksumIEEE(b[:len(b)-4]))
		return b
	}
	one, _ := layoutPack([]byte{1}, "planes")
	for _, idx := range []int{4, 5, 9, 11} {
		a := bytes.Clone(one)
		a[idx] = 255
		if _, err := layoutUnpack(fix(a)); err == nil {
			t.Fatal("invalid frame", idx)
		}
	}
	padded := layoutFrame([]byte{1}, ringInput{}, 2, ringZip([]byte{3, 0, 0, 0, 0, 0, 0, 0}))
	if _, err := layoutUnpack(padded); err == nil {
		t.Fatal("noncanonical plane padding")
	}
	if _, err := layoutPack(make([]byte, funnelLimit+1), "compact"); err == nil {
		t.Fatal("limit")
	}
	for _, d := range [][]byte{nil, []byte("zmath"), make([]byte, 400), pack14(make([]byte, 320)), encodeStream([]byte("probe"))} {
		f, err := layoutPack(d, "auto")
		z, e := funnelPack(d)
		a, u := layoutUnpack(f)
		if err != nil || e != nil || u != nil || len(f) > len(z) || !bytes.Equal(a, d) {
			t.Fatal("auto", err, e, u)
		}
	}
	t.Log("verified", count, "round trips and", 5*count, "malformed frames")
}
func layoutCorpus(t *testing.T, root string) []struct {
	name string
	data []byte
} {
	get := func(path string) []byte {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	var text []byte
	files, _ := filepath.Glob("examples/*.zm")
	if len(files) != 22 {
		t.Fatal("use the documented source commit")
	}
	for _, p := range files {
		text = append(text, bytes.ReplaceAll(get(p), []byte("\r\n"), []byte("\n"))...)
	}
	var group []struct {
		name string
		data []byte
	}
	add := func(s string, b []byte) {
		group = append(group, struct {
			name string
			data []byte
		}{s, b})
	}
	add("model", get("models/optdigits.v14"))
	add("geometry", get(filepath.Join(root, "geom.zmb")))
	add("programs", text)
	add("stream", encodeStream(text))
	rng := rand.New(rand.NewPCG(20261223, 7907))
	const n = 32768
	noise := make([]byte, n)
	for i := range noise {
		noise[i] = byte(rng.Uint32())
	}
	add("noise", noise)
	add("noise-stream", encodeStream(noise))
	for _, method := range []string{"uniform", "low3", "rare-high", "walk", "counter", "mirror", "weave", "bytes8"} {
		r := make([]byte, n)
		for i := range r {
			v := byte(rng.Uint32())
			switch method {
			case "uniform":
				r[i] = v & 31
			case "low3":
				r[i] = v & 7
			case "rare-high":
				r[i] = v & 7
				if v >= 248 {
					r[i] |= byte(1+rng.IntN(3)) << 3
				}
			case "walk":
				if i != 0 {
					r[i] = (r[i-1] + byte(rng.IntN(3)) - 1) & 31
				}
			case "counter":
				r[i] = byte(i & 31)
			case "mirror":
				r[i] = v & 31
				if i%2 == 1 {
					r[i] = r[i-1] ^ 31
				}
			case "weave", "bytes8":
				if i < 8 {
					r[i] = v
				} else {
					r[i] = r[i-8] + byte(rng.IntN(3)) - 1
				}
				if method == "weave" {
					r[i] &= 31
				}
			}
		}
		if method == "bytes8" {
			add(method, r)
		} else {
			add(method, pack14(flowProject(r)))
		}
	}
	add("fan", get(filepath.Join(root, "accelerometer.bin")))
	return group
}

type layoutCodec struct {
	name   string
	encode func([]byte) ([]byte, error)
	decode func([]byte) ([]byte, error)
}

func layoutControls(v14 bool) []layoutCodec {
	a := []layoutCodec{
		{"deflate", func(b []byte) ([]byte, error) { return ringFrame(b, ringInput{}, ringDeflate, ringZip(b)), nil }, funnelUnpack},
		{"quick", funnelQuick, funnelUnpack},
		{"pack", funnelPack, funnelUnpack},
	}
	for _, f := range []struct {
		s     string
		flags byte
	}{{"flow", 0}, {"flow-fold", flowFold}, {"fast", flowFast}, {"fast-fold", flowFast | flowFold}} {
		if v14 {
			f.flags |= flowInput
		}
		a = append(a, layoutCodec{f.s, func(d []byte) ([]byte, error) {
			var out bytes.Buffer
			e := encodeFlow(bytes.NewReader(d), &out, f.flags)
			return out.Bytes(), e
		}, func(d []byte) ([]byte, error) {
			var out bytes.Buffer
			e := decodeFlow(bytes.NewReader(d), &out)
			return out.Bytes(), e
		}})
	}
	for _, name := range append([]string{"auto"}, layouts...) {
		a = append(a, layoutCodec{name, func(b []byte) ([]byte, error) { return layoutPack(b, name) }, layoutUnpack})
	}
	return a
}
func TestPlaneExperiment(t *testing.T) {
	root := os.Getenv("LAYOUT_OUT")
	if root == "" {
		t.Skip("set LAYOUT_OUT for experiments")
	}
	rng := rand.New(rand.NewPCG(18077, 18078))
	f, err := os.OpenFile(filepath.Join(root, "layouts.csv"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	w.Write([]string{"input", "kind", "method", "mode", "trial", "source", "archive", "encode_ns", "decode_ns", "sha256"})
	for _, g := range layoutCorpus(t, root) {
		kind := layoutInput(g.data).kind
		methods := layoutControls(kind == 1)
		dig := fmt.Sprintf("%x", sha256.Sum256(g.data))
		for rep := -1; rep < 7; rep++ {
			for _, pos := range rng.Perm(len(methods)) {
				m := methods[pos]
				if (m.name == "two-low" || m.name == "lag-model") && kind == 0 {
					continue
				}
				start := layoutNano()
				b, e := m.encode(g.data)
				t1 := layoutNano()
				if e != nil {
					t.Fatal(g.name, m.name, e)
				}
				a, e := m.decode(b)
				t2 := layoutNano()
				if e != nil || !bytes.Equal(a, g.data) {
					t.Fatal(g.name, m.name, "restore", e)
				}
				if rep < 0 {
					continue
				}
				method := m.name
				switch string(b[:4]) {
				case "ZMF1":
					method = ringNames[b[5]]
				case "ZBP1":
					method = layouts[b[5]]
				}
				w.Write([]string{g.name, strconv.Itoa(int(kind)), m.name, method, strconv.Itoa(rep), strconv.Itoa(len(g.data)), strconv.Itoa(len(b)), strconv.FormatInt(t1-start, 10), strconv.FormatInt(t2-t1, 10), dig})
			}
		}
		w.Flush()
		if w.Error() != nil {
			t.Fatal(w.Error())
		}
		t.Log("verified", g.name, len(g.data))
	}
}
