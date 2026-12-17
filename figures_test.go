package main

import (
	"math/rand/v2"
	"testing"
	"time"
)

var startTime = time.Unix(123, 0)

func TestLegalBoards(t *testing.T) {
	rng := rand.New(rand.NewPCG(10, 20))
	for _, l := range levels {
		for range 500 {
			r := deal(l, rng.IntN)
			prev := r.start
			var moved [3]bool
			for n := 0; n <= l.moves; n++ {
				p := r.after(n)
				var seen [16]bool
				changes := 0
				for i, c := range p[:l.pieces] {
					if c < 0 || c >= l.side*l.side || seen[c] {
						t.Fatalf("bad cell at move %d: %+v", n, r)
					}
					seen[c] = true
					if c != prev[i] {
						dx, dy := c%l.side-prev[i]%l.side, c/l.side-prev[i]/l.side
						if dx*dx+dy*dy != 1 {
							t.Fatal("wrap or jump", r)
						}
						changes++
						moved[i] = true
					}
				}
				if n > 0 && changes != 1 {
					t.Fatal("expected one move", r)
				}
				prev = p
			}
			for _, ok := range moved[:l.pieces] {
				if !ok {
					t.Fatal("unmoved piece", r)
				}
			}
		}
	}
}

func (f *figures) key(key string) outcome { return f.handle(action{key: key}, startTime) }

func TestLateCountdown(t *testing.T) {
	f := newFigures(0, false, startTime)
	end := startTime.Add(studyTime)
	if !f.advance(end.Add(-time.Millisecond)) || f.secondsLeft != 1 || f.deadline() != end || f.phase != memorize {
		t.Fatal("late tick extended study", f)
	}
	if f.advance(end.Add(-1)) || !f.advance(end) || f.phase != cue || f.turn != 1 || f.deadline() != end.Add(cueTime) {
		t.Fatal("first cue", f)
	}
	f.restart(startTime)
	late := end.Add(2 * time.Second)
	if !f.advance(late) || f.secondsLeft != 0 || f.phase != cue || f.turn != 1 || f.deadline() != late.Add(cueTime) {
		t.Fatal("skipped or shortened cue", f)
	}
}

func TestStudyCountdown(t *testing.T) {
	f := newFigures(0, false, startTime)
	now := startTime
	for left := 3; left > 0; left-- {
		now = now.Add(time.Second)
		if f.secondsLeft != left || f.phase != memorize || f.turn != 0 || f.key("A") != ignored {
			t.Fatalf("expected %d seconds of study, got %+v", left, f)
		}
		if f.deadline() != now || f.advance(now.Add(-1)) || !f.advance(now) {
			t.Fatal("countdown boundary", f)
		}
	}
	if f.phase != cue || f.turn != 1 || f.secondsLeft != 0 {
		t.Fatal("first cue", f)
	}
}

func TestScoredTimingAndPlacement(t *testing.T) {
	f := newFigures(0, false, startTime)
	f.round = example
	now := startTime.Add(3 * time.Second)
	f.advance(now.Add(-time.Second))
	for i := 1; i <= 4; i++ {
		if f.deadline() != now || f.advance(now.Add(-1)) || !f.advance(now) || f.phase != cue || f.turn != i {
			t.Fatal("cue boundary", f)
		}
		for _, key := range []string{"Right", "A", "B", "Cell"} {
			if f.key(key) != ignored {
				t.Fatal("input leaked into cue")
			}
		}
		now = now.Add(1250 * time.Millisecond)
		if f.advance(now.Add(-1)) || !f.advance(now) || f.phase != gap {
			t.Fatal("gap boundary", f)
		}
		now = now.Add(250 * time.Millisecond)
	}
	if !f.advance(now) || f.phase != recall || f.cursor != 4 || !f.deadline().IsZero() || f.key("B") != ignored {
		t.Fatal("recall", f)
	}
	if f.key("Right") != changed || f.key("A") != placed || f.cursor != 4 {
		t.Fatal("first placement", f)
	}
	if f.handle(action{"Cell", 5}, now) != placed || f.phase != confirm || f.boards != 0 || f.key("Cell") != ignored {
		t.Fatal("duplicate guess, not submission", f)
	}
	if f.key("B") != changed || f.entered != 1 || f.cursor != 4 {
		t.Fatal("undo", f)
	}
	f.key("A")
	f.key("A")
	if f.phase != reveal || f.correct != 2 || f.perfect != 1 || f.boards != 1 {
		t.Fatal("worked solution is 5,4", f)
	}
	f.key("Down")
	f.key("A")
	if f.phase != replay {
		t.Fatal("expected replay")
	}
	for range 5 {
		f.key("A")
	}
	if f.phase != reveal || f.boards != 1 || f.correct != 2 {
		t.Fatal("rescored replay")
	}
	f.key("A")
	if f.phase != memorize || f.boards != 1 {
		t.Fatal("next board", f)
	}
	f.restart(now)
	if f.boards != 1 || f.due != now.Add(studyTime) {
		t.Fatal("restart", f)
	}
}

func TestVisibleExample(t *testing.T) {
	f := &figures{round: example, recallBoard: recallBoard{phase: walkthrough}}
	for _, key := range []string{"X", "Select", "Right", "Cell"} {
		if f.key(key) != ignored {
			t.Fatalf("%s changed example", key)
		}
	}
	steps := []positions{{4, 6}, {4, 7}, {5, 7}, {5, 4}}
	for i, want := range steps {
		if f.key("A") != changed || f.turn != i+1 || f.after(f.turn) != want || !f.deadline().IsZero() {
			t.Fatalf("expected one self-paced move to %v, got %+v", want, f)
		}
	}
	if f.key("A") != finished || f.boards != 0 {
		t.Fatal("expected an unscored finish", f)
	}
}

func TestPracticeStartsAtSelectedLevel(t *testing.T) {
	for i, l := range levels {
		f := newFigures(i, true, startTime)
		if f.phase != memorize || f.level != l || f.start == example.start || !f.deadline().IsZero() || f.secondsLeft != 0 {
			t.Fatal("expected a fresh untimed board", f)
		}
		if f.key("X") != ignored || f.key("Cell") != ignored || f.advance(startTime.Add(time.Hour)) {
			t.Fatal("advanced study without A", f)
		}
		for turn := 1; turn <= l.moves; turn++ {
			if f.key("A") != changed || f.phase != cue || f.turn != turn || !f.deadline().IsZero() {
				t.Fatalf("expected manual move %d, got %+v", turn, f)
			}
			if f.key("B") != ignored || f.key("X") != ignored || f.key("Cell") != ignored {
				t.Fatal("input leaked into hidden cue", f)
			}
		}
		if f.key("A") != changed || f.phase != recall {
			t.Fatal("expected recall", f)
		}
	}
}

func TestPracticeAndPartialCredit(t *testing.T) {
	f := newFigures(4, true, startTime)
	for range f.moves + 1 {
		f.key("A")
	}
	if f.phase != recall || f.key("Cell") != placed {
		t.Fatal(f)
	}
	f.key("A")
	f.key("A")
	f.key("A")
	if f.phase != reveal || f.boards != 0 || f.correct != 0 || f.perfect != 0 {
		t.Fatal("practice scored")
	}
	for guesses, want := range map[positions]int{{5, 5}: 1, {4, 5}: 0, {5, 4}: 2} {
		g := figures{round: example, recallBoard: recallBoard{phase: confirm, boards: 9}, guesses: guesses}
		g.key("A")
		if g.correct != want || g.key("A") != finished || g.boards != 10 {
			t.Fatal(g)
		}
	}
}
