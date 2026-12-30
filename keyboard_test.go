package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func (v *view) typeKeys(keys ...fyne.KeyName) {
	for _, k := range keys {
		v.desktopKey(k, 0)
		v.release(binding(k))
	}
}

func keyboardView(t *testing.T) *view {
	t.Helper()
	v := testView(t)
	v.keyboard = true
	v.refresh()
	return v
}

func TestKeyboardHelp(t *testing.T) {
	for i := range catalog() {
		v := keyboardView(t)
		seen := checkScreen(t, v, "Enter", "Open", "H", "Help")
		checkAbsent(t, seen, "Select", "Start")
		if i == 1 {
			v.typeKeys(fyne.KeyDown)
		}
		v.typeKeys(fyne.KeyH)
		checkScreen(t, v, "Press Enter or tap a game to see levels and modes.", "Esc")
		v.typeKeys(fyne.KeyEscape, fyne.KeyReturn)
		checkScreen(t, v, "Enter", "Confirm", "Esc", "Library", "H", "Help")
		v.typeKeys(fyne.KeyH, fyne.KeyDown, fyne.KeyReturn)
		seen = checkScreen(t, v, "Controls", "Enter", "Backspace", "Esc", "H", "P")
		checkAbsent(t, seen, "A", "B", "Select", "Start", "D-pad")
		if i == 1 {
			checkScreen(t, v, "0–9")
		}
	}
}

func TestKeyboardPromptSize(t *testing.T) {
	v := keyboardView(t)
	w := test.NewTempWindow(t, v.content)
	for _, size := range []fyne.Size{fyne.NewSize(620, 400), fyne.NewSize(640, 480)} {
		w.Resize(size)
		b := &boxes{boxRound: boxExample, recallBoard: recallBoard{phase: replay}}
		v.model.page, v.model.active = playing, b
		v.refresh()
		button := v.onlyTarget(t, action{key: "A"})
		before := button.Size()
		for range b.updates {
			v.typeKeys(fyne.KeySpace)
		}
		checkScreen(t, v, "Return to review", "Enter")
		if after := v.onlyTarget(t, action{key: "A"}).Size(); after != before {
			t.Errorf("replay button changed size: %v to %v", before, after)
		}
	}
}

func TestKeyboardNavigation(t *testing.T) {
	v := keyboardView(t)
	v.typeKeys(fyne.KeyH)
	checkScreen(t, v, "Library help")
	v.typeKeys(fyne.KeyEscape, fyne.KeyReturn, fyne.KeyH, fyne.KeySpace, fyne.KeyEnter)
	checkScreen(t, v, "Example", "Move 1 / 4")
	v.typeKeys(fyne.KeyEscape)
	checkScreen(t, v, "How to play")
	v.typeKeys(fyne.KeyBackspace, fyne.KeyDown, fyne.KeySpace)
	checkScreen(t, v, "Practice", "Memorize")
	for range 5 {
		v.typeKeys(fyne.KeyReturn)
	}
	v.desktopKey(fyne.KeyRight, 0)
	v.typeKeys(fyne.KeyReturn)
	v.desktopKey(fyne.KeyRight, 0)
	f := v.model.active.(*figures)
	if f.entered != 1 || f.cursor != f.neutral() {
		t.Fatal("held Right moved a second shape")
	}
	v.release("Right")
	v.typeKeys(fyne.KeyRight, fyne.KeyEscape, fyne.KeyDown, fyne.KeyDown)
	checkScreen(t, v, "Game paused", "Esc", "Resume")
	v.typeKeys(fyne.KeyEscape)
	if v.model.page != playing || f.entered != 1 || f.cursor != f.neutral()+1 {
		t.Fatal("Escape from exit lost draft")
	}
	checkScreen(t, v, "Backspace", "Undo", "Enter", "P")
	v.typeKeys(fyne.KeyBackspace)
	checkScreen(t, v, "Place Circle")
	v.typeKeys(fyne.KeyReturn, fyne.KeySpace, fyne.KeyEnter, fyne.KeyDown, fyne.KeySpace)
	checkScreen(t, v, "Replay")
	v.typeKeys(fyne.KeyEscape)
	checkScreen(t, v, "Solution")
	v.typeKeys(fyne.KeyP, fyne.KeyDown, fyne.KeyReturn)
	checkScreen(t, v, "Memory Game", "Updating Boxes")
}

