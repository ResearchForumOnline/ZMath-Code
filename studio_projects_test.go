//go:build !js && !zmath_runner

package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStudioProjects(t *testing.T) {
	const host = "127.0.0.1:45829"
	w, err := createWorkspace("", host)
	if err != nil {
		t.Fatal(err)
	}
	for input, want := range map[string]string{
		"make a 3D racing game": "racer", "build a 3D game": "racer", "create a 3D design": "design",
		"3D model editor": "design", "arcade game": "game", "game score counter": "app", "a photography portfolio": "website",
		"V14 inference": "inference", "BF16": "views", "BFloat16": "views", "Win32 panel": "desktop",
		"two qubits": "chip", "V14 inference block": "inference", "audio adapter": "device", "geometry": "geometry",
	} {
		if got := studioMatch(w.scorer, input); got != want {
			t.Errorf("%q: %s want %s", input, got, want)
		}
	}
	examples, err := studioExamples()
	if err != nil {
		t.Fatal(err)
	}
	call := func(a studioInput) *httptest.ResponseRecorder {
		data, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "http://"+host+"/api", bytes.NewReader(data))
		req.Header.Set("X-ZMath", w.token)
		req.Header.Set("Origin", "http://"+host)
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		w.ServeHTTP(res, req)
		if res.Code != 200 {
			t.Fatalf("status %d", res.Code)
		}
		return res
	}
	jsonCall := func(a studioInput, success bool) obj {
		res := call(a)
		var result obj
		if e := json.Unmarshal(res.Body.Bytes(), &result); e != nil || result["ok"] != success {
			t.Fatalf("%s/%s: %.400s", a.Project, a.Action, res.Body.String())
		}
		return result
	}
	for kind, example := range examples {
		a := studioInput{Action: "check", Source: example.Names[0], Files: example.Files, Project: kind}
		jsonCall(a, true)
		a.Action = "run"
		got := jsonCall(a, true)
		if creativeStarter(kind) && !strings.Contains(got["page"].(string), "<script>") {
			t.Fatal("missing browser preview", kind)
		}
		if kind == "racer" {
			a.Seed = 3
			a.Tick = 180
			for _, top := range []bool{false, true} {
				a.Top = top
				frame := jsonCall(a, true)["image"].(string)
				if frame == got["image"] {
					t.Fatal("preview did not change")
				}
				data, e := base64.StdEncoding.DecodeString(strings.TrimPrefix(frame, "data:image/png;base64,"))
				if e != nil {
					t.Fatal(e)
				}
				img, e := png.Decode(bytes.NewReader(data))
				if e != nil || img.Bounds().Dx() != 640 || img.Bounds().Dy() != 360 {
					t.Fatal("invalid frame")
				}
				got["image"] = frame
			}
			a.Tick = 4101
			jsonCall(a, false)
			a.Tick = 0
			a.Action = "build"
			jsonCall(a, false)
			a.Action = "check"
			original := a.Files["game.zm"]
			a.Files["game.zm"] = "fn ???\n" + original
			if bad := jsonCall(a, false); bad["file"] != "game.zm" || bad["line"] != float64(1) {
				t.Fatal(bad)
			}
			a.Files["game.zm"] = original
			a.Files["driver.c"] = "arbitrary C"
			jsonCall(a, false)
			delete(a.Files, "driver.c")
			delete(a.Files, "game.zm")
			jsonCall(a, false)
			a.Files["game.zm"] = original
		}
		a.Action = "download"
		a.Files[a.Source] += "\n# My edited snapshot\n"
		res := call(a)
		zipped, e := zip.NewReader(bytes.NewReader(res.Body.Bytes()), int64(res.Body.Len()))
		if e != nil {
			t.Fatalf("%s: %.200s", kind, res.Body.String())
		}
		for _, name := range append(example.Names, "project.txt") {
			f, e := zipped.Open("my-" + kind + "/" + name)
			if e != nil {
				t.Fatal(e)
			}
			data, e := io.ReadAll(f)
			f.Close()
			if e != nil || name == a.Source && string(data) != a.Files[name] {
				t.Fatal("edited source missing", kind, name)
			}
		}
	}
}
