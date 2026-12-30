//go:build !js && !zmath_runner

package main

import (
	"bytes"
	"context"
	"net/http/httptest"
	"testing"
)

func BenchmarkStudioRacer(b *testing.B) {
	for _, row := range []struct {
		name string
		tick int
		top  bool
	}{
		{"start", 0, false}, {"flight", 180, false}, {"overhead", 600, true},
	} {
		b.Run(row.name, func(b *testing.B) {
			w, err := createWorkspace("", "127.0.0.1:44817")
			if err != nil {
				b.Fatal(err)
			}
			catalog, err := studioExamples()
			if err != nil {
				b.Fatal(err)
			}
			a := studioInput{Action: "run", Project: "racer", Source: "game.zm", Files: catalog["racer"].Files, Tick: row.tick, Seed: 3, Top: row.top}
			b.ReportAllocs()
			for b.Loop() {
				res := httptest.NewRecorder()
				if err := w.handleProject(context.Background(), res, a); err != nil {
					b.Fatal(err)
				}
				if !bytes.Contains(res.Body.Bytes(), []byte("data:image/png;base64,")) {
					b.Fatal("frame missing")
				}
			}
		})
	}
}
