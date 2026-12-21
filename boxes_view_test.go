package main

import (
	"slices"
	"testing"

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
	checkScreen(t, v, "Updating Boxes", "How to play", "Try example")
	key("Down")
	key("A")
	checkScreen(t, v, "Controls", "Updates", "Box", "Digit", "Set digit", "Undo", "Compare answers")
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
	seen := checkScreen(t, v, "Middle", "Your answers", "Practice")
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
		checkAbsent(t, seen, "Updates start automatically.", "Keep track", "Change only that box.", "Set digit")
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
	seen := checkScreen(t, v, "Set digit", "Pause")
	checkAbsent(t, seen, "Box", "Digit", "A", "Undo")
	set := v.onlyTarget(t, action{key: "A"})
	test.Tap(set)
	test.Tap(set)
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
	set = v.onlyTarget(t, action{key: "A"})
	test.Tap(set)
	test.Tap(set) // stale Set must not submit
	seen = checkScreen(t, v, "5", "9", "Done", "Undo")
	checkAbsent(t, seen, "A", "Set", "Set digit", "Ready to check?")
	key("B")
	key("Down")
	key("A")
	checkMarks(t, v)
	done := v.onlyTarget(t, action{key: "A"})
	test.Tap(done)
	test.Tap(done)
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
