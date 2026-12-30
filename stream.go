//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const dataHeader = "Z14D\x01"

func encodeStream(b []byte) []byte {
	// The 32-byte checksum belongs to the same five-byte groups as the
	// payload. Only the last zero to four input bytes can share a group
	// with it. Keep that boundary on the stack instead of copying the file.
	sum := sha256.Sum256(b)
	const headerSize = len(dataHeader) + 4
	out := make([]byte, headerSize+packed14Size(len(b)+len(sum)))
	copy(out, dataHeader)
	binary.BigEndian.PutUint32(out[len(dataHeader):], uint32(len(b)))
	full := len(b) - len(b)%5
	pack14Into(out[headerSize:], b[:full])
	var tail [4 + sha256.Size]byte
	n := copy(tail[:], b[full:])
	n += copy(tail[n:], sum[:])
	pack14Into(out[headerSize+packed14Size(full):], tail[:n])
	return out
}

// Keep the public transport format strict while reading a bounded block at a
// time. There is no output file until every group and the checksum have passed.
func readDataStream(r io.Reader) ([]byte, error) {
	var head [len(dataHeader) + 4]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return nil, errors.New("invalid V14 data header")
		}
		return nil, err
	}
	if string(head[:len(dataHeader)]) != dataHeader {
		return nil, errors.New("invalid V14 data header")
	}
	n := int(binary.BigEndian.Uint32(head[len(dataHeader):]))
	if n < 0 || n > maxRaw {
		return nil, errors.New("invalid data length")
	}

	total := (n + sha256.Size + 4) / 5
	// Amortize system calls on larger files. The page contains whole
	// 14-byte groups, needs at most 896 KiB, and never includes the header.
	groupsPerRead := min(65536, max(4096, (total+15)/16))
	page := make([]byte, min(groupsPerRead, total)*14)
	var all []byte
	for start := 0; start < total; {
		groups := min(groupsPerRead, total-start)
		part := page[:groups*14]
		if _, err := io.ReadFull(r, part); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return nil, errors.New("V14 length mismatch")
			}
			return nil, err
		}
		if all == nil {
			all = make([]byte, total*5)
		}
		if err := unpack14Into(all[start*5:(start+groups)*5], part); err != nil {
			return nil, err
		}
		start += groups
	}
	if _, err := io.ReadFull(r, page[:1]); err != io.EOF {
		if err != nil {
			return nil, err
		}
		return nil, errors.New("V14 length mismatch")
	}
	for _, pad := range all[n+sha256.Size:] {
		if pad != 0 {
			return nil, errors.New("invalid V14 padding")
		}
	}
	sum := sha256.Sum256(all[:n])
	if !bytes.Equal(sum[:], all[n:n+sha256.Size]) {
		return nil, errors.New("data checksum mismatch")
	}
	return all[:n], nil
}
func decodeStream(b []byte) ([]byte, error) {
	return readDataStream(bytes.NewReader(b))
}
func readDataPath(path string) ([]byte, error) {
	if path == "-" {
		return readDataStream(os.Stdin)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readDataStream(f)
}
func streamFile(cmd string, a []string) error {
	if len(a) != 2 {
		return fmt.Errorf("usage: zmath %s INPUT NEW-OUTPUT", cmd)
	}
	var out []byte
	var n int
	if cmd == "encode" {
		if !strings.HasSuffix(strings.ToLower(a[1]), ".z14") {
			return errors.New("use a new .z14 output path")
		}
		b, e := readPath(a[0], maxRaw)
		if e != nil {
			return e
		}
		n = len(b)
		out = encodeStream(b)
	} else {
		var e error
		out, e = readDataPath(a[0])
		if e != nil {
			return e
		}
		n = len(dataHeader) + 4 + packed14Size(len(out)+sha256.Size)
	}
	if err := writeNew(a[1], out, 0600); err != nil {
		return err
	}
	fmt.Printf("%d bytes -> %d bytes. V14 data is public.\n", n, len(out))
	return nil
}
