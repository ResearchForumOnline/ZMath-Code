//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"fmt"
	"strings"
)

// Host-owned typed memory. Only the bound scalar operation is exposed.
// Sizes and strides count storage elements. The v14le carrier is a
// byte span with a logical word index, four words per seven bytes.
type bufferPort struct {
	storage, ctype, zmtype string
	matrix, write          bool
}

func checkedBuffer(f function, mode string) (bufferPort, error) {
	storage, matrix := strings.CutSuffix(mode, ":2d")
	b := bufferPort{storage: storage, matrix: matrix, zmtype: "i64"}
	switch storage {
	case "u8", "u16", "u32":
		b.ctype = "uint" + storage[1:] + "_t"
	case "i8", "i16", "i32", "i64":
		b.ctype = "int" + storage[1:] + "_t"
	case "v14":
		b.ctype, b.zmtype = "uint16_t", "z5"
	case "v14le":
		if matrix || f.Params != 1 || f.Types[0] != "i64" || f.Result != "z5" {
			return b, fmt.Errorf("emit-host: %s:v14le is read-only, use (i64) -> z5 on a linear byte span", f.Name)
		}
		b.ctype, b.zmtype = "uint8_t", "z5"
		return b, nil
	case "f16", "bf16":
		b.ctype, b.zmtype = "uint16_t", "f64"
	case "f32":
		b.ctype, b.zmtype = "float", "f64"
	case "f64":
		b.ctype, b.zmtype = "double", "f64"
	default:
		return b, fmt.Errorf("emit-host: unknown native buffer type %q for %s", mode, f.Name)
	}
	dims, indices := 1, "i64"
	if matrix {
		dims, indices = 2, "i64, i64"
	}
	if f.Params >= dims && f.Types[0] == "i64" && (!matrix || f.Types[1] == "i64") {
		if f.Params == dims && f.Result == b.zmtype {
			return b, nil
		}
		if f.Params == dims+1 && f.Types[dims] == b.zmtype && f.Result == "void" {
			if storage == "f16" || storage == "bf16" {
				return b, fmt.Errorf("emit-host: %s is read-only, use f32 or f64 for output", storage)
			}
			b.write = true
			return b, nil
		}
	}
	return b, fmt.Errorf("emit-host: invalid signature for %s:%s, use (%s) -> %s for reading or add a final %s parameter and return void for writable formats", f.Name, mode, indices, b.zmtype, b.zmtype)
}

func (w *headerWriter) bufferBody(f function, b bufferPort) {
	line := f.Code[0].Line
	buf := "ports->buf_" + f.Name
	w.line("    if(s->fuel--<=0) return zmi_error(ZMH_BUDGET,%d);", line)
	w.line("    if(!ports || !%s.data || %s.len>SIZE_MAX/sizeof(%s)) return zmi_error(ZMH_INPUT,%d);", buf, buf, b.ctype, line)
	if b.storage == "v14le" {
		// Check the representable group count before multiplying by 7. A
		// final partial group needs only 2, 4 or 6 bytes. Adjacent bits can
		// belong to another word and must never influence validation.
		w.line("    const size_t n=%s.len;", buf)
		w.line("    if(r0<0 || (uint64_t)r0/4>n/7) return zmi_error(ZMH_INDEX,%d);", line)
		w.line("    const size_t group=(size_t)((uint64_t)r0/4)*7;")
		w.line("    const unsigned bit=((unsigned)r0&3u)*14u, off=bit/8u, shift=bit&7u;")
		w.line("    if(n-group<off+2u+(shift>2u)) return zmi_error(ZMH_INDEX,%d);", line)
		w.line("    const uint8_t *p=%s.data+group+off;", buf)
		w.line("    uint32_t bits=(uint32_t)p[0]|((uint32_t)p[1]<<8);")
		w.line("    if(shift>2u) bits|=(uint32_t)p[2]<<16;")
		w.line("    const int64_t word=(bits>>shift)&16383u;")
		w.line("    if(zmi_rank(word)<0) return zmi_error(ZMH_V14,%d);", line)
		w.line("    return zmi_integer(word);")
		return
	}
	value := "r1"
	if b.matrix {
		value = "r2"
		// Prove full extent without ever multiplying an unchecked row by stride.
		// Padding after the very last row need not be mapped.
		w.line("    const size_t rows=%s.rows, cols=%s.cols, stride=%s.stride, n=%s.len;", buf, buf, buf, buf)
		w.line("    if(!rows || !cols || stride<cols || cols>n || rows-1>(n-cols)/stride) return zmi_error(ZMH_INPUT,%d);", line)
		w.line("    if(r0<0 || (uint64_t)r0>=rows || r1<0 || (uint64_t)r1>=cols) return zmi_error(ZMH_INDEX,%d);", line)
		w.line("    const size_t pos=(size_t)r0*stride+(size_t)r1;")
	} else {
		w.line("    if(r0<0 || (uint64_t)r0>=%s.len) return zmi_error(ZMH_INDEX,%d);", buf, line)
		w.line("    const size_t pos=(size_t)r0;")
	}
	if b.write {
		switch b.storage {
		case "u8", "u16", "u32":
			w.line("    if((uint64_t)%s>UINT%s_MAX) return zmi_error(ZMH_ARITHMETIC,%d);", value, b.storage[1:], line)
		case "i8", "i16", "i32":
			bits := b.storage[1:]
			w.line("    if(%s<INT%s_MIN || %s>INT%s_MAX) return zmi_error(ZMH_ARITHMETIC,%d);", value, bits, value, bits, line)
		case "f32":
			w.line("    if(!isfinite(%s) || fabs(%s)>(double)FLT_MAX) return zmi_error(ZMH_ARITHMETIC,%d);", value, value, line)
		case "f64":
			w.line("    if(!isfinite(%s)) return zmi_error(ZMH_ARITHMETIC,%d);", value, line)
		case "v14":
			w.line("    if(zmi_rank(%s)<0) return zmi_error(ZMH_V14,%d);", value, line)
		}
		w.line("    %s.data[pos]=(%s)%s;", buf, b.ctype, value)
		w.line("    return zmi_integer(0);")
		return
	}
	switch b.storage {
	case "f16", "bf16":
		// Decode exact finite values in binary64, including subnormals and
		// signed zero. No dependency on half intrinsics or host float layout.
		mant, bias, maxExp := 10, 15, 31
		if b.storage == "bf16" {
			mant, bias, maxExp = 7, 127, 255
		}
		w.line("    const unsigned bits=%s.data[pos];", buf)
		w.line("    const int e=(int)((bits>>%d)&%du);", mant, maxExp)
		w.line("    if(e==%d) return zmi_error(ZMH_INPUT,%d);", maxExp, line)
		w.line("    const unsigned m=(bits&%du)+(e ? %du : 0u);", (1<<mant)-1, 1<<mant)
		w.line("    const double v=ldexp((double)m,(e ? e : 1)-%d);", bias+mant)
		w.line("    return zmi_float((bits&32768u) ? -v : v);")
	case "f32", "f64":
		w.line("    double v=(double)%s.data[pos];", buf)
		w.line("    if(!isfinite(v)) return zmi_error(ZMH_INPUT,%d);", line)
		w.line("    return zmi_float(v);")
	case "v14":
		w.line("    int64_t v=%s.data[pos];", buf)
		w.line("    if(zmi_rank(v)<0) return zmi_error(ZMH_V14,%d);", line)
		w.line("    return zmi_integer(v);")
	default:
		w.line("    return zmi_integer((int64_t)%s.data[pos]);", buf)
	}
}
