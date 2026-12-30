//go:build !js && !zmath_runner

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image/png"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Opt in using an absolute path to a trusted local C17 compiler. Only the
// embedded, unmodified example is compiled and run. No HTTP listener is used.
func TestStudioNativeParity(t *testing.T) {
	cc := os.Getenv("ZMATH_STUDIO_TEST_CC")
	if cc == "" {
		t.Skip("set ZMATH_STUDIO_TEST_CC for native replay comparison")
	}
	if !filepath.IsAbs(cc) {
		t.Fatal("use an absolute C17 compiler path")
	}
	w, err := configuredWorkspace("", "127.0.0.1:45829", cc)
	if err != nil {
		t.Fatal(err)
	}
	items, err := studioExamples()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 13*time.Minute)
	defer cancel()
	files := items["racer"].Files
	response := httptest.NewRecorder()
	err = w.handleProject(ctx, response, studioInput{Project: "racer", Files: files, Source: "game.zm", Action: "build"})
	if err != nil {
		t.Fatal(err)
	}
	if response.Header().Get("Content-Type") != "application/octet-stream" {
		t.Fatal("expected a native binary")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "Aster")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if err = writeNew(bin, response.Body.Bytes(), 0700); err != nil {
		t.Fatal(err)
	}
	for _, top := range []bool{false, true} {
		for _, sample := range [][2]int{{0, 0}, {180, 3}, {467, 11}, {1500, 3}, {4100, 31}} {
			tick, seed := sample[0], sample[1]
			path := filepath.Join(dir, fmt.Sprintf("camera-%t-%d.ppm", top, tick))
			args := []string{"--frame", path, fmt.Sprint(tick), fmt.Sprint(seed)}
			if top {
				args = append([]string{"--top"}, args...)
			}
			cmd := exec.CommandContext(ctx, bin, args...)
			cmd.Dir = dir
			cmd.Env = toolEnvironment(false)
			if b, e := cmd.CombinedOutput(); e != nil {
				t.Fatalf("%v: %.500s", e, b)
			}
			native, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			game, e := w.racer.prepare(files)
			if e != nil {
				t.Fatal(e)
			}
			preview, e := game.preview(ctx, studioInput{Tick: tick, Seed: seed, Top: top})
			got := preview.PNG
			if e != nil {
				t.Fatal(e)
			}
			imageData, e := base64.StdEncoding.DecodeString(strings.TrimPrefix(got, "data:image/png;base64,"))
			if e != nil {
				t.Fatal(e)
			}
			frame, e := png.Decode(bytes.NewReader(imageData))
			if e != nil {
				t.Fatal(e)
			}
			var ppm bytes.Buffer
			ppm.WriteString("P6\n640 360\n255\n")
			for y := 0; y < 360; y++ {
				for x := 0; x < 640; x++ {
					r, g, b, _ := frame.At(x, y).RGBA()
					ppm.WriteByte(byte(r >> 8))
					ppm.WriteByte(byte(g >> 8))
					ppm.WriteByte(byte(b >> 8))
				}
			}
			if !bytes.Equal(native, ppm.Bytes()) {
				t.Fatalf("Studio and native RGB differ for tick %d seed %d overhead=%v", tick, seed, top)
			}
			t.Logf("Exact 640x360 RGB match at tick %d seed %d overhead=%v", tick, seed, top)
		}
	}
}
