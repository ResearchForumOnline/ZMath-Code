// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"math/bits"
	"math/rand"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
)

func mustProgram(t *testing.T, s string) *program {
	t.Helper()
	p, e := compile(s, "zm")
	if e != nil {
		t.Fatal(e)
	}
	return p
}
func TestCodebook(t *testing.T) {
	f, e := os.Open("data/vocabulary.csv")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	rows, e := csv.NewReader(f).ReadAll()
	if e != nil || len(rows) != 33 {
		t.Fatal(e)
	}
	minD, patterns, pairs := 14, 0, 0
	for a, x := range codewords {
		row := rows[a+1]
		if strconv.Itoa(a) != row[0] || fmt.Sprintf("%014b", x) != row[9] || phaseNames[phases[a][0]] != row[2] || phaseNames[phases[a][1]] != row[3] || decodeWord(x) != int64(a) {
			t.Fatal(a)
		}
		if x^codewords[31-a] != 0x3ffc {
			t.Fatal("mirror", a)
		}
		for _, y := range codewords[:a] {
			minD = min(minD, bits.OnesCount64(uint64(x^y)))
			pairs++
		}
		for mask := int64(1); mask < 16384; mask++ {
			if bits.OnesCount64(uint64(mask)) <= 5 {
				patterns++
				if decodeWord(x^mask) >= 0 {
					t.Fatal(a, mask)
				}
			}
		}
	}
	t.Log(minD, pairs, patterns)
	if minD != 6 || pairs != 496 || patterns != 111104 {
		t.Fatal("distance")
	}
	for _, op := range operations {
		if nameFor(wordsFor(op)) != op {
			t.Fatal(op)
		}
	}
}
func TestZ5AndLanes(t *testing.T) {
	p := mustProgram(t, `fn main(a: z5,b: z5) -> i64 {
 let u=value5(a);let v=value5(b);
 assert(~~a==a);assert(raw14(a)==v14(u));assert(a==from14(v14(u)));
 assert(value5(a+b)==((u+v)&31));assert(value5(a-b)==((u-v)&31));
 assert(value5(a*b)==((u*v)&31));assert(value5(a&b)==(u&v));assert(value5(a|b)==(u|v));assert(value5(a^b)==(u^v));assert((a!=b)==(u!=v));
 return value5(~a);
}`)
	for x := int64(0); x < 32; x++ {
		for y := int64(0); y < 32; y++ {
			_, v, e := execute(p, 0, []int64{codewords[x], codewords[y]}, 5000)
			if e != nil || v != 31-x {
				t.Fatal(x, y, v, e)
			}
			m := machine{}
			for l := int64(0); l < 4; l++ {
				if m.mac(l, m.pack(x-16), m.pack(y-16)) != (x-16)*(y-16) {
					t.Fatal(l, x, y)
				}
			}
			if m.sync() != 2 || m.macs != 4 {
				t.Fatal(m)
			}
		}
	}
}
func TestStream(t *testing.T) {
	r := rand.New(rand.NewSource(19))
	for i := 0; i < 1025; i++ {
		a := make([]byte, i)
		r.Read(a)
		z := pack14(a)
		b, e := unpack14(z, i)
		if e != nil || len(z) != 14*((i+4)/5) || !bytes.Equal(a, b) {
			t.Fatal(i, e)
		}
		if i > 0 {
			z[0] ^= 1
			if _, e := unpack14(z, i); e == nil {
				t.Fatal("accepted changed word")
			}
		}
	}
}
func TestExamples(t *testing.T) {
	entries, _ := resources.ReadDir("examples")
	k := keys{bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32)}
	for _, d := range entries {
		t.Run(d.Name(), func(t *testing.T) {
			p := mustProgram(t, resource("examples/"+d.Name()))
			args := map[string][]string{"ledger.zm": {"13", "8"}, "app.zm": {"25", "3"}, "functions.zm": {"50000"}, "distance.zm": {"5000"}, "rank.zm": {"4", "3", "1"}}[d.Name()]
			name := "main"
			if d.Name() == "rank.zm" {
				name = "rank"
			}
			expected := invoke(p, name, args, DefaultBudget)
			if !expected.OK {
				t.Fatal(expected)
			}
			for _, key := range []*keys{nil, &k} {
				b, e := artifact(p, key)
				if e != nil {
					t.Fatal(e)
				}
				q, e := loadArtifact(b, key)
				if e != nil {
					t.Fatal(e)
				}
				actual := invoke(q, name, args, DefaultBudget)
				if !actual.OK || actual.Output != expected.Output || actual.Value != expected.Value {
					t.Fatal(actual)
				}
				if key != nil {
					b2, _ := artifact(p, key)
					if bytes.Equal(b, b2) {
						t.Fatal("repeated encryption")
					}
					for _, bad := range []*keys{nil, {k.b, k.a}, {k.a, make([]byte, 32)}, {make([]byte, 32), k.b}} {
						if _, e := loadArtifact(b, bad); e == nil {
							t.Fatal("accepted wrong pair")
						}
					}
				}
				if _, e := loadArtifact(b[:len(b)-1], key); e == nil {
					t.Fatal("truncation")
				}
				b[len(b)-1] ^= 1
				if _, e := loadArtifact(b, key); e == nil {
					t.Fatal("changed byte")
				}
			}
			p.Funcs[0].Code[0].Word = 0
			if _, e := decodeIR(encodeIR(p)); e == nil {
				t.Fatal("invalid instruction")
			}
		})
	}
}
func TestNewKeys(t *testing.T) {
	t.Setenv("ZMATH_HOME", t.TempDir())
	t.Setenv("ZMATH_SECOND_KEY", t.TempDir()+"/other.key")
	if _, e := keyFiles(false); e == nil {
		t.Fatal("uninitialised")
	}
	a, e := keyFiles(true)
	if e != nil {
		t.Fatal(e)
	}
	b, e := keyFiles(true)
	if e != nil || !bytes.Equal(a.a, b.a) || !bytes.Equal(a.b, b.b) {
		t.Fatal(e)
	}
	t.Setenv("ZMATH_SECOND_KEY", t.TempDir()+"/missing")
	if _, e := keyFiles(true); e == nil {
		t.Fatal("replaced lost key")
	}
}
func TestIndependentCHSH(t *testing.T) {
	p := mustProgram(t, "fn main(a:f64,b:f64) -> f64 { qinit(2); h(0); cx(0,1); ry(0,a); ry(1,b); return ezz(0,1); }")
	corr := func(a, b float64) float64 {
		_, x, e := execute(p, 0, []int64{asBits(a), asBits(b)}, 1000)
		v := real64(x)
		if e != nil || math.Abs(v-math.Cos(a-b)) > 1e-12 {
			t.Fatal(v, a, b, e)
		}
		return v
	}
	for i := 0; i < 129; i++ {
		corr(float64(i)*0.11, float64(127-i)*0.37)
	}
	x := math.Pi / 4
	s := corr(0, x) + corr(0, -x) + corr(2*x, x) - corr(2*x, -x)
	if math.Abs(s-2*math.Sqrt2) > 1e-12 {
		t.Fatal(s)
	}
}
func TestExceptions(t *testing.T) {
	for _, src := range []string{"assert(0)", "print(1/0)", "v14(32)", "let a=zeros(1); print(a[1])", "qinit(15)", "qinit(1); cx(0,0)", "sqrt(-1.0)", "lane(4)", "from14(0)", "pack5(16)", "while 1 {print(1);}", "for i in range(0,5,0) {print(1);}", "main()", "print(z5(1)+1)", "print(unknown)", "let a=z5(-1)"} {
		r := process(request{Source: "fn main(){" + src + ";}"}, 4000)
		if r.OK {
			t.Error(src)
		}
	}
	r := process(request{Source: "fn main()->i64 {let s=0; for i in range(10,-1,-1) { if i==5 {continue;} if i<2 {break;} s+=i; } assert(1 or (1/0)); return s;}"}, 10000)
	if !r.OK || r.Value != int64(49) {
		t.Fatal(r)
	}
}
func TestLanguageBridges(t *testing.T) {
	sources := map[string]string{"py": "def square(x: int) -> int:\n    return x * x\n", "js": "function square(x) {return x*x;}", "ts": "export function square(x: number): number {return x*x;}", "c": "int square(int x) {return x*x;}", "cpp": "double square(double x) {return x*x;}"}
	for lang, s := range sources {
		a := process(request{Source: s, Language: lang, Entry: "square", Args: []json.Number{"7"}}, 5000)
		if !a.OK || fmt.Sprint(a.Value) != "49" {
			t.Errorf("%s: %+v", lang, a)
		}
	}
	var out bytes.Buffer
	e := bridge(strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":2,"method":"tools/list"}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"zmath_run","arguments":{"source":"fn main() -> i64 { return 6*7; }"}}}
`), &out, true)
	if e != nil || !strings.Contains(out.String(), "42") || strings.Count(out.String(), "\n") != 3 {
		t.Fatal(e, out.String())
	}
}
func TestStudio(t *testing.T) {
	host := "127.0.0.1:40401"
	w, e := createWorkspace("", host)
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range starters {
		body, _ := json.Marshal(studioInput{Action: "download", Project: name, Source: resource("examples/" + name + ".zm")})
		for _, mode := range []string{"good", "host", "token", "origin"} {
			r := httptest.NewRequest("POST", "http://"+host+"/api", bytes.NewReader(body))
			r.Header.Set("Content-Type", "application/json")
			if mode != "origin" {
				r.Header.Set("Origin", "http://"+host)
			}
			if mode != "token" {
				r.Header.Set("X-ZMath", w.token)
			}
			if mode == "host" {
				r.Host = "example.org"
			}
			o := httptest.NewRecorder()
			w.ServeHTTP(o, r)
			if mode != "good" {
				if o.Code != 403 {
					t.Fatal(mode)
				}
				continue
			}
			z, e := zip.NewReader(bytes.NewReader(o.Body.Bytes()), int64(o.Body.Len()))
			if e != nil || len(z.File) < 6 {
				t.Fatal(name, e, o.Body.String())
			}
		}
	}
}
