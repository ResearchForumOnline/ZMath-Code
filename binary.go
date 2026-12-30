//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"compress/flate"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"
)

const maxRaw = 8 << 20
const maxArtifact = 26 << 20
const publicHeader = "Z14P\x01"
const sealedHeader = "Z14S\x01"

type byteWriter []byte

func (w *byteWriter) integer(v int64) { *w = binary.AppendVarint(*w, v) }
func (w *byteWriter) number(n int)    { w.integer(int64(n)) }
func (w *byteWriter) str(s string)    { w.number(len(s)); *w = append(*w, s...) }
func encodeIR(p *program) []byte {
	var w byteWriter
	w.number(len(p.Funcs))
	for _, f := range p.Funcs {
		w.str(f.Name)
		w.str(f.Result)
		w.number(f.Params)
		w.number(len(f.Types))
		for _, t := range f.Types {
			w.str(t)
		}
		w.number(len(f.Code))
		for _, i := range f.Code {
			w = binary.BigEndian.AppendUint16(w, i.Word)
			if i.Ext != 0 {
				w = binary.BigEndian.AppendUint16(w, i.Ext)
			}
			w.number(i.D)
			w.number(i.A)
			w.number(i.B)
			w.integer(i.Imm)
			w.str(i.S)
			w.number(i.Line)
			w.number(len(i.Args))
			for _, x := range i.Args {
				w.number(x)
			}
		}
	}
	return w
}

type byteReader []byte

func (r *byteReader) integer() int64 {
	// The common one-byte zigzag case needs no varint loop.
	if len(*r) > 0 && (*r)[0] < 128 {
		u := (*r)[0]
		*r = (*r)[1:]
		return int64(u>>1) ^ -int64(u&1)
	}
	v, n := binary.Varint(*r)
	if n <= 0 {
		fail(0, "invalid or truncated integer")
	}
	// A multi-byte base-128 representation with a zero final
	// group is overlong. Varint already checks the top group for overflow.
	if n > 1 && (*r)[n-1] == 0 {
		fail(0, "non-canonical bytecode")
	}
	*r = (*r)[n:]
	return v
}
func (r *byteReader) number(min, max int) int {
	v := r.integer()
	if v < int64(min) || v > int64(max) {
		fail(0, "invalid bytecode field")
	}
	return int(v)
}
func (r *byteReader) str(max int) string {
	l := r.number(0, max)
	if l > len(*r) || !utf8.Valid((*r)[:l]) {
		fail(0, "invalid bytecode string")
	}
	s := string((*r)[:l])
	*r = (*r)[l:]
	return s
}

// Intern canonical type tokens without a string allocation per register.
// Unrecognized encodings go through the full string and verifier checks.
func (r *byteReader) regType() string {
	p := *r
	if len(p) >= 4 && p[0] == 6 {
		switch string(p[1:4]) {
		case "i64":
			*r = p[4:]
			return "i64"
		case "f64":
			*r = p[4:]
			return "f64"
		case "vec":
			*r = p[4:]
			return "vec"
		}
	}
	if len(p) >= 3 && p[0] == 4 && p[1] == 'z' && p[2] == '5' {
		*r = p[3:]
		return "z5"
	}
	return r.str(4)
}

// Non-negative register IDs below 64 fit in one byte. The
// grouped path requires three canonical unsigned zigzags in range.
// Signed sentinels and uncommon encodings keep the checked reader.
func (r *byteReader) operands(i *instruction) {
	p := *r
	if len(p) >= 3 && (p[0]|p[1]|p[2])&0x81 == 0 {
		i.D, i.A, i.B = int(p[0]>>1), int(p[1]>>1), int(p[2]>>1)
		*r = p[3:]
		return
	}
	i.D = r.number(-1, maxInstructions)
	i.A = r.number(-1, maxRegs)
	i.B = r.number(0, maxRegs)
}

