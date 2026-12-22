//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestWalkingSourceLines(t *testing.T) {
	lines := []string{"\ufeff# comments", "", "fn main() -> i64:", "    let v = 1+2+3+4+5+6+7+8+9+10+11+12", "    return v", ""}
	ref := lex(strings.Join(lines, "\n"), "zm")
	for mask := 0; mask < 1<<(len(lines)-1); mask++ {
		var src strings.Builder
		for j, s := range lines {
			if j > 0 {
				if mask&(1<<(j-1)) != 0 {
					src.WriteByte('\r')
				}
				src.WriteByte('\n')
			}
			src.WriteString(s)
		}
		if got := lex(src.String(), "zm"); !reflect.DeepEqual(ref, got) {
			t.Fatal(mask, got)
		}
	}
	if ref[len(ref)-1].line != len(lines) || lex("# one", "zm")[0].line != 1 {
		t.Fatal("end marker")
	}
	for _, v := range []struct{ src, want string }{
		{"\nfn main():\r\n", "line 3: incomplete block"},
		{"# comment\r\n\t# comment", "line 2: use spaces"},
		{"fn main():\n    return 42\r", "line 2: unexpected character"},
		{"\xff", "source must be valid UTF-8"}, {"#\x00", "source must be valid UTF-8"},
	} {
		if _, err := compile(v.src, "zm"); err == nil || !strings.HasPrefix(err.Error(), v.want) {
			t.Fatal(v.want, err)
		}
	}
}

func TestWalkPackageHeader(t *testing.T) {
	d := t.TempDir()
	if err := packageCLI(d, []string{"add", "std:stats"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	src := "# use here\r\n   use stats  \r\n \r\nfn main() -> i64:\n    return clamp(41,0,42)"
	got, e := withPackages(d, src)
	if e != nil || !strings.HasPrefix(got, strings.Replace(src, "   use stats  \r", "", 1)+"\n\n") {
		t.Fatal(got, e)
	}
	if _, e = compile(got, "zm"); e != nil {
		t.Fatal(e)
	}
	if _, e = withPackages(d, "\n# c\nuse stats\n  use bad name\n"); e == nil || !strings.HasPrefix(e.Error(), "line 4:") {
		t.Fatal(e)
	}
	if _, e = withPackages(d, "use stats\n# same\nuse stats"); e == nil || !strings.Contains(e.Error(), "duplicate package") {
		t.Fatal(e)
	}
	noImport := "\nfn main():\n    print(\"use stats\")\n"
	if got, e = withPackages(d, noImport); e != nil || got != noImport {
		t.Fatal(got, e)
	}
}

func BenchmarkWalkSource(b *testing.B) {
	for _, v := range []struct{ name, src string }{
		{"comments", strings.Repeat("#x \n", 130000) + "fn main():\n    print(42)\n"},
		{"statements", "fn main():\r\n" + strings.Repeat("    print(42)\r\n", 8000)},
		{"example", resource("examples/website.zm")},
	} {
		b.Run(v.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if len(lex(v.src, "zm")) == 0 {
					b.Fatal("no tokens")
				}
			}
		})
	}
}
