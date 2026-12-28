//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import "fmt"

// A buffer binding borrows typed host storage for this invocation. Only the
// named read or write operation is available. No pointer enters the program.
type bufferPort struct {
	ctype, zmtype, bounds string
	write                 bool
}

func checkedBuffer(f function, mode string) (bufferPort, error) {
	var b bufferPort
	switch mode {
	case "u8":
		b = bufferPort{"uint8_t", "i64", "r1<0 || r1>255", false}
	case "i8":
		b = bufferPort{"int8_t", "i64", "r1<INT8_MIN || r1>INT8_MAX", false}
	case "i16":
		b = bufferPort{"int16_t", "i64", "r1<INT16_MIN || r1>INT16_MAX", false}
	case "i32":
		b = bufferPort{"int32_t", "i64", "r1<INT32_MIN || r1>INT32_MAX", false}
	case "i64":
		b = bufferPort{"int64_t", "i64", "", false}
	case "f32":
		b = bufferPort{"float", "f64", "!isfinite(r1) || fabs(r1)>(double)FLT_MAX", false}
	case "f64":
		b = bufferPort{"double", "f64", "!isfinite(r1)", false}
	default:
		return b, fmt.Errorf("emit-host: unknown native buffer type %q for %s", mode, f.Name)
	}
	if f.Params == 1 && f.Types[0] == "i64" && f.Result == b.zmtype {
		return b, nil
	}
	if f.Params == 2 && f.Types[0] == "i64" && f.Types[1] == b.zmtype && f.Result == "void" {
		b.write = true
		return b, nil
	}
	return b, fmt.Errorf("emit-host: bind %s:%s as (i64) -> %s for reading or (i64, %s) -> void for writing", f.Name, mode, b.zmtype, b.zmtype)
}

func (w *headerWriter) bufferBody(f function, b bufferPort) {
	line := f.Code[0].Line
	buf := "ports->buf_" + f.Name
	w.line("    if(s->fuel--<=0) return zmi_error(ZMH_BUDGET,%d);", line)
	w.line("    if(!ports || !%s.data || %s.len>SIZE_MAX/sizeof(%s)) return zmi_error(ZMH_INPUT,%d);", buf, buf, b.ctype, line)
	w.line("    if(r0<0 || (uint64_t)r0>=%s.len) return zmi_error(ZMH_INDEX,%d);", buf, line)
	if b.write {
		if b.bounds != "" {
			w.line("    if(%s) return zmi_error(ZMH_ARITHMETIC,%d);", b.bounds, line)
		}
		w.line("    %s.data[(size_t)r0]=(%s)r1;", buf, b.ctype)
		w.line("    return zmi_integer(0);")
	} else if b.zmtype == "f64" {
		w.line("    double v=(double)%s.data[(size_t)r0];", buf)
		w.line("    if(!isfinite(v)) return zmi_error(ZMH_INPUT,%d);", line)
		w.line("    return zmi_float(v);")
	} else {
		w.line("    return zmi_integer((int64_t)%s.data[(size_t)r0]);", buf)
	}
}
