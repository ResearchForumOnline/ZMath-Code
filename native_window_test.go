//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Compile the actual emitted function twice in one executable. Keep all
// original scalar blocks and bypass only the fast span in the control.
func TestNativeWindowAndTags(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a native executable")
	}
	p := mustProgram(t, signalTestSource+`
fn changed(n: i64) -> i64:
    let x = z5(n)
    n = 0
    return value5(x)
fn joined(n: i64) -> i64:
    let x = z5(n)
    if n == 9:
        x = ~x
    return value5(x)
fn values(n: i64) -> i64:
    return value5(~z5(n))
fn signed(n: i64) -> i64:
    return signed5(pack5(n))
fn direct(n: i64) -> i64:
    return raw14(~z5(n))
fn legacy(n: i64) -> i64:
    return unv14(v14(n))
`)
	src, err := nativeSource(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(src)
	a, b := strings.Index(s, "func zfn0("), strings.Index(s, "func zfn1(")
	if a < 0 || b < a || strings.Count(s, "m.filterSpan(") != 1 {
		t.Fatal("missing native span")
	}
	if !strings.Contains(s, "^ 31") && !strings.Contains(s, "^31") {
		t.Fatal("missed V14 mirror value")
	}
	control := strings.NewReplacer("func zfn0(", "func scalar(", "m.filterSpan(", "noSpan(").Replace(s[a:b])
	dir := t.TempDir()
	for name, data := range map[string]string{
		"native.go":      s + "\n" + control,
		"machine.go":     runtimeSource,
		"codebook.go":    wordsSource,
		"native_test.go": nativeChecks,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "test", "-count=1", "native.go", "machine.go", "codebook.go", "native_test.go")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

const nativeChecks = `package main
import ("testing";"math/rand";"math";"fmt")
func noSpan(a,b,c,d,e int64)([]int64,int64){return nil,0}
func checkCall(f func(*machine,int64,int64)int64,m *machine)(v int64,err error){
    defer runtimeError(&err)
    v=f(m,0,math.MaxInt64-52)
    return
}
func TestAgainstScalar(t *testing.T){
    rng:=rand.New(rand.NewSource(1491))
    for _,n:=range []int{0,5,17,259,260,261,262,263,264,769,4103,64001}{
        v:=make([]int64,n)
        for i:=range v{v[i]=int64(rng.Uint64())}
        if n>5{v[0]=math.MinInt64;clear(v[1:5])}
        m:=&machine{fuel:DefaultBudget,ram:[][]int64{v}}
        _,err:=checkCall(scalar,m)
        if err!=nil {t.Fatal(err)}
        cost:=DefaultBudget-m.fuel
        for _,fuel:=range []int64{0,1,7,10,cost/2,cost-157,cost-63,cost-2,cost-1,cost,cost+1,DefaultBudget}{
            if fuel<0{continue}
            a:=&machine{fuel:fuel,ram:[][]int64{v}}
            b:=&machine{fuel:fuel,ram:[][]int64{v}}
            x,e:=checkCall(zfn0,a)
            y,f:=checkCall(scalar,b)
            if x!=y || fmt.Sprint(e)!=fmt.Sprint(f) || a.line!=b.line || a.fuel!=b.fuel || a.depth!=b.depth{
                t.Fatal(n,fuel,x,y,e,f,a.line,b.line,a.fuel,b.fuel)
            }
            if fuel>=cost && n>=260 && a.auto.integers==0 {t.Fatal("missed span",n)}
        }
    }
}
func callOne(f func(*machine,int64)int64,n int64)(v int64,err error){
    defer runtimeError(&err)
    v=f(&machine{fuel:DefaultBudget},n)
    return
}
func TestValues(t *testing.T){
    for n:=int64(0);n<32;n++{
        b:=n
        if n==9{b=31-n}
        want:=[]int64{n,b,31-n,n-16,codewords[31-n],n}
        for j,fn:=range []func(*machine,int64)int64{zfn1,zfn2,zfn3,zfn4,zfn5,zfn6}{
            x:=n
            if j==3{x-=16}
            y,err:=callOne(fn,x)
            if err!=nil || y!=want[j]{t.Fatal(j,n,y,err,want[j])}
            for _,bad:=range []int64{math.MinInt64,-17,32,math.MaxInt64}{
                if _,err=callOne(fn,bad);err==nil{t.Fatal("accepted",bad)}
            }
        }
    }
}
func TestAllTags(t *testing.T){
    for x:=int64(0);x<1<<14;x++ {
        val:=int64(-1)
        var signed uint8
        for i,w:=range codewords{if w==x{val=int64(i);signed=uint8(48+signed5(val))}}
        if decodeWord(x)!=val || laneTable[x]!=signed || decodeWord(x-(1<<14))!=-1 ||
           decodeWord(x+(1<<14))!=-1 || decodeWord(x|1<<60)!=-1 {t.Fatal(x,val,signed)}
    }
}
`
