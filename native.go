//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	_ "embed"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

//go:embed machine.go
var runtimeSource string

//go:embed codebook.go
var wordsSource string

// Bits 2 through 7 separate all 32 V14 words. Keep the full word as
// a tag and verify it, including the high bits of an arbitrary i64. A
// vacant slot is zero. The marker bit also distinguishes index zero.
func compactWords() (table [64]uint32, ok bool) {
	for i, w := range codewords {
		idx := (w >> 2) & 63
		if table[idx] != 0 || w < 0 || w >= 1<<14 {
			return table, false
		}
		table[idx] = uint32(w<<6) | 32 | uint32(i)
	}
	return table, true
}

// Emit constants so process startup need not build any tables. Unused
// data can be removed by the linker. Preserve the direct lookup for the
// inner product, including its invalid-word marker.
func nativeWordTables(s *strings.Builder) {
	table, ok := compactWords()
	if ok {
		fmt.Fprintln(s, "var nativeWords=[64]uint32{")
		for i, v := range table {
			if v != 0 {
				fmt.Fprintf(s, "%d:%d,\n", i, v)
			}
		}
		fmt.Fprintln(s, "}")
		fmt.Fprintln(s, "func decodeWord(n int64) int64 { t:=nativeWords[(n>>2)&63]; if t==0 || int64(t>>6)!=n {return -1};return int64(t&31) }")
	} else {
		// Keep future codebooks correct even if their projections collide.
		fmt.Fprintln(s, "func decodeWord(n int64) int64 { for i,w:=range codewords{if n==w{return int64(i)}};return -1 }")
	}
	fmt.Fprintln(s, "var laneTable=[1<<14]uint8{")
	for i, w := range codewords {
		fmt.Fprintf(s, "%d:%d,\n", w, 48+signed5(int64(i)))
	}
	fmt.Fprintln(s, "}")
	fmt.Fprintln(s, "func productLanes() *[1<<14]uint8 { return &laneTable }")
}

// Keep the two proven coefficients literal in the standalone loop.
// A sign-mask absolute value uses modulo-2^64 arithmetic, including
// MinInt64 where max(d,-d) has the same bit pattern as d.
func nativeFilter(s *strings.Builder, name string, k, center int64) {
	fmt.Fprintf(s, "func %s(e *vectorEngine,v []int64) int64 { var total int64; i:=0\n", name)
	for _, width := range []int{8, 4} {
		fmt.Fprintf(s, "for ;i+%d<len(v);i+=%d{ w:=v[i:i+%d]\n", width+3, width, width+4)
		for j := 0; j < width; j++ {
			fmt.Fprintf(s, "{d:=w[%d]+w[%d]+%d*w[%d]-%d*(w[%d]+w[%d]); sign:=d>>63;total+=(d^sign)-sign}\n", j, j+4, center, j+2, k, j+1, j+3)
		}
		fmt.Fprintln(s, "}")
	}
	fmt.Fprintln(s, "e.retire(2*i,false);return total}")
}

