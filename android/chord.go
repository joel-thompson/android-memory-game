package app

type systemKeyButton uint8

const (
	startButton systemKeyButton = 1 << iota
	selectButton
)

type systemKeyEdge uint8

const (
	buttonDown systemKeyEdge = iota
	buttonUp
	buttonCanceled
)

type systemKeyAction uint8

const (
	noAction systemKeyAction = iota
	tapStart
	tapSelect
	startAndSelect
)

type buttonChord struct {
	held systemKeyButton
	used bool
}

// Defer taps until release: either button can be the first half of the chord.
func (p *padInput) systemKey(button systemKeyButton, edge systemKeyEdge) systemKeyAction {
	if p.unfocused {
		return noAction
	}
	chord := &p.chord
	if edge == buttonDown {
		chord.held |= button
		if chord.held == startButton|selectButton && !chord.used {
			chord.used = true
			return startAndSelect
		}
		return noAction
	}

	if chord.held&button == 0 {
		return noAction // stray release, including one after focus loss
	}
	chord.held &^= button
	if chord.used {
		// Re-pressing one button while the other stays down is the same chord.
		chord.used = chord.held != 0
		return noAction
	}
	if edge == buttonCanceled {
		return noAction
	}
	if button == startButton {
		return tapStart
	}
	return tapSelect
}
