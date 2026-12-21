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
	"io"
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

var operations = strings.Fields("const move itof ftoi neg inv not bool text print step load store jmp jnz jz call builtin ret within advance // % pymod & | ^ << >> + - * / < > == != <= >= zmirror z+ z- z* z& z| z^ z== z!=")

func wordsFor(op string) (uint16, uint16) {
	for n, s := range operations {
		if s == op {
			if n < 31 {
				return uint16(codewords[n]), 0
			}
			return uint16(codewords[31]), uint16(codewords[n-31])
		}
	}
	fail(0, "unmapped instruction %s", op)
	return 0, 0
}
func nameFor(a, b uint16) string {
	if a >= 16384 || b >= 16384 {
		return ""
	}
	k := int(decodeTable[a]) - 1
	if k == 31 {
		j := int(decodeTable[b]) - 1
		if j < 0 {
			return ""
		}
		k += j
	} else if b != 0 {
		return ""
	}
	if k < 0 || k >= len(operations) {
		return ""
	}
	return operations[k]
}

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
	v, n := binary.Varint(*r)
	if n <= 0 {
		fail(0, "invalid or truncated integer")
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
			f.Types[b] = r.str(4)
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
			i.D = r.number(-1, maxInstructions)
			i.A = r.number(-1, maxRegs)
			i.B = r.number(0, maxRegs)
			i.Imm = r.integer()
			i.S = r.str(8192)
			i.Line = r.number(1, maxSource+1)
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
	verify(p)
	if !bytes.Equal(encodeIR(p), raw) {
		fail(0, "non-canonical bytecode")
	}
	return
}

// Exactly five input bytes become eight 5-bit payloads then fourteen bytes.
// All integer fields and bit streams here use most significant bit first.
func pack14(data []byte) []byte {
	out := make([]byte, 0, (len(data)+4)/5*14)
	var in, cur uint32
	var n, k uint
	for i := 0; i < ((len(data)+4)/5)*5; i++ {
		in <<= 8
		if i < len(data) {
			in |= uint32(data[i])
		}
		n += 8
		for n >= 5 {
			n -= 5
			cur = cur<<14 | uint32(codewords[(in>>n)&31])
			k += 14
			for k >= 8 {
				k -= 8
				out = append(out, byte(cur>>k))
			}
		}
	}
	return out
}
func unpack14(encoded []byte, n int) ([]byte, error) {
	if n < 0 || n > maxRaw+65536 || len(encoded) != (n+4)/5*14 {
		return nil, fmt.Errorf("V14 length mismatch")
	}
	out := make([]byte, 0, n+4)
	var in, cur uint32
	var bits, k uint
	for _, x := range encoded {
		in = in<<8 | uint32(x)
		bits += 8
		for bits >= 14 {
			bits -= 14
			a := decodeTable[(in>>bits)&16383]
			if a == 0 {
				return nil, fmt.Errorf("unrecognised V14 word")
			}
			cur = cur<<5 | uint32(a-1)
			k += 5
			if k >= 8 {
				k -= 8
				out = append(out, byte(cur>>k))
			}
		}
	}
	for _, v := range out[n:] {
		if v != 0 {
			return nil, fmt.Errorf("invalid V14 padding")
		}
	}
	return out[:n], nil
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
	raw, err := io.ReadAll(io.LimitReader(r, maxRaw+1))
	if err != nil || len(raw) > maxRaw || reader.Len() != 0 {
		return nil, fmt.Errorf("invalid compressed bytecode")
	}
	return decodeIR(raw)
}
