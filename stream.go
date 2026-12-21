//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
)

const dataHeader = "Z14D\x01"

func encodeStream(b []byte) []byte {
	head := binary.BigEndian.AppendUint32([]byte(dataHeader), uint32(len(b)))
	sum := sha256.Sum256(b)
	return append(head, pack14(append(b[:len(b):len(b)], sum[:]...))...)
}
func decodeStream(b []byte) ([]byte, error) {
	if len(b) < 9 || string(b[:5]) != dataHeader {
		return nil, errors.New("invalid V14 data header")
	}
	n := int(binary.BigEndian.Uint32(b[5:9]))
	if n < 0 || n > maxRaw {
		return nil, errors.New("invalid data length")
	}
	all, e := unpack14(b[9:], n+sha256.Size)
	if e != nil {
		return nil, e
	}
	sum := sha256.Sum256(all[:n])
	if !bytes.Equal(sum[:], all[n:]) {
		return nil, errors.New("data checksum mismatch")
	}
	return all[:n], nil
}
func streamFile(cmd string, a []string) error {
	if len(a) != 2 {
		return fmt.Errorf("usage: zmath %s INPUT NEW-OUTPUT", cmd)
	}
	limit := maxRaw
	if cmd == "decode" {
		limit = maxArtifact
	} else if !strings.HasSuffix(strings.ToLower(a[1]), ".z14") {
		return errors.New("use a new .z14 output path")
	}
	b, e := readPath(a[0], limit)
	if e != nil {
		return e
	}
	var out []byte
	if cmd == "encode" {
		out = encodeStream(b)
	} else {
		out, e = decodeStream(b)
		if e != nil {
			return e
		}
	}
	if e = writeNew(a[1], out, 0600); e != nil {
		return e
	}
	fmt.Printf("%d bytes -> %d bytes. V14 data is public.\n", len(b), len(out))
	return nil
}
