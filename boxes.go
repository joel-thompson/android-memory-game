package main

import (
	"math/rand/v2"
	"slices"
	"time"
)

const (
	boxStudyTime = 3 * time.Second
	boxCueTime   = 1250 * time.Millisecond
	boxGapTime   = 250 * time.Millisecond
)

type boxLevel struct{ count, updates int }

var boxLevels = [...]boxLevel{{2, 4}, {2, 5}, {2, 6}, {3, 6}}

type digits [3]int

type update struct{ box, delta int }

type boxRound struct {
	boxLevel
	start digits
	path  [6]update
}

var boxExample = boxRound{
	boxLevel: boxLevels[0],
	start:    digits{3, 7},
	path:     [6]update{{0, 1}, {1, -1}, {1, -1}, {0, 1}},
}

// Always calculate from the original board, including for replay and scoring.
func (r boxRound) after(n int) digits {
	values := r.start
	for _, u := range r.path[:n] {
		values[u.box] += u.delta
	}
	return values
}

func dealBoxes(l boxLevel, pick func(int) int) boxRound {
	r := boxRound{boxLevel: l}
	for i := range l.count {
		r.start[i] = pick(10)
	}
	var touched [3]bool
	remaining := l.count
	for turn := range l.updates {
		values := r.after(turn)
		var legal []update
		for i, value := range values[:l.count] {
			// Reserve one change per untouched box. Even at 0 or 9 there
			// is always a legal change; never wrap a running total.
			if remaining == l.updates-turn && touched[i] {
				continue
			}
			if value > 0 {
				legal = append(legal, update{i, -1})
			}
			if value < 9 {
				legal = append(legal, update{i, 1})
			}
		}
		u := legal[pick(len(legal))]
		r.path[turn] = u
		if !touched[u.box] {
			touched[u.box] = true
			remaining--
		}
	}
	return r
}

const blank = -1

type boxes struct {
	recallBoard
	cueClock
	boxRound
	cursor  int
	guesses digits
}

func newBoxes(difficulty int, practice bool, now time.Time) *boxes {
	b := &boxes{boxRound: boxRound{boxLevel: boxLevels[difficulty], start: boxExample.start}}
	b.practice = practice
	b.fresh(now)
	return b
}

func (b *boxes) fresh(now time.Time) {
	r := dealBoxes(b.boxLevel, rand.IntN)
	for r.start == b.start {
		r = dealBoxes(b.boxLevel, rand.IntN)
	}
	*b = boxes{recallBoard: b.nextBoard(), boxRound: r}
	b.guesses = digits{blank, blank, blank}
	if !b.practice {
		b.cueClock = startCues(now, b.updates, boxStudyTime, boxCueTime, boxGapTime)
	}
}

func (b *boxes) restart(now time.Time) {
	if b.phase == walkthrough {
		b.turn = 0
	} else if b.canRestart() {
		b.fresh(now)
	}
}

func (b *boxes) advance(now time.Time) bool {
	switch b.tick(now) {
	case noTick:
		return false
	case showCue:
		b.phase, b.turn = cue, b.turn+1
	case hideCue:
		b.phase = gap
	case cuesOver:
		b.phase = recall
	}
	return true
}

func (b *boxes) score() (hits int, matched [3]bool) {
	final := b.after(b.updates)
	for i, guess := range b.guesses[:b.count] {
		if guess == final[i] {
			hits++
			matched[i] = true
		}
	}
	return hits, matched
}

func (b *boxes) handle(a action, now time.Time) outcome {
	switch b.phase {
	case walkthrough, replay:
		return b.stepVisible(a, b.updates)
	case memorize, cue, gap:
		if !b.practice || a.key != "A" {
			return ignored
		}
		if b.turn == b.updates {
			b.phase = recall
		} else {
			b.phase, b.turn = cue, b.turn+1
		}
	case recall:
		return b.answer(a)
	case reveal:
		return b.reviewAction(a, now, b.fresh)
	}
	return changed
}

// The displayed digits are the choices. Moving between boxes never locks them.
func (b *boxes) ready() bool {
	return !slices.Contains(b.guesses[:b.count], blank)
}

// Skip filled boxes. Once complete, keep edits on the chosen box;
// only an explicit confirm may grade the board.
func (b *boxes) enterDigit(digit int) outcome {
	if digit < 0 || digit > 9 {
		return ignored
	}
	b.guesses[b.cursor] = digit
	for offset := 1; offset < b.count; offset++ {
		next := (b.cursor + offset) % b.count
		if b.guesses[next] == blank {
			b.cursor = next
			break
		}
	}
	return changed
}

func (b *boxes) answer(a action) outcome {
	switch a.key {
	case "A":
		if b.ready() {
			hits, _ := b.score()
			b.submit(hits, b.count)
			return placed
		}
		fallthrough
	case "Right":
		b.cursor = (b.cursor + 1) % b.count
	case "Left", "B":
		b.cursor = (b.cursor + b.count - 1) % b.count
	case "Digit":
		return b.enterDigit(a.index)
	case "Box":
		if a.index < 0 || a.index >= b.count || a.index == b.cursor {
			return ignored
		}
		b.cursor = a.index
	case "Up":
		// The picker cycles (Up starts at 0, Down at 9), not the math.
		b.guesses[b.cursor] = (b.guesses[b.cursor] + 1) % 10
	case "Down":
		b.guesses[b.cursor] = (max(b.guesses[b.cursor], 0) + 9) % 10
	default:
		return ignored
	}
	return changed
}
