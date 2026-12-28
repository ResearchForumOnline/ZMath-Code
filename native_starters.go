//go:build !js && !zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"embed"
	"fmt"
	"strings"
)

// The compiler ships a complete, offline project. Never read the user's
// working directory or execute an external tool when creating a starter.
//
//go:embed examples/device/* examples/raster/* examples/inference/* examples/views/*
var nativeFiles embed.FS

type nativeTemplate struct {
	stem, ports string
	extra       []string
}

var nativeTemplates = map[string]nativeTemplate{
	"device":    {"pcm", "formats,left:f32,right:f32,write_pcm:i16", []string{"device.h", "probe.c"}},
	"raster":    {"raster", "depth:i32,store_depth:i32,store_rgb:u8", []string{"target.h", "render.c"}},
	"inference": {"block", "activation:f32,gain:f32,weight:i16,row_scale:f32,work:f64,put_work:f64,store:f32", nil},
	"views":     {"views", "activation:f16:2d,scale:bf16,weight:v14:2d,save:v14:2d,pixel:u32:2d,code:u16:2d,put_code:u16:2d", nil},
}

func nativeStarter(name string) bool {
	_, ok := nativeTemplates[name]
	return ok
}

func nativeProject(name string) (map[string]string, error) {
	cfg, ok := nativeTemplates[name]
	if !ok {
		return nil, fmt.Errorf("unknown native starter %q", name)
	}
	files := map[string]string{"AGENTS.md": resource("AGENTS.md")}
	for _, file := range []string{"LICENSE", "NOTICE"} {
		data, err := desktopFiles.ReadFile(file)
		if err != nil {
			return nil, err
		}
		files[file] = string(data)
	}
	source, header := cfg.stem+".zm", cfg.stem+".h"
	for _, file := range append([]string{source, "check.c", "README.md"}, cfg.extra...) {
		data, err := nativeFiles.ReadFile("examples/" + name + "/" + file)
		if err != nil {
			return nil, err
		}
		files[file] = string(data)
	}
	p, err := compile(files[source], "zm")
	if err != nil {
		return nil, err
	}
	h, err := headerSource(p, header, strings.Split(cfg.ports, ","))
	if err != nil {
		return nil, err
	}
	files[header] = string(h)
	return files, nil
}
