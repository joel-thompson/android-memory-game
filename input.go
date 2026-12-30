package main

import (
	"time"

	"fyne.io/fyne/v2"
)

// One movement per fresh press. A direction held through a cue, menu or
// placement must not move the next cursor. The pad filters face-button repeats.
func (v *view) press(key string) {
	if v.background {
		return
	}
	switch key {
	case "Left", "Right", "Up", "Down":
		if v.held[key] {
			return
		}
		v.held[key] = true
	}
	v.act(action{key: key})
}

func (v *view) release(key string) { delete(v.held, key) }

func (v *view) cancelInput() {
	clear(v.held)
	v.model.pause(time.Now())
	v.schedule()
	v.refresh()
}

func (v *view) act(a action) {
	if v.background {
		return
	}
	result := v.model.handle(a, time.Now())
	if result == ignored {
		return
	}
	if (result == finished || result == retrySave) && v.model.page == results && !v.model.saving.failed {
		v.save(v.model.saving)
	}
	if result == loadHistory || result == clearHistory {
		v.updateHistory(v.model.browser, v.model.current(), result == clearHistory)
	}
	if result == placed && v.audio != nil {
		v.audio.play()
	}
	v.refresh()
	v.schedule()
}

// Only one timer is live. Stopping it can't retract an already queued UI
// callback, so the callback also checks its identity on the Fyne thread.
func (v *view) schedule() {
	if v.timer != nil {
		v.timer.Stop()
		v.timer = nil
	}
	due := v.model.deadline()
	if due.IsZero() {
		return
	}
	var timer *time.Timer
	timer = time.AfterFunc(time.Until(due), func() {
		fyne.Do(func() { v.tick(timer, time.Now()) })
	})
	v.timer = timer
}

func (v *view) tick(timer *time.Timer, now time.Time) {
	if timer != v.timer || v.background || v.model.page != playing {
		return
	}
	if v.model.active.advance(now) {
		v.refresh()
	}
	v.schedule()
}

// Desktop shortcuts never decode mobile protocol messages or vice versa.
// Always deliver key-up in the window, even if a modifier was pressed later.
func (v *view) desktopKey(name fyne.KeyName, mods fyne.KeyModifier) {
	if mods&(fyne.KeyModifierControl|fyne.KeyModifierAlt|fyne.KeyModifierSuper) != 0 {
		return
	}
	// Fyne normalizes the number row and keypad to the same digit names.
	if len(name) == 1 && name >= fyne.Key0 && name <= fyne.Key9 {
		v.act(action{"Digit", int(name[0] - '0')})
		return
	}
	switch name {
	case fyne.KeyReturn, fyne.KeyEnter, fyne.KeySpace:
		v.press("A")
	case fyne.KeyBackspace:
		v.press("B")
	case fyne.KeyEscape:
		v.press("Cancel")
	case fyne.KeyP:
		v.press("Start")
	case fyne.KeyH:
		v.press("Select")
	default:
		v.press(binding(name))
	}
}

func binding(name fyne.KeyName) string {
	switch name {
	case fyne.KeyF1:
		return "Start"
	case fyne.KeyF2:
		return "Select"
	case fyne.KeyF3:
		return "Start+Select"
	case fyne.KeyZ:
		return "L2"
	}
	return string(name)
}

// The patched mobile driver encodes releases and cancellation as typed presses.
// Virtual pad reports go through this exact receiver, never desktop shortcuts.
func (v *view) mobileKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyF4:
		v.release("B")
	case fyne.KeyF5:
		v.cancelInput()
	case fyne.KeyF6:
		v.release("Left")
	case fyne.KeyF7:
		v.release("Right")
	case fyne.KeyF8:
		v.release("Up")
	case fyne.KeyF9:
		v.release("Down")
	case fyne.KeyF10:
		v.press("L2")
	case fyne.KeyF11:
		v.release("L2")
	default:
		v.press(binding(e.Name))
	}
}
