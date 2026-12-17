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
	return []challenge{figuresChallenge(), boxesChallenge()}
}

func recallControls(cues, compare string, entry ...hint) []controlRow {
	return []controlRow{
		{"Menus", []hint{{key: "Up / Down", text: "Choose"}, {key: "A", text: "Confirm"}, {key: "B", text: "Back"}}},
		{"Setup", []hint{{key: "Left / Right", text: "Level"}, {key: "Select", text: "How to play"}}},
		{cues, []hint{{key: "A", text: "Step in Practice, the example or replay"}}},
		{"Recall", entry},
		{"Review", []hint{{key: "Left / Right", text: compare}}},
		{"Pause", []hint{{key: "Start", text: "Pause"}, {key: "B", text: "Resume"}}},
	}
}

func figuresChallenge() challenge {
	var descriptions []string
	for _, l := range levels {
		descriptions = append(descriptions, fmt.Sprintf("%d × %d   ·   %d shapes   ·   %d moves", l.side, l.side, l.pieces, l.moves))
	}
	return challenge{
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
		controls: recallControls("Moves", "Compare picks",
			hint{key: "D-pad", text: "Move"}, hint{key: "A", text: "Place"}, hint{key: "B", text: "Undo"}),
		example: func() session { return &figures{round: example, recallBoard: recallBoard{phase: walkthrough}} },
		start: func(level int, practice bool, now time.Time) session {
			return newFigures(level, practice, now)
		},
	}
}

func boxesChallenge() challenge {
	var descriptions []string
	for _, l := range boxLevels {
		descriptions = append(descriptions, fmt.Sprintf("%d boxes   ·   %d updates   ·   ±1", l.count, l.updates))
	}
	return challenge{
		id: "updating-boxes", title: "Updating Boxes", category: "NUMBER MEMORY",
		goal:           "Track the hidden numbers.\nEnter each final digit.",
		length:         fmt.Sprintf("%d boards   ·   2–5 min", boardsPerBlock),
		playDetail:     fmt.Sprintf("Timed · %d boards", boardsPerBlock),
		practiceDetail: "Self-paced · Unscored",
		cover:          boxesCover, levels: descriptions,
		rules: []string{
			"Remember the digit in each box before it disappears.",
			fmt.Sprintf("In Play, updates start after %d seconds. Practice is untimed.", boxStudyTime/time.Second),
			"Add or subtract 1 in the lit box only. Totals stay in 0–9.",
			"Set each final digit, then choose Done. Digits can repeat.",
		},
		controls: recallControls("Updates", "Compare answers",
			hint{key: "Left / Right", text: "Box"}, hint{key: "Up / Down", text: "Digit"},
			hint{key: "A", text: "Set"}, hint{key: "B", text: "Undo"}),
		example: func() session { return &boxes{boxRound: boxExample, recallBoard: recallBoard{phase: walkthrough}} },
		start: func(level int, practice bool, now time.Time) session {
			return newBoxes(level, practice, now)
		},
	}
}
