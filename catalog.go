package main

import (
	"fmt"
	"image"
	"time"

	"example.com/android-memory-game/history"
	"fyne.io/fyne/v2"
)

type controlRef struct {
	key, text string
}

type controlRow struct {
	context string
	keys    []controlRef
}

type challenge struct {
	id, title, category, goal, length string
	cover, thumbnail                  image.Image
	levels                            []string
	rules                             []string
	controls, keyboardControls        []controlRow
	playDetail, practiceDetail        string
	start                             func(int, bool, time.Time) session
	example                           func() session
	condition                         func(int) condition
	summarize                         func([]history.Record) levelHistory
}

type session interface {
	handle(action, time.Time) outcome
	deadline() time.Time
	advance(time.Time) bool
	resume(pausedFor time.Duration)
	canRestart() bool
	restart(time.Time)
	playScreen(*view) screen
	pauseInfo() pauseInfo
	resultCard() fyne.CanvasObject
	metrics() any
}

func catalog() []challenge {
	return []challenge{figuresChallenge(), boxesChallenge()}
}

func recallControls(cues, compare string, entry ...controlRef) []controlRow {
	return []controlRow{
		{"Menus", []controlRef{{"Up / Down", "Choose"}, {"A", "Confirm"}, {"B", "Back"}}},
		{"Setup", []controlRef{{"Left / Right", "Level"}, {"Select", "How to play"}}},
		{cues, []controlRef{{"A", "Step in Practice, the example or replay"}}},
		{"Recall", entry},
		{"Review", []controlRef{{"Left / Right", compare}}},
		{"Pause", []controlRef{{"Start", "Pause"}, {"B", "Resume"}}},
		{"History", []controlRef{{"Left / Right", "Level"}, {"A", "Details"}, {"Start", "Clear…"}}},
	}
}

func keyboardRecallControls(compare string, entry ...controlRow) []controlRow {
	rows := []controlRow{
		{"Menus", []controlRef{{"Up / Down", "Choose"}, {"Enter", "Confirm"}, {"Esc", "Back"}}},
		{"Setup", []controlRef{{"Left / Right", "Level"}, {"H", "Help"}}},
		{"Steps", []controlRef{{"Enter / Space", "Advance"}, {"Esc", "Leave example or replay"}}},
	}
	rows = append(rows, entry...)
	return append(rows,
		controlRow{"Review", []controlRef{{"Left / Right", compare}}},
		controlRow{"Pause", []controlRef{{"P", "Pause"}, {"Esc", "Pause play / resume"}}},
		controlRow{"History", []controlRef{{"Left / Right", "Level"}, {"Enter", "Details"}, {"P", "Clear…"}}})
}

func figuresChallenge() challenge {
	var descriptions []string
	for _, l := range levels {
		descriptions = append(descriptions, fmt.Sprintf("%d × %d   ·   %d shapes   ·   %d moves", l.side, l.side, l.pieces, l.moves))
	}
	return challenge{
		condition: figuresCondition, summarize: recallHistory("shapes"),
		id: "moving-figures", title: "Moving Figures", category: "SPATIAL MEMORY",
		goal:           "Track where the shapes land.",
		length:         fmt.Sprintf("%d boards   ·   2–5 min", boardsPerBlock),
		playDetail:     fmt.Sprintf("Timed · %d boards", boardsPerBlock),
		practiceDetail: "Self-paced · Unscored",
		cover:          figuresCover, thumbnail: figuresThumbnail, levels: descriptions,
		rules: []string{
			"Memorize the starting cells before the shapes disappear.",
			fmt.Sprintf("In Play, moves start after %d seconds. Practice is untimed.", studyTime/time.Second),
			"Follow each arrow one cell. No wrapping or overlaps.",
			"Place each shape at its final cell, then choose Done.",
		},
		controls: recallControls("Moves", "Compare picks",
			controlRef{"D-pad", "Move"}, controlRef{"A", "Place"}, controlRef{"B", "Undo"}),
		keyboardControls: keyboardRecallControls("Compare picks",
			controlRow{"Recall", []controlRef{{"Arrows", "Move"}, {"Enter", "Place"}, {"Backspace", "Undo"}}}),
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
		condition: boxesCondition, summarize: recallHistory("boxes"),
		id: "updating-boxes", title: "Updating Boxes", category: "NUMBER MEMORY",
		goal:           "Keep a running total in each box.",
		length:         fmt.Sprintf("%d boards   ·   2–5 min", boardsPerBlock),
		playDetail:     fmt.Sprintf("Timed · %d boards", boardsPerBlock),
		practiceDetail: "Self-paced · Unscored",
		cover:          boxesCover, thumbnail: boxesThumbnail, levels: descriptions,
		rules: []string{
			"Remember the digit in each box before it disappears.",
			fmt.Sprintf("In Play, updates start after %d seconds. Practice is untimed.", boxStudyTime/time.Second),
			"Add or subtract 1 in the lit box only. Totals stay in 0–9.",
			"Digits can repeat. Fill every box, then press Submit choices.",
		},
		controls: recallControls("Updates", "Compare answers",
			controlRef{"Left / Right", "Box"}, controlRef{"Up / Down", "Digit"},
			controlRef{"A", "Next / submit"}, controlRef{"B", "Previous"}),
		keyboardControls: keyboardRecallControls("Compare answers",
			controlRow{"Recall", []controlRef{{"Left / Right", "Box"}, {"Up / Down", "Cycle"}, {"0–9", "Type digit"}}},
			controlRow{"Answers", []controlRef{{"Enter", "Next / submit"}, {"Backspace", "Previous"}}}),
		example: func() session { return &boxes{boxRound: boxExample, recallBoard: recallBoard{phase: walkthrough}} },
		start: func(level int, practice bool, now time.Time) session {
			return newBoxes(level, practice, now)
		},
	}
}
