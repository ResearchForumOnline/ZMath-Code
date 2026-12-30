//go:build !js && !zmath_runner

package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Optional browser tests need a local Playwright package and a trusted
// Chromium executable. There is no HTTP server, external API key or compiler.
func TestHeadlessStudio(t *testing.T) {
	browser := os.Getenv("ZMATH_HEADLESS_BROWSER")
	if browser == "" {
		t.Skip("set ZMATH_HEADLESS_BROWSER to a local Chromium executable")
	}
	if !filepath.IsAbs(browser) {
		t.Fatal("use a trusted absolute browser path")
	}
	t.Setenv("OPENAI_API_KEY", "")
	const host = "127.0.0.1:48912"
	w, err := createWorkspace("", host)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	c := exec.CommandContext(ctx, "node", "tests/studio.cjs")
	c.Env = append(toolEnvironment(false), "ZMATH_HEADLESS_BROWSER="+browser, "NODE_PATH="+os.Getenv("NODE_PATH"))
	home := t.TempDir()
	for _, name := range []string{"TMP", "TEMP", "TMPDIR", "APPDATA", "LOCALAPPDATA", "HOME", "USERPROFILE", "XDG_CONFIG_HOME", "XDG_CACHE_HOME"} {
		c.Env = append(c.Env, name+"="+home)
	}
	if runtime.GOOS == "windows" {
		profile := filepath.Join(home, "profile")
		roaming, local := filepath.Join(profile, "AppData", "Roaming"), filepath.Join(profile, "AppData", "Local")
		for _, dir := range []string{roaming, local} {
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
		}
		drive := filepath.VolumeName(profile)
		c.Env = append(c.Env, "HOMEDRIVE="+drive, "HOMEPATH="+strings.TrimPrefix(profile, drive),
			"USERPROFILE="+profile, "HOME="+profile, "LOCALAPPDATA="+local, "APPDATA="+roaming)
		for _, key := range strings.Fields("SYSTEMDRIVE NUMBER_OF_PROCESSORS PROCESSOR_ARCHITECTURE COMMONPROGRAMFILES COMMONPROGRAMFILES(X86) COMMONPROGRAMW6432 ALLUSERSPROFILE OS PROCESSOR_LEVEL PROCESSOR_REVISION PROCESSOR_IDENTIFIER") {
			if value, ok := os.LookupEnv(key); ok {
				c.Env = append(c.Env, key+"="+value)
			}
		}
	}
	c.Stderr = os.Stderr
	input, err := c.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := c.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = c.Start(); err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	d, enc := json.NewDecoder(output), json.NewEncoder(input)
	for {
		var req struct{ Path, Method, Token, ContentType, Origin, Body string }
		if err = d.Decode(&req); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		switch req.Path {
		case "/studio":
			req.Path = w.path
		case "/api":
		default:
			t.Fatal("unexpected path")
		}
		request := httptest.NewRequest(req.Method, "http://"+host+req.Path, strings.NewReader(req.Body))
		request.Header.Set("Origin", req.Origin)
		request.Header.Set("X-ZMath", req.Token)
		request.Header.Set("Content-Type", req.ContentType)
		recorded := httptest.NewRecorder()
		w.ServeHTTP(recorded, request)
		headers := map[string]string{}
		for name := range recorded.Header() {
			headers[name] = recorded.Header().Get(name)
		}
		if err = enc.Encode(obj{"status": recorded.Code, "headers": headers, "data": recorded.Body.Bytes()}); err != nil {
			t.Fatal(err)
		}
	}
	if err = c.Wait(); err != nil {
		t.Fatal(err)
	}
}
