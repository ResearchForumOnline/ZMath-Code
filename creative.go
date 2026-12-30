//go:build !js && !zmath_runner

// Creative projects for the ZMath Code compiler. Apache-2.0.
package main

import (
	"crypto/rand"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

//go:embed examples/creative/*/*
var creativeFiles embed.FS

var creativeStems = map[string]string{"game": "orbit", "design": "quarta", "geometry": "geometry"}

func creativeStarter(name string) bool { return creativeStems[name] != "" }

// Only names chosen by the compiler can select this embedded directory.
// Always compile the generated script from the same .zm that the user receives.
func creativeProject(name string) (map[string]string, error) {
	if !creativeStarter(name) {
		return nil, fmt.Errorf("unknown creative project %q", name)
	}
	dir, err := fs.Sub(creativeFiles, "examples/creative/"+name)
	if err != nil {
		return nil, err
	}
	list, err := fs.ReadDir(dir, ".")
	if err != nil {
		return nil, err
	}
	files := map[string]string{"AGENTS.md": resource("AGENTS.md")}
	for _, key := range []string{"LICENSE", "NOTICE"} {
		b, e := desktopFiles.ReadFile(key)
		if e != nil {
			return nil, e
		}
		files[key] = string(b)
	}
	for _, f := range list {
		if f.IsDir() {
			return nil, fmt.Errorf("unexpected project directory %q", f.Name())
		}
		b, e := fs.ReadFile(dir, f.Name())
		if e != nil {
			return nil, e
		}
		files[f.Name()] = string(b)
	}
	stem := creativeStems[name]
	data, err := compileCreative(stem+".zm", files[stem+".zm"])
	if err != nil {
		return nil, err
	}
	files[stem+".js"] = data
	return files, nil
}
func compileCreative(name, src string) (string, error) {
	if !strings.HasSuffix(name, ".zm") || !hostName.MatchString(strings.TrimSuffix(name, ".zm")) {
		return "", fmt.Errorf("use an ASCII identifier for the ZMath module %q", name)
	}
	p, err := compile(src, "zm")
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	js, err := hostSource(p, strings.TrimSuffix(name, ".zm")+".js")
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return string(js), nil
}

// A project selects flat local inputs. There is no filesystem HTTP endpoint.
// .zm files always take precedence over their prebuilt .js snapshots.
var creativeExternal = regexp.MustCompile("(?i)<(?:script|link)\\b[^>]*(?:src|href)\\s*=")
var creativeName = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_-]{0,95}[.](css|js|zm)$")

const creativeLimit = 4 << 20

func creativeRead(dir *os.Root, name string, limit int) (string, error) {
	if !filepath.IsLocal(name) || filepath.Base(name) != name {
		return "", errors.New("use flat project names")
	}
	st, err := dir.Lstat(name)
	if err != nil {
		return "", err
	}
	if !st.Mode().IsRegular() || st.Size() > int64(limit) {
		return "", fmt.Errorf("%s must be a regular file up to %d bytes", name, limit)
	}
	f, err := dir.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := readLimited(f, limit)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) || strings.IndexByte(string(data), 0) != -1 {
		return "", fmt.Errorf("use UTF-8 text in %s", name)
	}
	return strings.TrimPrefix(string(data), "\ufeff"), nil
}

func creativePage(path string) ([]byte, error) {
	dir, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	return bundleSources(func(name string, limit int) (string, error) { return creativeRead(dir, name, limit) })
}

