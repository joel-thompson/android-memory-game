package main

import (
	"testing"
	"time"
)

func (m *model) key(key string) outcome {
	return m.handle(action{key: key}, startTime)
}

func TestCatalog(t *testing.T) {
	m := model{catalog: catalog()}
	for _, key := range []string{"Up", "Start", "Start+Select", "X", "Y", "B", "L2"} {
		if m.key(key) != ignored {
			t.Fatal(key)
		}
	}
	m.key("Down")
	m.key("A")
	m.key("Down")
	m.key("Right")
	m.key("Select")
	if m.page != help || m.key("Up") != ignored || m.key("Select") != ignored {
		t.Fatal(m)
	}
	m.key("A") // Try example
	if b := m.active.(*boxes); b.phase != walkthrough || b.boxRound != boxExample {
		t.Fatal("expected the fixed Boxes example")
	}
	m.key("B") // Help
	m.key("B") // setup
	if m.page != options || m.choice != 1 || m.difficulty != 1 {
		t.Fatal(m)
	}
	m.key("A")
	b := m.active.(*boxes)
	if b.phase != memorize || !b.practice || b.boxLevel != boxLevels[1] {
		t.Fatal(b)
	}
	m.key("Start")
	m.key("Down")
	m.key("Down")
	m.key("A")
	if m.page != library || m.current().id != "updating-boxes" || m.active != nil {
		t.Fatal(m)
	}
	m.key("Up")
	m.key("A")
	if m.difficulty != 0 || m.choice != 0 {
		t.Fatal("selection leaked")
	}
	m.key("B")
	if m.page != library {
		t.Fatal(m)
	}
}

func TestLibraryChoice(t *testing.T) {
	m := model{catalog: catalog(), difficulty: 4}
	for _, i := range []int{-1, len(m.catalog)} {
		if m.handle(action{"Choice", i}, startTime) != ignored || m.page != library || m.selected != 0 || m.difficulty != 4 {
			t.Fatalf("accepted invalid game %d", i)
		}
	}
	m.handle(action{"Choice", 0}, startTime)
	if m.page != options || m.difficulty != 4 {
		t.Fatal("reopening the selected game lost its level")
	}
	m.key("B")
	m.handle(action{"Choice", 1}, startTime)
	if m.page != options || m.selected != 1 || m.difficulty != 0 || m.choice != 0 {
		t.Fatal("tapping another game should open its first level with Play selected")
	}
}

func TestLibraryHelp(t *testing.T) {
	m := model{catalog: catalog(), difficulty: 3}
	m.selected = 1
	m.key("Select")
	for _, a := range []action{{key: "A"}, {key: "Select"}, {key: "Up"}, {key: "Down"}, {key: "Start"}, {"Choice", 0}} {
		if m.page != libraryHelp || m.handle(a, startTime) != ignored || m.active != nil {
			t.Fatalf("library help accepted %v: %+v", a, m)
		}
	}
	m.key("B")
	if m.page != library || m.selected != 1 || m.difficulty != 3 || m.helpReturn != nil {
		t.Fatal("lost library context", m)
	}
	m.key("A")
	if m.page != options {
		t.Fatal("fresh Open did not work")
	}
}

func TestHelpExample(t *testing.T) {
	for _, from := range []page{options, results} {
		m := model{catalog: catalog(), page: from, difficulty: 4, choice: 1}
		if from == results {
			m.choice = 2 // Return to library, below History
		}
		score := figures{round: round{level: levels[4]}, recallBoard: recallBoard{phase: reveal, boards: boardsPerBlock, correct: 22, perfect: 4}}
		want := score
		if from == results {
			m.active = &score
		}
		before := m
		for _, keys := range [][]string{
			{"A", "B"},                          // leave early
			{"A", "Start", "Down", "Down", "A"}, // exit through Pause
			{"A", "A", "A", "A", "A"},           // finish
		} {
			m.key("Select")
			if m.page != help || m.choice != 0 {
				t.Fatal("Try example should be selected by default")
			}
			m.key("A")
			f, ok := m.active.(*figures)
			if !ok || m.page != playing || f.phase != walkthrough || f.round != example || f.turn != 0 {
				t.Fatal("expected the fixed example regardless of level", f)
			}
			for _, key := range keys {
				m.key(key)
			}
			if m.page != help || m.active != nil || !m.deadline().IsZero() {
				t.Fatalf("%v didn't return to Help: %+v", keys, m)
			}
			m.key("B")
			if m.page != from || m.choice != before.choice || m.difficulty != before.difficulty ||
				m.active != before.active || score != want {
				t.Fatalf("Help lost the caller after %v: %+v", keys, m)
			}
		}
	}
}

