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

func TestScoredTimingAndPlacement(t *testing.T) {
	f := newFigures(0, false, startTime)
	f.round = example
	now := startTime.Add(3 * time.Second)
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
	f.resume(now)
	if f.boards != 1 || f.due != now.Add(studyTime) {
		t.Fatal("resume", f)
	}
}

func TestPracticeAndPartialCredit(t *testing.T) {
	f := newFigures(4, true, startTime)
	if f.phase != walkthrough || f.after(4) != (positions{5, 4}) {
		t.Fatal(f)
	}
	for range 5 {
		f.key("A")
	}
	if f.phase != memorize || f.level != levels[4] || f.advance(startTime.Add(time.Hour)) {
		t.Fatal(f)
	}
	for range 7 {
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
		g := figures{round: example, phase: confirm, guesses: guesses, boards: 9}
		g.key("A")
		if g.correct != want || g.key("A") != finished || g.boards != 10 {
			t.Fatal(g)
		}
	}
}
