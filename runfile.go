//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func readLimited(r io.Reader, n int) ([]byte, error) {
	b, e := io.ReadAll(io.LimitReader(r, int64(n)+1))
	if e != nil {
		return nil, e
	}
	if len(b) > n {
		return nil, fmt.Errorf("input larger than %d bytes", n)
	}
	return b, nil
}
func readPath(path string, n int) ([]byte, error) {
	if path == "-" {
		return readLimited(os.Stdin, n)
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	// A short source or bytecode file usually fits in one page. Avoid a
	// metadata query in this case. A short read alone does not mean EOF.
	if n <= maxSource || n == maxArtifact {
		page := make([]byte, min(n+1, 4096))
		count, err := io.ReadFull(f, page)
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return page[:count], nil
		}
		if err != nil {
			return nil, err
		}
		if count > n {
			return nil, fmt.Errorf("input larger than %d bytes", n)
		}
		return readRemainder(f, page[:count], n)
	}
	return readRemainder(f, nil, n)
}

func readRemainder(f *os.File, prefix []byte, limit int) ([]byte, error) {
	// Size is a hint only. Check the live stream including a possible
	// extra byte even if the file changes between stat and read.
	hint := len(prefix)
	if info, err := f.Stat(); err == nil && info.Mode().IsRegular() && info.Size() <= int64(limit) {
		hint = max(hint, int(info.Size()))
	}
	if len(prefix) == 0 {
		return readSized(f, limit, hint)
	}
	return readSizedFrom(f, limit, hint, prefix)
}

func readSized(r io.Reader, limit, hint int) ([]byte, error) {
	return readSizedFrom(r, limit, hint, nil)
}

func readSizedFrom(r io.Reader, limit, hint int, prefix []byte) ([]byte, error) {
	buf := bytes.NewBuffer(make([]byte, 0, min(limit, max(0, hint))+bytes.MinRead))
	buf.Write(prefix)
	n, err := buf.ReadFrom(io.LimitReader(r, int64(limit-len(prefix))+1))
	if err != nil {
		return nil, err
	}
	if n+int64(len(prefix)) > int64(limit) {
		return nil, fmt.Errorf("input larger than %d bytes", limit)
	}
	return buf.Bytes(), nil
}

func source(path string) (string, error) {
	b, e := readPath(path, maxSource)
	if e != nil {
		return "", e
	}
	lang := dialect(path)
	if lang != "zm" {
		return translate(string(b), lang)
	}
	dir := filepath.Dir(path)
	if path == "-" {
		dir = ""
	}
	return withPackages(dir, string(b))
}
func load(path string) (*program, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".zmb" || ext == ".zms" {
		b, e := readPath(path, maxArtifact)
		if e != nil {
			return nil, e
		}
		if ext == ".zms" {
			if !bytes.HasPrefix(b, []byte(sealedHeader)) {
				return nil, fmt.Errorf("expected a sealed .zms build")
			}
			k, e := keyFiles(false)
			if e != nil {
				return nil, e
			}
			return loadArtifact(b, &k)
		}
		return loadArtifact(b, nil)
	}
	s, e := source(path)
	if e != nil {
		return nil, e
	}
	return compile(s, "zm")
}

func printResult(r reply) error {
	if !r.OK {
		return errors.New(r.Error)
	}
	return writeResult(os.Stdout, r)
}

// Issue at most one write for a completed VM reply, keeping the same
// concatenation and newline rules even after a print! without a newline.
func writeResult(w io.Writer, r reply) error {
	// A returned integer needs at most 20 digits/sign plus the newline.
	// For a short scalar reply, skip the general format parser at exit.
	if number, ok := r.Value.(int64); ok && len(r.Output) <= 64 {
		var buf [64 + 21]byte
		line := append(buf[:0], r.Output...)
		line = strconv.AppendInt(line, number, 10)
		line = append(line, '\n')
		n, err := w.Write(line)
		if err == nil && n != len(line) {
			return io.ErrShortWrite
		}
		return err
	}
	if r.Value != nil {
		_, err := fmt.Fprintf(w, "%s%v\n", r.Output, r.Value)
		return err
	}
	if r.Output == "" {
		return nil
	}
	_, err := io.WriteString(w, r.Output)
	return err
}