func TestPauseClock(t *testing.T) {
	m := model{catalog: catalog()}
	m.begin(false, startTime)
	f := m.active.(*figures)
	// Interrupt each countdown second, cue and gap with 125 ms left.
	const remaining = 125 * time.Millisecond
	for i := range 3 + 2*f.moves {
		at := m.deadline().Add(-remaining)
		want := *f
		m.handle(action{key: "Start"}, at)
		if m.page != paused || !m.deadline().IsZero() || m.key("Select") != ignored {
			t.Fatal("pause didn't stop the timer", m)
		}
		key := "A"
		if i%2 == 0 {
			m.key("Down")
			m.key("Down")
			if m.choice != 2 || m.key("Down") != ignored {
				t.Fatal("expected exit at end of menu")
			}
			key = "B"
		}
		m.pause(at.Add(time.Second)) // focus loss while paused must not reset the clock
		now := at.Add(time.Minute)
		m.handle(action{key: key}, now)
		want.due = want.due.Add(time.Minute)
		if m.page != playing || m.active != f || *f != want {
			t.Fatalf("%s changed the board at step %d: %+v", key, i, f)
		}
		due := now.Add(remaining)
		if m.deadline() != due || f.advance(due.Add(-1)) || !f.advance(due) {
			t.Fatal("resume lost the partial interval", f)
		}
	}
	if f.phase != recall || !m.deadline().IsZero() {
		t.Fatal("didn't reach recall", f)
	}
}

func TestExplicitRestart(t *testing.T) {
	m := model{catalog: catalog()}
	m.begin(false, startTime)
	f := m.active.(*figures)
	f.phase, f.due, f.secondsLeft = confirm, time.Time{}, 0
	f.boards, f.correct, f.perfect = 3, 4, 1
	f.entered, f.guesses = 2, positions{1, 7}
	before := *f
	m.key("Start")
	m.key("Down")
	m.key("B")
	if m.page != playing || *f != before {
		t.Fatal("Back restarted or undid an answer", f)
	}
	m.key("Start")
	m.key("Down")
	now := startTime.Add(time.Hour)
	m.handle(action{key: "A"}, now)
	if m.page != playing || f.phase != memorize || f.start == before.start || f.entered != 0 || f.guesses != (positions{}) {
		t.Fatal("Restart didn't replace just this board", f)
	}
	if f.boards != 3 || f.correct != 4 || f.perfect != 1 || f.due != now.Add(studyTime) || f.secondsLeft != 3 {
		t.Fatal("Restart changed the score or lost study time", f)
	}
}

func TestPauseAndResults(t *testing.T) {
	m := model{catalog: catalog()}
	m.begin(false, startTime)
	f := m.active.(*figures)
	for i := 1; i <= boardsPerBlock; i++ {
		for !m.deadline().IsZero() {
			f.advance(m.deadline())
		}
		final := f.after(f.moves)
		for _, cell := range final[:f.pieces] {
			m.handle(action{"Cell", cell}, startTime)
		}
		m.key("A")
		m.key("Start")
		m.key("A")
		if f.phase != reveal || f.boards != i || f.perfect != i {
			t.Fatal(f)
		}
		m.key("A")
	}
	if m.page != results || f.correct != 20 || m.key("Start") != ignored {
		t.Fatal(m)
	}
	m.key("A")
	if m.page != playing || m.active == f || m.active.(*figures).boards != 0 {
		t.Fatal("play again")
	}
}

func TestBoxesBlock(t *testing.T) {
	m := model{catalog: catalog(), selected: 1, difficulty: 3}
	m.begin(false, startTime)
	b := m.active.(*boxes)
	for i := 1; i <= boardsPerBlock; i++ {
		for !m.deadline().IsZero() {
			b.advance(m.deadline())
		}
		solution := b.after(b.updates)
		for _, d := range solution[:b.count] {
			for range d + 1 {
				m.key("Up")
			}
			m.key("Right")
		}
		if b.boards != i-1 || b.phase != recall || !b.ready() {
			t.Fatal("expected one pending submission", b)
		}
		m.key("A")
		if b.boards != i || b.perfect != i || b.correct != 3*i {
			t.Fatal("wrong total", b)
		}
		m.key("A")
	}
	if m.page != results || b.correct != 30 {
		t.Fatal("expected final results", m)
	}
	m.key("Down")
	m.key("Down")
	score := *b
	for _, path := range [][]string{{"B"}, {"Start", "Down", "Down", "A"}, {"A", "A", "A", "A", "A"}} {
		m.key("Select")
		m.key("A")
		for _, key := range path {
			m.key(key)
		}
		if m.page != help || m.active != nil {
			t.Fatal("example lost Help", path)
		}
		m.key("B")
		if m.page != results || m.choice != 2 || m.active != b || *b != score {
			t.Fatal("example changed results", path)
		}
	}
	m.key("Up")
	m.key("Up")
	m.key("A")
	again := m.active.(*boxes)
	if m.page != playing || again == b || again.boards != 0 || again.boxLevel != b.boxLevel {
		t.Fatal("play again", m)
	}
}

func TestBackFromResults(t *testing.T) {
	f := &figures{recallBoard: recallBoard{boards: boardsPerBlock, correct: 12}}
	m := model{catalog: catalog(), page: results, active: f}
	m.key("Down")
	m.key("Select")
	m.key("B")
	if m.page != results || m.choice != 1 || m.active != f || f.correct != 12 {
		t.Fatal("Back lost results or focus")
	}
	m.key("B")
	if m.page != library || m.active != nil || m.key("B") != ignored {
		t.Fatal("Back from results", m)
	}
}
