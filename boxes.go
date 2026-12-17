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

// Each box keeps its own draft. Undo follows confirmation order, which
// needn't be left to right, and leaves the previous digit ready to edit.
type boxEntry struct {
	guesses digits
	cursor  int
	order   [3]int
	entered int
}

func (e boxEntry) locked(i int) bool {
	return slices.Contains(e.order[:e.entered], i)
}

func (e *boxEntry) edit(a action, count int) outcome {
	switch a.key {
	case "B":
		if e.entered == 0 {
			return ignored
		}
		e.entered--
		e.cursor = e.order[e.entered]
	case "Box":
		if a.index < 0 || a.index >= count || a.index == e.cursor || e.locked(a.index) {
			return ignored
		}
		e.cursor = a.index
	case "Left", "Right":
		step := 1
		if a.key == "Left" {
			step = -1
		}
		for i := e.cursor + step; i >= 0 && i < count; i += step {
			if !e.locked(i) {
				e.cursor = i
				return changed
			}
		}
		return ignored
	case "Up", "Down":
		// The picker cycles (Up starts at 0, Down at 9), not the math.
		d := e.guesses[e.cursor]
		if a.key == "Up" {
			e.guesses[e.cursor] = (d + 1) % 10
		} else {
			e.guesses[e.cursor] = (max(d, 0) + 9) % 10
		}
	case "A":
		if e.guesses[e.cursor] == blank {
			return ignored
		}
		e.order[e.entered] = e.cursor
		e.entered++
		if e.entered < count {
			for e.locked(e.cursor) {
				e.cursor = (e.cursor + 1) % count
			}
		}
		return placed
	default:
		return ignored
	}
	return changed
}

type boxes struct {
	recallBoard
	cueClock
	boxRound
	boxEntry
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
	case confirm:
		switch a.key {
		case "A":
			hits, _ := b.score()
			b.submit(hits, b.count)
		case "B":
			b.phase = recall
			return b.edit(a, b.count)
		default:
			return ignored
		}
	case recall:
		result := b.edit(a, b.count)
		if b.entered == b.count {
			b.phase = confirm
		}
		return result
	case reveal:
		return b.reviewAction(a, now, b.fresh)
	}
	return changed
}
