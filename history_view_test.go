package main

import (
	"testing"
	"time"

	"example.com/android-memory-game/history"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func figureResult(t *testing.T, level, hour, hits int) history.Record {
	t.Helper()
	m := model{catalog: catalog(), difficulty: level}
	finalReview(&m)
	f := m.active.(*figures)
	f.correct, f.perfect = hits, max(0, hits-10)
	r, err := m.completedRecord(time.Date(2025, 4, 15, hour, 0, 0, 0, time.Local))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestHistoryNavigation(t *testing.T) {
	v := keyboardView(t)
	store := history.Journal{Dir: t.TempDir()}
	flush := withStore(t, v, store)
	for i, hits := range []int{4, 15, 18, 12} {
		if err := store.Append(figureResult(t, 1, i, hits)); err != nil {
			t.Fatal(err)
		}
	}
	v.typeKeys(fyne.KeyReturn, fyne.KeyDown, fyne.KeyDown, fyne.KeyReturn)
	checkScreen(t, v, "Loading history…")
	flush()
	checkScreen(t, v, "No results at this level", "Level 1 of 5")
	v.typeKeys(fyne.KeyReturn, fyne.KeyLeft, fyne.KeyRight)
	checkScreen(t, v, "Personal best", "90%", "1 of 4", "15 Apr 25 · 03:00")
	v.typeKeys(fyne.KeyDown, fyne.KeyDown)
	test.Tap(v.onlyTarget(t, action{key: "Down"}))
	checkScreen(t, v, "4 of 4", "15 Apr 25 · 00:00")
	test.Tap(v.onlyTarget(t, action{"Choice", 3}))
	checkScreen(t, v, "4 / 20 shapes correct", "0 / 10 perfect boards", "15 Apr 2025 · 00:00:00")
	v.typeKeys(fyne.KeyRight, fyne.KeyReturn, fyne.KeyEscape)
	checkScreen(t, v, "4 of 4", "Level 2 of 5")
	v.typeKeys(fyne.KeyEscape)
	checkScreen(t, v, "Level 1 of 5", "History")
	if v.model.page != options || v.model.choice != 2 || v.model.difficulty != 0 {
		t.Fatal("history changed the setup selection")
	}
}

func TestHistoryFromResults(t *testing.T) {
	v := testView(t)
	v.model.selected, v.model.difficulty = 1, 3
	flush := withStore(t, v, history.Journal{Dir: t.TempDir()})
	finalReview(&v.model)
	session := v.model.active
	v.press("A")
	v.press("Down")
	v.release("Down")
	v.press("A") // must queue behind the save
	flush()
	flush()
	checkScreen(t, v, "Updating Boxes", "Level 4 of 4", "90%", "1 of 1")
	v.press("A")
	checkScreen(t, v, "27 / 30 boxes correct", "8 / 10 perfect boards")
	v.press("B")
	v.press("Left")
	v.press("B")
	if v.model.page != results || v.model.active != session || v.model.choice != 1 || v.model.difficulty != 3 {
		t.Fatal("lost original score or focus")
	}
	checkScreen(t, v, "27 / 30", "History", "Level 4")
	v.press("A")
	v.press("B")
	v.press("Down")
	v.press("A")
	flush() // stale response
	checkScreen(t, v, "Moving Figures", "Updating Boxes")
}

func TestHistoryUnavailable(t *testing.T) {
	v := testView(t)
	flush := withStore(t, v, history.Journal{})
	v.press("A")
	test.Tap(v.onlyTarget(t, action{"Choice", 2}))
	flush()
	checkScreen(t, v, "History unavailable. Go back and try again.")
	v.press("A")
	v.press("B")
	checkScreen(t, v, "Practice", "Play", "History")
}
