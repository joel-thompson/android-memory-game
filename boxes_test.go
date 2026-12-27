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
	b := newBoxes(3, true, startTime)
	b.phase = recall
	for _, a := range []action{{key: "X"}, {"Box", -1}, {"Box", 0}, {"Box", 3}} {
		if b.handle(a, startTime) != ignored {
			t.Fatal(a, b)
		}
	}

	// A and Right make the same move, even on a blank or a revisited box.
	next := func(want int) {
		t.Helper()
		right := *b
		if b.key("A") != changed || right.key("Right") != changed || *b != right || b.cursor != want {
			t.Fatal("advance", b, right)
		}
	}
	next(1)
	b.key("Down")
	next(2)
	b.key("Up")
	next(0)
	if b.guesses != (digits{blank, 9, 0}) {
		t.Fatal("navigation changed answers", b)
	}
	if b.handle(action{"Box", 1}, startTime) != changed {
		t.Fatal("cannot revisit filled box", b)
	}
	b.key("Up")
	next(2)
	b.key("B")
	if b.cursor != 1 || b.guesses != (digits{blank, 0, 0}) {
		t.Fatal("previous box or picker wrap", b)
	}
	b.key("Left")
	b.key("Up")
	if !b.ready() || b.phase != recall || b.key("Right") != changed || b.cursor != 1 {
		t.Fatal("all digits should still be editable", b)
	}
	b.key("Down")
	if b.guesses != (digits{0, 9, 0}) || b.key("A") != placed || b.phase != reveal {
		t.Fatal("submit edited choices", b)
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
		if b.phase != recall || b.ready() {
			t.Fatal("blank", b)
		}
		b.key("Up")
		for box := 1; box < l.count; box++ {
			b.key("A")
			b.key("Up")
		}
		if b.phase != recall || !b.ready() || b.key("A") != placed {
			t.Fatal("expected a single submit action", b)
		}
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
	if !b.advance(now) || b.phase != recall || !b.deadline().IsZero() || b.ready() {
		t.Fatal("untimed recall", b)
	}
}

func TestBoxesSubmitAndReview(t *testing.T) {
	for guesses, want := range map[digits]int{{5, 5}: 2, {5, 4}: 1, {4, 6}: 0} {
		b := &boxes{boxRound: boxExample, recallBoard: recallBoard{phase: recall}, guesses: guesses}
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
