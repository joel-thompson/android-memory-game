package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

func (f *figures) playScreen(v *view) screen {
	prompt, hints := f.prompt(v)
	return f.boardScreen(v, f.grid(v), prompt, hints)
}

// In hidden phases there is no shape or answer object in the grid. The only
// tappable cells are those of the current recall prompt.
func (f *figures) grid(v *view) fyne.CanvasObject {
	var visible positions
	n := f.pieces
	switch f.phase {
	case walkthrough, replay:
		visible = f.after(f.turn)
	case memorize:
		visible = f.start
	case reveal:
		visible = f.after(f.moves)
		if f.showGuesses {
			visible = f.guesses
		}
	default:
		n = 0
	}
	grid := container.NewGridWithColumns(f.side)
	for i := 0; i < f.side*f.side; i++ {
		var tokens []fyne.CanvasObject
		for piece, cell := range visible[:n] {
			if cell == i {
				tokens = append(tokens, icon(pieces[piece].art, 10))
			}
		}
		focused := f.phase == recall && i == f.cursor
		if focused {
			tokens = append(tokens, icon(pieces[f.entered].art, 10))
		}
		cell := boardCell(tokens, focused)
		if f.phase == recall {
			cell = v.target(action{"Cell", i}, cell)
		}
		grid.Add(inset(2, 2, cell))
	}
	return container.New(fitSquare{}, grid)
}

func boardCell(tokens []fyne.CanvasObject, focused bool) fyne.CanvasObject {
	tile := tileBase(focused)
	if len(tokens) == 0 {
		dot := box(rgb(0x51547C), 3)
		dot.SetMinSize(fyne.NewSquareSize(5))
		return container.NewStack(tile, container.NewCenter(dot))
	}
	if len(tokens) == 3 {
		top := container.NewGridWithColumns(2, tokens[:2]...)
		bottom := container.New(fitSquare{}, tokens[2])
		return container.NewStack(tile, inset(4, 4, container.NewGridWithRows(2, top, bottom)))
	}
	return container.NewStack(tile, inset(8, 8, container.NewGridWithColumns(len(tokens), tokens...)))
}

func (f *figures) prompt(v *view) (fyne.CanvasObject, []hint) {
	center := container.NewCenter
	var hints []hint
	var prompt fyne.CanvasObject
	var next string
	switch f.phase {
	case recall:
		piece := pieces[f.entered]
		prompt = column(12, center(label(fmt.Sprintf("SHAPE %d OF %d", f.entered+1, f.pieces), 14, lilac, true)),
			center(icon(piece.art, 74)), center(heading("Place "+piece.name)), center(note("Where did it land?")))
		hints = []hint{
			{key: "A", text: "Place", alternate: "Done"},
			{key: "B", text: "Undo", reserved: f.entered == 0},
		}
	case confirm:
		prompt = column(13, center(heading("All placed")), center(note("Ready to check?")))
		next = "Done"
		hints = []hint{{key: "A", text: "Done", alternate: "Place"}, {key: "B", text: "Undo"}}
	case reveal:
		prompt = f.review(v)
	default:
		if f.turn == 0 {
			prompt = f.startPrompt()
		} else {
			prompt = f.instruction()
		}
		next, hints = f.stepButtons(f.moves, "Next move", "Place shapes")
	}
	return v.boardPrompt(prompt, next), hints
}

func (f *figures) startPrompt() fyne.CanvasObject {
	center := container.NewCenter
	if f.phase == memorize && !f.practice {
		return studyPrompt(f.secondsLeft, "Moves start automatically.")
	}
	title, first, second := "Memorize", "Remember where", "each shape starts."
	switch f.phase {
	case walkthrough:
		title, first, second = "Watch the moves", "One cell at a time.", "No overlaps."
	case replay:
		title, first, second = "Starting board", "Step through", "the moves again."
	}
	return column(10, center(icon(eyeIcon, 44)), center(heading(title)), column(1, center(note(first)), center(note(second))))
}

func (f *figures) instruction() *fyne.Container {
	line := column(12, container.NewCenter(label(fmt.Sprintf("MOVE %d OF %d", f.turn, f.moves), 14, lilac, true)))
	if f.phase == gap {
		blank := box(panel, 0)
		blank.SetMinSize(fyne.NewSize(1, 74+12+heading("").MinSize().Height))
		line.Add(blank)
		return line
	}
	m := f.path[f.turn-1]
	piece := pieces[m.piece]
	line.Add(container.NewCenter(row(14, icon(piece.art, 74), icon(arrows[m.direction], 65))))
	line.Add(container.NewCenter(heading(piece.name + " " + m.direction)))
	return line
}

func (f *figures) review(v *view) fyne.CanvasObject {
	viewing := "Solution"
	if f.showGuesses {
		viewing = "Your picks"
	}
	hits, matched := f.score()
	marks := row(10)
	for i, ok := range matched[:f.pieces] {
		mark := incorrectIcon
		if ok {
			mark = correctIcon
		}
		pair := row(3, icon(pieces[i].art, 24), icon(mark, 20))
		marks.Add(container.NewStack(box(edge, 10), inset(7, 4, pair)))
	}
	count := heading(fmt.Sprintf("%d / %d correct", hits, f.pieces))
	return column(10, v.selector(viewing, true, true), container.NewCenter(count),
		container.NewCenter(marks), v.choices(f.choice, f.nextButton(), "Show moves"))
}

func (f *figures) resultCard() fyne.CanvasObject {
	return f.scoreCard(f.pieces, "Shapes correct")
}
