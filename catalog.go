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
	controls                          [][]hint
	playDetail, practiceDetail        string
	start                             func(int, bool, time.Time) session
	example                           func() session
}

type session interface {
	handle(action, time.Time) outcome
	deadline() time.Time
	advance(time.Time) bool
	resume(pausedFor time.Duration)
	canRestart() bool
	restart(time.Time)
	playScreen(*view) screen
	pauseInfo(difficulty int) pauseInfo
	resultCard() fyne.CanvasObject
}

func catalog() []challenge {
	var descriptions []string
	for _, l := range levels {
		descriptions = append(descriptions, fmt.Sprintf("%d × %d   ·   %d shapes   ·   %d moves", l.side, l.side, l.pieces, l.moves))
	}
	return []challenge{{
		id: "moving-figures", title: "Moving Figures", category: "SPATIAL MEMORY",
		goal:           "Follow the hidden shapes.\nPlace them where they land.",
		length:         fmt.Sprintf("%d boards   ·   2–5 min", boardsPerBlock),
		playDetail:     fmt.Sprintf("Timed · %d boards", boardsPerBlock),
		practiceDetail: "Self-paced · Unscored",
		cover:          figuresCover, levels: descriptions,
		rules: []string{
			"Memorize the starting cells before the shapes disappear.",
			fmt.Sprintf("Play: %d seconds to study. Practice and example: A to step.", studyTime/time.Second),
			"Follow each arrow one cell. No wrapping or overlaps.",
			"Place each shape at its final cell, then choose Done.",
		},
		controls: [][]hint{
			{{key: "Up / Down", text: "Choose"}, {key: "Left / Right", text: "Level / compare"}, {key: "D-pad", text: "Move"}},
			{{key: "A", text: "Confirm / place"}, {key: "B", text: "Back / resume / undo"}, {key: "Start", text: "Pause"}},
		},
		example: func() session { return &figures{round: example, phase: walkthrough} },
		start: func(level int, practice bool, now time.Time) session {
			return newFigures(level, practice, now)
		},
	}}
}
