package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

func (r *recallBoard) boardStatus() string {
	if r.phase == walkthrough {
		return "Example"
	}
	if r.practice {
		return "Practice"
	}
	board := r.boards
	if r.canRestart() {
		board++
	}
	return fmt.Sprintf("Board %d / %d", board, boardsPerBlock)
}

func (r *recallBoard) pauseInfo() pauseInfo {
	p := pauseInfo{status: r.boardStatus(), leave: "Return to library"}
	if r.phase == walkthrough {
		p.restart, p.leave = "Restart example", "Return to Help"
		return p
	}
	if !r.practice {
		p.leave, p.warning = "End run and return to library", "Leaving discards your score."
	}
	if r.canRestart() {
		p.restart = "Restart board"
	}
	return p
}

// One task at a time. The primary action is the button, never a second
// footer shortcut. Back is only advertised when it has a special meaning.
type boardPrompt struct {
	cue           fyne.CanvasObject
	primary, back string
}

func (p boardPrompt) content(v *view) fyne.CanvasObject {
	if p.primary == "" {
		return column(0, layout.NewSpacer(), p.cue, layout.NewSpacer())
	}
	button := v.button(p.primary, "", true, action{key: "A"})
	if p.cue == nil {
		return container.NewCenter(button)
	}
	return column(12, layout.NewSpacer(), p.cue, layout.NewSpacer(), button)
}

func (r *recallBoard) boardScreen(v *view, field fyne.CanvasObject, prompt boardPrompt) screen {
	status := r.boardStatus()
	if r.phase == replay {
		status = "Replay"
	}
	width := box(panel, 0)
	width.SetMinSize(fyne.NewSize(221, 1))
	card := surface(inset(12, 12, container.NewStack(width, prompt.content(v))))
	body := container.NewBorder(nil, nil, nil, card, inset(7, 0, field))
	var shortcuts []shortcut
	if v.keyboard && r.phase == reveal {
		shortcuts = append(shortcuts, shortcut{"A", "Confirm"})
	}
	if prompt.back != "" {
		shortcuts = append(shortcuts, shortcut{"B", prompt.back})
	}
	shortcuts = append(shortcuts, shortcut{"Start", "Pause"})
	return screen{title: v.model.current().title, body: body, status: status, shortcuts: shortcuts}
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

func (r *recallBoard) stepPrompt(cue fyne.CanvasObject, count int, next, answer string) boardPrompt {
	p := boardPrompt{cue: cue}
	switch r.phase {
	case walkthrough:
		answer, p.back = "Return to Help", "Help"
	case replay:
		answer, p.back = "Return to review", "Review"
	default:
		if !r.practice {
			return p
		}
	}
	if r.turn == count {
		p.primary, p.back = answer, ""
	} else {
		p.primary = next
	}
	return p
}

func (r *recallBoard) startPrompt(seconds int) fyne.CanvasObject {
	title := "Memorize"
	if r.phase == walkthrough || r.phase == replay {
		title = "Starting board"
	}
	prompt := column(10, container.NewCenter(icon(eyeIcon, 44)), container.NewCenter(heading(title)))
	if r.phase == memorize && !r.practice {
		digit := label(fmt.Sprint(seconds), 22, mint, false)
		digit.TextStyle.Monospace = true
		digit.Alignment = fyne.TextAlignCenter
		prompt.Add(digit)
	}
	return prompt
}

func (r *recallBoard) scoreCard(total int, title string) fyne.CanvasObject {
	return column(7, container.NewCenter(icon(starIcon, 44)),
		container.NewCenter(label(fmt.Sprintf("%d / %d", r.correct, r.boards*total), 40, mint, true)),
		container.NewCenter(note(title)),
		container.NewCenter(badge(fmt.Sprintf("%d / %d perfect boards", r.perfect, r.boards))))
}
