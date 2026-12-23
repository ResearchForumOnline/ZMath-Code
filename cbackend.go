//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed runtime/ring.h
var cRing string

//go:embed runtime/numeric.h
var cRuntime string

//go:embed runtime/geometry.h
var cGeometry string

// Do not add tables and helpers to unrelated numeric and byte kernels.
func usesGeometry(p *program) bool {
	for _, f := range p.Funcs {
		for _, i := range f.Code {
			if i.Op == "builtin" {
				switch i.S {
				case "pair", "phasedot", "zreflect", "zinner", "zalign", "recover14":
					return true
				}
			}
		}
	}
	return false
}

// A direct z5 conversion already checked its payload. Reuse that payload
// for the dot product only while both registers still have the same values.
// The original conversion, its range check and the block charge stay in C.
func checkedPayload(code []instruction, starts map[int]bool, pc, word int) (int, bool) {
	for j := pc - 1; j >= 0 && pc-j <= 24 && !starts[j+1]; j-- {
		x := code[j]
		if x.D != word {
			continue
		}
		if x.Op != "builtin" || x.S != "z5" || len(x.Args) != 1 {
			break
		}
		src := x.Args[0]
		for k := j; k < pc; k++ {
			if code[k].D == src {
				return 0, false
			}
		}
		return src, true
	}
	return 0, false
}

//go:embed runtime/signals.h
var cSignals string

//go:embed runtime/reduce.h
var cReduce string

//go:embed runtime/blocks.h
var cBlocks string

//go:embed runtime/energy.h
var cEnergy string

//go:embed runtime/filter.h
var cFilter string

func cQuote(s string) string {
	var out strings.Builder
	out.WriteByte('"')
	for _, v := range []byte(s) {
		fmt.Fprintf(&out, "\\x%02x", v)
	}
	out.WriteByte('"')
	return out.String()
}

