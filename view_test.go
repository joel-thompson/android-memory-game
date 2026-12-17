package main

import (
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

func testView(t *testing.T) *view {
	t.Helper()
	test.NewTempApp(t)
	v := newView()
	t.Cleanup(func() {
		if v.timer != nil {
			v.timer.Stop()
		}
	})
	return v
}

// Growing beyond the small window on one page also clips subsequent pages.
func checkScreen(t *testing.T, v *view, want ...string) map[string]bool {
	t.Helper()
	// Leave room for the window's four-unit padding on each edge.
	if min := v.content.MinSize(); min.Width > 612 || min.Height > 392 {
		t.Errorf("page %d needs %v inside a 620 × 400 window", v.model.page, min)
	}
	seen := make(map[string]bool)
	for _, obj := range test.LaidOutObjects(v.content) {
		if label, ok := obj.(*canvas.Text); ok {
			seen[label.Text] = true
		}
	}
	for _, label := range want {
		if !seen[label] {
			t.Errorf("page %d missing %q", v.model.page, label)
		}
	}
	return seen
}

func (v *view) onlyTarget(t *testing.T, a action) *target {
	t.Helper()
	if len(v.targets[a]) != 1 {
		t.Fatalf("want one target for %v, got %d", a, len(v.targets[a]))
	}
	return v.targets[a][0]
}

func TestHelpByPage(t *testing.T) {
	v := testView(t)
	key := func(k string) { v.act(action{key: k}) }
	key("Select")
	seen := checkScreen(t, v, "Library help", "Memory Game", "Open a challenge", "Find the rules", "Back")
	if len(v.targets) != 1 || seen["Try example"] || seen["Controls"] || seen[v.model.current().title] || seen["Use Up and Down to browse the library."] {
		t.Fatal("library help shows game actions or unavailable navigation")
	}
	test.Tap(v.onlyTarget(t, action{key: "B"}))
	key("A")
	key("Down")
	key("Right")
	key("Select")
	seen = checkScreen(t, v, "How to play", "Try example", "Controls", "Back")
	if seen["A"] || seen["Place"] || seen["Confirm"] || len(v.targets) != 3 {
		t.Fatal("gameplay bindings mixed with Help actions")
	}
	try := v.onlyTarget(t, action{"Choice", 0})
	test.Tap(v.onlyTarget(t, action{"Choice", 1}))
	test.Tap(try) // stale target
	seen = checkScreen(t, v, "Controls", "Menus", "Confirm", "Setup", "Level", "Moves", "Recall", "Place", "Undo", "Review", "Compare picks", "Resume")
	if len(v.targets) != 1 || seen["Try example"] {
		t.Fatal("control diagrams should not be live")
	}
	key("A")
	key("Down")
	key("Select")
	if v.model.page != controls {
		t.Fatal("reference accepted input")
	}
	test.Tap(v.onlyTarget(t, action{key: "B"}))
	if v.model.page != help || v.model.choice != 1 {
		t.Fatal("Controls lost focus")
	}
	key("B")
	if v.model.page != options || v.model.choice != 1 || v.model.difficulty != 1 {
		t.Fatal("Help lost setup focus or level")
	}
}

func TestLevelLimits(t *testing.T) {
	v := testView(t)
	v.act(action{key: "A"})
	left, right := action{key: "Left"}, action{key: "Right"}
	v.act(left)
	checkScreen(t, v, "Level 1 of 5", "Timed · 10 boards", "Self-paced · Unscored")
	if v.targets[left] != nil || v.targets[right] == nil {
		t.Fatal("wrong arrows enabled at first level")
	}
	for range len(levels) - 1 {
		test.Tap(v.onlyTarget(t, right))
	}
	v.act(right)
	checkScreen(t, v, "Level 5 of 5")
	if v.targets[right] != nil || v.targets[left] == nil {
		t.Fatal("wrong arrows enabled at last level")
	}
	test.Tap(v.onlyTarget(t, left))
	checkScreen(t, v, "Level 4 of 5")
}

func TestControlPositions(t *testing.T) {
	v := testView(t)
	test.NewTempWindow(t, v.content).Resize(fyne.NewSize(620, 400))
	position := func(text string) fyne.Position {
		t.Helper()
		for _, obj := range test.LaidOutObjects(v.content) {
			if label, ok := obj.(*canvas.Text); ok && label.Text == text {
				return fyne.CurrentApp().Driver().AbsolutePositionForObject(label)
			}
		}
		t.Fatalf("missing label %q", text)
		return fyne.Position{}
	}
	stable := func(key string, labels ...string) {
		t.Helper()
		before := make(map[string]fyne.Position)
		for _, label := range labels {
			before[label] = position(label)
		}
		v.act(action{key: key})
		for _, label := range labels {
			if got := position(label); got != before[label] {
				t.Errorf("%s moved %q from %v to %v", key, label, before[label], got)
			}
		}
	}

	title := v.model.current().title
	cover := v.cover.Size()
	origin := fyne.CurrentApp().Driver().AbsolutePositionForObject(v.cover)
	stable("A", title)
	if v.cover.Size() != cover || fyne.CurrentApp().Driver().AbsolutePositionForObject(v.cover) != origin {
		t.Fatal("cover moved between library and setup")
	}
	v.act(action{key: "Select"})
	stable("Down", "Try example", "Controls", "Back")
	stable("Up", "Try example", "Controls", "Back")
	v.act(action{key: "B"})
	stable("Down", "Play", "Practice", "Timed · 10 boards", "Self-paced · Unscored")
	v.act(action{key: "A"})
	f := v.model.active.(*figures)
	for _, p := range []phase{walkthrough, memorize, replay} {
		f.phase, f.turn = p, 0
		v.refresh()
		stable("A", "Next move", "Pause")
		f.turn = f.moves - 1
		v.refresh()
		stable("A", "Pause")
	}

	f.phase = recall
	v.refresh()
	undo := action{key: "B"}
	if v.targets[undo] != nil {
		t.Fatal("empty Undo slot is tappable")
	}
	stable("A", "Place", "Pause")
	if v.targets[undo] == nil {
		t.Fatal("missing Undo after placement")
	}
	stable("A", "A", "B", "Undo", "Pause")
	stable("B", "A", "B", "Undo", "Pause")
	stable("B", "Place", "Pause")
	if v.targets[undo] != nil {
		t.Fatal("Undo still tappable after last placement removed")
	}
	v.act(action{key: "Start"})
	stable("Down", "Resume", "Restart board", "Return to library")
	stable("Down", "Resume", "Restart board", "Return to library")
}

func TestCountdownAlignment(t *testing.T) {
	v := testView(t)
	w := test.NewTempWindow(t, v.content)
	for _, size := range []fyne.Size{fyne.NewSize(620, 400), fyne.NewSize(640, 480)} {
		w.Resize(size)
		v.model.begin(false, startTime)
		type bounds struct {
			fyne.Position
			fyne.Size
		}
		initial := make(map[string]bounds)
		for _, digit := range []string{"3", "2", "1"} {
			v.refresh()
			checkScreen(t, v, "Memorize", digit, "Moves start automatically.")
			for _, obj := range test.LaidOutObjects(v.content) {
				label, ok := obj.(*canvas.Text)
				if !ok {
					continue
				}
				key := label.Text
				if key == digit {
					key = "countdown"
				}
				box := bounds{fyne.CurrentApp().Driver().AbsolutePositionForObject(label), label.MinSize()}
				if digit == "3" {
					initial[key] = box
				} else if box != initial[key] {
					t.Errorf("%v: %q moved from %v to %v at %s", size, key, initial[key], box, digit)
				}
			}
			v.model.active.advance(v.model.deadline())
		}
	}
}

func TestHelpWithoutExample(t *testing.T) {
	v := testView(t)
	v.model.catalog[0].example = nil
	v.act(action{key: "A"})
	v.act(action{key: "Select"})
	v.act(action{key: "Down"})
	if checkScreen(t, v, "How to play", "Controls", "Back")["Try example"] || v.targets[action{"Choice", 1}] != nil {
		t.Fatal("Help offers a missing example")
	}
	v.act(action{key: "A"})
	checkScreen(t, v, "Controls", "Confirm")
	v.act(action{key: "B"})
	checkScreen(t, v, "How to play", "Controls")
}

func TestExamplePause(t *testing.T) {
	v := testView(t)
	key := func(k string) { v.act(action{key: k}) }
	key("A")
	key("Select")
	try := v.onlyTarget(t, action{"Choice", 0})
	test.Tap(try)
	test.Tap(try) // stale Try example must not also take the first step
	checkScreen(t, v, "Example", "Watch the moves", "Next move", "Help")
	key("A")
	checkScreen(t, v, "MOVE 1 OF 4", "Circle Down")
	before := *v.model.active.(*figures)
	key("Start")
	seen := checkScreen(t, v, "Example", "Resume", "Restart example", "Return to Help")
	if seen["Leaving discards your score."] || seen["Return to library"] {
		t.Fatal("example doesn't leave for the library or lose the caller's score")
	}
	key("Down")
	key("Down")
	key("B")
	if v.model.page != playing || *v.model.active.(*figures) != before || v.timer != nil {
		t.Fatal("B didn't restore the same example step")
	}
	key("Start")
	key("Down")
	key("A")
	checkScreen(t, v, "Watch the moves")
	for range 4 {
		key("A")
	}
	checkScreen(t, v, "MOVE 4 OF 4", "Return to Help")
	last := v.onlyTarget(t, action{key: "A"})
	test.Tap(last)
	test.Tap(last) // don't reopen the example
	checkScreen(t, v, "How to play", "Try example")
	key("A")
	test.Tap(v.onlyTarget(t, action{key: "B"}))
	checkScreen(t, v, "How to play", "Try example")
}

func TestPauseChoices(t *testing.T) {
	v := testView(t)
	const warning = "Leaving discards your score."
	const exit = "End run and return to library"
	key := func(k string) { v.act(action{key: k}) }
	for _, tc := range []struct {
		phase    phase
		practice bool
		restart  string
	}{
		{memorize, true, "Restart board"},
		{recall, true, "Restart board"},
		{replay, true, ""},
		{memorize, false, "Restart board"},
		{cue, false, "Restart board"},
		{gap, false, "Restart board"},
		{recall, false, "Restart board"},
		{confirm, false, "Restart board"},
		{reveal, false, ""},
		{replay, false, ""},
	} {
		f := &figures{practice: tc.practice, round: example, phase: tc.phase, turn: 1}
		v.model.active, v.model.page = f, playing
		if !tc.practice {
			f.boards, f.correct = 9, 12
			if tc.restart == "" {
				f.boards++
			}
		}
		if tc.phase == reveal {
			f.showGuesses, f.choice = true, 1
		}
		before := *f
		key("Start")
		seen := checkScreen(t, v, "Game paused", "Resume")
		if tc.practice {
			if seen[warning] || seen[exit] || !seen["Return to library"] {
				t.Fatalf("wrong Practice exit: %v", seen)
			}
		} else {
			checkScreen(t, v, warning, exit, "Level 1    ·    Board 10 / 10")
		}
		last := 1
		if tc.restart != "" {
			checkScreen(t, v, tc.restart)
			last = 2
		} else if seen["Restart board"] || v.targets[action{"Choice", 2}] != nil {
			t.Fatal("submitted board offers restart")
		}
		if v.model.choice != 0 {
			t.Fatal("Resume not selected on opening Pause")
		}
		back := v.onlyTarget(t, action{key: "B"})
		for range last {
			key("Down")
		}
		test.Tap(back) // stale target
		if v.model.page != paused || v.model.choice != last {
			t.Fatal("stale Back tap")
		}
		test.Tap(v.onlyTarget(t, action{key: "B"}))
		if v.model.page != playing || v.model.active != f || *f != before {
			t.Fatalf("Back changed phase %d or its contents: %+v", tc.phase, f)
		}
		key("Start")
		test.Tap(v.onlyTarget(t, action{"Choice", last}))
		if v.model.page != library || v.model.active != nil {
			t.Fatal("exit tap didn't end the session")
		}
	}
}

func TestAShortcuts(t *testing.T) {
	v := testView(t)
	a := action{key: "A"}
	// Exercise both the main button and the footer on separate visits.
	for i := range 2 {
		open := v.targets[a]
		if len(open) != 2 {
			t.Fatalf("expected two Open targets, got %d", len(open))
		}
		test.Tap(open[i])
		checkScreen(t, v, "Choose a mode")
		test.Tap(open[1-i])
		if v.model.page != options {
			t.Fatal("stale Open started play")
		}
		v.model.begin(false, startTime)
		f := v.model.active.(*figures)
		for !f.deadline().IsZero() {
			f.advance(f.deadline())
		}
		v.refresh()
		v.act(action{key: "Right"})
		place := v.onlyTarget(t, a)
		test.Tap(place)
		test.Tap(place)
		if f.phase != recall || f.entered != 1 || f.guesses[0] != 5 {
			t.Fatal("Place must use the cursor exactly once", f)
		}
		test.Tap(v.onlyTarget(t, a))
		checkScreen(t, v, "All placed", "Done")
		done := v.targets[a]
		if f.boards != 0 || len(done) != 2 {
			t.Fatal("both Done targets required before submission")
		}
		test.Tap(done[i])
		checkScreen(t, v, "Solution")
		test.Tap(done[1-i])
		if f.boards != 1 || f.phase != reveal {
			t.Fatal("Done must submit once without advancing to another board", f)
		}
		v.act(action{key: "Start"})
		v.act(action{key: "Down"})
		v.act(a)
	}
}

func TestTouchAndController(t *testing.T) {
	v := testView(t)
	key := func(name fyne.KeyName) { v.mobileKey(&fyne.KeyEvent{Name: name}) }
	key(fyne.KeyA)
	test.Tap(v.onlyTarget(t, action{"Choice", 1}))
	f := v.model.active.(*figures)
	if f.phase != memorize || v.timer != nil || v.targets[action{"Cell", 1}] != nil {
		t.Fatal(f)
	}
	if checkScreen(t, v, "Memorize", "Next move")["3"] {
		t.Fatal("Practice advertised a study deadline")
	}
	key(fyne.KeyRight)
	for range 5 {
		key(fyne.KeyA)
	}
	key(fyne.KeyRight)
	if f.cursor != 4 || f.phase != recall {
		t.Fatal("held across cues", f)
	}
	key(fyne.KeyF7)
	key(fyne.KeyRight)
	if f.cursor != 5 {
		t.Fatal("fresh press", f)
	}
	tile := v.onlyTarget(t, action{"Cell", 1})
	test.Tap(tile)
	test.Tap(tile)
	if f.guesses[0] != 1 || f.entered != 1 || f.cursor != 4 {
		t.Fatal("stale tap", f)
	}
	key(fyne.KeyDown)
	before := *f
	key(fyne.KeyF5)
	test.Tap(v.onlyTarget(t, action{"Choice", 0}))
	if *f != before || v.model.page != playing {
		t.Fatal("blur then resume lost a placement or cursor", f)
	}
	key(fyne.KeyF1)
	test.Tap(v.onlyTarget(t, action{"Choice", 1}))
	if f.phase != memorize || f.entered != 0 || f.start == before.start || v.timer != nil {
		t.Fatal("explicit Practice restart", f)
	}
}

func TestDesktopBindingsAndStaleTick(t *testing.T) {
	v := testView(t)
	press := func(k fyne.KeyName) { v.press(binding(k)); v.release(binding(k)) }
	press(fyne.KeyA)
	press(fyne.KeyF2)
	press(fyne.KeyB)
	press(fyne.KeyA)
	checkScreen(t, v, "Memorize", "3", "Moves start automatically.")
	old := v.timer
	if old == nil {
		t.Fatal("expected timer")
	}
	press(fyne.KeyF1)
	v.setForeground(false)
	press(fyne.KeyA)
	test.Tap(v.onlyTarget(t, action{"Choice", 0}))
	v.setForeground(true)
	if v.model.page != paused || v.timer != nil {
		t.Fatal("input into paused app")
	}
	press(fyne.KeyB)
	v.tick(old, time.Now().Add(time.Hour))
	checkScreen(t, v, "Memorize", "3")
	if v.timer == nil || v.timer == old {
		t.Fatal("timer was not rearmed on Resume")
	}
	press(fyne.KeyF1)
	press(fyne.KeyDown)
	press(fyne.KeyDown)
	press(fyne.KeyA)
	second := v.model.current()
	second.id = "other"
	v.model.catalog = append(v.model.catalog, second)
	press(fyne.KeyDown)
	if v.coverID != second.id {
		t.Fatal("library still shows the first cover")
	}
	press(fyne.KeyA)
	press(fyne.KeyA)
	f := v.model.active.(*figures)
	v.tick(old, time.Now().Add(time.Hour))
	if f.phase != memorize || v.timer == old {
		t.Fatal("stale timer")
	}
	for _, want := range []string{"2", "1"} {
		v.timer.Stop()
		v.tick(v.timer, f.deadline())
		checkScreen(t, v, "Memorize", want)
		v.refresh()
		if f.phase != memorize || f.turn != 0 || v.timer == nil {
			t.Fatal("countdown", f)
		}
	}
	v.timer.Stop()
	v.tick(v.timer, f.deadline())
	if f.phase != cue || v.targets[action{"Cell", 1}] != nil {
		t.Fatal(f)
	}
	v.refresh()
	if f.turn != 1 {
		t.Fatal("redraw advanced play")
	}
}

func TestReviewFeedback(t *testing.T) {
	v := testView(t)
	checkMarks := func(want ...fyne.Resource) {
		t.Helper()
		var got []fyne.Resource
		for _, obj := range test.LaidOutObjects(v.content) {
			if img, ok := obj.(*canvas.Image); ok && (img.Resource == correctIcon || img.Resource == incorrectIcon) {
				got = append(got, img.Resource)
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got marks %v, want %v", got, want)
		}
	}
	key := func(k string) { v.act(action{key: k}) }
	for _, tc := range []struct {
		guesses          positions
		circle, triangle fyne.Resource
		hits             int
	}{
		{positions{4, 5}, incorrectIcon, incorrectIcon, 0},
		{positions{5, 5}, correctIcon, incorrectIcon, 1},
		{positions{4, 4}, incorrectIcon, correctIcon, 1},
		{positions{5, 4}, correctIcon, correctIcon, 2},
	} {
		f := &figures{round: example, phase: recall, cursor: 4}
		v.model.active, v.model.page = f, playing
		for _, cell := range tc.guesses[:f.pieces] {
			v.act(action{"Cell", cell})
			checkMarks()
		}
		checkScreen(t, v, "Done")
		key("A")
		checkScreen(t, v, "Solution")
		checkMarks(tc.circle, tc.triangle)
		key("Left")
		checkScreen(t, v, "Your picks")
		checkMarks(tc.circle, tc.triangle)
		key("Down")
		key("A")
		checkMarks()
		key("B")
		checkMarks(tc.circle, tc.triangle)
		if f.boards != 1 || f.correct != tc.hits {
			t.Fatalf("replay changed score for %v: %+v", tc.guesses, f)
		}
	}
}

func TestThreeGuessesInOneCell(t *testing.T) {
	test.NewTempApp(t)
	var tokens []fyne.CanvasObject
	for _, p := range pieces {
		tokens = append(tokens, icon(p.art, 10))
	}
	w := test.NewTempWindow(t, boardCell(tokens, false))
	w.Resize(fyne.NewSquareSize(70)) // 62-unit tile plus window padding
	position := fyne.CurrentApp().Driver().AbsolutePositionForObject
	left, right, bottom := position(tokens[0]), position(tokens[1]), position(tokens[2])
	if left.Y != right.Y || bottom.Y <= left.Y || bottom.X <= left.X || bottom.X >= right.X {
		t.Fatalf("want two above one, got %v, %v, %v", left, right, bottom)
	}
	for _, token := range tokens {
		if s := token.Size(); min(s.Width, s.Height) < 20 {
			t.Errorf("shared guess too small: %v", s)
		}
	}
}

func TestGridOnlyDrawsDisclosedPieces(t *testing.T) {
	v := testView(t)
	f := newFigures(4, true, startTime)
	// Inspect the board independently of the prompt. No text or font glyphs
	// are needed to identify a piece, including in the smaller 4 × 4 cells.
	check := func(want ...fyne.Resource) {
		t.Helper()
		seen := make(map[fyne.Resource]int)
		var visit func(fyne.CanvasObject)
		visit = func(obj fyne.CanvasObject) {
			switch o := obj.(type) {
			case *fyne.Container:
				for _, child := range o.Objects {
					visit(child)
				}
			case *target:
				visit(o.content)
			case *canvas.Image:
				seen[o.Resource]++
			case *canvas.Text:
				t.Fatalf("unexpected text on board: %q", o.Text)
			}
		}
		visit(f.grid(v))
		for _, resource := range want {
			if seen[resource] != 1 {
				t.Fatalf("phase %d: expected one %s", f.phase, resource.Name())
			}
			delete(seen, resource)
		}
		if len(seen) != 0 {
			t.Fatalf("phase %d: extra artwork %v", f.phase, seen)
		}
	}
	check(pieces[0].art, pieces[1].art, pieces[2].art)
	for range f.moves {
		f.key("A")
		check()
	}
	f.key("A")
	for _, p := range pieces {
		check(p.art)
		f.key("A")
	}
	check()
	f.key("A")
	check(pieces[0].art, pieces[1].art, pieces[2].art)
	f.key("Right")
	check(pieces[0].art, pieces[1].art, pieces[2].art)
}
