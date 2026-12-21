// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestToolSecrets(t *testing.T) {
	const marker = "synthetic-secret-for-tests"
	for _, n := range []string{"OPENAI_API_KEY", "ZMATH_SECOND_KEY", "GH_TOKEN", "AWS_SECRET_ACCESS_KEY", "DATABASE_URL", "MY_UNKNOWN_PRIVATE_SETTING"} {
		t.Setenv(n, marker)
	}
	for _, b := range []bool{false, true} {
		env := strings.Join(toolEnvironment(b), "\n")
		if strings.Contains(env, marker) || !strings.Contains(env, "PATH=") {
			t.Fatal("unexpected child environment", b)
		}
	}
}
func TestPrivateStudio(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "fake-test-key")
	const host = "127.0.0.1:51510"
	a, e := createWorkspace("", host)
	if e != nil {
		t.Fatal(e)
	}
	b, e := createWorkspace("", host)
	if e != nil {
		t.Fatal(e)
	}
	if a.path == b.path || a.token == b.token || a.path == "/"+a.token {
		t.Fatal("session isolation")
	}
	var last string
	for _, p := range []string{"/", b.path, a.path, a.path} {
		r := httptest.NewRequest("GET", "http://"+host+p, nil)
		o := httptest.NewRecorder()
		a.ServeHTTP(o, r)
		if p != a.path {
			if o.Code != 403 || bytes.Contains(o.Body.Bytes(), []byte(a.token)) {
				t.Fatal("private link required")
			}
			continue
		}
		csp := o.Header().Get("Content-Security-Policy")
		if o.Code != 200 || o.Header().Get("Cache-Control") != "no-store" || o.Header().Get("Referrer-Policy") != "no-referrer" || strings.Contains(csp, "script-src 'unsafe-inline'") || !strings.Contains(csp, "frame-ancestors 'none'") || o.Header().Get("Cross-Origin-Opener-Policy") != "same-origin" {
			t.Fatal("response policy")
		}
		_, body, ok := strings.Cut(o.Body.String(), "<script nonce=\"")
		nonce, _, end := strings.Cut(body, "\">")
		if !ok || !end || nonce == last || !strings.Contains(csp, "'nonce-"+nonce+"'") || strings.Contains(body, "fake-test-key") {
			t.Fatal("script isolation")
		}
		last = nonce
	}
}
func TestVMLimits(t *testing.T) {
	for _, action := range []string{"readfile(0)", "network(0)", "shell(0)", "getenv(0)", "let v=zeros(-1)", "let v=zeros(1048577)", "let v=zeros(2); v[-1]=1", "let v=zeros(1); print(v[1])", "while 1 {let x=1;}", "qinit(15)", "from14(0)"} {
		if r := process(request{Source: "fn main(){" + action + ";}"}, 10000); r.OK {
			t.Error(action)
		}
	}
	r := process(request{Source: "fn main()->i64 {let v=zeros(2); v[1]=42; return v[1];}"}, 10000)
	if !r.OK || r.Value != int64(42) {
		t.Fatal("valid input should still work")
	}
}
func TestSealIntegrity(t *testing.T) {
	a := bytes.Repeat([]byte{1}, 32)
	b := bytes.Repeat([]byte{2}, 32)
	c := bytes.Repeat([]byte{3}, 32)
	plain := []byte("ZMath functional test")
	sealed, e := cryptBody(keys{a, b}, plain, true)
	if e != nil {
		t.Fatal(e)
	}
	got, e := cryptBody(keys{a, b}, sealed, false)
	if e != nil || !bytes.Equal(got, plain) {
		t.Fatal("round trip")
	}
	for _, pair := range []keys{{c, b}, {a, c}, {b, a}, {a, a}} {
		if _, e := cryptBody(pair, sealed, false); e == nil {
			t.Fatal("wrong key accepted")
		}
	}
	sealed[len(sealed)-1] ^= 1
	if _, e := cryptBody(keys{a, b}, sealed, false); e == nil {
		t.Fatal("damaged artifact accepted")
	}
}
