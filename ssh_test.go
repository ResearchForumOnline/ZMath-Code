// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSSHTargets(t *testing.T) {
	for _, v := range []string{"lab", "alice@build-1.example", "bob_2@localhost", "127.0.0.1", "::1", "build@2001:db8::1"} {
		if !sshTarget(v) {
			t.Errorf("rejected %q", v)
		}
	}
	for _, v := range []string{"", "-V", "host name", "@host", "x@", "me@-bad", "a@b@c", "../test", "alice;bob", "a\nb", "$hostname", "h|other", "h%echo", "?host", "user:pass@host", strings.Repeat("x", 321)} {
		if sshTarget(v) {
			t.Errorf("accepted %q", v)
		}
	}
}

func sampleFile(t *testing.T, src string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "main source $ example.zm")
	if e := os.WriteFile(p, []byte(src), 0600); e != nil {
		t.Fatal(e)
	}
	return p
}

func TestSSHLocalCheckAndIsolation(t *testing.T) {
	src := "fn main(x: i64, y: f64, w: z5) -> i64:\n    print!(\"<β>\", y, value5(w))\n    return x\n"
	file := sampleFile(t, src)
	count := 0
	echo := func(_ context.Context, options []string, input []byte) ([]byte, error) {
		count++
		if n := len(options); options[n-1] != "zmath bridge" || options[n-2] != "dev@home" || options[n-3] != "--" {
			t.Fatal("bad remote command")
		}
		for _, flag := range []string{"-T", "-x", "-a", "BatchMode=yes", "StrictHostKeyChecking=yes", "UpdateHostKeys=no", "ClearAllForwardings=yes", "PermitLocalCommand=no", "ControlPath=none"} {
			if !slices.Contains(options, flag) {
				t.Fatal("missing", flag)
			}
		}
		if bytes.Contains(input, []byte(file)) || strings.Contains(strings.Join(options, " "), file) {
			t.Fatal("local path leaked")
		}
		var q request
		if err := strict(input, &q); err != nil || q.Source != src || q.Action != "run" || len(q.Args) != 3 || q.Args[2] != "5" {
			t.Fatal("payload mismatch", err)
		}
		var out bytes.Buffer
		err := bridge(bytes.NewReader(input), &out, false)
		return out.Bytes(), err
	}
	a := []string{"dev@home", file, "9223372036854775807", "1.5", "5"}
	r, err := remoteRun(context.Background(), a, echo)
	if err != nil || !r.OK || r.Value != json.Number("9223372036854775807") || r.Output != "<β>1.55" {
		t.Fatalf("reply %+v, %v", r, err)
	}
	for _, bad := range [][]string{
		{"lab", file, "1", "0", "32"}, {"lab", file, "1", "NaN", "0"}, {"lab", file, "1", "2"}, {"lab", file, "1", "0", "1", "2"},
		{"lab", file + ".zms"}, {"lab", sampleFile(t, "invalid code")}, {"lab", sampleFile(t, "fn other():\n    print(1)\n")},
		{"lab", file, "1;2", "0", "0"}, {"lab", file, "1", "0", "-1"}, {"bad host", file}, {"--", "-V", file},
	} {
		if _, err := remoteRun(context.Background(), bad, echo); err == nil {
			t.Fatal("sent invalid request", bad[0])
		}
	}
	if count != 1 {
		t.Fatal("invalid request reached the SSH transport")
	}
}

func TestSSHErrors(t *testing.T) {
	f := sampleFile(t, "fn main():\n    print(4)\n")
	for _, msg := range []string{"noise", "null", "{}", "{\"ok\":true}\n{}", "{\"ok\":true,\"value\":[0]}"} {
		_, e := remoteRun(context.Background(), []string{"host", f}, func(_ context.Context, _ []string, _ []byte) ([]byte, error) { return []byte(msg), nil })
		if e == nil {
			t.Fatal("accepted", msg)
		}
	}
	_, err := remoteRun(context.Background(), []string{"host", f}, func(_ context.Context, _ []string, _ []byte) ([]byte, error) { return nil, context.DeadlineExceeded })
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("lost timeout")
	}
	b := sshBuffer{limit: 4}
	if _, e := b.Write([]byte("1234")); e != nil {
		t.Fatal(e)
	}
	if _, e := b.Write([]byte("5")); e == nil || b.buf.Len() != 4 {
		t.Fatal("missing SSH cap")
	}
}
