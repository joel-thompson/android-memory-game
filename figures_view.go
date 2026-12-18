package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

func (f *figures) playScreen(v *view) screen {
	return f.boardScreen(v, f.grid(v), f.prompt(v))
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

func (f *figures) prompt(v *view) boardPrompt {
	switch f.phase {
	case recall:
		piece := pieces[f.entered]
		p := boardPrompt{cue: container.NewCenter(icon(piece.art, 74)), primary: "Place " + piece.name}
		if f.entered > 0 {
			p.back = "Undo"
		}
		return p
	case confirm:
		return boardPrompt{primary: "Done", back: "Undo"}
	case reveal:
		return boardPrompt{cue: f.review(v)}
	default:
		return f.stepPrompt(f.instruction(), f.moves, "Next move", "Place shapes")
	}
}

func (f *figures) instruction() fyne.CanvasObject {
	if f.turn == 0 {
		return f.startPrompt(f.secondsLeft)
	}
	line := column(12, container.NewCenter(label(fmt.Sprintf("Move %d / %d", f.turn, f.moves), 16, lilac, true)))
	if f.phase == gap {
		blank := box(panel, 0)
		blank.SetMinSize(fyne.NewSize(1, 74))
		line.Add(blank)
		return line
	}
	m := f.path[f.turn-1]
	line.Add(container.NewCenter(row(14, icon(pieces[m.piece].art, 74), icon(arrows[m.direction], 65))))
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
