//go:build !js && !zmath_runner

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"slices"
	"sync"
)

const studioTicks = 4100 // same bound as the native --frame command

// A single local Studio process holds only its latest validated racer.
// No global cache, disk writes, user-supplied state or target executables.
type studioRacer struct {
	mu      sync.Mutex
	source  []string
	current *studioSession
}

type studioSession struct {
	*compiledRacer
	mu        sync.Mutex
	last      *replayPoint
	registers [256][]int64
	pixels    *image.RGBA
	encoder   *png.EncoderBuffer
}

func (r *studioRacer) prepare(files map[string]string) (*studioSession, error) {
	source := make([]string, len(racerParts))
	for i, name := range racerParts {
		text, ok := files[name]
		if !ok {
			return nil, errors.New("missing " + name)
		}
		source[i] = text
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current != nil && slices.Equal(source, r.source) {
		return r.current, nil
	}
	compiled, _, err := racerSource(files)
	if err != nil {
		return nil, err
	}
	r.source = source
	r.current = &studioSession{compiledRacer: compiled}
	return r.current, nil
}

// The saved point is taken before drawing, so changing the timing of screen
// refreshes cannot reset the VM budget or affect the game state.
type replayPoint struct {
	tick, seed int
	top        bool
	controls   []uint16 // nil means demo_input
	state      [64]int64
	fuel       int64
}

func (r *replayPoint) prefix(a studioInput) bool {
	if r == nil || r.tick > a.Tick || r.seed != a.Seed || r.top != a.Top {
		return false
	}
	if a.Controls == nil {
		return r.controls == nil
	}
	return r.controls != nil && slices.Equal(r.controls, a.Controls[:r.tick])
}

type studioFrame struct {
	PNG    string
	Flight obj
}

// The session mutex protects the reusable PNG encoder and all working buffers.
func (s *studioSession) Get() *png.EncoderBuffer  { return s.encoder }
func (s *studioSession) Put(b *png.EncoderBuffer) { s.encoder = b }

// One frame uses the exact edited ZMath program. The browser supplies a course,
// camera and optional input history. Every continuation is checked against that
// history. Rewinding or changing one control replays from the start.
func (s *studioSession) preview(ctx context.Context, a studioInput) (frame studioFrame, err error) {
	if a.Tick < 0 || a.Tick > studioTicks || a.Seed < 0 || a.Seed > 31 {
		return frame, errors.New("use ticks 0–4100 and a course seed 0–31")
	}
	if a.Controls != nil && len(a.Controls) != a.Tick {
		return frame, errors.New("supply one control value per replay tick")
	}
	for _, key := range a.Controls {
		if key > 511 {
			return frame, errors.New("control values must be in 0–511")
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err = ctx.Err(); err != nil {
		return frame, err
	}
	defer runtimeError(&err)
	p := s.p
	m := &machine{fuel: 25000000, registers: &s.registers}
	state := m.alloc(64)
	values := m.vector(state)
	values[7] = int64(a.Seed)
	if a.Top {
		values[17] = 1
	}
	first := 0
	if s.last.prefix(a) {
		first = s.last.tick
		m.fuel = s.last.fuel
		copy(values, s.last.state[:])
	}
	var next [64]int64
	if s.pixels == nil {
		s.pixels = image.NewRGBA(image.Rect(0, 0, 640, 360))
	}
	pixels := s.pixels.Pix
	for i := 0; i < len(pixels); i += 4 {
		pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = 0, 0, 0, 255
	}
	put, span := p.find("put"), p.find("span")
	writing, drawing := false, false
	m.port = func(id int, v [4]int64) bool {
		switch id {
		case put:
			if !writing || v[0] < 0 || v[0] >= 64 {
				m.stop("invalid state write")
			}
			next[v[0]] = v[1]
			return true
		case span:
			y, l, r, c := v[0], v[1], v[2], v[3]
			if !drawing || y < 0 || y >= 360 || r < l || c < 0 || c > 0xffffff {
				m.stop("invalid frame span")
			}
			l = max(l, 0)
			r = min(r, 640)
			if l < r {
				m.charge(r - l)
			}
			for x := l; x < r; x++ {
				offset := (y*640 + x) * 4
				pixels[offset], pixels[offset+1], pixels[offset+2] = byte(c>>16), byte(c>>8), byte(c)
			}
			return true
		}
		return false
	}
	// The native driver gives each public entry fresh scratch vectors.
	call := func(index int, args ...int64) int64 {
		m.ram = m.ram[:1]
		m.used = len(values)
		return interpret(m, p, index, args)
	}
	demo, advance := p.find("demo_input"), p.find("advance_game")
	for i := first; i < a.Tick; i++ {
		if i%32 == 0 && ctx.Err() != nil {
			return frame, ctx.Err()
		}
		var keys int64
		if a.Controls == nil {
			keys = call(demo, state)
			if keys < 0 || keys > 511 {
				m.stop("invalid demo input")
			}
		} else {
			keys = int64(a.Controls[i])
		}
		copy(next[:], values)
		writing = true
		if call(advance, state, keys) != 1 {
			m.stop("advance_game failed")
		}
		writing = false
		copy(values, next[:])
	}
	point := &replayPoint{tick: a.Tick, seed: a.Seed, top: a.Top, controls: slices.Clone(a.Controls), fuel: m.fuel}
	copy(point.state[:], values)
	drawing = true
	for _, name := range []string{"world", "hud"} {
		if call(p.find(name), 0, 360, state) != 1 {
			m.stop(name + " failed")
		}
	}
	if err = ctx.Err(); err != nil {
		return frame, err
	}
	var data bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed, BufferPool: s}
	if err = encoder.Encode(&data, s.pixels); err != nil {
		return frame, err
	}
	s.last = point
	frame.PNG = "data:image/png;base64," + base64.StdEncoding.EncodeToString(data.Bytes())
	frame.Flight = obj{"tick": a.Tick, "mode": values[0], "distance": values[2], "x": values[3],
		"score": values[5], "shields": values[6], "course": values[7], "pickups": values[12], "overhead": values[17] == 1}
	return frame, nil
}
