package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

func (b *boxes) playScreen(v *view) screen {
	prompt, hints := b.prompt(v)
	return b.boardScreen(v, b.tiles(v), prompt, hints)
}

func (b *boxes) resultCard() fyne.CanvasObject {
	return b.scoreCard(b.count, "Boxes correct")
}

func (b *boxes) name(i int) string {
	if i == 0 {
		return "Left"
	}
	if i == b.count-1 {
		return "Right"
	}
	return "Middle"
}

func (u update) sign() string {
	if u.delta < 0 {
		return "−"
	}
	return "+"
}

// Only construct numbers that belong on screen. In particular, hidden cues
// never create a text object for the old value, the new one or earlier cues.
func (b *boxes) tiles(v *view) fyne.CanvasObject {
	var values digits
	var marks [3]bool
	switch b.phase {
	case memorize:
		values = b.start
	case walkthrough, replay:
		values = b.after(b.turn)
	case recall, confirm:
		values = b.guesses
	case reveal:
		values = b.after(b.updates)
		if b.showGuesses {
			values = b.guesses
		}
		_, marks = b.score()
	}
	grid := container.NewGridWithColumns(b.count)
	for i := range b.count {
		text := fmt.Sprint(values[i])
		active := b.turn > 0 && (b.phase == cue || b.phase == walkthrough || b.phase == replay) && b.path[b.turn-1].box == i
		switch {
		case b.phase == cue && active:
			text = b.path[b.turn-1].sign() + "1"
		case b.phase == cue || b.phase == gap:
			text = ""
		case values[i] == blank:
			text = "—"
		}
		tile := b.tile(v, i, text, active)
		var status fyne.CanvasObject = spaceFor(note("Set"))
		if b.phase == reveal {
			mark := incorrectIcon
			if marks[i] {
				mark = correctIcon
			}
			status = icon(mark, 22)
		} else if (b.phase == recall || b.phase == confirm) && b.locked(i) {
			status = note("Set")
		}
		title := label(b.name(i), 17, soft, true)
		grid.Add(inset(3, 0, column(7, container.NewCenter(title), tile, container.NewCenter(status))))
	}
	return column(0, layout.NewSpacer(), grid, layout.NewSpacer())
}

func (b *boxes) tile(v *view, i int, text string, active bool) fyne.CanvasObject {
	focused := b.phase == recall && i == b.cursor
	tile := tileBase(focused)
	tile.SetMinSize(fyne.NewSize(80, 142))
	color := ink
	if active {
		tile.FillColor, tile.StrokeColor, color = lilac, lilac, night
	}
	var middle fyne.CanvasObject
	if text == "" {
		dot := box(tileEdge, 5)
		dot.SetMinSize(fyne.NewSquareSize(10))
		middle = dot
	} else {
		middle = label(text, 46, color, true)
	}
	cell := container.NewStack(tile, container.NewCenter(middle))
	if focused {
		arrow := func(key string) fyne.CanvasObject {
			return v.target(action{key: key}, inset(0, 10, container.NewCenter(icon(arrows[key], 21))))
		}
		cell.Add(container.NewBorder(arrow("Up"), arrow("Down"), nil, nil))
	} else if b.phase == recall && !b.locked(i) {
		return v.target(action{"Box", i}, cell)
	}
	return cell
}

func (b *boxes) prompt(v *view) (fyne.CanvasObject, []hint) {
	center := container.NewCenter
	var prompt fyne.CanvasObject
	var hints []hint
	next := ""
	switch b.phase {
	case recall, confirm:
		detail := "Choose each final digit."
		if b.phase == confirm {
			next, detail = "Done", "Ready to check?"
		}
		prompt = column(12, center(heading("Your answers")), center(note(detail)))
		set := hint{key: "A", text: "Set", alternate: "Done", reserved: b.guesses[b.cursor] == blank}
		if b.phase == confirm {
			set = hint{key: "A", text: "Done", alternate: "Set"}
		}
		hints = []hint{{key: "Left / Right", text: "Box", reserved: b.count-b.entered < 2},
			{key: "Up / Down", text: "Digit", reserved: b.phase == confirm},
			set, {key: "B", text: "Undo", reserved: b.entered == 0}}
	case reveal:
		viewing := "Solution"
		if b.showGuesses {
			viewing = "Your answers"
		}
		hits, _ := b.score()
		prompt = column(14, v.selector(viewing, true, true),
			center(heading(fmt.Sprintf("%d / %d correct", hits, b.count))),
			v.choices(b.choice, b.nextButton(), "Show updates"))
	default:
		prompt = b.updatePrompt()
		next, hints = b.stepButtons(b.updates, "Next update", "Enter answers")
	}
	return v.boardPrompt(prompt, next), hints
}

func (b *boxes) updatePrompt() fyne.CanvasObject {
	center := container.NewCenter
	if b.phase == memorize && !b.practice {
		return studyPrompt(b.secondsLeft, "Updates start automatically.")
	}
	if b.turn == 0 {
		title, detail := "Memorize", "Remember each digit."
		if b.phase == walkthrough || b.phase == replay {
			title, detail = "Starting digits", "Watch one box change."
		}
		return column(10, center(icon(eyeIcon, 44)), center(heading(title)), center(note(detail)))
	}
	line := column(12, center(label(fmt.Sprintf("UPDATE %d OF %d", b.turn, b.updates), 14, lilac, true)))
	if b.phase == walkthrough || b.phase == replay {
		u := b.path[b.turn-1]
		before, after := b.after(b.turn-1), b.after(b.turn)
		line.Add(center(heading(b.name(u.box) + " box")))
		line.Add(center(heading(fmt.Sprintf("%d %s 1 = %d", before[u.box], u.sign(), after[u.box]))))
	} else {
		line.Add(center(heading("Keep track")))
		line.Add(center(note("Change only that box.")))
	}
	return line
}
