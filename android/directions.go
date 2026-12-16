// Package app: copied beside controller_android.go in the staged Fyne mobile driver.
package app

type padInput struct {
	directions padDirections
	l2         padTrigger
	chord      buttonChord
	unfocused  bool
}

func (p *padInput) focus(focused bool) {
	p.unfocused = !focused
	if !focused {
		// System releases may never arrive. Keep sampling D-pad and L2
		// holds so a later motion sample can't turn them into fresh presses.
		p.chord = buttonChord{}
	}
}

func (p *padInput) motion(trigger, x, y float32, modifier func(bool), direction func(padDirection, bool)) {
	if p.unfocused {
		modifier = func(bool) {}
		direction = func(padDirection, bool) {}
	}
	p.l2.axis(trigger, modifier)
	p.directions.axis(x, left, right, direction)
	p.directions.axis(y, up, down, direction)
}

// Android pads can expose L2 as a button, an analog trigger, or both.
// Emit one edge for their combined state. Hysteresis rejects axis jitter.
type padTrigger struct {
	key, analog bool
}

func (p *padTrigger) button(pressed bool, emit func(bool)) {
	old := p.key || p.analog
	p.key = pressed
	if held := p.key || p.analog; held != old {
		emit(held)
	}
}

func (p *padTrigger) axis(value float32, emit func(bool)) {
	old := p.key || p.analog
	if value >= 0.5 {
		p.analog = true
	} else if value <= 0.25 {
		p.analog = false
	}
	if held := p.key || p.analog; held != old {
		emit(held)
	}
}

type padDirection int

const (
	left padDirection = iota
	right
	up
	down
)
const (
	keySource = 1
	hatSource = 2
)

// Some controllers report the same D-pad via keys and joystick samples. A
// direction is held until both sources release it. Route tests through these
// same methods on the host without needing Android NDK input-event pointers.
type padDirections struct{ held [4]uint8 }

func (p *padDirections) edge(d padDirection, source uint8, pressed bool, emit func(padDirection, bool)) {
	old := p.held[d]
	if pressed {
		p.held[d] |= source
	} else {
		p.held[d] &^= source
	}
	if (old == 0) != (p.held[d] == 0) {
		emit(d, p.held[d] != 0)
	}
}
func (p *padDirections) axis(value float32, negative, positive padDirection, emit func(padDirection, bool)) {
	// Release first on direct reversals, even without an intervening neutral sample.
	if value >= -0.5 {
		p.edge(negative, hatSource, false, emit)
	}
	if value <= 0.5 {
		p.edge(positive, hatSource, false, emit)
	}
	if value < -0.5 {
		p.edge(negative, hatSource, true, emit)
	} else if value > 0.5 {
		p.edge(positive, hatSource, true, emit)
	}
}
