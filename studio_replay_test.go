//go:build !js && !zmath_runner

package main

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
)

func testRacer(t *testing.T) (*studioRacer, *studioSession, map[string]string) {
	t.Helper()
	files, err := racerProject()
	if err != nil {
		t.Fatal(err)
	}
	var w studioRacer
	game, err := w.prepare(files)
	if err != nil {
		t.Fatal(err)
	}
	return &w, game, files
}

func TestRacerReplayHistory(t *testing.T) {
	w, g, files := testRacer(t)
	run := func(s *studioSession, a studioInput) studioFrame {
		t.Helper()
		f, e := s.preview(context.Background(), a)
		if e != nil {
			t.Fatal(e)
		}
		return f
	}
	cold := func(a studioInput) studioFrame { return run(&studioSession{compiledRacer: g.compiledRacer}, a) }
	compare := func(a studioInput) {
		t.Helper()
		live := run(g, a)
		reference := cold(a)
		if !maps.Equal(live.Flight, reference.Flight) || live.PNG != reference.PNG {
			t.Fatal("replay differs from cold render", a.Tick, a.Seed, a.Top)
		}
	}
	a := studioInput{Seed: 3, Tick: 1, Controls: []uint16{4}}
	start := run(g, a)
	if start.Flight["mode"] != int64(1) {
		t.Fatal("start", start.Flight)
	}
	a.Tick = 8
	a.Controls = append(a.Controls, 1, 0, 0, 0, 0, 0, 0)
	left := run(g, a)
	if left.Flight["x"].(int64) >= 0 {
		t.Fatal("left", left.Flight)
	}
	a.Controls[1] = 2
	right := run(g, a)
	if right.Flight["x"].(int64) <= 0 || right.PNG == left.PNG {
		t.Fatal("right", right.Flight)
	}
	compare(a)
	a.Tick = 16
	a.Controls = append(a.Controls, 0, 32, 0, 0, 0, 0, 0, 0)
	compare(a)
	if !run(g, a).Flight["overhead"].(bool) {
		t.Fatal("camera failed")
	}
	a.Tick = 2
	a.Controls = a.Controls[:2]
	compare(a)
	a.Controls = nil
	compare(a)
	a.Tick = 210
	a.Top = true
	compare(a)
	a.Seed = 16
	compare(a)
	a.Tick = studioTicks
	finish := run(g, a)
	if finish.Flight["mode"] != int64(4) || finish.Flight["score"] != int64(5490) || finish.Flight["pickups"] != int64(24) {
		t.Fatal("finish", finish.Flight)
	}
	compare(a)
	// An edit to any source must invalidate the previous compiled snapshot.
	snapshot := maps.Clone(files)
	for _, name := range racerParts {
		original := files[name]
		files[name] = "fn ???\n" + original
		if _, err := w.prepare(files); err == nil {
			t.Fatal("stale build", name)
		}
		files[name] = original
	}
	files["game.zm"] = strings.Replace(files["game.zm"], "return 100 + 20", "return 130 + 20", 1)
	edited, e := w.prepare(files)
	if e != nil {
		t.Fatal(e)
	}
	if edited == g || run(edited, a).Flight["score"] != int64(5490+24*30) {
		t.Fatal("edited rules were not used")
	}
	original, e := w.prepare(snapshot)
	if e != nil || run(original, a).PNG != finish.PNG {
		t.Fatal("original snapshot not restored", e)
	}
}

func TestRacerBadInputsAndFuel(t *testing.T) {
	_, g, files := testRacer(t)
	for _, a := range []studioInput{
		{Seed: -1}, {Seed: 32}, {Tick: -1}, {Tick: 4101}, {Tick: 1, Controls: []uint16{}},
		{Tick: 1, Controls: []uint16{512}}, {Tick: 0, Controls: []uint16{4}},
	} {
		if _, err := g.preview(context.Background(), a); err == nil {
			t.Fatalf("accepted %#v", a)
		}
	}
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if _, err := g.preview(ctx, studioInput{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	a := studioInput{Tick: 300, Seed: 3}
	if _, err := g.preview(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	original := g.last.fuel
	if _, err := g.preview(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	if g.last.fuel != original {
		t.Fatal("display changed simulation budget")
	}
	g.last.fuel = 0
	a.Tick++
	if _, err := g.preview(context.Background(), a); err == nil || !strings.Contains(err.Error(), "budget") {
		t.Fatal("budget bypass", err)
	}
	files["engine.zm"] = strings.Replace(files["engine.zm"], "return 4", "return 512", 1)
	var cache studioRacer
	invalid, err := cache.prepare(files)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = invalid.preview(context.Background(), a); err == nil || !strings.Contains(err.Error(), "demo input") {
		t.Fatal(err)
	}
}

func TestRacerConcurrentRequests(t *testing.T) {
	w, g, files := testRacer(t)
	cases := []studioInput{{Seed: 17, Tick: 10, Top: true}, {Seed: 4, Tick: 4, Controls: []uint16{4, 2, 0, 0}}}
	refs := make([]string, len(cases))
	for i, a := range cases {
		f, e := g.preview(context.Background(), a)
		if e != nil {
			t.Fatal(e)
		}
		refs[i] = f.PNG
	}
	var wg sync.WaitGroup
	for j := range 4 {
		i := j % len(cases)
		wg.Add(1)
		go func() {
			defer wg.Done()
			game, e := w.prepare(files)
			if e != nil {
				t.Error(e)
				return
			}
			f, e := game.preview(context.Background(), cases[i])
			if e != nil || f.PNG != refs[i] {
				t.Errorf("crossed request %d: %v", i, e)
			}
		}()
	}
	wg.Wait()
}

func TestRacerIncrementalMatchesFreshControls(t *testing.T) {
	_, g, _ := testRacer(t)
	a := studioInput{Seed: 0, Tick: 1, Controls: []uint16{4}}
	// Two consecutive partial sequences must behave exactly like one full run.
	for _, input := range [][]uint16{{1, 1, 1, 1, 1, 1}, {16, 0, 0}, {4, 2, 0}, {8, 0}, {32, 1, 1, 0}} {
		a.Controls = append(slices.Clone(a.Controls), input...)
		a.Tick = len(a.Controls)
		frame, err := g.preview(context.Background(), a)
		if err != nil {
			t.Fatal(err)
		}
		full := studioSession{compiledRacer: g.compiledRacer}
		fresh, err := full.preview(context.Background(), a)
		if err != nil || frame.PNG != fresh.PNG || g.last.fuel != full.last.fuel {
			t.Fatal("incremental mismatch", a.Tick, err)
		}
	}
}
