//go:build !js && !zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed examples/desktop/* LICENSE NOTICE
var desktopFiles embed.FS

// The same .zm scorer and exact V14 words back the terminal example. Generate
// the header from verified source, with only four named host callbacks.
func desktopProject() (map[string]string, error) {
	weights, err := digitWords(digitData)
	if err != nil {
		return nil, err
	}
	var header strings.Builder
	header.WriteString("/* " + digitCredit + " */\n#include <stdint.h>\nstatic const int64_t digit_centers[5120]={\n")
	for i, n := range weights {
		fmt.Fprintf(&header, "%d,", n)
		if i%16 == 15 {
			header.WriteByte('\n')
		}
	}
	header.WriteString("};\n")
	files := map[string]string{"weights.h": header.String(), "AGENTS.md": resource("AGENTS.md")}
	for _, name := range []string{"LICENSE", "NOTICE", "examples/desktop/panel.zm", "examples/desktop/window.c", "examples/desktop/README.md"} {
		b, err := desktopFiles.ReadFile(name)
		if err != nil {
			return nil, err
		}
		files[strings.TrimPrefix(name, "examples/desktop/")] = string(b)
	}
	src := strings.Replace(digitSource, "fn main(", "fn classify(", 1) + "\n" + files["panel.zm"]
	delete(files, "panel.zm")
	files["main.zm"] = src
	p, err := compile(src, "zm")
	if err != nil {
		return nil, err
	}
	h, err := headerSource(p, "panel.h", []string{"ink", "put_ink", "device", "draw"})
	if err != nil {
		return nil, err
	}
	files["panel.h"] = string(h)
	return files, nil
}
