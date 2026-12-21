// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

type obj = map[string]any

func strict(data []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	d.UseNumber()
	if err := d.Decode(v); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("expected one JSON object")
	}
	return nil
}
func toolInfo() []obj {
	out := []obj{}
	for _, t := range []struct{ n, desc string }{{"check", "Type check ZMath Code without running it."}, {"run", "Run a bounded ZMath program with numeric arguments. No files or network."}, {"translate", "Import a small supported numeric source file into ZMath syntax."}} {
		props := obj{"source": obj{"type": "string", "maxLength": maxSource}, "language": obj{"type": "string", "enum": []string{"zm", "py", "c", "cpp", "js", "ts"}}}
		if t.n == "run" {
			props["entry"] = obj{"type": "string"}
			props["vectors"] = obj{"type": "array", "maxItems": maxArity, "items": obj{"type": "array", "items": obj{"type": "integer"}}}
			props["args"] = obj{"type": "array", "maxItems": maxArity, "items": obj{"type": "number"}}
		}
		out = append(out, obj{"name": "zmath_" + t.n, "description": t.desc, "inputSchema": obj{"type": "object", "properties": props, "required": []string{"source"}, "additionalProperties": false}})
	}
	return out
}
func rpc(line []byte) any {
	var r struct {
		JSONRPC string
		ID      json.RawMessage
		Method  string
		Params  json.RawMessage
	}
	output := obj{"jsonrpc": "2.0", "id": nil}
	problem := func(code int, why string) any { output["error"] = obj{"code": code, "message": why}; return output }
	if e := json.Unmarshal(line, &r); e != nil {
		return problem(-32700, "Parse error")
	}
	if len(r.ID) != 0 {
		output["id"] = r.ID
	}
	if r.JSONRPC != "2.0" || r.Method == "" {
		return problem(-32600, "Invalid Request")
	}
	if len(r.ID) == 0 {
		return nil
	}
	var result any
	switch r.Method {
	case "initialize":
		var params struct{ ProtocolVersion string }
		if json.Unmarshal(r.Params, &params) != nil {
			return problem(-32602, "Expected initialization parameters")
		}
		ver := params.ProtocolVersion
		switch ver {
		case "2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05":
		default:
			ver = "2025-11-25"
		}
		result = obj{"protocolVersion": ver, "capabilities": obj{"tools": obj{}}, "serverInfo": obj{"name": "zmath-code", "version": version}, "instructions": resource("AGENTS.md")}
	case "ping":
		result = obj{}
	case "tools/list":
		result = obj{"tools": toolInfo()}
	case "tools/call":
		var call struct {
			Name      string
			Arguments json.RawMessage
		}
		var q request
		if json.Unmarshal(r.Params, &call) != nil || strict(call.Arguments, &q) != nil || len(q.Source) == 0 {
			return problem(-32602, "Expected tool name and source")
		}
		switch call.Name {
		case "zmath_check", "zmath_run", "zmath_translate":
			q.Action = call.Name[6:]
		default:
			return problem(-32602, "Unknown tool")
		}
		r := process(q, 5000000)
		text, _ := json.Marshal(r)
		result = obj{"content": []obj{{"type": "text", "text": string(text)}}, "isError": !r.OK}
	default:
		return problem(-32601, "Unknown method")
	}
	output["result"] = result
	return output
}
func bridge(input io.Reader, output io.Writer, mcp bool) error {
	scan := bufio.NewScanner(input)
	scan.Buffer(make([]byte, 16384), 2*maxSource+16384)
	enc := json.NewEncoder(output)
	for scan.Scan() {
		var answer any
		if mcp {
			answer = rpc(scan.Bytes())
			if answer == nil {
				continue
			}
		} else {
			var q request
			if e := strict(scan.Bytes(), &q); e != nil {
				answer = negative(e)
			} else {
				answer = process(q, DefaultBudget)
			}
		}
		if err := enc.Encode(answer); err != nil {
			return err
		}
	}
	return scan.Err()
}
