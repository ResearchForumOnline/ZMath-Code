// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

func dialect(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".zq":
		return "zq"
	case ".py", ".zpy":
		return "py"
	case ".js", ".mjs", ".zjs":
		return "js"
	case ".ts", ".zts":
		return "ts"
	case ".c":
		return "c"
	case ".cpp", ".cc", ".cxx", ".zcpp":
		return "cpp"
	}
	return "zm"
}
func mathAlias(s string) bool {
	switch s {
	case "pi", "sin", "cos", "tan", "exp", "sqrt", "log", "log2", "ceil", "floor", "tanh", "fabs", "pow", "hypot", "atan2":
		return true
	}
	return false
}

func prepare(src, lang string) (string, error) {
	if lang != "py" && lang != "ts" && lang != "js" {
		return src, nil
	}
	lines := strings.Split(src, "\n")
	for n, line := range lines {
		t := strings.TrimSpace(line)
		if lang == "py" {
			if t == "import math" {
				lines[n] = ""
				continue
			}
			if strings.HasPrefix(t, "from math import ") {
				for _, f := range strings.Split(t[17:], ",") {
					if !mathAlias(strings.TrimSpace(f)) {
						return "", fmt.Errorf("line %d: unsupported math import %s", n+1, f)
					}
				}
				lines[n] = ""
				continue
			}
			if strings.HasPrefix(t, "import ") || strings.HasPrefix(t, "from ") {
				return "", fmt.Errorf("line %d: use the ZPython bridge for external modules", n+1)
			}
		} else {
			if strings.HasPrefix(t, "export function ") {
				lines[n] = strings.Replace(line, "export function ", "function ", 1)
			}
		}
	}
	return strings.Join(lines, "\n"), nil
}
func translate(src, lang string) (string, error) {
	if lang == "zq" {
		return quantumSource(src)
	}
	if lang == "zm" {
		return "", fmt.Errorf("choose a .py, .js, .ts, .c or .cpp source file")
	}
	s, err := prepare(src, lang)
	if err != nil {
		return "", err
	}
	tree, err := parse(s, lang)
	if err != nil {
		return "", err
	}
	if _, err = lower(tree, lang); err != nil {
		return "", err
	}
	var o strings.Builder
	fmt.Fprintf(&o, "# %s import. Check the numeric and scope rules in docs/LANGUAGE.md.\n", map[string]string{"py": "ZPython", "js": "ZJavaScript", "ts": "ZTypeScript", "cpp": "ZC++", "c": "ZC"}[lang])
	var write func(*expr)
	write = func(x *expr) {
		switch x.op {
		case "name", "num", "str":
			o.WriteString(x.s)
		case "unary":
			o.WriteString("(")
			o.WriteString(x.s + " ")
			write(x.args[0])
			o.WriteString(")")
		case "index":
			write(x.args[0])
			o.WriteString("[")
			write(x.args[1])
			o.WriteString("]")
		case "binary":
			if lang == "py" && x.s == "%" {
				o.WriteString("pymod(")
				write(x.args[0])
				o.WriteString(", ")
				write(x.args[1])
				o.WriteString(")")
				return
			}
			o.WriteString("(")
			if (lang == "py" || lang == "js" || lang == "ts") && x.s == "/" {
				o.WriteString("f64(")
				write(x.args[0])
				o.WriteString(")")
			} else {
				write(x.args[0])
			}
			o.WriteString(" " + x.s + " ")
			write(x.args[1])
			o.WriteString(")")
		case "call":
			o.WriteString(x.s + "(")
			for i, a := range x.args {
				if i != 0 {
					o.WriteString(", ")
				}
				write(a)
			}
			o.WriteString(")")
		}
	}
	var body func([]*stmt, int)
	body = func(stmts []*stmt, level int) {
		space := strings.Repeat("    ", level)
		for _, s := range stmts {
			o.WriteString(space)
			switch s.op {
			case "let":
				o.WriteString("let " + s.name)
				if s.typ != "" {
					o.WriteString(": " + s.typ)
				}
				o.WriteString(" = ")
				write(s.args[0])
			case "set":
				write(s.args[0])
				o.WriteString(" = ")
				write(s.args[1])
			case "eval":
				write(s.args[0])
			case "return":
				o.WriteString("return")
				if len(s.args) > 0 {
					o.WriteString(" ")
					write(s.args[0])
				}
			case "print":
				o.WriteString("print(")
				for j, e := range s.args {
					if j > 0 {
						o.WriteString(", ")
					}
					write(e)
				}
				o.WriteString(")")
			case "if", "for", "cfor", "while":
				switch s.op {
				case "for":
					o.WriteString("for " + s.name + " in range(")
					for j, e := range s.args {
						if j != 0 {
							o.WriteString(", ")
						}
						write(e)
					}
					o.WriteString(")")
				case "cfor":
					o.WriteString("for (let " + s.name + " = ")
					write(s.args[0])
					o.WriteString("; " + s.name + " < ")
					write(s.args[1])
					o.WriteString("; " + s.name + "++)")
				default:
					o.WriteString(s.op + " ")
					write(s.args[0])
				}
				o.WriteString(" {\n")
				body(s.body, level+1)
				o.WriteString(space + "}")
				if len(s.other) > 0 {
					o.WriteString(" else {\n")
					body(s.other, level+1)
					o.WriteString(space + "}")
				}
			default:
				o.WriteString(s.op)
			}
			o.WriteString("\n")
		}
	}
	for _, f := range tree.fns {
		o.WriteString("\nfn " + f.s + "(")
		for i, a := range f.args {
			if i > 0 {
				o.WriteString(", ")
			}
			o.WriteString(a.name + ": " + a.typ)
		}
		o.WriteString(") -> " + f.result + " {\n")
		body(f.body, 1)
		o.WriteString("}\n")
	}
	result := o.String()
	if _, err := compile(result, "zm"); err != nil {
		return "", fmt.Errorf("translation validation: %w", err)
	}
	return result, nil
}
