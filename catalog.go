package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
)

type challenge struct {
	id, title, category, goal, length string
	cover                             fyne.Resource
	levels                            []string
	rules                             []string
	controls, pauseNote               string
	start                             func(int, bool, time.Time) session
}

type session interface {
	handle(action, time.Time) outcome
	deadline() time.Time
	advance(time.Time) bool
	resume(time.Time)
	playScreen(*view) screen
	resultCard() fyne.CanvasObject
}

func catalog() []challenge {
	var descriptions []string
	for _, l := range levels {
		descriptions = append(descriptions, fmt.Sprintf("%d × %d   ·   %d shapes   ·   %d moves", l.side, l.side, l.pieces, l.moves))
	}
	return []challenge{{
		id: "moving-figures", title: "Moving Figures", category: "SPATIAL MEMORY",
		goal:   "Follow the hidden shapes.\nPlace them where they land.",
		length: "10 boards   ·   2–5 min",
		cover:  figuresCover(), levels: descriptions,
		rules: []string{
			"Remember where each shape starts.",
			"Follow the arrows in your head. Each move is one cell.",
			"Shapes stay on the board and never overlap.",
			"Place each shape, then choose Done. Take your time.",
			"Use Left / Right to compare your picks with the solution.",
		},
		controls:  "D-pad: Move      A: Place / Done      B: Undo      Start: Pause",
		pauseNote: "Unfinished boards restart with a new layout.",
		start: func(level int, practice bool, now time.Time) session {
			return newFigures(level, practice, now)
		},
	}}
}