func decodeIR(raw []byte) (p *program, err error) {
	defer catch(&err)
	if len(raw) > maxRaw {
		fail(0, "bytecode size limit")
	}
	r := byteReader(raw)
	p = &program{Funcs: make([]function, r.number(1, maxFns))}
	remaining := maxInstructions
	for j := range p.Funcs {
		f := &p.Funcs[j]
		f.Name = r.str(96)
		f.Result = r.str(4)
		f.Params = r.number(0, maxArity)
		f.Types = make([]string, r.number(f.Params, maxRegs))
		for b := range f.Types {
			f.Types[b] = r.regType()
		}
		n := r.number(1, remaining)
		remaining -= n
		if n > len(r)/8 {
			fail(0, "truncated instructions")
		}
		f.Code = make([]instruction, n)
		for k := range f.Code {
			i := &f.Code[k]
			if len(r) < 2 {
				fail(0, "truncated V14 opcode")
			}
			i.Word = binary.BigEndian.Uint16(r)
			r = r[2:]
			if i.Word == uint16(codewords[31]) {
				if len(r) < 2 {
					fail(0, "truncated V14 extension")
				}
				i.Ext = binary.BigEndian.Uint16(r)
				r = r[2:]
			}
			i.Op = nameFor(i.Word, i.Ext)
			if i.Op == "" {
				fail(0, "invalid V14 opcode")
			}
			r.operands(i)
			i.Imm = r.integer()
			if len(r) > 0 && r[0] == 0 {
				r = r[1:]
			} else {
				i.S = r.str(8192)
			}
			i.Line = r.number(1, maxSource+1)
			if len(r) > 0 && r[0] == 0 {
				r = r[1:]
				continue
			}
			na := r.number(0, maxArity)
			if na != 0 {
				i.Args = make([]int, na)
				for t := range i.Args {
					i.Args[t] = r.number(0, maxRegs-1)
				}
			}
		}
	}
	if len(r) != 0 {
		fail(0, "trailing instructions")
	}
	// Canonicality is checked at the point of consumption. Counts and
	// lengths use integer(), strings preserve their bytes, and a nonzero
	// extension is read exactly for the escape word. No fields remain.
	verify(p)
	return
}

// Exactly five input bytes become eight 5-bit payloads then fourteen bytes.
// All integer fields and bit streams here use most significant bit first.
func packed14Size(n int) int { return (n + 4) / 5 * 14 }

func pack14(data []byte) []byte {
	out := make([]byte, packed14Size(len(data)))
	pack14Into(out, data)
	return out
}

// Pack into an existing frame. A partial group is zero padded, so split
// a message only at a multiple of five input bytes.
func pack14Into(out, data []byte) {
	out = out[:packed14Size(len(data))]
	for i := 0; i < len(out); i += 14 {
		var x uint64
		if len(data) >= 5 {
			x = uint64(binary.BigEndian.Uint32(data))<<8 | uint64(data[4])
			data = data[5:]
		} else {
			var tail [5]byte
			copy(tail[:], data)
			x = uint64(binary.BigEndian.Uint32(tail[:]))<<8 | uint64(tail[4])
		}
		save56(out[i:], expand20(x>>20))
		save56(out[i+7:], expand20(x))
	}
}

func unpack14(encoded []byte, n int) ([]byte, error) {
	if n < 0 || n > maxRaw+65536 || len(encoded) != (n+4)/5*14 {
		return nil, fmt.Errorf("V14 length mismatch")
	}
	out := make([]byte, len(encoded)/14*5)
	if err := unpack14Into(out, encoded); err != nil {
		return nil, err
	}
	for _, x := range out[n:] {
		if x != 0 {
			return nil, fmt.Errorf("invalid V14 padding")
		}
	}
	return out[:n], nil
}

// Decode complete groups into a buffer of exactly five bytes per group.
func unpack14Into(out, encoded []byte) error {
	for j := 0; j < len(out); j += 5 {
		a := project20(load56(encoded))
		b := project20(load56(encoded[7:]))
		if a|b >= 1<<20 {
			return fmt.Errorf("unrecognised V14 word")
		}
		binary.BigEndian.PutUint32(out[j:], a<<12|b>>8)
		out[j+4] = byte(b)
		encoded = encoded[14:]
	}
	return nil
}

type keys struct{ a, b []byte }

