// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	maxSource = 1 << 20
	maxTokens = 120000
	maxDepth  = 160
	maxFns    = 512
	maxArity  = 32
)

type diagnostic struct {
	line int
	why  string
}

func (d diagnostic) Error() string {
	if d.line > 0 {
		return fmt.Sprintf("line %d: %s", d.line, d.why)
	}
	return d.why
}
func fail(line int, format string, a ...any) { panic(diagnostic{line, fmt.Sprintf(format, a...)}) }
func catch(err *error) {
	if x := recover(); x != nil {
		if d, ok := x.(diagnostic); ok {
			*err = d
		} else {
			panic(x)
		}
	}
}

type token struct {
	s    string
	line int
}

func ident(c byte) bool { return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func digit(c byte) bool { return c >= '0' && c <= '9' }
func validName(s string) bool {
	if len(s) == 0 || len(s) > 96 || !ident(s[0]) {
		return false
	}
	for i := 1; i < len(s); i++ {
		if !ident(s[i]) && !digit(s[i]) {
			return false
		}
	}
	return true
}

func lex(src, lang string) []token {
	if len(src) > maxSource || !utf8.ValidString(src) || strings.IndexByte(src, 0) >= 0 {
		fail(0, "source must be valid UTF-8, up to 1 MiB and free of NUL bytes")
	}
	src = strings.TrimPrefix(src, "\ufeff")
	var tokens []token
	widths := []int{0}
	indentStyle := false
	need := false
	brace := 0
	last := 0
	// Consume one line at a time. A source with many short lines needs
	// neither a second copy of the file nor a string header for each row.
	// Cut only CR followed by LF. Keep the empty row after a final LF so
	// token line numbers and end-of-file diagnostics stay identical.
	var scratch [16]string
	for rest, more := src, true; more; {
		var row string
		row, rest, more = strings.Cut(rest, "\n")
		if more {
			row, _ = strings.CutSuffix(row, "\r")
		}
		last++
		line := last
		if strings.IndexByte(row, '\t') >= 0 {
			fail(line, "use spaces for indentation")
		}
		s := strings.TrimLeft(row, " ")
		indent := len(row) - len(s)
		if s == "" {
			continue
		}
		if (lang == "cpp" || lang == "c") && strings.HasPrefix(s, "#") {
			switch strings.Join(strings.Fields(s), "") {
			case "#include<iostream>", "#include<cstdio>", "#include<stdio.h>", "#include<cstdint>", "#include<stdint.h>", "#include<cmath>", "#include<math.h>":
				continue
			}
			fail(line, "unsupported preprocessor directive")
		}
		a := scratch[:0]
		for i := 0; i < len(s); {
			c := s[i]
			if c == ' ' {
				i++
				continue
			}
			if c == '#' && (lang == "zm" || lang == "py") {
				break
			}
			if (lang == "cpp" || lang == "c" || lang == "js" || lang == "ts") && strings.HasPrefix(s[i:], "//") {
				break
			}
			start := i
			i++
			switch {
			case ident(c):
				for i < len(s) && (ident(s[i]) || digit(s[i])) {
					i++
				}
				if i-start > 96 {
					fail(line, "identifier too long")
				}
			case digit(c):
				if c == '0' && i < len(s) && strings.ContainsRune("xb", rune(s[i])) {
					i++
					for i < len(s) && (digit(s[i]) || ident(s[i])) {
						i++
					}
				} else {
					for i < len(s) && (digit(s[i]) || s[i] == '_') {
						i++
					}
					if i < len(s) && s[i] == '.' {
						i++
						for i < len(s) && digit(s[i]) {
							i++
						}
					}
					if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
						i++
						if i < len(s) && (s[i] == '-' || s[i] == '+') {
							i++
						}
						for i < len(s) && digit(s[i]) {
							i++
						}
					}
				}
				if i-start > 96 {
					fail(line, "number too long")
				}
			case c == '"':
				closed := false
				for i < len(s) {
					if s[i] == '\\' {
						i += 2
						continue
					}
					if s[i] == '"' {
						i++
						closed = true
						break
					}
					i++
				}
				if !closed {
					fail(line, "unterminated string")
				}
			case strings.ContainsRune("(){}[];,.=<>!:^&|+-*/%~", rune(c)):
				if i < len(s) {
					switch s[start : i+1] {
					case "==", "!=", "<=", ">=", "<<", ">>", "++", "--", "&&", "||", "->", "+=", "-=", "*=", "/=", "%=", "::", "//", ":=":
						i++
					}
				}
				if (lang == "js" || lang == "ts") && i < len(s) && s[i] == '=' && (s[start:i] == "==" || s[start:i] == "!=") {
					i++
				}
			default:
				fail(line, "unexpected character %q", c)
			}
			a = append(a, s[start:i])
			if len(a)+len(tokens) > maxTokens {
				fail(line, "too many tokens")
			}
		}
		if len(a) == 0 {
			continue
		}
		emit := func(t string) { tokens = append(tokens, token{t, line}) }
		colon := a[len(a)-1] == ":"
		if colon {
			if brace > 0 {
				fail(line, "choose indentation or braces within a block")
			}
			indentStyle = true
		}
		if indentStyle {
			if need {
				if indent <= widths[len(widths)-1] {
					fail(line, "expected an indented block")
				}
				widths = append(widths, indent)
				need = false
			} else {
				for indent < widths[len(widths)-1] {
					emit("}")
					widths = widths[:len(widths)-1]
				}
				if indent != widths[len(widths)-1] {
					fail(line, "inconsistent indentation")
				}
			}
		}
		if colon {
			a = a[:len(a)-1]
		}
		for _, part := range a {
			if part == "{" || part == "}" {
				if indentStyle {
					fail(line, "cannot mix explicit braces and indentation blocks")
				}
				if part == "{" {
					brace++
				} else {
					brace--
					if brace < 0 {
						fail(line, "extra closing brace")
					}
				}
			}
			switch part {
			case "===":
				part = "=="
			case "!==":
				part = "!="
			}
			emit(part)
		}
		if colon {
			emit("{")
			need = true
		} else if t := a[len(a)-1]; t != "{" && t != ";" && t != "}" {
			emit(";")
		}
	}
	if need || brace != 0 {
		fail(last, "incomplete block")
	}
	for len(widths) > 1 {
		tokens = append(tokens, token{"}", last})
		widths = widths[:len(widths)-1]
	}
	return append(tokens, token{"", last})
}