// All vectors start zero. If every store preserves a 14-bit bound, all
// subsequent loads satisfy it as well, including through aliases. Unknown
// definitions and multi-write registers deliberately lose this fact.
func compactCells(p *program) bool {
	for _, f := range p.Funcs {
		count := make([]int, len(f.Types))
		for i := 0; i < f.Params; i++ {
			count[i]++
		}
		for _, x := range f.Code {
			switch x.Op {
			case "store", "jmp", "jz", "jnz", "text", "print", "ret", "step":
				continue
			}
			if x.D >= 0 {
				count[x.D]++
			}
		}
		ok := make([]bool, len(f.Types))
		for _, x := range f.Code {
			if x.Op == "builtin" && x.S == "zhist" {
				return false
			}
			if x.Op == "store" {
				if !ok[x.B] {
					return false
				}
				continue
			}
			if x.D < 0 || x.D >= len(ok) || count[x.D] != 1 {
				continue
			}
			switch x.Op {
			case "move":
				ok[x.D] = ok[x.A]
			case "const":
				ok[x.D] = x.Imm >= 0 && x.Imm < 16384
			case "load", "not", "bool", "==", "!=", "<", ">", "<=", ">=":
				ok[x.D] = true
			case "&":
				ok[x.D] = ok[x.A] || ok[x.B]
			case "^", "|":
				ok[x.D] = ok[x.A] && ok[x.B]
			case "builtin":
				switch x.S {
				case "v14", "pack5", "mirror", "raw14", "unv14", "value5", "valid14", "first", "second":
					ok[x.D] = true
				}
			}
		}
	}
	return true
}
func cSource(p *program, bytesMode bool) ([]byte, error) {
	entry := p.find("main")
	if entry < 0 {
		return nil, fmt.Errorf("missing main")
	}
	f := p.Funcs[entry]
	if bytesMode {
		if f.Params != 2 || f.Types[0] != "vec" || f.Types[1] != "i64" || f.Result != "i64" {
			return nil, fmt.Errorf("use fn main(data: vec, arg: i64) -> i64")
		}
		for _, g := range p.Funcs {
			for _, op := range g.Code {
				if op.Op == "store" || op.Op == "text" || op.Op == "print" ||
					(op.Op == "builtin" && (op.S == "zeros" || op.S == "zhist" || op.S == "zfold5" || op.S == "zunfold5")) {
					return nil, fmt.Errorf("line %d: byte functions require read-only input and a scalar result", op.Line)
				}
			}
		}
	} else {
		for _, t := range f.Types[:f.Params] {
			if t == "vec" {
				return nil, fmt.Errorf("main must take scalar inputs")
			}
		}
	}
	if f.Result == "vec" {
		return nil, fmt.Errorf("return a scalar from main")
	}
	var out strings.Builder
	put := func(s string, args ...any) { fmt.Fprintf(&out, s+"\n", args...) }
	put("/* V14 table by Shafaet Brady Hussain, CC BY 4.0 https://doi.org/10.5281/zenodo.25464668 */")
	put("static const unsigned short W[32]={")
	for _, v := range codewords {
		put("%d,", v)
	}
	put("};\nstatic const unsigned char P[32][2]={")
	for _, q := range phases {
		put("{%d,%d},", q[0], q[1])
	}
	put("};\nstatic const char *LABEL[32]={")
	for i, q := range phases {
		put("%s,", cQuote(fmt.Sprintf("%05b [%s, %s] %014b", i, phaseNames[q[0]], phaseNames[q[1]], codewords[i])))
	}
	put("};")
	if bytesMode {
		put("#define ZM_BYTES 1")
	}
	// Construct the exact reverse lookup at build time. Most programs
	// never use it, so the linker can now discard it altogether.
	if table, ok := compactWords(); ok {
		put("#define ZM_TAGS 1")
		put("static const unsigned int tags[64]={")
		for index, v := range table {
			if v != 0 {
				put("[%d]=%d,", index, v)
			}
		}
		put("};")
	} else {
		put("static const unsigned char rev[16384]={")
		for index, v := range codewords {
			put("[%d]=%d,", v, index+1)
		}
		put("};")
	}
	if bytesMode || compactCells(p) {
		put("#define ZM_COMPACT 1")
	}
	mask, tags := signalCells(p)
	if bytesMode || os.Getenv("ZMATH_FULL_WORDS") == "1" || !compactCells(p) {
		tags = nil
	}
	if tags != nil {
		put("#define ZM_SIGNAL %d", mask)
	}
	put("%s", cRuntime)
	if !bytesMode {
		put("%s", cRing)
	}
	if bytesMode && usesPairDecode(p) && os.Getenv("ZMATH_SCALAR") != "1" {
		put("%s", pairShuffleTable())
	}
	put("%s", cBlocks)
	if usesGeometry(p) {
		put("static const signed char INNER[32][32]={")
		for _, row := range innerProducts {
			out.WriteByte('{')
			for _, x := range row {
				fmt.Fprintf(&out, "%d,", x)
			}
			put("},")
		}
		put("};")
		put("static const unsigned short PAIR[6][6]={")
		for _, row := range pairWords {
			put("{%d,%d,%d,%d,%d,%d},", row[0], row[1], row[2], row[3], row[4], row[5])
		}
		put("};")
		put("%s", cGeometry)
	}
	put("%s", cReduce)
	if bytesMode {
		put("%s", cEnergy)
		put("%s", cFilter)
	}
	put("%s", cSignals)
	ty := func(t string) string {
		if t == "vec" {
			return "V"
		}
		return "I"
	}
	reg := func(k int) string { return fmt.Sprintf("r%d", k) }
	var terminal map[int]bool
	if bytesMode && os.Getenv("ZMATH_SCALAR") != "1" {
		terminal = terminalByteLoops(p, entry)
	}
	regs := 0
	for n, g := range p.Funcs {
		regs += len(g.Types)
		if regs > 12000 {
			return nil, fmt.Errorf("numeric backend register limit")
		}
		if g.Result == "f64" {
			return nil, fmt.Errorf("use native for floating point")
		}
		var params []string
		if bytesMode {
			params = append(params, "I *remaining")
		}
		for j, t := range g.Types {
			if t == "f64" {
				return nil, fmt.Errorf("use native for floating point")
			}
			if j < g.Params {
				params = append(params, ty(t)+" "+reg(j))
			}
		}
		if len(params) == 0 {
			params = []string{"void"}
		}
		qualifier := ""
		if bytesMode && inlineByteHelper(g.Code) && os.Getenv("ZMATH_SCALAR") != "1" {
			qualifier = "ZM_SHORT "
		}
		declaration := qualifier
		if bytesMode && n != entry && len(g.Code) >= 40 && os.Getenv("ZMATH_SCALAR") != "1" {
			// Leave large loops in their own functions. Inlining can force
			// every branch of a dispatcher to set up the heaviest stack frame.
			for i, op := range g.Code {
				if op.Op == "jmp" && op.D < i {
					declaration = "ZM_LOOP_FN "
					break
				}
			}
		}
		if terminal[n] {
			// Inline once into a leaf with a scalar calling convention.
			// Do not fold any of the original instruction charges.
			declaration = "ZM_SHORT "
		}
		put("static %s%s f%d(%s){", declaration, ty(g.Result), n, strings.Join(params, ","))
		for j := g.Params; j < len(g.Types); j++ {
			put("%s r%d={0};", ty(g.Types[j]), j)
		}
		if qualifier == "" {
			put("charge(1);")
		}
		start := map[int]bool{0: true}
		for j, x := range g.Code {
			switch x.Op {
			case "jmp", "jnz", "jz":
				start[x.D] = true
				start[j+1] = true
			case "ret":
				start[j+1] = true
			}
		}
		blockStart := out.Len()
		lines := make([]string, len(g.Code))
		prefix := make([]string, len(g.Code))
		for pc, i := range g.Code {
			prev := out.Len()
			if start[pc] {
				end := pc + 1
				for end < len(g.Code) && !start[end] {
					end++
				}
				cost := end - pc
				// Short helpers have no back edge. Their entry cost can
				// be accounted for together with their first block.
				if pc == 0 && qualifier != "" {
					cost++
				}
				put("L%d: charge(%d);", pc, cost)
			}
			prefix[pc] = out.String()[prev:]
			prev = out.Len()
			a, b, d := reg(i.A), reg(i.B), reg(i.D)
			emit := func(v string) {
				if i.D >= 0 {
					put("%s=%s;", d, v)
				} else {
					put("%s;", v)
				}
			}
			var args []string
			for _, v := range i.Args {
				args = append(args, reg(v))
			}
			op := nameFor(i.Word, i.Ext)
			switch op {
			case "const":
				emit(fmt.Sprintf("(I)UINT64_C(%d)", uint64(i.Imm)))
			case "move":
				emit(a)
			case "inv":
				emit("~" + a)
			case "neg":
				emit("(I)(-(U)" + a + ")")
			case "not":
				emit("!" + a)
			case "bool":
				emit("!!" + a)
			case "zmirror":
				emit("mirror(" + a + ")")
			case "z+", "z-", "z*", "z^", "z&", "z|":
				emit("W[(dec(" + a + ")" + op[1:] + "dec(" + b + "))&31]")
			case "z==", "z!=":
				emit(a + op[1:] + b)
			case "+", "-", "*":
				emit("(I)((U)" + a + op + "(U)" + b + ")")
			case "/", "//", "%", "pymod":
				emit(fmt.Sprintf("divop(%s,%s,%d)", a, b, map[string]int{"/": 0, "//": 1, "%": 2, "pymod": 3}[op]))
			case ">>":
				emit(a + ">>shift(" + b + ")")
			case "<<":
				emit("(I)((U)" + a + "<<shift(" + b + "))")
			case "<", ">", "<=", ">=", "==", "!=", "&", "^", "|":
				emit(a + op + b)
			case "step":
				put("if(!%s)stop(\"zero step\");", a)
			case "within":
				emit("within(" + a + "," + b + "," + args[0] + ")")
			case "advance":
				emit("advance(" + a + "," + b + ")")
			case "load":
				emit("raw(*cell(" + a + "," + b + "))")
			case "store":
				value := b
				if tags != nil {
					value = tags[n][pc]
				}
				put("*cell(%s,%s)=%s;", d, a, value)
			case "jmp":
				put("goto L%d;", i.D)
			case "jz":
				put("if(!%s)goto L%d;", a, i.D)
			case "jnz":
				put("if(%s)goto L%d;", a, i.D)
			case "call":
				if i.A >= n {
					return nil, fmt.Errorf("line %d: define helpers before callers and use native for recursion", i.Line)
				}
				if terminal[i.A] {
					emit(fmt.Sprintf("zm_end%d(%s.p,%s.n,budget)", i.A, args[0], args[0]))
					break
				}
				if bytesMode {
					args = append([]string{"remaining"}, args...)
				}
				emit(fmt.Sprintf("f%d(%s)", i.A, strings.Join(args, ",")))
			case "text":
				put("text(%s,%d);", cQuote(i.S), len(i.S))
			case "print":
				put("printnum(%s,%d);", a, truth(g.Types[i.A] == "z5"))
			case "ret":
				if i.A < 0 {
					put("return 0;")
				} else {
					put("return %s;", a)
				}
			case "builtin":
				joined := strings.Join(args, ",")
				switch i.S {
				case "zfold5", "zunfold5":
					emit(fmt.Sprintf("zm_ring_words(%s,%d)", joined, truth(i.S == "zunfold5")))
				case "zeros":
					emit("vec(" + joined + ")")
				case "len":
					emit(joined + ".n")
				case "dot8", "sad8", "bits8", "eqmask", "diffmask":
					emit("zm_" + i.S + "(ZM_PASS " + joined + ")")
				case "parity64", "popcount", "ctz", "u16le", "u64le", "decimal_pair", "recover14", "pair":
					emit("zm_" + i.S + "(" + joined + ")")
				case "raw14":
					emit(joined)
				case "from14":
					emit("(dec(" + joined + ")," + joined + ")")
				case "v14", "z5":
					emit("word(" + joined + ")")
				case "unv14", "value5":
					emit("dec(" + joined + ")")
				case "valid14":
					emit("valid(" + joined + ")")
				case "zinner":
					x, okX := checkedPayload(g.Code, start, pc, i.Args[0])
					y, okY := checkedPayload(g.Code, start, pc, i.Args[1])
					if okX && okY && os.Getenv("ZMATH_SCALAR") != "1" {
						emit("inner5(" + reg(x) + "," + reg(y) + ")")
					} else {
						emit("zinner(" + joined + ")")
					}
				case "mirror", "signed5", "phasedot", "zreflect":
					emit(i.S + "(" + joined + ")")
				case "zalign":
					emit("zalign(ZM_PASS " + joined + ")")
				case "first", "second":
					emit(fmt.Sprintf("P[dec(%s)][%d]", joined, truth(i.S == "second")))
				case "pack5":
					emit("pack(" + joined + ")")
				case "dot", "zdot":
					emit(fmt.Sprintf("dot(ZM_PASS %s,%d)", joined, truth(i.S == "zdot")))
				case "zmirrors", "zcenter", "zdist":
					emit(fmt.Sprintf("stats(ZM_PASS %s,%d)", joined, map[string]int{"zdist": 1, "zmirrors": 2, "zcenter": 3}[i.S]))
				case "zhist":
					emit("counts(" + joined + ")")
				case "zinvalid":
					emit("invalid(ZM_PASS " + joined + ")")
				case "assert":
					put("if(!%s)stop(\"assertion failed\");", joined)
				case "min", "max":
					emit(args[0] + map[string]string{"min": "<", "max": ">"}[i.S] + args[1] + "?" + args[0] + ":" + args[1])
				case "pymod":
					emit("divop(" + joined + ",3)")
				default:
					return nil, fmt.Errorf("line %d: %s requires the full native backend", i.Line, i.S)
				}
			default:
				return nil, fmt.Errorf("line %d: %s requires the full native backend", i.Line, op)
			}
			lines[pc] = out.String()[prev:]
		}
		fused := map[int]string{}
		if bytesMode && os.Getenv("ZMATH_SCALAR") != "1" {
			// Keep slow paths small. Duplicating inline vector code for
			// every fallback can dwarf the checked hot loop.
			for pc := range g.Code {
				if !start[pc] {
					continue
				}
				if tile := tileLoop(g.Code, pc, start); tile != "" {
					fused[pc] = tile
				} else if fast := rowEnergy(g.Code, pc); fast != "" {
					fused[pc] = fast
					for k := pc + 2; k < g.Code[pc+1].D-2; k++ {
						lines[k] = strings.Replace(lines[k], "=zm_dot8(", "=zm_checked_dot(", 1)
					}
				} else if fast := maskLoop(g.Code, pc, lines, start); fast != "" {
					fused[pc] = fast
					for k := pc + 2; k < g.Code[pc+1].D-2; k++ {
						lines[k] = strings.Replace(lines[k], "=zm_eqmask(", "=zm_checked_mask(", 1)
					}
				}
			}
			groupProducts(g.Code, start, lines)
		}
		header := out.String()[:blockStart]
		out.Reset()
		out.WriteString(header)
		for j, line := range lines {
			if start[j] && os.Getenv("ZMATH_SCALAR") != "1" {
				if bytesMode {
					out.WriteString(sparseSum(g.Code, j))
					out.WriteString(fused[j])
					out.WriteString(byteLoop(g.Code, j, lines, start))
				} else {
					out.WriteString(unrollSeries(g.Code, j, lines))
				}
			}
			out.WriteString(prefix[j])
			out.WriteString(line)
		}
		put("}")
		if terminal[n] {
			// The byte ABI checks the size before entering user code. Its
			// only vector is read-only and has at most maxCells bytes.
			// Keep a signed wide budget for exact exhaustion handling.
			put("static ZM_OUTLINE I zm_end%d(const uint8_t *p,uint32_t n,I left){V v={p,n};return f%d(&left,v);}", n, n)
		}
	}
	if bytesMode {
		if compactByteEntry(f.Code, terminal) {
			put("#ifdef __clang__")
			put("__attribute__((minsize))")
			put("#endif")
		}
		put("int64_t zmath_bytes(const uint8_t *data,size_t n,int64_t arg){")
		put("if(n>1048576 || (n && !data))stop(\"invalid byte input\");")
		put("I fuel=50000000-(I)n;")
		put("V input={data,(I)n}; return f%d(&fuel,input,arg);}", entry)
		put("#undef stop")
		return []byte(out.String()), nil
	}
	put("int main(int argc,char **argv){if(argc!=%d)stop(\"wrong argument count\");", f.Params+1)
	var args []string
	for j, t := range f.Types[:f.Params] {
		args = append(args, fmt.Sprintf("scalar(argv[%d],%d)", j+1, truth(t == "z5")))
	}
	put("I result=f%d(%s);", entry, strings.Join(args, ","))
	if f.Result != "void" {
		put("printnum(result,%d);putchar(10);", truth(f.Result == "z5"))
	}
	put("return 0;}")
	return []byte(out.String()), nil
}
func cBuild(p *program, out string, emit bool) error {
	src, e := cSource(p, false)
	if e != nil {
		return e
	}
	if emit {
		if !strings.HasSuffix(out, ".c") {
			return fmt.Errorf("use a new .c output")
		}
		return writeNew(out, src, 0644)
	}
	if _, e := os.Lstat(out); !os.IsNotExist(e) {
		return fmt.Errorf("choose a new executable path")
	}
	cc := os.Getenv("ZMATH_CC")
	if cc == "" {
		for _, name := range []string{"clang", "gcc", "cc", "zig"} {
			if p, e := exec.LookPath(name); e == nil {
				cc = p
				break
			}
		}
	}
	if cc == "" {
		return fmt.Errorf("fast needs clang, gcc or zig on PATH, or a ZMATH_CC path")
	}
	dir, e := os.MkdirTemp("", "zmath-cc-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	if e = writeNew(filepath.Join(dir, "kernel.c"), src, 0600); e != nil {
		return e
	}
	bin := "program"
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	args := []string{"-std=c17", "-O3", "kernel.c", "-o", bin}
	if strings.TrimSuffix(filepath.Base(cc), ".exe") == "zig" {
		args = append([]string{"cc"}, args...)
	}
	cmd := exec.Command(cc, args...)
	cmd.Dir = dir
	cmd.Env = toolEnvironment(false)
	if msg, e := cmd.CombinedOutput(); e != nil {
		return fmt.Errorf("C compilation: %v %s", e, msg)
	}
	b, e := os.ReadFile(filepath.Join(dir, bin))
	if e != nil {
		return e
	}
	return writeNew(out, b, 0700)
}
