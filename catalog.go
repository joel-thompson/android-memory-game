package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
)

type controlRow struct {
	context string
	keys    []hint
}

type challenge struct {
	id, title, category, goal, length string
	cover                             fyne.Resource
	levels                            []string
	rules                             []string
	controls                          []controlRow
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
			fmt.Sprintf("In Play, moves start after %d seconds. Practice is untimed.", studyTime/time.Second),
			"Follow each arrow one cell. No wrapping or overlaps.",
			"Place each shape at its final cell, then choose Done.",
		},
		controls: []controlRow{
			{"Menus", []hint{{key: "Up / Down", text: "Choose"}, {key: "A", text: "Confirm"}, {key: "B", text: "Back"}}},
			{"Setup", []hint{{key: "Left / Right", text: "Level"}, {key: "Select", text: "How to play"}}},
			{"Moves", []hint{{key: "A", text: "Step in Practice, the example or replay"}}},
			{"Recall", []hint{{key: "D-pad", text: "Move"}, {key: "A", text: "Place"}, {key: "B", text: "Undo"}}},
			{"Review", []hint{{key: "Left / Right", text: "Compare picks"}}},
			{"Pause", []hint{{key: "Start", text: "Pause"}, {key: "B", text: "Resume"}}},
		},
		example: func() session { return &figures{round: example, phase: walkthrough} },
		start: func(level int, practice bool, now time.Time) session {
			return newFigures(level, practice, now)
		},
	}}
}
