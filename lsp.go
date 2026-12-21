//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

type lspMessage struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params struct {
		TextDocument struct {
			URI     string `json:"uri"`
			Text    string `json:"text"`
			Version int    `json:"version"`
		} `json:"textDocument"`
		Position struct{ Line, Character int } `json:"position"`
		Changes  []struct {
			Text  string
			Range json.RawMessage
		} `json:"contentChanges"`
	} `json:"params"`
}

func lspRead(r *bufio.Reader) (lspMessage, error) {
	var msg lspMessage
	size := -1
	for lines := 0; ; lines++ {
		raw, e := r.ReadSlice('\n')
		if e != nil {
			return msg, e
		}
		if lines >= 24 {
			return msg, errors.New("too many LSP headers")
		}
		line := strings.TrimSpace(string(raw))
		if line == "" {
			break
		}
		key, v, ok := strings.Cut(line, ":")
		if !ok {
			return msg, errors.New("malformed LSP header")
		}
		if strings.EqualFold(key, "Content-Length") {
			if size >= 0 {
				return msg, errors.New("duplicate LSP length")
			}
			size, e = strconv.Atoi(strings.TrimSpace(v))
			if e != nil || size < 1 || size > 8*maxSource {
				return msg, errors.New("invalid LSP length")
			}
		}
	}
	if size < 0 {
		return msg, errors.New("missing LSP length")
	}
	b := make([]byte, size)
	if _, e := io.ReadFull(r, b); e != nil {
		return msg, e
	}
	e := json.Unmarshal(b, &msg)
	return msg, e
}
func lspWrite(w io.Writer, packet obj) error {
	packet["jsonrpc"] = "2.0"
	b, e := json.Marshal(packet)
	if e != nil {
		return e
	}
	if _, e = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n", len(b)); e != nil {
		return e
	}
	_, e = w.Write(b)
	return e
}
func lspRange(line, start, end int) obj {
	return obj{"start": obj{"line": line, "character": start}, "end": obj{"line": line, "character": end}}
}
func utfWidth(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}
func atWord(s string, col int) string {
	if col < 0 {
		return ""
	}
	index := 0
	for _, r := range s {
		if col == 0 {
			break
		}
		col -= utf16.RuneLen(r)
		if col < 0 {
			return ""
		}
		index += len(string(r))
	}
	if col != 0 {
		return ""
	}
	left, right := index, index
	for left > 0 && (ident(s[left-1]) || digit(s[left-1])) {
		left--
	}
	for right < len(s) && (ident(s[right]) || digit(s[right])) {
		right++
	}
	return s[left:right]
}

type editorSymbol struct {
	name, signature string
	where           obj
}
type editorDocument struct {
	lines       []string
	symbols     []editorSymbol
	diagnostics []obj
	bytes       int
}

