package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

func (r *recallBoard) boardStatus(difficulty int) string {
	if r.phase == walkthrough {
		return "Example"
	}
	if r.practice {
		return fmt.Sprintf("Practice    ·    Level %d    ·    Unscored", difficulty+1)
	}
	board := r.boards
	if r.canRestart() {
		board++
	}
	return fmt.Sprintf("Level %d    ·    Board %d / %d", difficulty+1, board, boardsPerBlock)
}

func (r *recallBoard) pauseInfo(difficulty int) pauseInfo {
	p := pauseInfo{status: r.boardStatus(difficulty), leave: "Return to library"}
	if r.phase == walkthrough {
		p.restart, p.leave = "Restart example", "Return to Help"
		return p
	}
	if !r.practice {
		p.leave, p.warning = "End run and return to library", "Leaving discards your score."
	}
	if r.canRestart() {
		p.restart, p.note = "Restart board", "Restarting gives you a new board."
	}
	return p
}

func (r *recallBoard) boardScreen(v *view, field, prompt fyne.CanvasObject, hints []hint) screen {
	m := &v.model
	status := r.boardStatus(m.difficulty)
	if r.phase == replay {
		status = "Replay"
	}
	width := box(panel, 0)
	width.SetMinSize(fyne.NewSize(221, 1))
	card := surface(inset(12, 12, container.NewStack(width, prompt)))
	body := container.NewBorder(nil, nil, nil, card, inset(7, 0, field))
	return screen{m.current().title, status, body, append(hints, hint{key: "Start", text: "Pause"})}
}

func (r *recallBoard) nextButton() string {
	switch {
	case r.practice:
		return "Try another"
	case r.boards == boardsPerBlock:
		return "Results"
	default:
		return "Next board"
	}
}

// Center the prompt in the space above the fixed action row.
func (v *view) boardPrompt(prompt fyne.CanvasObject, next string) fyne.CanvasObject {
	content := column(12, layout.NewSpacer(), prompt, layout.NewSpacer())
	if next != "" {
		content.Add(v.button(next, "", true, action{key: "A"}))
	}
	return content
}

func (r *recallBoard) stepButtons(count int, next, answer string) (string, []hint) {
	var hints []hint
	switch r.phase {
	case walkthrough:
		answer = "Return to Help"
		hints = []hint{{key: "B", text: "Help"}}
	case replay:
		answer = "Return to review"
		hints = []hint{{key: "B", text: "Review"}}
	default:
		if !r.practice {
			return "", nil
		}
	}
	if r.turn == count {
		next = answer
	}
	return next, hints
}

func studyPrompt(seconds int, detail string) fyne.CanvasObject {
	center := container.NewCenter
	digit := label(fmt.Sprint(seconds), 22, mint, false)
	digit.TextStyle.Monospace = true
	digit.Alignment = fyne.TextAlignCenter
	return column(10, center(icon(eyeIcon, 44)), center(heading("Memorize")),
		digit, center(note(detail)))
}

func (r *recallBoard) scoreCard(total int, title string) fyne.CanvasObject {
	return column(7, container.NewCenter(icon(starIcon, 44)),
		container.NewCenter(label(fmt.Sprintf("%d / %d", r.correct, r.boards*total), 40, mint, true)),
		container.NewCenter(note(title)),
		container.NewCenter(badge(fmt.Sprintf("%d / %d perfect boards", r.perfect, r.boards))))
}