func locations() (string, string, error) {
	home := os.Getenv("ZMATH_HOME")
	if home == "" {
		d, err := os.UserConfigDir()
		if err != nil {
			return "", "", err
		}
		home = filepath.Join(d, "ZMathCode")
	}
	b := os.Getenv("ZMATH_SECOND_KEY")
	if b == "" {
		b = filepath.Join(home, "second.key")
	}
	return filepath.Join(home, "first.key"), b, nil
}
func keyFiles(create bool) (keys, error) {
	var k keys
	a, b, e := locations()
	if e != nil {
		return k, e
	}
	x, _ := filepath.Abs(a)
	y, _ := filepath.Abs(b)
	if x == y || runtime.GOOS == "windows" && strings.EqualFold(x, y) {
		return k, fmt.Errorf("two distinct key paths required")
	}
	_, ea := os.Lstat(a)
	_, eb := os.Lstat(b)
	if create && os.IsNotExist(ea) && os.IsNotExist(eb) {
		for _, path := range []string{a, b} {
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				return k, err
			}
			v := make([]byte, 32)
			if _, err := rand.Read(v); err != nil {
				return k, err
			}
			if err := writeNew(path, v, 0600); err != nil {
				return k, fmt.Errorf("could not create pair, preserve any existing key: %w", err)
			}
		}
	}
	load := func(path string) ([]byte, error) {
		info, e := os.Lstat(path)
		if e != nil || !info.Mode().IsRegular() || info.Size() != 32 {
			return nil, fmt.Errorf("missing or invalid key at %s; restore your original pair", path)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
			return nil, fmt.Errorf("private key permissions required on %s", path)
		}
		return os.ReadFile(path)
	}
	if k.a, e = load(a); e != nil {
		return keys{}, e
	}
	if k.b, e = load(b); e != nil {
		return keys{}, e
	}
	if bytes.Equal(k.a, k.b) {
		return keys{}, fmt.Errorf("independent keys required")
	}
	return k, nil
}
func writeNew(path string, data []byte, mode os.FileMode) error {
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if e != nil {
		return e
	}
	_, e = f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	err := f.Close()
	if e == nil {
		e = err
	}
	if e != nil {
		os.Remove(path)
	}
	return e
}
func gcm(k []byte) (cipher.AEAD, error) {
	if len(k) != 32 {
		return nil, fmt.Errorf("AES-256 key required")
	}
	c, e := aes.NewCipher(k)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCMWithRandomNonce(c)
}
func cryptBody(k keys, b []byte, seal bool) ([]byte, error) {
	if bytes.Equal(k.a, k.b) {
		return nil, fmt.Errorf("two independent keys required")
	}
	a, e := gcm(k.a)
	if e != nil {
		return nil, e
	}
	c, e := gcm(k.b)
	if e != nil {
		return nil, e
	}
	ctx := func(role string) []byte { return []byte(sealedHeader + "/zmath-code/" + role) }
	if seal {
		key := make([]byte, 32)
		if _, e = rand.Read(key); e != nil {
			return nil, e
		}
		defer clear(key)
		d, err := gcm(key)
		if err != nil {
			return nil, err
		}
		wrap := c.Seal(nil, nil, a.Seal(nil, nil, key, ctx("A")), ctx("B"))
		return append(wrap, d.Seal(nil, nil, b, ctx("program"))...), nil
	}
	bad := fmt.Errorf("protected build authentication failed")
	n := 32 + a.Overhead() + c.Overhead()
	if len(b) < n {
		return nil, bad
	}
	inner, e := c.Open(nil, nil, b[:n], ctx("B"))
	if e != nil {
		return nil, bad
	}
	key, e := a.Open(nil, nil, inner, ctx("A"))
	if e != nil {
		return nil, bad
	}
	defer clear(key)
	d, e := gcm(key)
	if e != nil {
		return nil, bad
	}
	raw, e := d.Open(nil, nil, b[n:], ctx("program"))
	if e != nil {
		return nil, bad
	}
	return raw, nil
}
func artifact(p *program, k *keys) ([]byte, error) {
	data := encodeIR(p)
	if len(data) > maxRaw {
		return nil, fmt.Errorf("bytecode too large")
	}
	var z bytes.Buffer
	w, err := flate.NewWriter(&z, flate.BestSpeed)
	if err != nil {
		return nil, err
	}
	if _, err = w.Write(data); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	payload := z.Bytes()
	head := publicHeader
	if k != nil {
		head = sealedHeader
		payload, err = cryptBody(*k, payload, true)
		if err != nil {
			return nil, err
		}
	} else {
		sum := sha256.Sum256(payload)
		payload = append(payload, sum[:]...)
	}
	if len(payload) > maxRaw+65536 {
		return nil, fmt.Errorf("file size limit")
	}
	return append(binary.BigEndian.AppendUint32([]byte(head), uint32(len(payload))), pack14(payload)...), nil
}
func loadArtifact(data []byte, k *keys) (*program, error) {
	if len(data) < 9 || len(data) > maxArtifact {
		return nil, fmt.Errorf("invalid file size")
	}
	head := string(data[:5])
	if head != publicHeader && head != sealedHeader {
		return nil, fmt.Errorf("unrecognised ZMath Code header")
	}
	payload, err := unpack14(data[9:], int(binary.BigEndian.Uint32(data[5:9])))
	if err != nil {
		return nil, err
	}
	if head == sealedHeader {
		if k == nil {
			return nil, fmt.Errorf("both keys required")
		}
		payload, err = cryptBody(*k, payload, false)
		if err != nil {
			return nil, err
		}
	} else {
		if k != nil {
			return nil, fmt.Errorf("expected a protected build")
		}
		if len(payload) < 32 {
			return nil, fmt.Errorf("short public build")
		}
		n := len(payload) - 32
		s := sha256.Sum256(payload[:n])
		if !bytes.Equal(s[:], payload[n:]) {
			return nil, fmt.Errorf("checksum mismatch")
		}
		payload = payload[:n]
	}
	reader := bytes.NewReader(payload)
	r := flate.NewReader(reader)
	defer r.Close()
	// Estimate expanded length without trusting the compressed input.
	// Avoid allocating the full format limit for tiny programs.
	raw, err := readSized(r, maxRaw, min(4*len(payload), 512<<10))
	if err != nil || len(raw) > maxRaw || reader.Len() != 0 {
		return nil, fmt.Errorf("invalid compressed bytecode")
	}
	return decodeIR(raw)
}
