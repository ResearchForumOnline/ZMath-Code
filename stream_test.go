package main

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestCompact(t *testing.T) {
	for _, s := range []string{
		"fn main(){ let a=zeros(1); a[0]=-1; }",
		"fn main(n:i64){ let a=zeros(1); a[0]=n; }",
		"fn main(){ let a=zeros(1); let c=3; c=999999; a[0]=c; }",
		"fn main(){ let a=zeros(1); let b=a; b[0]=65537; }",
		"fn main(){ let a=zeros(1); let b=zhist(a); }",
	} {
		if compactCells(mustProgram(t, s)) {
			t.Fatal(s)
		}
	}
	if !compactCells(mustProgram(t, resource("examples/distance.zm"))) {
		t.Fatal("missed v14 proof")
	}
}
func TestData(t *testing.T) {
	r := rand.New(rand.NewSource(45869))
	for _, n := range []int{0, 1, 2, 3, 4, 5, 255, 256, 12037, 1048576} {
		b := make([]byte, n)
		r.Read(b)
		z := encodeStream(b)
		out, e := decodeStream(z)
		if e != nil || !bytes.Equal(out, b) {
			t.Fatal(n, e)
		}
		z[9] ^= 2
		if _, e := decodeStream(z); e == nil {
			t.Fatal("bit error")
		}
	}
}

// Demonstrate that the stored instruction selects the operation at runtime.
func TestEncodedDispatch(t *testing.T) {
	p := mustProgram(t, "fn main(a:z5,b:z5)->i64 { return value5(a+b); }")
	check := func(expected int64) {
		r := invoke(p, "main", []string{"5", "3"}, 100)
		if !r.OK || r.Value != expected {
			t.Fatal(r, expected)
		}
	}
	check(8)
	for j := range p.Funcs[0].Code {
		i := &p.Funcs[0].Code[j]
		if i.Op == "z+" {
			i.Word, i.Ext = wordsFor("z*")
			// Keep compiler metadata unchanged. Only stored V14 opcodes have changed.
			check(15)
			i.Ext ^= 1
			if invoke(p, "main", []string{"5", "3"}, 100).OK {
				t.Fatal("invalid extension accepted")
			}
			return
		}
	}
	t.Fatal("encoded add missing")
}
