package main

import (
	"math/rand/v2"
	"testing"
	"time"
)

func TestBoxExample(t *testing.T) {
	for turn, want := range []digits{{3, 7}, {4, 7}, {4, 6}, {4, 5}, {5, 5}} {
		if got := boxExample.after(turn); got != want {
			t.Fatalf("after %d: got %v, want %v", turn, got, want)
		}
	}
}

func TestBoxGeneration(t *testing.T) {
	rng := rand.New(rand.NewPCG(17, 20))
	for _, l := range boxLevels {
		for range 500 {
			r := dealBoxes(l, rng.IntN)
			var touched [3]bool
			values := r.start
			for _, d := range values[:l.count] {
				if d < 0 || d > 9 {
					t.Fatal("bad start", r)
				}
			}
			for i, u := range r.path[:l.updates] {
				if u.box < 0 || u.box >= l.count || (u.delta != 1 && u.delta != -1) {
					t.Fatal("bad update", r)
				}
				touched[u.box] = true
				values[u.box] += u.delta
				if values[u.box] < 0 || values[u.box] > 9 || r.after(i+1) != values {
					t.Fatalf("bad update %d: %+v", i, r)
				}
			}
			for _, ok := range touched[:l.count] {
				if !ok {
					t.Fatal("untouched box", r)
				}
			}
		}
	}
}

func TestBoxEntry(t *testing.T) {
	e := boxEntry{guesses: digits{blank, blank, blank}}
	key := func(k string) outcome { return e.edit(action{key: k}, 3) }
	for _, a := range []action{{key: "A"}, {key: "B"}, {key: "Left"}, {"Box", -1}, {"Box", 3}} {
		if e.edit(a, 3) != ignored {
			t.Fatal(a, e)
		}
	}
	key("Up")
	key("Right")
	key("Down")
	if e.guesses != (digits{0, 9, blank}) || key("A") != placed || e.cursor != 2 {
		t.Fatal("drafts or advance", e)
	}
	if e.edit(action{"Box", 1}, 3) != ignored || key("Left") != changed || e.cursor != 0 {
		t.Fatal("skip confirmed boxes", e)
	}
	key("Down")
	key("Up")
	if e.guesses[0] != 0 || key("Right") != changed || e.cursor != 2 {
		t.Fatal("picker wrap or skip", e)
	}
	key("Up")
	if key("A") != placed || e.cursor != 0 || key("A") != placed || e.entered != 3 {
		t.Fatal("equal answers", e)
	}
	for _, i := range []int{0, 2, 1} {
		if key("B") != changed || e.cursor != i || e.locked(i) || e.guesses != (digits{0, 9, 0}) {
			t.Fatal("undo", i, e)
		}
	}
}

func (b *boxes) key(key string) outcome { return b.handle(action{key: key}, startTime) }

func TestBoxesPractice(t *testing.T) {
	for i, l := range boxLevels {
		b := newBoxes(i, true, startTime)
		if b.phase != memorize || b.boxLevel != l || b.start == boxExample.start || !b.deadline().IsZero() {
			t.Fatal("practice", b)
		}
		for turn := 1; turn <= l.updates; turn++ {
			if b.key("A") != changed || b.turn != turn || b.phase != cue {
				t.Fatal("manual cue", b)
			}
			if b.key("B") != ignored || b.key("Up") != ignored || b.advance(startTime.Add(time.Hour)) {
				t.Fatal("input leaked", b)
			}
		}
		b.key("A")
		if b.phase != recall || b.key("A") != ignored || b.key("B") != ignored {
			t.Fatal("blank", b)
		}
		for range l.count {
			b.key("Up")
			b.key("A")
		}
		if b.phase != confirm || b.key("Up") != ignored || b.key("B") != changed || b.cursor != l.count-1 {
			t.Fatal("undo from Done", b)
		}
		b.key("Down")
		b.key("A")
		b.key("A")
		if b.phase != reveal || b.canRestart() || b.boards != 0 || b.correct != 0 || b.perfect != 0 {
			t.Fatal("practice scored", b)
		}
		before := b.start
		if b.key("A") != changed || b.phase != memorize || b.start == before {
			t.Fatal("try another", b)
		}
	}
}

func TestBoxesTiming(t *testing.T) {
	b := newBoxes(0, false, startTime)
	end := startTime.Add(3 * time.Second)
	if !b.advance(end.Add(-1)) || b.secondsLeft != 1 || b.deadline() != end {
		t.Fatal("late countdown", b)
	}
	now := end.Add(time.Second)
	for turn := 1; turn <= b.updates; turn++ {
		if !b.advance(now) || b.phase != cue || b.turn != turn || b.deadline() != now.Add(1250*time.Millisecond) {
			t.Fatal("cue", b)
		}
		for _, key := range []string{"A", "B", "Up", "Box", "Right", "Select"} {
			if b.key(key) != ignored {
				t.Fatal("leaked into cue", key)
			}
		}
		now = b.deadline()
		if b.advance(now.Add(-1)) || !b.advance(now) || b.phase != gap || b.key("A") != ignored {
			t.Fatal("gap", b)
		}
		b.resume(time.Minute)
		now = now.Add(time.Minute + 250*time.Millisecond)
		if b.deadline() != now || b.advance(now.Add(-1)) {
			t.Fatal("shifted deadline", b)
		}
	}
	if !b.advance(now) || b.phase != recall || !b.deadline().IsZero() || b.key("A") != ignored {
		t.Fatal("untimed recall", b)
	}
}

func TestBoxesSubmitAndReview(t *testing.T) {
	for guesses, want := range map[digits]int{{5, 5}: 2, {5, 4}: 1, {4, 6}: 0} {
		b := &boxes{boxRound: boxExample, recallBoard: recallBoard{phase: confirm}, boxEntry: boxEntry{guesses: guesses, entered: 2}}
		b.key("A")
		if b.phase != reveal || b.correct != want || b.boards != 1 || (b.perfect == 1) != (want == 2) {
			t.Fatal("score", b)
		}
		b.key("Right")
		if !b.showGuesses || b.key("Down") != changed || b.key("A") != changed || b.phase != replay {
			t.Fatal("review", b)
		}
		for range b.updates + 1 {
			b.key("A")
		}
		if b.phase != reveal || b.boards != 1 || b.correct != want || b.canRestart() {
			t.Fatal("rescored", b)
		}
		b.key("A")
		b.key("Up")
		start := b.start
		b.restart(startTime)
		if b.start == start || b.guesses[0] != blank || b.boards != 1 || b.correct != want || b.phase != memorize {
			t.Fatal("restart", b)
		}
	}
}
