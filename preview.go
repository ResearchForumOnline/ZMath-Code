//go:build !js && !zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"crypto/rand"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type page struct {
	host string
	path string
	data []byte
}

func (p page) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Host != p.host || r.URL.Path != p.path || (r.Method != "GET" && r.Method != "HEAD") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	w.Header().Set("Content-Length", fmt.Sprint(len(p.data)))
	w.Write(p.data)
}
func preview(args []string) error {
	path := args[0]
	if len(args) > 2 || len(args) == 2 && args[1] != "--no-open" {
		return fmt.Errorf("use zmath preview FILE [--no-open]")
	}
	if s, e := os.Stat(path); e == nil && s.IsDir() {
		path = filepath.Join(path, "main.zm")
	}
	var data []byte
	if strings.EqualFold(filepath.Ext(path), ".html") {
		b, e := readPath(path, maxOutput)
		if e != nil {
			return e
		}
		data = b
	} else {
		p, e := load(path)
		if e != nil {
			return e
		}
		r := invoke(p, "main", nil, DefaultBudget)
		if !r.OK {
			return fmt.Errorf("%s", r.Error)
		}
		data = []byte(r.Output)
	}
	server, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	defer server.Close()
	addr := server.Addr().String()
	path = "/" + rand.Text()
	u := "http://" + addr + path
	fmt.Println("Preview", u)
	fmt.Println("Keep this preview link private. Restart to refresh. Ctrl+C to stop.")
	if len(args) == 1 {
		if e = openURL(u); e != nil {
			fmt.Println("Open the link above in your browser.")
		}
	}
	srv := http.Server{Handler: page{addr, path, data}, ReadHeaderTimeout: 3 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	return srv.Serve(server)
}
