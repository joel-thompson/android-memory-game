package app

import "testing"

func TestChord(t *testing.T) {
	for _, first := range []systemKeyButton{startButton, selectButton} {
		second := startButton | selectButton ^ first
		for _, release := range []systemKeyButton{first, second} {
			var p padInput
			check := func(button systemKeyButton, edge systemKeyEdge, want systemKeyAction) {
				t.Helper()
				if got := p.systemKey(button, edge); got != want {
					t.Fatalf("button %d, edge %d: got %d, want %d", button, edge, got, want)
				}
			}
			check(first, buttonDown, noAction)
			check(first, buttonDown, noAction)
			check(second, buttonDown, startAndSelect)
			check(release, buttonUp, noAction)
			check(release, buttonDown, noAction)
			check(release, buttonCanceled, noAction)
			check((startButton|selectButton)^release, buttonUp, noAction)
			check(startButton, buttonDown, noAction)
			check(startButton, buttonUp, tapStart)
			check(selectButton, buttonDown, noAction)
			check(selectButton, buttonUp, tapSelect)
			check(first, buttonDown, noAction)
			p.focus(false)
			check(second, buttonDown, noAction)
			p.focus(true)
			check(first, buttonUp, noAction)
			check(second, buttonUp, noAction)
			check(first, buttonDown, noAction)
			check(first, buttonCanceled, noAction)
			check(first, buttonUp, noAction)
		}
	}
}
