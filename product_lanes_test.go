// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"strings"
	"testing"
)

func TestV14LaneReaders(t *testing.T) {
	// Exercise the same table concurrently, with independent budgets.
	const workers = 32
	start := make(chan struct{})
	results := make(chan *[1 << 14]uint8, workers)
	for j := 0; j < workers; j++ {
		go func(j int) {
			<-start
			m := machine{fuel: 32}
			table := productLanes()
			xs, ys := codewords, codewords
			want := int64(0)
			for k := range xs {
				ys[k] = codewords[(k+j)&31]
				want += signed5(int64(k)) * signed5(int64((k+j)&31))
			}
			if m.vectorDot(nil, nil, true) != 0 || m.vectorDot(xs[:], ys[:], true) != want || m.fuel != 0 || m.auto.words != 32 || m.auto.cycles != 9 {
				results <- nil
				return
			}
			results <- table
		}(j)
	}
	close(start)
	for i := 0; i < workers; i++ {
		if got := <-results; got == nil || got != productLanes() {
			t.Error("unexpected product, budget, cycles or table address")
		}
	}
}

func TestStaticOpcodeOrder(t *testing.T) {
	const previous = "const move itof ftoi neg inv not bool text print step load store jmp jnz jz call builtin ret within advance // % pymod & | ^ << >> + - * / < > == != <= >= zmirror z+ z- z* z& z| z^ z== z!="
	if strings.Join(operations[:], " ") != previous {
		t.Fatal("opcode order changed")
	}
}
