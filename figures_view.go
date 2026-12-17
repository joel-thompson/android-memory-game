package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

func (f *figures) boardStatus(difficulty int) string {
	if f.phase == walkthrough {
		return "Example"
	}
	if f.practice {
		return fmt.Sprintf("Practice    ·    Level %d    ·    Unscored", difficulty+1)
	}
	board := f.boards
	if f.canRestart() {
		board++
	}
	return fmt.Sprintf("Level %d    ·    Board %d / %d", difficulty+1, board, boardsPerBlock)
}

func (f *figures) pauseInfo(difficulty int) pauseInfo {
	p := pauseInfo{status: f.boardStatus(difficulty), leave: "Return to library"}
	if f.phase == walkthrough {
		p.restart, p.leave = "Restart example", "Return to Help"
		return p
	}
	if !f.practice {
		p.leave, p.warning = "End run and return to library", "Leaving discards your score."
	}
	if f.canRestart() {
		p.restart, p.note = "Restart board", "Restarting gives you a new layout."
	}
	return p
}

func (f *figures) playScreen(v *view) screen {
	m := &v.model
	status := f.boardStatus(m.difficulty)
	if f.phase == replay {
		status = "Replay"
	}
	prompt, hints := f.prompt(v)
	width := box(panel, 0)
	width.SetMinSize(fyne.NewSize(221, 1))
	card := surface(inset(12, 12, container.NewStack(width, prompt)))
	body := container.NewBorder(nil, nil, nil, card, inset(7, 0, f.grid(v)))
	return screen{m.current().title, status, body, append(hints, hint{key: "Start", text: "Pause"})}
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
	tile := box(tileFill, 14)
	tile.StrokeWidth, tile.StrokeColor = 1, tileEdge
	if focused {
		tile.FillColor = rgb(0x334260)
		tile.StrokeColor, tile.StrokeWidth = mint, 3
	}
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
		if f.practice || f.phase == replay || f.phase == walkthrough {
			next = "Next move"
			if f.turn == f.moves {
				switch f.phase {
				case walkthrough:
					next = "Return to Help"
				case replay:
					next = "Return to review"
				default:
					next = "Place shapes"
				}
			}
			switch f.phase {
			case walkthrough:
				hints = []hint{{key: "B", text: "Help"}}
			case replay:
				hints = []hint{{key: "B", text: "Review"}}
			}
		}
	}
	// Center the prompt in the space above the fixed action row.
	content := column(12, layout.NewSpacer(), prompt, layout.NewSpacer())
	if next != "" {
		content.Add(v.button(next, "", true, action{key: "A"}))
	}
	return content, hints
}

func (f *figures) startPrompt() *fyne.Container {
	center := container.NewCenter
	if f.phase == memorize && !f.practice {
		digit := label(fmt.Sprint(f.secondsLeft), 22, mint, false)
		digit.TextStyle.Monospace = true
		digit.Alignment = fyne.TextAlignCenter
		return column(10, center(icon(eyeIcon, 44)), center(heading("Memorize")),
			digit, center(note("Moves start automatically.")))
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
		blank := canvas.NewRectangle(panel)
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
	viewing, next := "Solution", "Next board"
	if f.showGuesses {
		viewing = "Your picks"
	}
	if f.boards == boardsPerBlock {
		next = "Results"
	}
	if f.practice {
		next = "Try another"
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
		container.NewCenter(marks), v.choices(f.choice, next, "Show moves"))
}

func (f *figures) resultCard() fyne.CanvasObject {
	return column(7, container.NewCenter(icon(starIcon, 44)),
		container.NewCenter(label(fmt.Sprintf("%d / %d", f.correct, f.boards*f.pieces), 40, mint, true)),
		container.NewCenter(note("Shapes correct")),
		container.NewCenter(badge(fmt.Sprintf("%d / %d perfect boards", f.perfect, f.boards))))
}
