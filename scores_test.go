package main

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"example.com/android-memory-game/history"
)

// Deliver queued UI callbacks explicitly, including after the player navigates away.
func withStore(t *testing.T, v *view, store history.Store) func() {
	t.Helper()
	callbacks := make(chan func(), 16)
	v.store = store
	v.post = func(f func()) { callbacks <- f }
	t.Cleanup(func() {
		if v.pending != nil {
			<-v.pending
		}
	})
	return func() {
		t.Helper()
		select {
		case fn := <-callbacks:
			fn()
		case <-time.After(3 * time.Second):
			t.Fatal("no history response")
		}
	}
}

func finalReview(m *model) {
	m.begin(false, startTime)
	r := recallBoard{phase: reveal, boards: 10, correct: 18, perfect: 8}
	switch s := m.active.(type) {
	case *figures:
		s.cueClock = cueClock{}
		s.recallBoard = r
	case *boxes:
		s.cueClock = cueClock{}
		r.correct = 27
		s.recallBoard = r
	}
}

func TestRecordOnlyOnResults(t *testing.T) {
	for i, difficulty := range []int{2, 3} {
		v := testView(t)
		m := &v.model
		m.selected, m.difficulty = i, difficulty
		store := history.Journal{Dir: t.TempDir()}
		flush := withStore(t, v, store)
		keys := func(seq ...string) {
			for _, k := range seq {
				v.act(action{key: k})
			}
		}
		finalReview(m)
		keys("Down", "A", "A", "B", "Start", "Down", "A") // replay then discard
		keys("A", "Select", "A", "B", "B", "Down", "A", "Start", "Down", "A", "Start", "Down", "Down", "A")
		if m.page != library || v.pending != nil {
			t.Fatal("practice, restart, example or discarded run saved")
		}
		finalReview(m)
		keys("A")
		flush()
		if m.page != results || m.saving != nil {
			t.Fatal("didn't finish saving")
		}
		v.refresh()
		before := v.pending
		keys("Select", "A", "B", "B")
		if v.pending != before || m.page != results {
			t.Fatal("help replayed completion")
		}
		keys("A")
		switch s := m.active.(type) {
		case *figures:
			s.recallBoard = recallBoard{phase: reveal, boards: 10}
		case *boxes:
			s.recallBoard = recallBoard{phase: reveal, boards: 10}
		}
		keys("A")
		flush()
		rows, bad, err := store.Load(m.current().id)
		if err != nil || bad != 0 || len(rows) != 2 || rows[0].ID == rows[1].ID {
			t.Fatal(rows, err)
		}
		var settings map[string]int
		var got recallMetrics
		if json.Unmarshal(rows[0].Settings, &settings) != nil || json.Unmarshal(rows[0].Metrics, &got) != nil ||
			got != (recallMetrics{18 + i*9, 20 + i*10, 8, 10}) || settings[[]string{"moves", "updates"}[i]] != 6 ||
			rows[0].LevelID != m.current().condition(difficulty).level || rows[0].Mode != "play" {
			t.Fatal(rows[0], got, settings)
		}
	}
}

type delayedStore struct {
	history.Store
	writes chan history.Record
}

func (s delayedStore) Append(r history.Record) error {
	s.writes <- r
	return errors.New("storage full")
}

func TestDelayedSaveAndRetry(t *testing.T) {
	v := testView(t)
	writes := make(chan history.Record)
	flush := withStore(t, v, delayedStore{writes: writes})
	finalReview(&v.model)
	v.press("A")
	checkScreen(t, v, "Saving…", "Play again")
	first := <-writes
	flush()
	checkScreen(t, v, "Result not saved", "Retry save")
	v.press("Start")
	v.press("A") // play again while retry is blocked
	if (<-writes).ID != first.ID {
		t.Fatal("retry changed the record ID")
	}
	flush()
	if v.model.saving != nil || v.model.page != playing {
		t.Fatal("stale failure changed the new game")
	}
}
