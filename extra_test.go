// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/bits"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestOpenAI(t *testing.T) {
	const secret = "test-placeholder-never-transmit"
	t.Setenv("OPENAI_API_KEY", secret)
	w, e := createWorkspace("", "127.0.0.1")
	if e != nil || bytes.Contains(w.home, []byte(secret)) {
		t.Fatal("key in page", e)
	}
	a := agentRequest{Model: models[0].ID, Project: "chip", Prompt: "Show parity", Source: resource("examples/chip.zm")}
	calls, status := 0, 200
	mock := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.Method != "POST" || r.URL.String() != "https://api.openai.com/v1/responses" || r.Header.Get("Authorization") != "Bearer "+secret {
			t.Fatal("request")
		}
		buf, _ := io.ReadAll(r.Body)
		var data obj
		if json.Unmarshal(buf, &data) != nil || data["store"] != false || data["max_output_tokens"] != float64(4096) || bytes.Contains(buf, []byte(secret)) {
			t.Fatal("bad body")
		}
		calls++
		src := "bad code"
		if calls == 2 {
			if !strings.Contains(string(buf), "diagnostic") {
				t.Fatal("missing feedback")
			}
			src = a.Source
		}
		b, _ := json.Marshal(obj{"status": "completed", "usage": obj{"input_tokens": 100, "output_tokens": 200}, "output": []obj{{"type": "message", "content": []obj{{"type": "output_text", "text": src}}}}})
		return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(b)), Header: http.Header{}}, nil
	})}
	run := func() agentResult { return suggestCode(context.Background(), mock, secret, a) }
	r := run()
	if r.OK || calls != 1 || r.Source != "" {
		t.Fatal("no auto retry")
	}
	a.Repair = true
	calls = 0
	r = run()
	if !r.OK || r.Attempts != 2 || r.Input != 200 || r.Output != 400 || r.Source != a.Source {
		t.Fatal(r)
	}
	status = 429
	r = run()
	if r.OK || r.Attempts != 1 || !strings.Contains(r.Error, "429") {
		t.Fatal(r)
	}
	a.Model = "unlisted"
	r = run()
	if r.OK || r.Attempts != 0 {
		t.Fatal(r)
	}
	a.Model = models[0].ID
	a.Prompt = secret
	if run().Attempts != 0 {
		t.Fatal("prompt leak")
	}
}
func TestPreview(t *testing.T) {
	p := page{"127.0.0.1:10001", "/local-session", []byte("<html>example</html>")}
	for _, path := range []string{p.path, "/", "/main.zm", "/keys", "/api"} {
		w := httptest.NewRecorder()
		p.ServeHTTP(w, httptest.NewRequest("GET", "http://"+p.host+path, nil))
		if path == p.path {
			if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), p.data) || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") {
				t.Fatal(w)
			}
		} else if w.Code != 404 {
			t.Fatal(path)
		}
	}
}
func TestReductions(t *testing.T) {
	rnd := rand.New(rand.NewSource(5724))
	for n := 1; n <= 160; n++ {
		v := make([]int64, n)
		m := machine{fuel: 10000000}
		var dist, pairs, dot int64
		for i := range v {
			j := rnd.Intn(32)
			w := codewords[j]
			v[i] = w
			d := j
			if d >= 16 {
				d -= 32
			}
			dot += int64(d * d)
			for _, u := range v[:i] {
				dist += int64(bits.OnesCount64(uint64(u ^ w)))
				if u^w == 0x3ffc {
					pairs++
				}
			}
		}
		best, cost := int64(0), 1<<30
		for _, w := range codewords {
			c := 0
			for _, x := range v {
				c += bits.OnesCount64(uint64(x ^ w))
			}
			if c < cost {
				cost = c
				best = w
			}
		}
		m.ram = [][]int64{v}
		if m.zdist(v) != dist || m.wordStats("zmirrors", v) != pairs || m.wordStats("zcenter", v) != best || m.callBuiltin("zdot", 0, 0) != dot {
			t.Fatal(n)
		}
		for i := 0; i < n; i += 17 {
			v[i] ^= 4
		}
		if m.wordStats("zinvalid", v) != int64((n+16)/17) {
			t.Fatal(n)
		}
	}
}
func TestIntentHoldout(t *testing.T) {
	p := mustProgram(t, resource("examples/rank.zm"))
	cases := [][]string{
		{"online bakery menu", "my wedding photography portfolio", "a band homepage", "a restaurant site", "promote a new business online", "a simple html landing page", "gallery of photos", "store for local artists", "a page for a quiz", "publish my writing"},
		{"calculate paint costs", "convert kilograms", "weekly shopping list", "mortgage calculator", "timer for my desk", "inventory tool", "salary and tax estimate", "budget tracker", "game score counter", "tip splitter"},
		{"two entangled qubits", "test XOR logic", "a bell circuit", "train a neural network", "simulate a gate", "matrix multiply experiment", "binary zba model", "classifier inference", "ai chip calculator", "study interference"},
		{"", "", "website calculator", "calculator chip", "experiment blog", "build a thing", "something cool", "cat", "123", "?"}}
	yes, base, empty := 0, 0, 0
	for j, row := range cases {
		for _, sentence := range row {
			want := ""
			if j < 3 {
				want = starters[j]
			}
			got, _ := recommend(p, sentence)
			if got == want {
				yes++
			}
			if got == "" {
				empty++
			}
			top, b := 0, ""
			for k, r := range corpus {
				v := wordsOf(r)
				count := 0
				for x := range wordsOf(sentence) {
					if v[x] {
						count++
					}
				}
				if count > top {
					top = count
					b = starters[k]
				} else if count == top {
					b = ""
				}
			}
			if b == want {
				base++
			}
		}
	}
	t.Logf("40 prompts: scorer %d, overlap %d, deferrals %d", yes, base, empty)
	if yes < 26 {
		t.Fatal("routing regression")
	}
}
func TestDirectExamples(t *testing.T) {
	for _, s := range []string{"fn main() {print(pair(\"−0\",\"−0\"));}", "fn main(){print(pair(\"m\",\"0\"));}", "fn main(){let a=zeros(0);print(zcenter(a));}"} {
		if process(request{Source: s}, 50000).OK {
			t.Fatal(s)
		}
	}
	for j := 0; j < 32; j++ {
		p := phases[j]
		src := fmt.Sprintf("fn main()->i64 {return value5(pair(%q,%q));}", phaseNames[p[0]], phaseNames[p[1]])
		if process(request{Source: src}, 5000).Value != int64(j) {
			t.Fatal(j)
		}
	}
}
