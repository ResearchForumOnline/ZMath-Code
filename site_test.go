// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestLiteralParity(t *testing.T) {
	// Test both the common escaped spans and the general strconv path.
	rng := rand.New(rand.NewSource(14066))
	alphabet := []rune("αβ−0 <div>📄 \t\\\"\n\r\x00\x01\v\u2028ß")
	for i := 0; i < 2500; i++ {
		raw := make([]rune, rng.Intn(98))
		for k := range raw {
			raw[k] = alphabet[rng.Intn(len(alphabet))]
		}
		q := strconv.Quote(string(raw))
		got, err := literalText(q)
		if err != nil || got != string(raw) {
			t.Fatalf("%q got %q, %v", q, got, err)
		}
	}
	for _, tc := range []struct {
		str   string
		valid bool
	}{
		{"", true}, {strings.Repeat("x", 8192), true}, {strings.Repeat("x", 8193), false},
		{"\\xFF", false}, {"\\q", false}, {"\\uD800", false}, {"\\U00110000", false},
		{"\\101\\x41\\u0041\\U00000041", true}, {"\\n\\t\\\\\\\"z", true},
	} {
		src := "fn main():\n    print!(\"" + tc.str + "\")\n"
		r := process(request{Source: src}, DefaultBudget)
		if tc.valid != r.OK {
			t.Fatalf("literal length %d: %s", len(tc.str), r.Error)
		}
		if r.OK {
			want, err := strconv.Unquote("\"" + tc.str + "\"")
			if err != nil || want != r.Output {
				t.Fatalf("literal mismatch %q", tc.str)
			}
		}
	}
}

func TestBufferedBridgeOrderAndRecovery(t *testing.T) {
	var in, out bytes.Buffer
	var want []reply
	for i := 0; i < 83; i++ {
		q := request{Source: fmt.Sprintf("fn main() -> i64:\n    print!(\"<html>&\",%d)\n    return %d\n", i, i)}
		if i == 17 {
			q.Source = strings.Repeat("# padding to cross scanner boundaries\n", 7000) + q.Source
		}
		if i%5 == 0 {
			q.Source = "fn main():\n    print!(1 / 0)\n"
		}
		if i%11 == 0 {
			q.Source += "?\n"
		}
		if i%9 == 0 {
			in.WriteString("{\"bogus\":1}\r\n")
			want = append(want, reply{})
		}
		b, _ := json.Marshal(q)
		in.Write(b)
		if i != 82 {
			in.WriteString("\r\n")
		}
		want = append(want, process(q, DefaultBudget))
	}
	if err := bridge(&in, &out, false); err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSuffix(out.Bytes(), []byte{'\n'}), []byte{'\n'})
	if len(lines) != len(want) {
		t.Fatal("reply count", len(lines))
	}
	for i, line := range lines {
		var got reply
		if e := strict(line, &got); e != nil {
			t.Fatal(e)
		}
		w := want[i]
		if got.OK != w.OK || (!got.OK && got.Error == "") || got.Output != w.Output || fmt.Sprint(got.Value) != fmt.Sprint(w.Value) || got.Fuel != w.Fuel {
			t.Fatalf("line %d got %+v want %+v", i, got, w)
		}
	}
	if e := bridge(strings.NewReader(strings.Repeat(" ", maxRequestLine+1)), io.Discard, false); e == nil {
		t.Fatal("missing line cap")
	}
}

func TestInteractiveBridgeBeforeEOF(t *testing.T) {
	input, requestPipe := io.Pipe()
	read, output := io.Pipe()
	defer requestPipe.Close()
	defer read.Close()
	finished := make(chan error, 1)
	go func() { finished <- bridge(input, output, false); output.Close(); input.Close() }()
	ready := make(chan error, 1)
	go func() {
		_, e := io.WriteString(requestPipe, "{\"source\":\"fn main() -> i64 { return 21; }\"}\n")
		if e == nil {
			var got reply
			e = json.NewDecoder(bufio.NewReader(read)).Decode(&got)
			if e == nil && (!got.OK || got.Value != float64(21)) {
				e = errors.New("unexpected response")
			}
		}
		ready <- e
	}()
	select {
	case e := <-ready:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("bridge waited for a second request")
	}
	requestPipe.Close()
	if e := <-finished; e != nil {
		t.Fatal(e)
	}
}

func BenchmarkBridgeEscapedOutput(b *testing.B) {
	text := strings.Repeat("<a title=\"β\">test</a>\n", 180)
	src := "fn main():\n" + strings.Repeat("    print!("+strconv.Quote(text)+")\n", 4)
	line, _ := json.Marshal(request{Action: "run", Source: src})
	data := bytes.Repeat(append(line, '\n'), 32)
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if e := bridge(bytes.NewReader(data), io.Discard, false); e != nil {
			b.Fatal(e)
		}
	}
}
