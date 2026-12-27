package main

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

func TestBoxesLibraryAndHelp(t *testing.T) {
	v := testView(t)
	key := func(k string) { v.act(action{key: k}) }
	key("Down")
	row := v.onlyTarget(t, action{"Choice", 1})
	key("A")
	test.Tap(row) // A stale row must not activate Practice in setup.
	if !hasIcon(test.LaidOutObjects(v.content), boxesCover) || v.model.choice != 0 {
		t.Fatal("cover changed or stale row selected Practice")
	}
	checkScreen(t, v, "Updating Boxes", "Level 1 of 4", "Play", "Practice")
	for range 3 {
		key("Right")
	}
	checkScreen(t, v, "Level 4 of 4", "3 boxes   ·   6 updates   ·   ±1")
	key("Down")
	key("Select")
	checkScreen(t, v, "Updating Boxes", "How to play", "Try example", "Digits can repeat. Fill every box, then press Submit choices.")
	key("Down")
	key("A")
	checkScreen(t, v, "Controls", "Updates", "Box", "Digit", "Next / submit", "Previous", "Compare answers")
	key("B")
	key("Up")
	key("A")
	checkScreen(t, v, "Starting board", "3", "7", "Next update")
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
	seen := checkScreen(t, v, "Middle", "Your answers", "Practice", "Next box")
	checkAbsent(t, seen, "Box", "Digit", "Set digit", "A", "Undo", "Choose each final digit.")
	key("Start")
	key("Down")
	key("Down")
	key("A")
	key("Up")
	key("A")
	checkScreen(t, v, "Moving Figures", "Level 1 of 5", "Play")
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
		seen := checkScreen(t, v, "Left", "Right", "Board 1 / 10", "Pause")
		checkAbsent(t, seen, "Updates start automatically.", "Keep track", "Change only that box.", "Submit choices")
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
		checkFaces(t, v, "quiet", "quiet")
		checkScreen(t, v, n, "Memorize")
		b.advance(b.deadline())
	}
	for _, step := range []struct{ sign, left, right string }{
		{"+1", "lit", "quiet"},
		{"−1", "quiet", "lit"},
		{"−1", "quiet", "lit"},
		{"+1", "lit", "quiet"},
	} {
		check(step.sign)
		checkFaces(t, v, step.left, step.right)
		b.advance(b.deadline())
		check()
		checkFaces(t, v, "quiet", "quiet")
		b.advance(b.deadline())
	}
	check("—", "—")
}

func checkFaces(t *testing.T, v *view, want ...string) {
	t.Helper()
	var got []string
	for _, obj := range test.LaidOutObjects(v.content) {
		if img, ok := obj.(*canvas.Image); ok {
			switch img.Image {
			case litBox:
				got = append(got, "lit")
			case quietBox:
				got = append(got, "quiet")
			}
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("box faces %v, want %v", got, want)
	}
}

func TestBoxesVisibleEntriesAndReview(t *testing.T) {
	v := testView(t)
	test.NewTempWindow(t, v.content).Resize(fyne.NewSize(620, 400))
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
	if b.guesses[0] != blank {
		t.Fatal("held Up carried into entry")
	}
	v.release("Up")
	tap := func(a action) { test.Tap(v.onlyTarget(t, a)) }
	next := v.onlyTarget(t, action{key: "A"})
	test.Tap(next)
	test.Tap(next)
	if b.cursor != 1 {
		t.Fatal("Next box should advance just once")
	}
	arrow := v.onlyTarget(t, action{key: "Up"})
	test.Tap(arrow)
	test.Tap(arrow)
	if b.guesses[1] != 0 {
		t.Fatal("stale arrow tap")
	}
	for range 5 {
		key("Up")
	}
	seen := checkScreen(t, v, "Your answers", "Next box", "Pause", "5", "—")
	checkAbsent(t, seen, "Submit choices", "Set", "Set digit", "Undo")
	tap(action{key: "A"})
	next = v.onlyTarget(t, action{key: "A"})
	position := fyne.CurrentApp().Driver().AbsolutePositionForObject
	at, size := position(next), next.Size()
	tap(action{key: "Down"})
	test.Tap(next) // A stale Next box must not submit the newly completed board.
	if submit := v.onlyTarget(t, action{key: "A"}); position(submit) != at || submit.Size() != size {
		t.Fatal("primary button moved or resized when the last box was filled")
	}
	seen = checkScreen(t, v, "5", "9", "Submit choices", "Pause")
	checkAbsent(t, seen, "Next box", "Done", "Set", "Undo")
	checkMarks(t, v)
	before := *b
	v.cancelInput()
	checkScreen(t, v, "Resume", "Restart board")
	key("Down")
	key("B")
	if *b != before {
		t.Fatal("blur lost digit or cursor")
	}
	tap(action{"Box", 1})
	tap(action{"Box", 0})
	tap(action{key: "Down"})
	checkScreen(t, v, "5", "8", "Submit choices")
	checkMarks(t, v)
	submit := v.onlyTarget(t, action{key: "A"})
	test.Tap(submit)
	test.Tap(submit)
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
