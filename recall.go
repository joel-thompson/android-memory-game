package main

import "time"

// Optional bookkeeping for games with a worked example, a block of boards
// and a review after each submission. The shell only knows about session.
const boardsPerBlock = 10

type phase int

const (
	walkthrough phase = iota
	memorize
	cue
	gap
	recall
	confirm
	reveal
	replay
)

type recallBoard struct {
	practice                 bool
	boards, correct, perfect int

	phase       phase
	turn        int
	choice      int
	showGuesses bool
}

func (r recallBoard) nextBoard() recallBoard {
	return recallBoard{practice: r.practice, boards: r.boards, correct: r.correct, perfect: r.perfect, phase: memorize}
}

func (r *recallBoard) canRestart() bool {
	return r.phase != reveal && r.phase != replay
}

func (r *recallBoard) submit(hits, total int) {
	r.phase, r.choice, r.showGuesses = reveal, 0, false
	if r.practice {
		return
	}
	r.boards++
	r.correct += hits
	if hits == total {
		r.perfect++
	}
}

// The same visible steps teach the example and replay the submitted board.
func (r *recallBoard) stepVisible(a action, count int) outcome {
	switch {
	case a.key == "A" && r.turn < count:
		r.turn++
	case a.key != "A" && a.key != "B" && a.key != "Cancel":
		return ignored
	case r.phase == walkthrough:
		return finished
	default:
		r.phase = reveal
	}
	return changed
}

func (r *recallBoard) reviewAction(a action, now time.Time, fresh func(time.Time)) outcome {
	switch a.key {
	case "Left", "Right":
		r.showGuesses = !r.showGuesses
	case "Up", "Down":
		return choose(&r.choice, a.key, 2)
	case "Choice", "A":
		if a.key == "Choice" {
			if a.index < 0 || a.index > 1 {
				return ignored
			}
			r.choice = a.index
		}
		switch {
		case r.choice == 1:
			r.phase, r.turn, r.choice, r.showGuesses = replay, 0, 0, false
		case r.boards == boardsPerBlock:
			return finished
		default:
			fresh(now)
		}
	default:
		return ignored
	}
	return changed
}
