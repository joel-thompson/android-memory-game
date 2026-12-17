package main

import (
	"math/rand/v2"
	"time"
)

// Positions are row-major cell indices. A piece's index is its identity,
// both when moving and when scoring (two swapped answers are both wrong).
type level struct{ side, pieces, moves int }

var levels = [...]level{
	{3, 2, 4}, {3, 2, 5}, {3, 2, 6}, {3, 3, 6}, {4, 3, 6},
}

const (
	studyTime = 3 * time.Second
	cueTime   = 1250 * time.Millisecond
	gapTime   = 250 * time.Millisecond
)

type positions [3]int
type move struct {
	piece     int
	direction string
}

type round struct {
	level
	start positions
	path  [6]move
}

var example = round{
	level: levels[0],
	start: positions{1, 6},
	path:  [6]move{{0, "Down"}, {1, "Right"}, {0, "Right"}, {1, "Up"}},
}

func step(cell, side int, direction string) int {
	switch direction {
	case "Left":
		if cell%side > 0 {
			return cell - 1
		}
	case "Right":
		if cell%side < side-1 {
			return cell + 1
		}
	case "Up":
		if cell >= side {
			return cell - side
		}
	case "Down":
		if cell < side*(side-1) {
			return cell + side
		}
	}
	return cell
}

func (r round) after(n int) positions {
	p := r.start
	for _, m := range r.path[:n] {
		p[m.piece] = step(p[m.piece], r.side, m.direction)
	}
	return p
}

func deal(l level, pick func(int) int) round {
	for {
		r := round{level: l}
		var occupied [16]bool
		for i := range l.pieces {
			// Pick from the remaining cells, not a retry loop on occupied cells.
			n := pick(l.side*l.side - i)
			for cell, taken := range occupied {
				if taken {
					continue
				}
				if n == 0 {
					r.start[i], occupied[cell] = cell, true
					break
				}
				n--
			}
		}
		var moved [3]bool
		remaining := l.pieces
		p := r.start
		for turn := range l.moves {
			var legal []move
			for i, cell := range p[:l.pieces] {
				// Leave at least one turn per untouched piece.
				if remaining == l.moves-turn && moved[i] {
					continue
				}
				for _, dir := range []string{"Up", "Down", "Left", "Right"} {
					if !occupied[step(cell, l.side, dir)] {
						legal = append(legal, move{i, dir})
					}
				}
			}
			if len(legal) == 0 {
				break // An untouched corner piece is boxed in; redeal.
			}
			m := legal[pick(len(legal))]
			r.path[turn] = m
			i := m.piece
			occupied[p[i]] = false
			p[i] = step(p[i], l.side, m.direction)
			occupied[p[i]] = true
			if !moved[i] {
				moved[i], remaining = true, remaining-1
			}
		}
		if r.path[l.moves-1].direction != "" {
			return r
		}
	}
}

type figures struct {
	recallBoard
	cueClock
	round
	cursor, entered int
	guesses         positions
}

func newFigures(difficulty int, practice bool, now time.Time) *figures {
	// Treat the worked example as the previous layout for the first deal.
	f := &figures{recallBoard: recallBoard{practice: practice}, round: round{level: levels[difficulty], start: example.start}}
	f.fresh(now)
	return f
}

func (f *figures) fresh(now time.Time) {
	r := deal(f.level, rand.IntN)
	for r.start == f.start {
		r = deal(f.level, rand.IntN)
	}
	*f = figures{recallBoard: f.nextBoard(), round: r}
	if !f.practice {
		f.cueClock = startCues(now, f.moves, studyTime, cueTime, gapTime)
	}
}

func (f *figures) restart(now time.Time) {
	if f.phase == walkthrough {
		f.turn = 0
	} else if f.canRestart() {
		f.fresh(now)
	}
}

func (f *figures) advance(now time.Time) bool {
	switch f.tick(now) {
	case noTick:
		return false
	case hideCue:
		f.phase = gap
	case showCue, cuesOver:
		f.nextCue()
	}
	return true
}

func (f *figures) nextCue() {
	if f.turn == f.moves {
		f.phase, f.due = recall, time.Time{}
		f.cursor = f.neutral()
	} else {
		f.phase, f.turn = cue, f.turn+1
	}
}

func (f *figures) neutral() int {
	mid := (f.side - 1) / 2
	return mid*f.side + mid
}

// Submission and review use the same comparison, even for repeated guesses.
func (f *figures) score() (hits int, matched [3]bool) {
	final := f.after(f.moves)
	for i, guess := range f.guesses[:f.pieces] {
		if guess == final[i] {
			matched[i] = true
			hits++
		}
	}
	return hits, matched
}

func (f *figures) handle(a action, now time.Time) outcome {
	switch f.phase {
	case walkthrough, replay:
		return f.stepVisible(a, f.moves)
	case memorize, cue, gap:
		if !f.practice || a.key != "A" {
			return ignored
		}
		f.nextCue()
	case recall, confirm:
		return f.answer(a)
	case reveal:
		return f.reviewAction(a, now, f.fresh)
	}
	return changed
}

func (f *figures) answer(a action) outcome {
	if a.key == "B" && f.entered > 0 {
		f.entered--
		f.phase, f.cursor = recall, f.neutral()
		return changed
	}
	if f.phase == confirm {
		if a.key != "A" {
			return ignored
		}
		hits, _ := f.score()
		f.submit(hits, f.pieces)
		return changed
	}
	switch a.key {
	case "Cell":
		if a.index < 0 || a.index >= f.side*f.side {
			return ignored
		}
		f.cursor = a.index
	case "A":
	default:
		next := step(f.cursor, f.side, a.key)
		if next == f.cursor {
			return ignored
		}
		f.cursor = next
		return changed
	}
	// Repeated cells are legal guesses. Rejecting one would leak an answer.
	f.guesses[f.entered] = f.cursor
	f.entered++
	f.cursor = f.neutral()
	if f.entered == f.pieces {
		f.phase = confirm
	}
	return placed
}
