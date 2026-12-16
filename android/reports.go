package app

// Controller receives decoded reports in order. The caller serializes access
// and delivers Emit's typed key names to the mobile canvas (or the playtest).
type Controller struct {
	pad   padInput
	faces map[string]bool
	Emit  func(string)
}

type KeyReport struct {
	Button                 string
	Down, Repeat, Canceled bool
}

func (c *Controller) Focus(focused bool) {
	c.pad.focus(focused)
	if !focused {
		clear(c.faces)
		c.Emit("F5")
	}
}

// Motion always samples all three axes, with the modifier before directions.
func (c *Controller) Motion(x, y, trigger float32) {
	c.pad.motion(trigger, x, y, c.emitL2, c.emitDirection)
}

// Cancel just the joystick sources. A key may still be holding an axis.
func (c *Controller) CancelMotion() {
	c.Motion(0, 0, 0)
}

var arrows = [...]string{"Left", "Right", "Up", "Down"}
var releases = [...]string{"F6", "F7", "F8", "F9"}

func (c *Controller) emitDirection(d padDirection, pressed bool) {
	if c.pad.unfocused {
		return
	}
	if pressed {
		c.Emit(arrows[d])
	} else {
		c.Emit(releases[d])
	}
}

func (c *Controller) emitL2(pressed bool) {
	if c.pad.unfocused {
		return
	}
	if pressed {
		c.Emit("F10")
	} else {
		c.Emit("F11")
	}
}

func (c *Controller) Key(k KeyReport) {
	if k.Down && k.Repeat {
		return
	}
	switch k.Button {
	case "Start", "Select":
		c.systemKey(k)
	case "L2":
		c.pad.l2.button(k.Down, c.emitL2)
	case "A", "B", "X", "Y":
		if c.pad.unfocused || c.faces[k.Button] == k.Down {
			return
		}
		if c.faces == nil {
			c.faces = make(map[string]bool)
		}
		c.faces[k.Button] = k.Down
		if k.Down {
			c.Emit(k.Button)
		} else if k.Button == "B" {
			// B has a dedicated release message for apps with hold actions.
			if k.Canceled {
				c.Emit("F5")
			} else {
				c.Emit("F4")
			}
		}
	default:
		for d, name := range arrows {
			if name == k.Button {
				c.pad.directions.edge(padDirection(d), keySource, k.Down, c.emitDirection)
				return
			}
		}
	}
}

func (c *Controller) systemKey(k KeyReport) {
	button := startButton
	if k.Button == "Select" {
		button = selectButton
	}
	edge := buttonUp
	if k.Down {
		edge = buttonDown
	} else if k.Canceled {
		edge = buttonCanceled
	}
	switch c.pad.systemKey(button, edge) {
	case tapStart:
		c.Emit("F1")
	case tapSelect:
		c.Emit("F2")
	case startAndSelect:
		c.Emit("F3")
	}
}
