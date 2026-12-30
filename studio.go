//go:build !js && !zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed studio.html
var studioHTML string

func newProject(a []string) error {
	if len(a) == 0 || len(a) > 2 || (!starter(a[0]) && a[0] != "desktop" && !nativeStarter(a[0]) && !creativeStarter(a[0]) && a[0] != "racer" && a[0] != "schedule") {
		return errors.New("usage: zmath new website|app|chip|desktop|device|raster|inference|views|racer|schedule|game|design|geometry [new-folder]")
	}
	name := a[0]
	path := "my-" + name
	if len(a) == 2 {
		path = a[1]
	}
	var files map[string]string
	var e error
	if name == "desktop" {
		files, e = desktopProject()
	} else if name == "schedule" {
		files, e = scheduleProject()
	} else if name == "racer" {
		files, e = racerProject()
	} else if creativeStarter(name) {
		files, e = creativeProject(name)
	} else if nativeStarter(name) {
		files, e = nativeProject(name)
	} else {
		files, e = project(name, resource("examples/"+name+".zm"))
	}
	if e != nil {
		return e
	}
	if studioKind(name) {
		files["project.txt"] = name + "\n"
	}
	if e = os.Mkdir(path, 0755); e != nil {
		return fmt.Errorf("choose a new folder: %w", e)
	}
	for file, s := range files {
		mode := os.FileMode(0644)
		if strings.HasSuffix(file, ".command") {
			mode = 0755
		}
		if e = writeNew(filepath.Join(path, file), []byte(s), mode); e != nil {
			return e
		}
	}
	if name == "desktop" {
		fmt.Printf("Created %s\nRun zmath run %q or see README.md for the Win32 build.\n", path, filepath.Join(path, "main.zm"))
	} else if name == "schedule" {
		fmt.Printf("Created %s. Run zmath run %q or see README.md for examples.\n", path, filepath.Join(path, "team.zm"))
	} else if name == "racer" {
		fmt.Printf("Created %s. Check with zmath native-game %q --check or see README.md for a native build.\n", path, path)
	} else if name == "geometry" {
		fmt.Printf("Created %s with geometry.zm and geometry.js. Open index.html or see README.md for examples.\n", path)
	} else if creativeStarter(name) {
		fmt.Printf("Created %s. Open index.html or edit %s.zm and use zmath play \"%s\".\n", path, creativeStems[name], path)
	} else if nativeStarter(name) {
		fmt.Printf("Created %s with a generated header. See %s for build and test instructions.\n", path, filepath.Join(path, "README.md"))
	} else {
		fmt.Printf("Created %s\nPreview with zmath serve %q\n", path, path)
	}
	return nil
}
func exportSite(p *program, out string) error {
	r := invoke(p, "main", nil, DefaultBudget)
	if !r.OK {
		return errors.New(r.Error)
	}
	if !strings.HasSuffix(strings.ToLower(out), ".html") {
		return fmt.Errorf("choose an .html output")
	}
	return writeNew(out, []byte(r.Output), 0644)
}
func openURL(addr string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", addr)
	case "darwin":
		cmd = exec.Command("open", addr)
	default:
		cmd = exec.Command("xdg-open", addr)
	}
	cmd.Env = toolEnvironment(true)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

type workspace struct {
	key         string
	addr, token string
	path        string
	home        []byte
	slots       chan struct{}
	scorer      *program
	compiler    string
	building    chan struct{}
	racer       studioRacer
}

func createWorkspace(path, host string) (*workspace, error) {
	return configuredWorkspace(path, host, "")
}
func configuredWorkspace(path, host, compiler string) (*workspace, error) {
	projects, err := studioExamples()
	if err != nil {
		return nil, err
	}
	sources := map[string]string{}
	for _, name := range starters {
		sources[name] = resource("examples/" + name + ".zm")
	}
	initial := "website"
	folder := ""
	if path != "" {
		folder, err = loadStudioFolder(path, projects, sources)
		if err != nil {
			return nil, err
		}
		initial = folder
	}
	scorer, e := compile(resource("examples/rank.zm"), "zm")
	if e != nil {
		return nil, e
	}
	token := rand.Text()
	extras := map[string]string{}
	for _, n := range []string{"rose", "ledger", "bell", "zero", "hello", "likeness", "entangle", "codebook", "geometry", "signed"} {
		extras[n] = resource("examples/" + n + ".zm")
	}
	settings, e := json.Marshal(obj{"folder": folder, "projects": projects, "build": compiler != "", "windows": runtime.GOOS == "windows", "samples": sources, "extras": extras, "kind": initial, "token": token, "version": version, "models": models, "connected": os.Getenv("OPENAI_API_KEY") != ""})
	if e != nil {
		return nil, e
	}
	page := strings.Replace(studioHTML, "__ZM_SETTINGS__", string(settings), 1)
	return &workspace{
		key: os.Getenv("OPENAI_API_KEY"), addr: host, token: token, path: "/" + rand.Text(),
		home: []byte(page), slots: make(chan struct{}, 2), scorer: scorer, compiler: compiler, building: make(chan struct{}, 1),
	}, nil
}

