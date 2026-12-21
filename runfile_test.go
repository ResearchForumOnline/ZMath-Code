//go:build !js

package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"testing/iotest"
)

func TestReadPathPageAndLimits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.zm")
	for _, n := range []int{0, 1, 511, 512, 513, 4095, 4096, 4097, 65535, 65536, 65537, maxSource, maxSource + 1} {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i*73 + i/1024)
		}
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
		for _, limit := range []int{0, 4095, 4096, 4097, n, maxSource, maxSource + 1} {
			got, err := readPath(path, limit)
			if (err != nil) != (n > limit) || err == nil && !bytes.Equal(got, b) {
				t.Fatalf("n=%d limit=%d got=%d err=%v", n, limit, len(got), err)
			}
		}
	}
}
func TestPrefixAndChangingSize(t *testing.T) {
	prefix := bytes.Repeat([]byte{0x76}, 4096)
	for _, n := range []int{0, 1, 512, 65000} {
		rest := bytes.Repeat([]byte{0x97}, n)
		for _, hint := range []int{0, 100, 4096, 4097, 1 << 20} {
			for _, limit := range []int{4096, 4096 + n, 4097 + n} {
				got, e := readSizedFrom(iotest.HalfReader(bytes.NewReader(rest)), limit, hint, prefix)
				if (e != nil) != (4096+n > limit) || e == nil && !bytes.Equal(got, append(bytes.Clone(prefix), rest...)) {
					t.Fatal(n, hint, limit, e)
				}
			}
		}
	}
	if _, e := readSizedFrom(iotest.ErrReader(io.ErrClosedPipe), 8192, 8192, prefix); e != io.ErrClosedPipe {
		t.Fatal(e)
	}
}

type resultSink struct {
	calls int
	data  bytes.Buffer
	err   error
}

func (w *resultSink) Write(b []byte) (int, error) {
	w.calls++
	if w.err != nil {
		return 0, w.err
	}
	return w.data.Write(b)
}
func TestReplyWrites(t *testing.T) {
	for _, v := range []struct {
		out   string
		value any
		text  string
		calls int
	}{
		{"", nil, "", 0}, {"hello\n", nil, "hello\n", 1}, {"n=", int64(-3), "n=-3\n", 1}, {"100%", 1.25, "100%1.25\n", 1}, {"", int64(0), "0\n", 1},
	} {
		w := new(resultSink)
		r := reply{Output: v.out, Value: v.value, OK: true}
		if e := writeResult(w, r); e != nil || w.calls != v.calls || w.data.String() != v.text {
			t.Fatal(v, w, e)
		}
		if v.calls != 0 {
			w.err = io.ErrClosedPipe
			if !errors.Is(writeResult(w, r), w.err) {
				t.Fatal("write failure lost")
			}
		}
	}
}
func TestBufferedFlowArchive(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input")
	out := filepath.Join(dir, "test.zmf")
	plain := filepath.Join(dir, "out")
	src := make([]byte, 146327)
	for i := range src {
		src[i] = byte(i*9 + i/271)
	}
	if err := os.WriteFile(input, src, 0600); err != nil {
		t.Fatal(err)
	}
	if err := flowCLI([]string{"flow", input, "-o", out, "--fast", "--wire-v14"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	var reference bytes.Buffer
	if err := encodeFlow(bytes.NewReader(src), &reference, flowFast|flowWire); err != nil {
		t.Fatal(err)
	}
	got, e := os.ReadFile(out)
	if e != nil || !bytes.Equal(got, reference.Bytes()) {
		t.Fatal("archive mismatch", e)
	}
	if err := flowCLI([]string{"unflow", out, "-o", plain}, io.Discard); err != nil {
		t.Fatal(err)
	}
	b, e := os.ReadFile(plain)
	if e != nil || !bytes.Equal(src, b) {
		t.Fatal("restore", e)
	}
	if e := os.WriteFile(out, got[:len(got)-1], 0600); e != nil {
		t.Fatal(e)
	}
	if e := flowCLI([]string{"unflow", out, "-o", plain + ".bad"}, io.Discard); e == nil {
		t.Fatal("truncated archive accepted")
	}
	if _, e := os.Stat(plain + ".bad"); !os.IsNotExist(e) {
		t.Fatal("partial output remained")
	}
}

type shortScalarWriter struct{}

func (shortScalarWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestScalarExitBoundary(t *testing.T) {
	for _, length := range []int{0, 1, 63, 64, 65, 8192} {
		output := string(bytes.Repeat([]byte("x"), length))
		for _, v := range []struct {
			n    int64
			want string
		}{
			{-1 << 63, "-9223372036854775808"}, {1<<63 - 1, "9223372036854775807"}, {0, "0"},
		} {
			r := reply{OK: true, Output: output, Value: v.n}
			w := new(resultSink)
			if e := writeResult(w, r); e != nil || w.calls != 1 || w.data.String() != output+v.want+"\n" {
				t.Fatal(length, v, e)
			}
			if length <= 64 && writeResult(shortScalarWriter{}, r) != io.ErrShortWrite {
				t.Fatal("short integer output")
			}
		}
	}
}