// literalText runs once for each parsed string. lex has already checked
// the quotes, UTF-8, and line boundaries. Copy ordinary spans in bulk.
// Less common escapes retain the full strconv syntax and validation.
func literalText(raw string) (string, error) {
	text := raw[1 : len(raw)-1]
	i := strings.IndexByte(text, '\\')
	if i < 0 {
		return text, nil
	}
	var out strings.Builder
	out.Grow(len(text))
	for i >= 0 {
		if i+1 == len(text) {
			return "", strconv.ErrSyntax
		}
		out.WriteString(text[:i])
		switch text[i+1] {
		case '\\', '"':
			out.WriteByte(text[i+1])
		case 'n':
			out.WriteByte('\n')
		case 'r':
			out.WriteByte('\r')
		case 't':
			out.WriteByte('\t')
		default:
			return strconv.Unquote(raw)
		}
		text = text[i+2:]
		i = strings.IndexByte(text, '\\')
	}
	out.WriteString(text)
	return out.String(), nil
}

type expr struct {
	literal string // decoded value for str, preserving the token for translation
	token
	op     string
	args   []*expr
	height int
}

func node(t token, op string, args ...*expr) *expr {
	h := 1
	for _, a := range args {
		if a != nil && a.height >= h {
			h = a.height + 1
		}
	}
	if h > maxDepth {
		fail(t.line, "expression too deep")
	}
	return &expr{token: t, op: op, args: args, height: h}
}