func bundleSources(read func(string, int) (string, error)) ([]byte, error) {
	spec, err := read("play.json", 4096)
	if err != nil {
		return nil, err
	}
	var names []string
	if err = json.Unmarshal([]byte(spec), &names); err != nil || len(names) == 0 || len(names) > 24 {
		return nil, errors.New("play.json requires a JSON array of 1 to 24 file names")
	}
	html, err := read("index.html", maxSource)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	size, modules := len(html), 0
	replacements := []string{}
	for _, name := range names {
		if !creativeName.MatchString(name) {
			return nil, fmt.Errorf("invalid file in play.json: %q", name)
		}
		ref := name
		if strings.HasSuffix(name, ".zm") {
			ref = strings.TrimSuffix(name, ".zm") + ".js"
		}
		lower := strings.ToLower(ref)
		if seen[lower] {
			return nil, fmt.Errorf("duplicate output %q in play.json", ref)
		}
		seen[lower] = true
		kind := "script"
		tag := "<script src=\"" + ref + "\"></script>"
		if strings.HasSuffix(name, ".css") {
			kind = "style"
			tag = "<link rel=\"stylesheet\" href=\"" + ref + "\">"
		}
		if strings.Count(html, tag) != 1 {
			return nil, fmt.Errorf("index.html needs exactly one %s", tag)
		}
		text, e := read(name, maxSource)
		if e != nil {
			return nil, e
		}
		if strings.HasSuffix(name, ".zm") {
			modules++
			text, e = compileCreative(name, text)
			if e != nil {
				return nil, e
			}
		}
		if strings.Contains(strings.ToLower(text), "</"+kind) {
			return nil, fmt.Errorf("%s contains a closing %s tag, escape the slash in embedded text", name, kind)
		}
		inline := "<" + kind + ">\n" + text + "\n</" + kind + ">"
		size += len(inline) - len(tag)
		if size > creativeLimit {
			return nil, errors.New("bundle exceeds 4 MiB")
		}
		replacements = append(replacements, tag, inline)
	}
	if modules == 0 {
		return nil, errors.New("list at least one ZMath .zm module in play.json")
	}
	// Scan original markup without inspecting JavaScript strings inserted by this compiler.
	stripped := append([]string(nil), replacements...)
	for i := 1; i < len(stripped); i += 2 {
		stripped[i] = ""
	}
	if creativeExternal.MatchString(strings.NewReplacer(stripped...).Replace(html)) {
		return nil, errors.New("unresolved script or link in index.html. List each .zm, .js and .css in play.json and use the starter tags")
	}
	return []byte(strings.NewReplacer(replacements...).Replace(html)), nil
}
func bundleCreative(args []string) error {
	if len(args) != 3 || args[1] != "-o" || !strings.EqualFold(filepath.Ext(args[2]), ".html") {
		return errors.New("use zmath bundle FOLDER -o NEW.html")
	}
	b, err := creativePage(args[0])
	if err != nil {
		return err
	}
	if err = writeNew(args[2], b, 0644); err != nil {
		return err
	}
	fmt.Printf("Built %s from source (%d bytes).\n", args[2], len(b))
	return nil
}

type creativeServer struct {
	addr, route, dir string
	slot             chan struct{}
}

func (s *creativeServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Host != s.addr || r.URL.Path != s.route || (r.Method != "GET" && r.Method != "HEAD") {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Content-Security-Policy", "sandbox allow-scripts allow-downloads; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	select {
	case s.slot <- struct{}{}:
		defer func() { <-s.slot }()
	default:
		http.Error(w, "Build in progress. Reload in a moment.", http.StatusServiceUnavailable)
		return
	}
	b, err := creativePage(s.dir)
	if err != nil {
		http.Error(w, err.Error()+"\nSave the fix and reload.", http.StatusUnprocessableEntity)
		return
	}
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Length", fmt.Sprint(len(b)))
	if r.Method == "GET" {
		w.Write(b)
	}
}

func playCreative(args []string) error {
	if len(args) < 1 || len(args) > 2 || (len(args) == 2 && args[1] != "--no-open") {
		return errors.New("use zmath play FOLDER [--no-open]")
	}
	path, err := filepath.Abs(args[0])
	if err != nil {
		return err
	}
	if _, err = creativePage(path); err != nil {
		return err
	}
	server, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer server.Close()
	h := &creativeServer{server.Addr().String(), "/" + rand.Text(), path, make(chan struct{}, 1)}
	url := "http://" + h.addr + h.route
	fmt.Println("ZMath preview", url)
	fmt.Println("Trusted projects only. Keep this link private. Save and reload to rebuild. Ctrl+C stops the preview.")
	if len(args) == 1 {
		if e := openURL(url); e != nil {
			fmt.Println("Open the link above in your browser.")
		}
	}
	srv := http.Server{Handler: h, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	return srv.Serve(server)
}
