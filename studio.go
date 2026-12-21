// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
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
	"unicode"
)

var starters = []string{"website", "app", "chip"}

func starter(name string) bool {
	for _, s := range starters {
		if s == name {
			return true
		}
	}
	return false
}
func defaults(name string) []json.Number {
	if name == "app" {
		return []json.Number{"36", "2"}
	}
	return nil
}
func project(name, src string) (map[string]string, error) {
	if !starter(name) {
		return nil, errors.New("choose website, app or chip")
	}
	p, err := compile(src, "zm")
	if err != nil {
		return nil, err
	}
	data := map[string]string{"main.zm": src, "AGENTS.md": resource("AGENTS.md"), "project.txt": name + "\n",
		"README.md":        "# My ZMath Code " + name + "\n\nOpen this folder in your AI editor. Read AGENTS.md.\n\nRun zmath serve . to start the local editor and preview.\nRun zmath check main.zm to validate changes.\nThe Studio preview keeps edits in memory. Export a ZIP to save them.\n",
		"Open Windows.cmd": "@echo off\r\ncd /d \"%~dp0\"\r\nzmath serve .\r\nif errorlevel 1 pause\r\n",
		"Open.command":     "#!/bin/sh\ncd \"$(dirname \"$0\")\" || exit 1\nexec zmath serve .\n"}
	if name == "website" {
		r := invoke(p, "main", nil, 5000000)
		if !r.OK {
			return nil, errors.New(r.Error)
		}
		data["index.html"] = r.Output
	}
	return data, nil
}
func newProject(a []string) error {
	if len(a) > 2 || !starter(a[0]) {
		return errors.New("usage: zmath new website|app|chip [new-folder]")
	}
	name := a[0]
	path := "my-" + name
	if len(a) == 2 {
		path = a[1]
	}
	files, e := project(name, resource("examples/"+name+".zm"))
	if e != nil {
		return e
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
	fmt.Printf("Created %s\nPreview with zmath serve %q\n", path, path)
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

type studioInput struct {
	Model   string
	Repair  bool
	Action  string
	Project string
	Source  string
	Prompt  string
	Args    []json.Number
}
type workspace struct {
	key         string
	addr, token string
	path        string
	home        []byte
	slots       chan struct{}
	scorer      *program
}

func createWorkspace(path, host string) (*workspace, error) {
	sources := map[string]string{}
	for _, name := range starters {
		sources[name] = resource("examples/" + name + ".zm")
	}
	initial := "website"
	if path != "" {
		data, e := readPath(filepath.Join(path, "project.txt"), 32)
		if e != nil {
			return nil, e
		}
		initial = strings.TrimSpace(string(data))
		if !starter(initial) {
			return nil, errors.New("invalid project.txt")
		}
		data, e = readPath(filepath.Join(path, "main.zm"), maxSource)
		if e != nil {
			return nil, e
		}
		sources[initial] = string(data)
	}
	scorer, e := compile(resource("examples/rank.zm"), "zm")
	if e != nil {
		return nil, e
	}
	token := rand.Text()
	extras := map[string]string{}
	for _, n := range []string{"rose", "ledger", "bell", "zero", "hello", "likeness", "entangle", "codebook"} {
		extras[n] = resource("examples/" + n + ".zm")
	}
	settings, e := json.Marshal(obj{"samples": sources, "extras": extras, "kind": initial, "token": token, "version": version, "models": models, "connected": os.Getenv("OPENAI_API_KEY") != ""})
	if e != nil {
		return nil, e
	}
	page := strings.Replace(resource("studio.html"), "__ZM_SETTINGS__", string(settings), 1)
	return &workspace{os.Getenv("OPENAI_API_KEY"), host, token, "/" + rand.Text(), []byte(page), make(chan struct{}, 2), scorer}, nil
}

// Small supervised bag-of-words model. A word can belong to multiple categories.
// The scorer is an ordinary ZMath program. No requests leave this process.
var corpus = []string{
	"build a portfolio website personal site webpage landing page blog photo gallery web shop store bakery menu restaurant artist business startup homepage services products showcase band photography html page cv online website brand event contact resume designs travel wedding about news profile advertise company",
	"make an interactive application desktop app tool calculator estimate paint planner budget expense tracker expenses convert price mortgage interest input chart count timer utility form calculate dashboard shopping list todo costs quantity litres habit inventory task notes game quiz invoice money score salary tax converter",
	"simulate a quantum circuit simulator chip gate qubits qubit bell zba binary algebra ai neural classifier network inference machine learning vector lanes multiply matrix perceptron parity experiment xor logic train model physics entanglement hardware cpu quantum math lab",
}

func wordsOf(s string) map[string]bool {
	set := map[string]bool{}
	for _, v := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if len(v) > 3 && strings.HasSuffix(v, "s") {
			v = strings.TrimSuffix(v, "s")
		}
		if len(v) > 2 || v == "ai" {
			set[v] = true
		}
	}
	return set
}
func recommend(p *program, text string) (string, []int64) {
	vocab := []map[string]bool{}
	for _, row := range corpus {
		vocab = append(vocab, wordsOf(row))
	}
	hits := [3]int64{}
	only := [3]int64{}
	for word := range wordsOf(text) {
		total := 0
		for _, set := range vocab {
			if set[word] {
				total++
			}
		}
		for i, set := range vocab {
			if set[word] {
				hits[i]++
				if total == 1 {
					only[i]++
				}
			}
		}
	}
	best := -1
	score := int64(0)
	var scores []int64
	for i := range hits {
		conflict := max(hits[(i+1)%3], hits[(i+2)%3])
		_, v, e := execute(p, p.find("rank"), []int64{min(12, hits[i]), min(12, only[i]), min(12, conflict)}, 10000)
		if e != nil {
			return "", nil
		}
		scores = append(scores, v)
		if v > score {
			best = i
			score = v
		} else if v == score {
			best = -1
		}
	}
	if best < 0 {
		return "", scores
	}
	return starters[best], scores
}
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
	if !starter(a.Project) || len(a.Source) > maxSource || len(a.Prompt) > 4000 {
		respond(negative(errors.New("invalid project or size")))
		return
	}
	switch a.Action {
	case "draft":
		respond(suggestCode(r.Context(), openAIClient, w.key, agentRequest{a.Model, a.Prompt, a.Source, a.Project, a.Args, a.Repair}))
	case "suggest":
		name, _ := recommend(w.scorer, a.Prompt)
		respond(obj{"ok": true, "project": name})
	case "run", "check":
		respond(process(request{Source: a.Source, Action: a.Action, Args: a.Args}, 5000000))
	case "download":
		files, e := project(a.Project, a.Source)
		if e != nil {
			respond(negative(e))
			return
		}
		data, e := projectZip(files, a.Project)
		if e != nil {
			respond(negative(e))
			return
		}
		h.Set("Content-Type", "application/zip")
		h.Set("Content-Disposition", "attachment; filename=my-"+a.Project+".zip")
		o.Write(data)
	default:
		respond(negative(errors.New("unknown action")))
	}
}
func projectZip(files map[string]string, kind string) ([]byte, error) {
	var buf bytes.Buffer
	zipw := zip.NewWriter(&buf)
	for name, src := range files {
		f := &zip.FileHeader{Name: "my-" + kind + "/" + name, Method: zip.Deflate}
		if strings.HasSuffix(name, ".command") {
			f.SetMode(0755)
		} else {
			f.SetMode(0644)
		}
		out, e := zipw.CreateHeader(f)
		if e != nil {
			return nil, e
		}
		if _, e = out.Write([]byte(src)); e != nil {
			return nil, e
		}
	}
	if e := zipw.Close(); e != nil {
		return nil, e
	}
	return buf.Bytes(), nil
}
func startStudio(path string, flags []string) error {
	open := true
	for _, s := range flags {
		switch s {
		case "--no-open":
			open = false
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
	return studio(path, open)
}
func studio(path string, open bool) error {
	server, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer server.Close()
	addr := server.Addr().String()
	w, e := createWorkspace(path, addr)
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
	srv := http.Server{Handler: w, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 195 * time.Second, IdleTimeout: 45 * time.Second, MaxHeaderBytes: 16384}
	return srv.Serve(server)
}
