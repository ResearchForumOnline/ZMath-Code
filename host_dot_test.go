//go:build !js && !zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"strings"
	"testing"
)

const dotFixture = `fn input_at(j: i64) -> f64:
    return 1.0
fn w(j: i64) -> f64:
    return 0.0
fn project(width: i64, base: i64, other: i64) -> f64:
    let s = 0.0
    let t = 1.0
    for j in range(width):
        let u = input_at(j)
        s += u * w(base+j)
        t += u * w(other+j)
    return s + t
`

func TestNativeCheckedDot(t *testing.T) {
	port := []string{"input_at:f32", "w:f32"}
	for _, tc := range []struct {
		name, source string
		ports        []string
		want         bool
	}{
		{"two lanes", dotFixture, port, true},
		{"offset on both", strings.Replace(dotFixture, "input_at(j)\n", "input_at(other+j)\n", 1), port, true},
		{"direct", strings.NewReplacer("        let u = input_at(j)\n", "", "u * w(base+j)", "input_at(j) * w(base+j)", "        t += u * w(other+j)\n", "").Replace(dotFixture), port, true},
		{"one lane", strings.Replace(dotFixture, "        t += u * w(other+j)\n", "", 1), port, true},
		{"callback X", dotFixture, []string{"input_at", "w:f32"}, false},
		{"callback W", dotFixture, []string{"input_at:f32", "w"}, false},
		{"different storage", dotFixture, []string{"input_at:f64", "w:f32"}, false},
		{"half", dotFixture, []string{"input_at:f32", "w:f16"}, false},
		{"different operators", strings.Replace(dotFixture, "t +=", "t -=", 1), port, false},
		{"index offset", strings.Replace(dotFixture, "input_at(j)\n", "input_at(j+1)\n", 1), port, false},
		{"dependent", strings.Replace(dotFixture, "t +=", "s +=", 1), port, false},
		{"extra work", strings.Replace(dotFixture, "        t +=", "        assert(j < 10)\n        t +=", 1), port, false},
		{"not bound", dotFixture, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, err := headerSource(mustProgram(t, tc.source), "Meter.h", tc.ports)
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Contains(string(h), "Checked f32 dot prefix")
			if got != tc.want {
				t.Fatalf("got fast path %v, want %v", got, tc.want)
			}
			if got {
				for _, part := range []string{"depth<63", "s->fuel/", "SIZE_MAX/sizeof(float)", "len-(size_t)", "(int64_t)n*", "isfinite(a0)", "ZMH_BUDGET"} {
					if !strings.Contains(string(h), part) {
						t.Errorf("missing %q", part)
					}
				}
			}
		})
	}
}

func TestNativeDotRegisterGuards(t *testing.T) {
	p := mustProgram(t, dotFixture)
	f := p.Funcs[p.find("project")]
	w := headerWriter{buffers: map[int]bufferPort{0: {storage: "f32"}, 1: {storage: "f32"}}}
	at := -1
	for pc := range f.Code {
		if d, ok := w.dotLoop(f, pc); ok {
			if at >= 0 || d.cost != 20 || len(d.lanes) != 2 {
				t.Fatalf("unexpected plan %#v", d)
			}
			at = pc
		}
	}
	if at < 0 {
		t.Fatal("fixture not matched")
	}
	// A use of the loop operand after the exit must preserve the scalar tail.
	escaped := f
	escaped.Code = append([]instruction(nil), f.Code...)
	escaped.Code[len(escaped.Code)-1].A = f.Code[at+3].D
	plan, ok := w.dotLoop(escaped, at)
	if !ok || !plan.keepLast {
		t.Fatal("lost a live loop register")
	}
	for name, damage := range map[string]func([]instruction){
		"changed end":      func(i []instruction) { i[0].B = i[5].D },
		"sum as temp":      func(i []instruction) { i[5].D = i[8].A; i[6].Args = []int{i[5].D} },
		"step overwritten": func(i []instruction) { i[15].B = i[2].D },
		"changed base":     func(i []instruction) { i[5].A = i[2].D },
		"changed exit":     func(i []instruction) { i[1].D-- },
		"changed jump":     func(i []instruction) { i[16].D++ },
	} {
		altered := f
		altered.Code = append([]instruction(nil), f.Code...)
		damage(altered.Code[at:])
		if _, ok := w.dotLoop(altered, at); ok {
			t.Errorf("accepted %s", name)
		}
	}
}

func TestNativePairedEnergy(t *testing.T) {
	src := strings.Split(dotFixture, "fn project")[0] + "fn energy(width: i64, b0: i64, b1: i64, initial: f64) -> f64:\n    let s = initial\n    let t = 1.0\n    for j in range(width):\n        let u = input_at(b0+j)\n        let v = w(b1+j)\n        let a = u + v\n        let c = u - v\n        s += a * a\n        t += c * c\n    return 0.25 * (s-t)\n"
	for _, tc := range []struct {
		s    string
		want bool
	}{
		{src, true},
		{strings.Replace(src, "u - v", "u + v", 1), false},
		{strings.Replace(src, "a * a", "a * c", 1), false},
		{strings.Replace(src, "t += c", "s += c", 1), false},
	} {
		p := mustProgram(t, tc.s)
		h, err := headerSource(p, "Readout.h", []string{"input_at:f32", "w:f32"})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(h), "Checked f32 paired energy prefix") != tc.want {
			t.Fatal(tc.s)
		}
		if tc.want && !strings.Contains(string(h), "s->fuel/23") {
			t.Fatal("wrong paired energy fuel")
		}
	}
}