type stmt struct {
	token
	op, name, typ string
	args          []*expr
	body, other   []*stmt
}
type param struct{ name, typ string }
type definition struct {
	token
	args   []param
	result string
	body   []*stmt
}
type tree struct{ fns []*definition }
type parser struct {
	ts       []token
	i, depth int
	lang     string
}

func (p *parser) t() token         { return p.ts[p.i] }
func (p *parser) at(s string) bool { return p.t().s == s }
func (p *parser) take() token {
	t := p.t()
	if t.s == "" {
		fail(t.line, "unexpected end of input")
	}
	p.i++
	return t
}
func (p *parser) eat(s string) bool {
	if p.at(s) {
		p.take()
		return true
	}
	return false
}
func (p *parser) want(s string) {
	if !p.eat(s) {
		fail(p.t().line, "expected %q, got %q", s, p.t().s)
	}
}
func (p *parser) name() token {
	t := p.take()
	if !validName(t.s) {
		fail(t.line, "expected a name, got %q", t.s)
	}
	return t
}
func (p *parser) push() {
	p.depth++
	if p.depth > maxDepth {
		fail(p.t().line, "nesting too deep")
	}
}
func (p *parser) pop() { p.depth-- }
func (p *parser) end() {
	if !p.eat(";") && !p.at("}") && !p.at("") {
		fail(p.t().line, "expected end of statement, got %q", p.t().s)
	}
}
func (p *parser) skip() {
	for p.eat(";") {
	}
}
func isType(s string) bool {
	switch s {
	case "int", "int64_t", "long", "i64", "double", "float", "f64", "void", "vec", "bool":
		return true
	}
	return false
}
func (p *parser) typ() string {
	t := p.name()
	switch t.s {
	case "i64", "int", "int64_t", "bool":
		return "i64"
	case "long":
		p.eat("long")
		return "i64"
	case "float", "double", "f64", "number":
		return "f64"
	case "None":
		return "void"
	case "vec", "void", "z5":
		return t.s
	}
	fail(t.line, "expected i64, f64, vec or void")
	return ""
}
func parse(src, lang string) (out *tree, err error) {
	defer catch(&err)
	p := &parser{ts: lex(src, lang), lang: lang}
	out = &tree{}
	var top []*stmt
	for p.skip(); !p.at(""); p.skip() {
		tok := p.t()
		if p.eat("fn") || p.eat("def") || p.eat("function") {
			out.fns = append(out.fns, p.function("", false))
		} else if isType(tok.s) {
			mark := p.i
			ty := p.typ()
			if validName(p.t().s) && p.ts[p.i+1].s == "(" {
				out.fns = append(out.fns, p.function(ty, true))
			} else {
				p.i = mark
				top = append(top, p.statement())
			}
		} else {
			top = append(top, p.statement())
		}
		if len(out.fns) > maxFns {
			fail(tok.line, "too many functions")
		}
	}
	if len(top) > 0 {
		out.fns = append(out.fns, &definition{token: token{"main", 1}, result: "void", body: top})
	}
	if len(out.fns) == 0 {
		fail(1, "empty program")
	}
	return
}
func (p *parser) function(ty string, ct bool) *definition {
	f := &definition{token: p.name(), result: ty}
	p.want("(")
	if ct && p.at("void") {
		p.take()
		p.want(")")
	} else if !p.eat(")") {
		for {
			var name token
			typ := "i64"
			if ct {
				typ = p.typ()
				name = p.name()
			} else {
				name = p.name()
				if p.eat(":") {
					typ = p.typ()
				}
			}
			f.args = append(f.args, param{name.s, typ})
			if len(f.args) > maxArity {
				fail(name.line, "too many parameters")
			}
			if p.eat(")") {
				break
			}
			p.want(",")
		}
	}
	if !ct && (p.eat("->") || p.lang == "ts" && p.eat(":")) {
		f.result = p.typ()
	}
	f.body = p.block()
	if f.result == "" {
		f.result = "void"
		if hasValue(f.body) {
			f.result = "i64"
		}
	}
	if ct && f.s == "main" && f.result == "i64" && (len(f.body) == 0 || f.body[len(f.body)-1].op != "return") {
		f.body = append(f.body, &stmt{token: f.token, op: "return", args: []*expr{node(token{"0", f.line}, "num")}})
	}
	return f
}
func hasValue(body []*stmt) bool {
	for _, s := range body {
		if s.op == "return" && len(s.args) != 0 || hasValue(s.body) || hasValue(s.other) {
			return true
		}
	}
	return false
}
func (p *parser) block() []*stmt {
	p.push()
	defer p.pop()
	p.skip()
	p.want("{")
	var b []*stmt
	for p.skip(); !p.eat("}"); p.skip() {
		if p.at("") {
			fail(p.t().line, "expected closing brace")
		}
		b = append(b, p.statement())
	}
	return b
}
func (p *parser) statement() *stmt {
	p.push()
	defer p.pop()
	t := p.t()
	s := &stmt{token: t, op: t.s}
	val := func() *expr { return p.expr(1) }
	switch t.s {
	case "if", "elif", "while":
		p.take()
		s.args = []*expr{val()}
		s.body = p.block()
		if s.op != "while" {
			s.op = "if"
			p.skip()
			if p.eat("else") {
				if p.at("if") {
					s.other = []*stmt{p.statement()}
				} else {
					s.other = p.block()
				}
			} else if p.at("elif") {
				s.other = []*stmt{p.statement()}
			}
		}
		return s
	case "for":
		p.take()
		if p.eat("(") {
			if isType(p.t().s) {
				if p.typ() != "i64" {
					fail(t.line, "expected integer loop")
				}
			} else if !p.eat("let") {
				fail(t.line, "expected integer loop declaration")
			}
			s.name = p.name().s
			p.want("=")
			start := val()
			p.want(";")
			p.want(s.name)
			p.want("<")
			stop := val()
			p.want(";")
			if p.eat("++") {
				p.want(s.name)
			} else {
				p.want(s.name)
				p.want("++")
			}
			p.want(")")
			s.args = []*expr{start, stop}
			s.op = "cfor"
		} else {
			s.name = p.name().s
			p.want("in")
			p.want("range")
			s.args = p.arglist()
			if len(s.args) < 1 || len(s.args) > 3 {
				fail(t.line, "range takes one to three arguments")
			}
		}
		s.body = p.block()
		return s
	case "return":
		p.take()
		if !p.at(";") && !p.at("}") && !p.at("") {
			s.args = []*expr{val()}
		}
	case "print", "println", "console", "printf", "std":
		p.take()
		s.op = "print"
		if t.s == "print" && p.lang == "zm" && p.eat("!") {
			s.op = "emit"
		}
		if t.s == "std" {
			p.want("::")
			p.want("cout")
			p.want("<<")
			s.args = []*expr{p.expr(9)}
			p.want("<<")
			if p.eat("std") {
				p.want("::")
				p.want("endl")
			} else {
				p.want("\"\\n\"")
			}
		} else {
			if t.s == "console" {
				p.want(".")
				p.want("log")
			}
			s.args = p.arglist()
			if t.s == "printf" {
				if len(s.args) != 2 || s.args[0].op != "str" {
					fail(t.line, "only integer printf with newline is supported")
				}
				switch s.args[0].s {
				case "\"%lld\\n\"", "\"%d\\n\"", "\"%ld\\n\"":
				default:
					fail(t.line, "expected integer printf with newline")
				}
				s.args = s.args[1:]
			}
		}
	case "break", "continue", "pass":
		p.take()
	default:
		declared := p.eat("let") || p.eat("var") || p.eat("auto") || (p.lang == "js" || p.lang == "ts") && p.eat("const")
		if !declared && isType(p.t().s) && p.ts[p.i+1].s != "(" {
			s.typ = p.typ()
			declared = true
		}
		if declared {
			s.op = "let"
			s.name = p.name().s
			if p.eat(":") {
				s.typ = p.typ()
			}
			p.want("=")
			s.args = []*expr{val()}
		} else {
			lhs := val()
			switch p.t().s {
			case "=", ":=", "+=", "-=", "*=", "/=", "%=":
				op := p.take()
				if lhs.op != "name" && lhs.op != "index" {
					fail(t.line, "invalid assignment target")
				}
				rhs := val()
				if op.s == ":=" {
					if lhs.op != "name" {
						fail(t.line, "expected variable")
					}
					s.op = "let"
					s.name = lhs.s
					s.args = []*expr{rhs}
				} else {
					s.op = "set"
					if op.s != "=" {
						if lhs.op == "index" {
							if p.lang != "zm" {
								fail(t.line, "indexed compound assignment requires ZMath source")
							}
							// Preserve the operation. Desugaring here would evaluate
							// a possibly stateful subscript twice.
							s.name = op.s[:1]
						} else {
							op.s = op.s[:1]
							rhs = node(op, "binary", lhs, rhs)
						}
					}
					s.args = []*expr{lhs, rhs}
				}
			default:
				if lhs.op != "call" {
					fail(t.line, "expected an assignment or a function call")
				}
				s.op = "eval"
				s.args = []*expr{lhs}
			}
		}
	}
	p.end()
	return s
}
func (p *parser) arglist() []*expr {
	p.want("(")
	var a []*expr
	if !p.eat(")") {
		for {
			a = append(a, p.expr(1))
			if len(a) > maxArity {
				fail(p.t().line, "too many arguments")
			}
			if p.eat(")") {
				break
			}
			p.want(",")
		}
	}
	return a
}

