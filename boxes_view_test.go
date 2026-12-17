package main

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

func TestBoxesLibraryAndHelp(t *testing.T) {
	v := testView(t)
	checkScreen(t, v, "Moving Figures", "Next game")
	browse := v.onlyTarget(t, action{key: "Down"})
	test.Tap(browse)
	checkScreen(t, v, "Updating Boxes", "Previous game", "Challenge 2 / 2")
	cover := v.cover
	key := func(k string) { v.act(action{key: k}) }
	key("A")
	test.Tap(browse) // stale library tap
	if v.cover != cover || v.model.choice != 0 {
		t.Fatal("cover changed or stale Next game selected Practice")
	}
	checkScreen(t, v, "Level 1 of 4", "Play", "Practice")
	for range 3 {
		key("Right")
	}
	checkScreen(t, v, "Level 4 of 4", "3 boxes   ·   6 updates   ·   ±1")
	key("Down")
	key("Select")
	checkScreen(t, v, "Updating Boxes", "How to play", "Try example")
	key("Down")
	key("A")
	checkScreen(t, v, "Controls", "Updates", "Box", "Digit", "Set", "Undo", "Compare answers")
	key("B")
	key("Up")
	key("A")
	checkScreen(t, v, "Starting digits", "3", "7", "Next update")
	for _, equation := range []string{"3 + 1 = 4", "7 − 1 = 6", "6 − 1 = 5", "4 + 1 = 5"} {
		key("A")
		checkScreen(t, v, equation)
	}
	key("A")
	key("B")
	key("A")
	checkScreen(t, v, "Memorize", "Middle", "Next update")
	for range 7 {
		key("A")
	}
	checkScreen(t, v, "Middle", "Your answers", "Digit")
	key("Start")
	key("Down")
	key("Down")
	key("A")
	test.Tap(v.onlyTarget(t, action{key: "Up"}))
	checkScreen(t, v, "Moving Figures", "Next game")
}

func TestBoxesHiddenUpdates(t *testing.T) {
	v := testView(t)
	v.model.selected = 1
	v.model.begin(false, startTime)
	b := v.model.active.(*boxes)
	b.boxRound = boxExample
	check := func(want ...string) {
		t.Helper()
		v.refresh()
		checkScreen(t, v, "Left", "Right")
		var got []string
		for _, obj := range test.LaidOutObjects(v.content) {
			if label, ok := obj.(*canvas.Text); ok && label.TextSize == 46 {
				got = append(got, label.Text)
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("turn %d phase %d: got %v, want %v", b.turn, b.phase, got, want)
		}
		if b.phase != recall && (len(v.targets) != 1 || v.targets[action{key: "Start"}] == nil) {
			t.Fatal("expected only Pause during timed presentation")
		}
	}
	for _, n := range []string{"3", "2", "1"} {
		check("3", "7")
		checkScreen(t, v, n, "Memorize")
		b.advance(b.deadline())
	}
	for _, sign := range []string{"+1", "−1", "−1", "+1"} {
		check(sign)
		b.advance(b.deadline())
		check()
		b.advance(b.deadline())
	}
	check("—", "—")
}

func TestBoxesVisibleEntriesAndReview(t *testing.T) {
	v := testView(t)
	key := func(k string) { v.press(k); v.release(k) }
	key("Down")
	key("A")
	key("Down")
	key("A")
	b := v.model.active.(*boxes)
	b.boxRound = boxExample
	v.press("Up")
	for range 5 {
		key("A")
	}
	v.press("Up")
	if b.guesses[0] != blank || v.targets[action{key: "A"}] != nil {
		t.Fatal("held Up carried into entry or blank can be set")
	}
	v.release("Up")
	tap := func(a action) { test.Tap(v.onlyTarget(t, a)) }
	tap(action{"Box", 1})
	arrow := v.onlyTarget(t, action{key: "Up"})
	test.Tap(arrow)
	test.Tap(arrow)
	if b.guesses[1] != 0 {
		t.Fatal("stale arrow tap")
	}
	for range 5 {
		key("Up")
	}
	tap(action{key: "A"})
	checkScreen(t, v, "Your answers", "Set", "5", "—", "Undo")
	tap(action{key: "Down"})
	before := *b
	v.cancelInput()
	checkScreen(t, v, "Resume", "Restart board")
	key("Down")
	key("B")
	if *b != before {
		t.Fatal("blur lost digit, cursor or undo history")
	}
	key("A")
	checkScreen(t, v, "Your answers", "5", "9", "Done")
	key("B")
	key("Down")
	key("A")
	checkMarks(t, v)
	done := v.targets[action{key: "A"}]
	if len(done) != 2 {
		t.Fatal("missing Done shortcuts")
	}
	test.Tap(done[1])
	test.Tap(done[0])
	checkScreen(t, v, "Solution", "1 / 2 correct", "Show updates")
	checkMarks(t, v, incorrectIcon, correctIcon)
	key("Right")
	checkScreen(t, v, "Your answers", "8", "5")
	checkMarks(t, v, incorrectIcon, correctIcon)
	key("Down")
	key("A")
	key("A")
	checkScreen(t, v, "Replay", "3 + 1 = 4")
	checkMarks(t, v)
	key("B")
	checkScreen(t, v, "Solution", "1 / 2 correct")
}
