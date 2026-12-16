package app

import (
	"reflect"
	"testing"
)

func TestL2Edges(t *testing.T) {
	var p padTrigger
	var got []bool
	emit := func(held bool) { got = append(got, held) }
	p.axis(0.1, emit)
	p.button(true, emit)
	p.axis(1, emit)
	p.button(true, emit)
	p.button(false, emit)
	p.axis(0.4, emit)
	p.axis(0, emit)
	p.axis(0.6, emit)
	p.axis(0, emit)
	p.button(true, emit)
	p.button(false, emit)
	if want := []bool{true, false, true, false, true, false}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestHeldHatAcrossFocusAndTriggerSample(t *testing.T) {
	var p padInput
	modified := false
	presses, jumps := 0, 0
	sample := func(trigger, y float32) {
		p.motion(trigger, 0, y, func(on bool) { modified = on }, func(d padDirection, on bool) {
			if d == down && on {
				presses++
				if modified {
					jumps++
				}
			}
		})
	}
	sample(0, 1) // hat Down moves once before focus loss
	p.focus(false)
	p.focus(true)
	sample(1, 1) // squeezing L2 resends the unchanged hat
	if !modified || presses != 1 || jumps != 0 {
		t.Fatalf("held hat replayed: presses=%d jumps=%d", presses, jumps)
	}
	sample(1, 0)
	sample(1, 1)
	if presses != 2 || jumps != 1 {
		t.Fatal("fresh Down failed to jump")
	}

	p.focus(false)
	modified = false // F5 disarms the app, not the physical L2 and hat.
	p.focus(true)
	sample(1, 1)
	if modified {
		t.Fatal("held L2 re-armed after focus loss")
	}

	p.focus(false)
	sample(0, 0)
	sample(1, 1) // new press, but while unfocused: latch without acting
	p.focus(true)
	sample(1, 1)
	if modified || presses != 2 || jumps != 1 {
		t.Fatal("background press leaked")
	}
}

func TestPadEdges(t *testing.T) {
	var p padDirections
	type edge struct {
		d    padDirection
		down bool
	}
	var got []edge
	emit := func(d padDirection, on bool) { got = append(got, edge{d, on}) }
	p.axis(-1, left, right, emit)
	p.axis(-1, left, right, emit)
	p.edge(left, keySource, true, emit)
	p.edge(left, keySource, true, emit)
	p.axis(0, left, right, emit)
	p.edge(left, keySource, false, emit)
	p.edge(left, keySource, false, emit)
	p.axis(1, up, down, emit)
	p.axis(-1, up, down, emit)
	p.axis(0, up, down, emit)
	want := []edge{{left, true}, {left, false}, {down, true}, {down, false}, {up, true}, {up, false}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