func nativeSource(p *program) ([]byte, error) {
	main := p.find("main")
	if main < 0 {
		return nil, fmt.Errorf("native output requires main")
	}
	var s strings.Builder
	write := func(t string, a ...any) { fmt.Fprintf(&s, t+"\n", a...) }
	write("package main\nimport (\"os\")")
	nativeWordTables(&s)
	var helpers strings.Builder
	specialized := map[[2]int64]string{}
	for n, f := range p.Funcs {
		r := func(i int) string { return fmt.Sprintf("r%d", i) }
		sig := []string{"m *machine"}
		for j := 0; j < f.Params; j++ {
			sig = append(sig, r(j)+" int64")
		}
		write("func zfn%d(%s) int64 {", n, strings.Join(sig, ","))
		write("m.enter()")
		for j := f.Params; j < len(f.Types); j++ {
			write("var %s int64; _=%s", r(j), r(j))
		}
		targets := map[int]bool{}
		starts := map[int]bool{0: true}
		for pc, op := range f.Code {
			switch op.Op {
			case "jmp", "jnz", "jz":
				targets[op.D] = true
				starts[op.D] = true
				starts[pc+1] = true
			case "ret":
				starts[pc+1] = true
			}
		}
		// In a straight-line sequence, the source of a checked Z5 word
		// already gives its five-bit value. Remember only a contiguous
		// chain, never a value across a join or a source assignment.
		word, origin, flip := -1, -1, false
		for pc, i := range f.Code {
			if starts[pc] {
				word = -1
			}
			known := word >= 0
			src := origin
			mask := flip
			prev := word
			word = -1
			if i.D >= 0 && i.D != src && known && i.A == prev && (i.Op == "move" || i.Op == "zmirror") {
				word = i.D
				if i.Op == "zmirror" {
					flip = !flip
				}
			} else if i.Op == "builtin" && (i.S == "z5" || i.S == "pack5" || i.S == "v14") && i.D != i.Args[0] {
				word, origin, flip = i.D, i.Args[0], false
			}
			if targets[pc] {
				write("L%d:", pc)
			}
			// The label precedes the guard, with no new live variables at
			// a jump target. Insufficient fuel takes the original block
			// path, preserving native charge order and error locations.
			if targets[pc] && i.Op == "<" {
				if w, ok := planWindow(&f, pc); ok {
					key := [2]int64{w.k, w.center}
					name := specialized[key]
					if name == "" && len(specialized) < 16 {
						name = fmt.Sprintf("nativeBlock%d", len(specialized))
						specialized[key] = name
						nativeFilter(&helpers, name, w.k, w.center)
					}
					eval := fmt.Sprintf("%s(&m.auto,v)", name)
					if name == "" {
						eval = fmt.Sprintf("m.auto.filter(v,%d,%d)", w.k, w.center)
					}
					write("if v,n:=m.filterSpan(r%d,r%d,r%d,r%d,%d);n>0 { r%d+=%s;r%d+=n }", w.source, w.idx, w.limit, w.step, w.cost, w.sum, eval, w.idx)
				}
			}
			if starts[pc] {
				end := pc + 1
				for end < len(f.Code) && !starts[end] {
					end++
				}
				write("m.line=%d;m.charge(%d)", i.Line, end-pc)
			}
			a, b, d := r(i.A), r(i.B), r(i.D)
			put := func(e string) {
				if i.D < 0 {
					write("_=%s", e)
				} else {
					write("%s=%s", d, e)
				}
			}
			switch i.Op {
			case "zmirror":
				if known && i.A == prev {
					put(a + "^0x3ffc")
				} else {
					put("m.zmirror(" + a + ")")
				}
			case "z+", "z-", "z*", "z&", "z|", "z^", "z==", "z!=":
				put("m.zalu(" + strconv.Quote(i.Op) + "," + a + "," + b + ")")
			case "const":
				put(strconv.FormatInt(i.Imm, 10))
			case "move":
				put(a)
			case "itof":
				put("asBits(float64(" + a + "))")
			case "ftoi":
				put("m.callBuiltin(\"i64\"," + a + ")")
			case "neg":
				if f.Types[i.A] == "i64" {
					put("-" + a)
				} else {
					put("asBits(-real64(" + a + "))")
				}
			case "not":
				put("truth(" + a + "==0)")
			case "bool":
				put("truth(" + a + "!=0)")
			case "inv":
				put("^" + a)
			case "print":
				write("m.line=%d;m.num(%s,%q)", i.Line, a, f.Types[i.A])
			case "text":
				write("m.line=%d;m.write(%q)", i.Line, i.S)
			case "step":
				write("if %s==0{m.line=%d;m.stop(\"range step cannot be zero\")}", a, i.Line)
			case "load":
				write("m.line=%d", i.Line)
				put("*m.cell(" + a + "," + b + ")")
			case "store":
				write("m.line=%d;*m.cell(%s,%s)=%s", i.Line, d, a, b)
			case "jmp":
				write("goto L%d", i.D)
			case "jz":
				write("if %s==0{goto L%d}", a, i.D)
			case "jnz":
				write("if %s!=0{goto L%d}", a, i.D)
			case "within":
				put("within(" + a + "," + b + "," + r(i.Args[0]) + ")")
			case "advance":
				put("m.advance(" + a + "," + b + ")")
			case "call", "builtin":
				args := ""
				for _, k := range i.Args {
					args += "," + r(k)
				}
				write("m.line=%d", i.Line)
				if i.Op == "call" {
					put(fmt.Sprintf("zfn%d(m%s)", i.A, args))
				} else {
					// Keep the original validation and line for the encoding.
					// 31-i is the complement of the five decoded bits.
					if known && len(i.Args) == 1 && i.Args[0] == prev && (i.S == "value5" || i.S == "unv14" || i.S == "signed5" || i.S == "raw14") {
						value := "(" + r(src) + "&31)"
						if mask {
							value = "(" + value + "^31)"
						}
						if i.S == "signed5" {
							value = "signed5(" + value + ")"
						}
						if i.S == "raw14" {
							value = r(prev)
						}
						put(value)
						continue
					}
					switch i.S {
					case "pair", "phasedot", "zreflect", "zinner", "zalign":
						put("m." + i.S + "(" + args[1:] + ")")
					case "zfold5", "zunfold5":
						put(fmt.Sprintf("m.ringWords(%s,%t)", args[1:], i.S == "zunfold5"))
					case "zeros":
						put("m.alloc(" + r(i.Args[0]) + ")")
					case "len":
						put("int64(len(m.vector(" + r(i.Args[0]) + ")))")
					case "pack5":
						put("m.pack(" + r(i.Args[0]) + ")")
					case "signed5":
						put("signed5(m.decode(" + r(i.Args[0]) + "))")
					case "dot", "zdot":
						put(fmt.Sprintf("m.vectorDot(m.vector(%s),m.vector(%s),%t)", r(i.Args[0]), r(i.Args[1]), i.S == "zdot"))
					case "raw14":
						write("m.decode(%s)", r(i.Args[0]))
						put(r(i.Args[0]))
					case "v14", "z5":
						put("m.word(" + r(i.Args[0]) + ")")
					case "unv14", "value5":
						put("m.decode(" + r(i.Args[0]) + ")")
					case "valid14":
						put("truth(decodeWord(" + r(i.Args[0]) + ")>=0)")
					case "recover14":
						put("recover14(" + r(i.Args[0]) + ")")
					case "min", "max":
						put(i.S + "(" + args[1:] + ")")
					default:
						put("m.callBuiltin(" + strconv.Quote(i.S) + args + ")")
					}
				}
			case "ret":
				if i.A < 0 {
					a = "0"
				}
				write("m.depth--;return %s", a)
			default:
				op := i.Op
				floating := f.Types[i.A] == "f64"
				if floating {
					a = "real64(" + a + ")"
					b = "real64(" + b + ")"
				}
				if comparison(op) {
					put("truth(" + a + op + b + ")")
					continue
				}
				if floating {
					write("m.line=%d", i.Line)
					put("m.finite(" + a + op + b + ")")
					continue
				}
				switch op {
				case "/", "//", "%":
					write("m.line=%d", i.Line)
					put("m." + map[string]string{"/": "idiv", "//": "floor", "%": "rem"}[op] + "(" + a + "," + b + ")")
				case "pymod":
					put(a + "-m.floor(" + a + "," + b + ")*" + b)
				case "<<", ">>":
					put(a + op + "m.shift(" + b + ")")
				default:
					put(a + " " + op + " " + b)
				}
			}
		}
		write("}")
	}
	s.WriteString(helpers.String())
	f := p.Funcs[main]
	args := ""
	types := ""
	for i := 0; i < f.Params; i++ {
		args += fmt.Sprintf(",vals[%d]", i)
		types += strconv.Quote(f.Types[i]) + ","
	}
	write("func start()(err error){defer runtimeError(&err);m:=&machine{fuel:DefaultBudget}")
	write("vals,err:=arguments(os.Args[1:],[]string{%s});if err!=nil{return err};_=vals", types)
	write("v:=zfn%d(m%s);_=v", main, args)
	if f.Result == "vec" {
		return nil, fmt.Errorf("main cannot return a vector")
	}
	if f.Result != "void" {
		write("m.num(v,%q);m.write(\"\\n\")", f.Result)
	}
	write("if m.out.Len()!=0 {_,_=os.Stdout.WriteString(m.out.String())};return nil}\nfunc main(){if err:=start();err!=nil{reportError(err)}}")
	return format.Source([]byte(s.String()))
}

