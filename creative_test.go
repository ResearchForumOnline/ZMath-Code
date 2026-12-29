//go:build !js && !zmath_runner

package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreativeOffline(t *testing.T) {
	if _, e := creativeProject("../design"); e == nil {
		t.Fatal("unexpected project")
	}
	for _, kind := range []string{"game", "design", "geometry"} {
		t.Run(kind, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "my "+kind)
			err := newProject([]string{kind, dir})
			if err != nil {
				t.Fatal(err)
			}
			if newProject([]string{kind, dir}) == nil {
				t.Fatal("overwrote project")
			}
			out, err := creativePage(dir)
			if err != nil {
				t.Fatal(err)
			}
			stem := creativeStems[kind]
			js, err := os.ReadFile(filepath.Join(dir, stem+".js"))
			if err != nil || !bytes.Contains(out, js) || !bytes.Contains(out, []byte("ZMath_"+stem)) {
				t.Fatal("new and bundle must compile the same ZMath source")
			}
			if bytes.Contains(out, []byte("<script src=")) || bytes.Contains(out, []byte("<link rel=\"stylesheet\"")) {
				t.Fatal("starter still references external resources")
			}
			if err = os.WriteFile(filepath.Join(dir, stem+".js"), []byte("unwanted stale code"), 0644); err != nil {
				t.Fatal(err)
			}
			check, err := creativePage(dir)
			if err != nil || !bytes.Equal(out, check) {
				t.Fatal("bundled the old generated output")
			}
			name := filepath.Join(dir, "custom page.html")
			args := []string{dir, "-o", name}
			if e := bundleCreative(args); e != nil {
				t.Fatal(e)
			}
			if bundleCreative(args) == nil {
				t.Fatal("overwrote page")
			}
			if e := os.WriteFile(filepath.Join(dir, stem+".zm"), []byte("fn invalid("), 0644); e != nil {
				t.Fatal(e)
			}
			bad := filepath.Join(dir, "broken.html")
			if e := bundleCreative([]string{dir, "-o", bad}); e == nil {
				t.Fatal("invalid source accepted")
			}
			if _, e := os.Stat(bad); !os.IsNotExist(e) {
				t.Fatal("bad build left output")
			}
			if original, e := os.ReadFile(name); e != nil || !bytes.Equal(original, out) {
				t.Fatal("existing page changed")
			}
		})
	}
}

func TestCreativePreview(t *testing.T) {
	dir := t.TempDir()
	write := func(file, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, file), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("index.html", "<script src=\"game.js\"></script>")
	write("play.json", "[\"game.zm\"]")
	write("game.zm", "fn speed() -> i64 { return 5; }")
	h := creativeServer{"127.0.0.1:4321", "/demo", dir, make(chan struct{}, 1)}
	send := func(verb, host, path string, expected int) string {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(verb, "http://"+host+path, nil)
		h.ServeHTTP(w, req)
		if w.Code != expected {
			t.Fatalf("%s %s got %d expected %d", verb, path, w.Code, expected)
		}
		if expected == 200 && (w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'none'")) {
			t.Fatal("missing response restrictions")
		}
		return w.Body.String()
	}
	first := send("GET", h.addr, h.route, 200)
	if !strings.Contains(first, "ZMath_game") {
		t.Fatal("missing module")
	}
	if send("HEAD", h.addr, h.route, 200) != "" {
		t.Fatal("HEAD body")
	}
	send("GET", h.addr, "/game.zm", 404)
	send("GET", "example.test", h.route, 404)
	send("POST", h.addr, h.route, 404)
	h.slot <- struct{}{}
	send("GET", h.addr, h.route, 503)
	<-h.slot
	write("game.zm", "fn speed() -> i64 { return 7; }")
	if first == send("GET", h.addr, h.route, 200) {
		t.Fatal("source not refreshed")
	}
	write("game.zm", "bad input")
	send("GET", h.addr, h.route, 422)
	write("game.zm", "fn speed() -> i64 { return 5; }")
	if first != send("GET", h.addr, h.route, 200) {
		t.Fatal("failed to recover")
	}
	for _, invalid := range []string{"[]", "bad json", "[\"../game.zm\"]", "[\"game.zm\",\"game.js\"]", "[\"unknown.zm\"]", "[\"game.js\"]", "[\"game.zm\",\"img.png\"]", "[\"D:/my.zm\"]"} {
		write("play.json", invalid)
		if _, err := creativePage(dir); err == nil {
			t.Errorf("accepted %s", invalid)
		}
	}
	write("play.json", "[\"game.zm\",\"app.js\"]")
	write("index.html", "<script src=\"game.js\"></script><script src=\"app.js\"></script>")
	write("play.json", "[\"game.zm\"]")
	send("GET", h.addr, h.route, 422)
	write("play.json", "[\"game.zm\",\"app.js\"]")
	write("app.js", "const unsafe='</ScRipt>'")
	send("GET", h.addr, h.route, 422)
	write("app.js", strings.Repeat("x", maxSource+1))
	send("GET", h.addr, h.route, 422)
}
