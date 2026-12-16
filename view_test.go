package main

import (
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

	v.act(action{key: "A"})
	stable("Down", "Play", "Practice")
	v.act(action{key: "A"})
	f := v.model.active.(*figures)
	for _, p := range []phase{walkthrough, memorize, replay} {
		f.phase, f.turn = p, 0
		v.refresh()
		stable("A", "Next move")
	}

	f.phase = recall
	v.refresh()
	undo := action{key: "B"}
	if v.targets[undo] != nil {
		t.Fatal("empty Undo slot is tappable")
	}
	stable("A", "Move", "Place", "Pause")
	if v.targets[undo] == nil {
		t.Fatal("missing Undo after placement")
	}
	stable("B", "Move", "Place", "Pause")
	if v.targets[undo] != nil {
		t.Fatal("Undo still tappable after last placement removed")
	}
}

func TestTouchAndController(t *testing.T) {
	v := testView(t)
	key := func(name fyne.KeyName) { v.mobileKey(&fyne.KeyEvent{Name: name}) }
	open := v.targets[action{key: "A"}]
	test.Tap(open)
	test.Tap(open) // stale tap
	if v.model.page != options {
		t.Fatal(v.model)
	}
	test.Tap(v.targets[action{"Choice", 1}])
	f := v.model.active.(*figures)
	for range 5 {
		key(fyne.KeyA)
	}
	if f.phase != memorize || v.timer != nil || v.targets[action{"Cell", 1}] != nil {
		t.Fatal(f)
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
	tile := v.targets[action{"Cell", 1}]
	test.Tap(tile)
	test.Tap(tile)
	if f.guesses[0] != 1 || f.entered != 1 || f.cursor != 4 {
		t.Fatal("stale tap", f)
	}
	key(fyne.KeyF5)
	test.Tap(v.targets[action{"Choice", 0}])
	if f.phase != memorize || f.entered != 0 {
		t.Fatal("blur then resume", f)
	}
}

func TestDesktopBindingsAndStaleTick(t *testing.T) {
	v := testView(t)
	press := func(k fyne.KeyName) { v.press(binding(k)); v.release(binding(k)) }
	press(fyne.KeyA)
	press(fyne.KeyF2)
	press(fyne.KeyB)
	press(fyne.KeyA)
	old := v.timer
	if old == nil {
		t.Fatal("expected timer")
	}
	press(fyne.KeyF1)
	v.setForeground(false)
	press(fyne.KeyA)
	test.Tap(v.targets[action{"Choice", 0}])
	v.setForeground(true)
	if v.model.page != paused || v.timer != nil {
		t.Fatal("input into paused app")
	}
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
	v.tick(v.timer, f.deadline())
	if f.phase != cue || v.targets[action{"Cell", 1}] != nil {
		t.Fatal(f)
	}
	v.refresh()
	if f.turn != 1 {
		t.Fatal("redraw advanced play")
	}
}

func TestGridOnlyDrawsDisclosedPieces(t *testing.T) {
	v := testView(t)
	f := newFigures(4, true, startTime)
	f.fresh(startTime)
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
}