var prec = map[string]int{"or": 1, "||": 1, "and": 2, "&&": 2, "|": 3, "^": 4, "&": 5, "==": 6, "!=": 6, "<": 7, ">": 7, "<=": 7, ">=": 7, "<<": 8, ">>": 8, "+": 9, "-": 9, "*": 10, "/": 10, "%": 10, "//": 10}

func (p *parser) precedence(s string) int {
	if p.lang == "py" {
		switch s {
		case "|":
			return 4
		case "^":
			return 5
		case "&":
			return 6
		case "==", "!=", "<", "<=", ">", ">=":
			return 3
		}
	}
	return prec[s]
}
func (p *parser) expr(min int) *expr {
	p.push()
	defer p.pop()
	t := p.take()
	var x *expr
	switch t.s {
	case "(":
		x = p.expr(1)
		p.want(")")
	case "-", "+", "!", "~", "not":
		bp := 11
		if t.s == "not" {
			bp = 3
		}
		x = node(t, "unary", p.expr(bp))
	case "true", "True":
		x = node(token{"1", t.line}, "num")
	case "false", "False":
		x = node(token{"0", t.line}, "num")
	default:
		if digit(t.s[0]) {
			x = node(t, "num")
		} else if t.s[0] == '"' {
			v, err := literalText(t.s)
			if err != nil || len(v) > 8192 || !utf8.ValidString(v) {
				fail(t.line, "invalid string literal")
			}
			x = node(t, "str")
			x.literal = v
		} else if validName(t.s) {
			if (t.s == "math" && p.lang == "py" || t.s == "Math" && (p.lang == "js" || p.lang == "ts")) && p.eat(".") {
				t = p.name()
				if t.s == "PI" {
					t.s = "pi"
				}
				if !mathAlias(t.s) {
					fail(t.line, "unsupported math member %q", t.s)
				}
			}
			if p.at("(") {
				x = node(t, "call", p.arglist()...)
			} else {
				x = node(t, "name")
			}
		} else {
			fail(t.line, "unexpected token %q in expression", t.s)
		}
	}
	for p.eat("[") {
		index := p.expr(1)
		p.want("]")
		x = node(t, "index", x, index)
	}
	for {
		tok := p.t()
		bp := p.precedence(tok.s)
		if bp < min {
			break
		}
		if p.lang == "py" && bp == 3 && x.op == "binary" && p.precedence(x.s) == 3 {
			fail(tok.line, "chained comparisons are unsupported")
		}
		p.take()
		x = node(tok, "binary", x, p.expr(bp+1))
	}
	return x
}
