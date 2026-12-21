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

func nativeSource(p *program) ([]byte, error) {
	main := p.find("main")
	if main < 0 {
		return nil, fmt.Errorf("native output requires main")
	}
	var s strings.Builder
	write := func(t string, a ...any) { fmt.Fprintf(&s, t+"\n", a...) }
	write("package main\nimport (\"os\"; \"fmt\")")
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
		for pc, i := range f.Code {
			if targets[pc] {
				write("L%d:", pc)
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
					write("%s", e)
				} else {
					write("%s=%s", d, e)
				}
			}
			switch i.Op {
			case "zmirror":
				put("m.zmirror(" + a + ")")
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
					switch i.S {
					case "v14":
						put("m.word(" + r(i.Args[0]) + ")")
					case "unv14":
						put("m.decode(" + r(i.Args[0]) + ")")
					case "valid14":
						put("truth(decodeWord(" + r(i.Args[0]) + ")>=0)")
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
	write("fmt.Print(m.out.String());return nil}\nfunc main(){if err:=start();err!=nil{reportError(err)}}")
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
