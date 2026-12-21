//go:build js && wasm

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"encoding/json"
	"fmt"
	"syscall/js"
)

func main() {
	var rank *program
	js.Global().Set("zmathRun", js.FuncOf(func(self js.Value, args []js.Value) any {
		var q studioInput
		respond := func(v any) string { b, _ := json.Marshal(v); return string(b) }
		if len(args) != 1 || strict([]byte(args[0].String()), &q) != nil || !starter(q.Project) || len(q.Prompt) > 4000 || len(q.Source) > maxSource {
			return respond(negative(fmt.Errorf("invalid input")))
		}
		switch q.Action {
		case "suggest":
			if rank == nil {
				var err error
				rank, err = compile(resource("examples/rank.zm"), "zm")
				if err != nil {
					return respond(negative(err))
				}
			}
			kind, _ := recommend(rank, q.Prompt)
			return respond(obj{"ok": true, "project": kind})
		case "run", "check":
			return respond(processZM(request{Action: q.Action, Source: q.Source, Args: q.Args}, 5000000))
		case "download":
			files, e := project(q.Project, q.Source)
			if e != nil {
				return respond(negative(e))
			}
			data, e := projectZip(files, q.Project)
			if e != nil {
				return respond(negative(e))
			}
			a := js.Global().Get("Uint8Array").New(len(data))
			js.CopyBytesToJS(a, data)
			return a
		}
		return respond(negative(fmt.Errorf("unsupported browser action")))
	}))
	select {}
}
