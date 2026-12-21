package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

func (b *boxes) playScreen(v *view) screen {
	return b.boardScreen(v, b.tiles(v), b.prompt(v))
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
		} else if b.phase == recall && b.locked(i) {
			status = note("Set")
		}
		title := label(b.name(i), 17, soft, true)
		grid.Add(inset(3, 0, column(7, container.NewCenter(title), tile, container.NewCenter(status))))
	}
	return column(0, layout.NewSpacer(), grid, layout.NewSpacer())
}

// Only the blank face stretches. Keep the usual mint ring for digit entry.
func boxFace(focused, active bool) fyne.CanvasObject {
	size := fyne.NewSize(80, 142)
	if focused {
		focus := tileBase(true)
		focus.SetMinSize(size)
		return focus
	}
	face := quietBox
	if active {
		face = litBox
	}
	art := canvas.NewImageFromImage(face)
	art.SetMinSize(size)
	return art
}

func (b *boxes) tile(v *view, i int, text string, active bool) fyne.CanvasObject {
	focused := b.phase == recall && i == b.cursor
	var middle fyne.CanvasObject
	if text == "" {
		dot := box(tileEdge, 5)
		dot.SetMinSize(fyne.NewSquareSize(10))
		middle = dot
	} else {
		color := ink
		if active {
			color = night
		}
		middle = label(text, 46, color, true)
	}
	cell := container.NewStack(boxFace(focused, active), container.NewCenter(middle))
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

func (b *boxes) prompt(v *view) boardPrompt {
	switch b.phase {
	case recall:
		var p boardPrompt
		if b.guesses[b.cursor] == blank {
			p.cue = container.NewCenter(heading("Your answers"))
		} else {
			p.primary = "Set digit"
		}
		if b.entered > 0 {
			p.back = "Undo"
		}
		return p
	case confirm:
		return boardPrompt{primary: "Done", back: "Undo"}
	case reveal:
		viewing := "Solution"
		if b.showGuesses {
			viewing = "Your answers"
		}
		hits, _ := b.score()
		review := column(14, v.selector(viewing, true, true),
			container.NewCenter(heading(fmt.Sprintf("%d / %d correct", hits, b.count))),
			v.choices(b.choice, b.nextButton(), "Show updates"))
		return boardPrompt{cue: review}
	default:
		return b.stepPrompt(b.updatePrompt(), b.updates, "Next update", "Enter answers")
	}
}

func (b *boxes) updatePrompt() fyne.CanvasObject {
	if b.turn == 0 {
		return b.startPrompt(b.secondsLeft)
	}
	line := column(12, container.NewCenter(label(fmt.Sprintf("Update %d / %d", b.turn, b.updates), 16, lilac, true)))
	if b.phase == walkthrough || b.phase == replay {
		u := b.path[b.turn-1]
		before, after := b.after(b.turn-1), b.after(b.turn)
		line.Add(container.NewCenter(heading(fmt.Sprintf("%d %s 1 = %d", before[u.box], u.sign(), after[u.box]))))
	}
	return line
}
