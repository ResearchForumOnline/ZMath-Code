package main

import (
	"os"
	"testing"
)

func TestByteKernelRestrictions(t *testing.T) {
	for _, src := range []string{
		"fn main(n:i64)->i64 {return n;}",
		"fn main(v:vec,n:i64)->i64 {let b=v; b[0]=1; return n;}",
		"fn main(v:vec,n:i64)->i64 {let a=zeros(1);return n;}",
		"fn main(v:vec,n:i64)->i64 {print(n);return n;}",
		"fn main(v:vec,n:i64)->i64 {let h=zhist(v);return h[0];}",
	} {
		if _, err := cSource(mustProgram(t, src), true); err == nil {
			t.Fatal(src)
		}
	}
}

func TestByteKernelAnswers(t *testing.T) {
	s, err := os.ReadFile("bench/practical/task.zm")
	if err != nil {
		t.Fatal(err)
	}
	p := mustProgram(t, string(s))
	if _, err := cSource(p, true); err != nil {
		t.Fatal(err)
	}
	check := func(task int64, data []byte, want int64) {
		v := make([]int64, len(data))
		for i, b := range data {
			v[i] = int64(b)
		}
		_, got, e := executeWithVectors(p, p.find("main"), []int64{0, task}, [][]int64{v}, DefaultBudget)
		if e != nil || got != want {
			t.Fatalf("task %d got %d, want %d, err %v", task, got, want, e)
		}
	}
	check(1, []byte("href=\" href=\"href="), 2)
	check(2, []byte("tail\n2,33,...\n4,1,...\n4,3,"), 70)
	img := make([]byte, 3601)
	img[1800] = 255
	check(3, img, 1020)
	check(4, []byte("abcdeAbXXe!"), 19)
	power := make([]byte, 32)
	power[0] = 255
	power[1] = 255
	power[30] = 2
	check(5, power[:30], -1)
	check(5, power, 2)
	if os.Getenv("ZMATH_CHECK_FILES") == "" {
		return
	}
	for i, item := range []struct {
		path         string
		offset, want int64
	}{
		{"pages.bin", 77984, 1050}, {"clock.csv", 20353, 25914520}, {"blue.bin", 81600, 38252082},
		{"v1.bin", 2297355, 29709}, {"watts.bin", 2148520, 120222},
	} {
		b := make([]byte, 550000)
		read := func(name string, dst []byte) {
			f, e := os.Open("build/practical/" + name)
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			if _, e = f.ReadAt(dst, item.offset); e != nil {
				t.Fatal(e)
			}
		}
		if i == 3 {
			read(item.path, b[:275000])
			read("v2.bin", b[275000:])
		} else {
			read(item.path, b)
		}
		check(int64(i+1), b, item.want)
	}
}