func native(p *program, out string) error {
	if _, err := os.Lstat(out); !os.IsNotExist(err) {
		return fmt.Errorf("choose an unused output path")
	}
	src, err := nativeSource(p)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "zmath-native-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	for name, text := range map[string]string{"machine.go": runtimeSource, "codebook.go": wordsSource, "main.go": string(src)} {
		if err = writeNew(filepath.Join(dir, name), []byte(text), 0600); err != nil {
			return err
		}
	}
	goexe, err := exec.LookPath("go")
	if err != nil {
		return fmt.Errorf("native builds need Go 1.24+ on PATH; run or build needs no Go installation")
	}
	tmp := filepath.Join(dir, "result.exe")
	cmd := exec.Command(goexe, "build", "-trimpath", "-buildvcs=false", "-o", tmp, "main.go", "machine.go", "codebook.go")
	cmd.Dir = dir
	cmd.Env = append(toolEnvironment(false), "GOTOOLCHAIN=local", "CGO_ENABLED=0", "GOFLAGS=", "GOWORK=off", "GOENV=off", "GOPROXY=off")
	if msg, e := cmd.CombinedOutput(); e != nil {
		return fmt.Errorf("native compilation: %v %s", e, msg)
	}
	data, err := os.ReadFile(tmp)
	if err != nil {
		return err
	}
	return writeNew(out, data, 0700)
}
