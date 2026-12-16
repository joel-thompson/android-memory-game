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
	second := m.current()
	second.id = "second"
	m.catalog = append(m.catalog, second)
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
	if m.page != help || m.key("Down") != ignored || m.key("Select") != ignored {
		t.Fatal(m)
	}
	m.key("B")
	if m.page != options || m.choice != 1 || m.difficulty != 1 {
		t.Fatal(m)
	}
	m.key("A")
	f := m.active.(*figures)
	if f.phase != walkthrough || f.load != levels[1] {
		t.Fatal(f)
	}
	m.key("Start")
	m.key("Down")
	m.key("A")
	if m.page != library || m.current().id != "second" || m.active != nil {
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

func TestPauseAndResults(t *testing.T) {
	m := model{catalog: catalog()}
	m.key("A")
	m.key("A")
	f := m.active.(*figures)
	if m.deadline() != startTime.Add(studyTime) {
		t.Fatal(f)
	}
	before := f.start
	m.key("Start")
	if m.page != paused || !m.deadline().IsZero() || m.key("B") != ignored {
		t.Fatal(m)
	}
	m.handle(action{key: "A"}, startTime.Add(time.Minute))
	if before == f.start || m.deadline() != startTime.Add(time.Minute+studyTime) {
		t.Fatal("didn't restart")
	}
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