func TestModifiedShortcuts(t *testing.T) {
	v := testView(t)
	modified := func(keys ...fyne.KeyName) {
		for _, mod := range []fyne.KeyModifier{fyne.KeyModifierControl, fyne.KeyModifierAlt, fyne.KeyModifierSuper} {
			for _, key := range keys {
				v.desktopKey(key, mod)
				v.release(binding(key))
			}
		}
	}
	modified(fyne.KeyDown, fyne.KeyH, fyne.KeyReturn)
	if v.model.page != library || v.model.selected != 0 {
		t.Fatal("modified navigation")
	}
	v.typeKeys(fyne.KeyA, fyne.KeyReturn, fyne.KeyF1, fyne.KeyDown, fyne.KeyDown)
	modified(fyne.KeyA, fyne.KeyReturn, fyne.KeySpace, fyne.KeyEnter, fyne.KeyEscape, fyne.KeyBackspace)
	if v.model.page != paused || v.model.choice != 2 {
		t.Fatal("modified shortcut activated or dismissed End run")
	}
	v.typeKeys(fyne.KeyEscape)
	checkScreen(t, v, "Board 1 / 10", "Memorize")
}

func TestKeyboardDigits(t *testing.T) {
	v := keyboardView(t)
	v.typeKeys(fyne.KeyDown, fyne.KeyReturn, fyne.KeyRight, fyne.KeyRight, fyne.KeyRight, fyne.KeyDown, fyne.KeyReturn)
	b := v.model.active.(*boxes)
	for range b.updates + 1 {
		v.typeKeys(fyne.Key5, fyne.KeySpace)
	}
	if b.phase != recall || b.guesses != (digits{blank, blank, blank}) {
		t.Fatal("digits leaked into recall", b)
	}
	v.desktopKey(fyne.Key1, fyne.KeyModifierControl)
	v.mobileKey(&fyne.KeyEvent{Name: fyne.Key9})
	v.typeKeys(fyne.KeyRight, fyne.Key0)
	if b.cursor != 2 || b.guesses != (digits{blank, 0, blank}) {
		t.Fatal("expected middle zero", b)
	}
	v.typeKeys(fyne.KeyLeft, fyne.Key7, fyne.Key9)
	if b.cursor != 0 || b.guesses != (digits{blank, 7, 9}) {
		t.Fatal("overwrite and wrap", b)
	}
	v.typeKeys(fyne.Key5, fyne.KeyBackspace, fyne.KeyEscape, fyne.Key3, fyne.KeyEscape)
	if b.cursor != 2 || b.guesses != (digits{5, 7, 9}) {
		t.Fatal("pause or previous changed answers", b)
	}
	for i := range 10 {
		v.typeKeys(fyne.KeyName(rune('0' + i)))
		if b.cursor != 2 || b.guesses != (digits{5, 7, i}) || b.phase != recall {
			t.Fatal("expected edit without submission", b)
		}
	}
	v.desktopKey(fyne.KeyA, fyne.KeyModifierControl)
	checkScreen(t, v, "Submit choices", "Enter", "P", "Type 0–9 or use ↑ ↓")
	v.typeKeys(fyne.KeyEnter, fyne.Key2)
	if b.phase != reveal || b.guesses != (digits{5, 7, 9}) {
		t.Fatal("explicit submit or ignored digit in review", b)
	}
}

func TestDesktopAliasesNotMobileKeys(t *testing.T) {
	v := testView(t)
	for _, name := range []fyne.KeyName{fyne.KeyH, fyne.KeyReturn, fyne.KeyEnter, fyne.KeySpace} {
		v.mobileKey(&fyne.KeyEvent{Name: name})
	}
	if v.model.page != library {
		t.Fatal("desktop shortcuts leaked to controller")
	}
}