func editorFolder(uri string) string {
	u, e := url.Parse(uri)
	if e != nil || u.Scheme != "file" || u.Host != "" || strings.HasPrefix(u.Path, "//") || strings.Contains(u.Path, "\\") {
		return ""
	}
	path := u.Path
	if runtime.GOOS == "windows" && strings.HasPrefix(path, "/") {
		path = path[1:]
	}
	path = filepath.FromSlash(path)
	if !filepath.IsAbs(path) {
		return ""
	}
	return filepath.Dir(path)
}
func inspectDocument(uri, raw string) *editorDocument {
	d := &editorDocument{diagnostics: []obj{}, lines: []string{""}}
	var e error
	var code string
	if len(raw) > maxSource {
		e = errors.New("source exceeds 1 MiB")
	} else {
		d.lines = strings.Split(raw, "\n")
		d.bytes = len(raw)
		code, e = withPackages(editorFolder(uri), raw)
	}
	if e == nil {
		var t *tree
		t, e = parse(code, "zm")
		if e == nil {
			for _, f := range t.fns {
				var params []string
				for _, a := range f.args {
					params = append(params, a.name+": "+a.typ)
				}
				signature := "fn " + f.s + "(" + strings.Join(params, ", ") + ") -> " + f.result
				var ref obj
				if f.line > 0 && f.line <= len(d.lines) {
					line := d.lines[f.line-1]
					pos := strings.Index(line, f.s+"(")
					if pos < 0 {
						pos = strings.Index(line, f.s)
					}
					if pos >= 0 {
						start := utfWidth(line[:pos])
						ref = lspRange(f.line-1, start, start+len(f.s))
					}
				}
				d.symbols = append(d.symbols, editorSymbol{f.s, signature, ref})
			}
			_, e = lower(t, "zm")
		}
	}
	if e != nil {
		ix := max(0, min(len(d.lines)-1, negative(e).Line-1))
		d.diagnostics = append(d.diagnostics, obj{"range": lspRange(ix, 0, utfWidth(strings.TrimRight(d.lines[ix], "\r"))), "severity": 1, "source": "ZMath Code", "message": e.Error()})
	}
	return d
}
func signature(name, s string) string {
	var params []string
	for i := 1; i < len(s); i++ {
		params = append(params, charType(s[i]))
	}
	return name + "(" + strings.Join(params, ", ") + ") -> " + charType(s[0])
}
func (d *editorDocument) query(q lspMessage) any {
	var word string
	pos := q.Params.Position
	if pos.Line >= 0 && pos.Line < len(d.lines) {
		word = atWord(d.lines[pos.Line], pos.Character)
	}
	items := []obj{}
	switch q.Method {
	case "textDocument/documentSymbol":
		for _, f := range d.symbols {
			if f.where != nil {
				items = append(items, obj{"name": f.name, "detail": f.signature, "kind": 12, "range": f.where, "selectionRange": f.where})
			}
		}
		return items
	case "textDocument/completion":
		for _, f := range d.symbols {
			items = append(items, obj{"label": f.name, "kind": 3, "detail": f.signature})
		}
		for name, s := range intrinsic {
			items = append(items, obj{"label": name, "kind": 3, "detail": signature(name, s)})
		}
		for _, k := range strings.Fields("fn let return if else while for in range break continue print use i64 f64 vec z5") {
			if intrinsic[k] == "" {
				items = append(items, obj{"label": k, "kind": 14})
			}
		}
		sort.Slice(items, func(i, j int) bool { return items[i]["label"].(string) < items[j]["label"].(string) })
		return items
	case "textDocument/definition":
		for _, f := range d.symbols {
			if f.name == word && f.where != nil {
				return obj{"uri": q.Params.TextDocument.URI, "range": f.where}
			}
		}
	case "textDocument/hover":
		detail := ""
		if s := intrinsic[word]; s != "" {
			detail = signature(word, s)
		}
		for _, f := range d.symbols {
			if f.name == word {
				detail = f.signature
			}
		}
		if detail != "" {
			return obj{"contents": obj{"kind": "plaintext", "value": detail}}
		}
	}
	return nil
}

// Full document synchronization. No evaluation or package installation.
func languageServer(in io.Reader, out io.Writer) error {
	r := bufio.NewReader(in)
	docs := map[string]*editorDocument{}
	total := 0
	closing := false
	for {
		q, e := lspRead(r)
		if errors.Is(e, io.EOF) {
			return nil
		}
		if e != nil {
			return e
		}
		if q.Method == "exit" {
			return nil
		}
		var answer any
		response := obj{"id": q.ID}
		uri := q.Params.TextDocument.URI
		doc := docs[uri]
		if closing {
			response["error"] = obj{"code": -32600, "message": "shutting down"}
		} else {
			switch q.Method {
			case "initialize":
				answer = obj{"serverInfo": obj{"name": "ZMath Code", "version": version},
					"capabilities": obj{"textDocumentSync": 1, "completionProvider": obj{}, "hoverProvider": true, "definitionProvider": true, "documentSymbolProvider": true}}
			case "shutdown":
				closing = true
			case "textDocument/didOpen", "textDocument/didChange", "textDocument/didClose":
				raw := q.Params.TextDocument.Text
				if q.Method == "textDocument/didChange" {
					changes := q.Params.Changes
					if len(changes) == 0 || doc == nil {
						continue
					}
					last := changes[len(changes)-1]
					if len(last.Range) > 0 && string(last.Range) != "null" {
						return errors.New("expected a full document")
					}
					raw = last.Text
				}
				if len(uri) > 8192 {
					return errors.New("URI too long")
				}
				if doc != nil {
					total -= doc.bytes
					delete(docs, uri)
				}
				diagnostics := []obj{}
				if q.Method != "textDocument/didClose" {
					if len(docs) >= 128 || total+len(raw) > 8*maxSource {
						diagnostics = append(diagnostics, obj{"severity": 2, "message": "Close some documents to free editor capacity", "range": lspRange(0, 0, 0)})
					} else {
						doc = inspectDocument(uri, raw)
						docs[uri] = doc
						total += doc.bytes
						diagnostics = doc.diagnostics
					}
				}
				if e = lspWrite(out, obj{"method": "textDocument/publishDiagnostics", "params": obj{"uri": uri, "diagnostics": diagnostics}}); e != nil {
					return e
				}
				continue
			case "textDocument/documentSymbol", "textDocument/completion", "textDocument/hover", "textDocument/definition":
				if doc != nil {
					answer = doc.query(q)
				}
			default:
				response["error"] = obj{"code": -32601, "message": "method not found"}
			}
		}
		if q.ID != nil {
			if response["error"] == nil {
				response["result"] = answer
			}
			if e = lspWrite(out, response); e != nil {
				return e
			}
		}
	}
}