// Small supervised bag-of-words model. A word can belong to multiple categories.
// The scorer is an ordinary ZMath program. No requests leave this process.
func (w *workspace) ServeHTTP(o http.ResponseWriter, r *http.Request) {
	h := o.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
	h.Set("Content-Security-Policy", "default-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	if r.Host != w.addr {
		http.Error(o, "invalid host", 403)
		return
	}
	if r.URL.Path == w.path && r.Method == "GET" {
		nonce := rand.Text()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"'; style-src 'unsafe-inline'; connect-src 'self'; frame-src 'self'; img-src data:; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("Content-Type", "text/html; charset=utf-8")
		o.Write(bytes.Replace(w.home, []byte("<script>"), []byte("<script nonce=\""+nonce+"\">"), 1))
		return
	}
	if r.URL.Path != "/api" || r.Method != "POST" || r.Header.Get("Origin") != "http://"+w.addr || r.Header.Get("X-ZMath") != w.token || r.Header.Get("Content-Type") != "application/json" {
		http.Error(o, "local studio only", 403)
		return
	}
	select {
	case w.slots <- struct{}{}:
		defer func() { <-w.slots }()
	default:
		http.Error(o, "busy", 429)
		return
	}
	h.Set("Content-Type", "application/json")
	respond := func(a any) { json.NewEncoder(o).Encode(a) }
	body, e := readLimited(r.Body, 2*maxSource)
	if e != nil {
		respond(negative(e))
		return
	}
	var a studioInput
	if e = strict(body, &a); e != nil {
		respond(negative(e))
		return
	}
	if !(starter(a.Project) || studioKind(a.Project)) || len(a.Source) > maxSource || len(a.Prompt) > 4000 {
		respond(negative(errors.New("invalid project or size")))
		return
	}
	if a.Action == "suggest" {
		respond(obj{"ok": true, "project": studioMatch(w.scorer, a.Prompt)})
		return
	}
	if studioKind(a.Project) {
		if err := w.handleProject(r.Context(), o, a); err != nil {
			respond(studioFailure(a, err))
		}
		return
	}
	switch a.Action {
	case "draft":
		respond(suggestCode(r.Context(), openAIClient, w.key, agentRequest{a.Model, a.Prompt, a.Source, a.Project, a.Args, a.Repair}))
	case "run", "check":
		respond(process(request{Source: a.Source, Action: a.Action, Args: a.Args}, 5000000))
	case "download", "sources":
		files := map[string]string{"main.zm": a.Source}
		if a.Action == "download" {
			files, e = project(a.Project, a.Source)
			if e != nil {
				respond(negative(e))
				return
			}
		}
		if e := sendStudioZip(o, a, files); e != nil {
			respond(negative(e))
		}
	default:
		respond(negative(errors.New("unknown action")))
	}
}
func startStudio(path string, flags []string) error {
	open := true
	compiler := ""
	for i := 0; i < len(flags); i++ {
		s := flags[i]
		switch s {
		case "--no-open":
			open = false
		case "--cc":
			i++
			if i >= len(flags) || !filepath.IsAbs(flags[i]) {
				return errors.New("--cc requires the absolute path of a trusted C17 compiler")
			}
			var err error
			compiler, _, err = gameCompiler(flags[i])
			if err != nil {
				return err
			}
		case "--key":
			key, e := sessionKey()
			if e != nil {
				return e
			}
			if e = os.Setenv("OPENAI_API_KEY", key); e != nil {
				return e
			}
		default:
			return fmt.Errorf("unknown studio option %q", s)
		}
	}
	return studioWithCompiler(path, open, compiler)
}
func studio(path string, open bool) error {
	return studioWithCompiler(path, open, "")
}
func studioWithCompiler(path string, open bool, compiler string) error {
	server, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer server.Close()
	addr := server.Addr().String()
	w, e := configuredWorkspace(path, addr, compiler)
	// Never forward the API credential to the browser process.
	os.Unsetenv("OPENAI_API_KEY")
	if e != nil {
		return e
	}
	u := "http://" + addr + w.path
	fmt.Println("ZMath Code Studio", u)
	fmt.Println("Keep this session link private. Press Ctrl+C here to stop.")
	if open {
		if e := openURL(u); e != nil {
			fmt.Println("Open the link above in your browser.")
		}
	}
	srv := http.Server{Handler: w, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 13 * time.Minute, IdleTimeout: 45 * time.Second, MaxHeaderBytes: 16384}
	return srv.Serve(server)
}
