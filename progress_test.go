package main

import (
	"slices"
	"testing"

	"example.com/android-memory-game/history"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestHistoryGroupsAndTrends(t *testing.T) {
	c := figuresChallenge()
	var rows []history.Record
	for i, score := range []int{20, 12, 14, 13, 15, 16, 15, 17, 16, 18, 19} {
		rows = append(rows, figureResult(t, 0, i, score))
	}
	rows = append(rows, figureResult(t, 1, 1, 0))
	for _, change := range []func(*history.Record){
		func(r *history.Record) { r.Rules++ },
		func(r *history.Record) { r.Settings = []byte(`{"moves":8}`) },
		func(r *history.Record) { r.Metrics = []byte(`{"total":0}`) },
		func(r *history.Record) { r.Mode = "practice" },
		func(r *history.Record) { r.GameID = "another" },
	} {
		r := figureResult(t, 0, 20, 1)
		change(&r)
		rows = append(rows, r)
	}
	data, hidden := historyLevels(c, rows)
	got := data[0]
	if hidden != 5 || len(got.entries) != 11 || got.best != "100%" || got.recent != "Average of 5:  85.0%" ||
		got.comparison != "+15.0 pp vs previous 5" || !slices.Equal(got.trend, []float64{.6, .7, .65, .75, .8, .75, .85, .8, .9, .95}) {
		t.Fatal(hidden, got)
	}
	if data[1].recent != "Average of 1:  0.0%" || data[1].comparison != "Compare after 10 games" || len(data[2].entries) != 0 {
		t.Fatal(data[1:])
	}
	img := trendGraph([]float64{0, .5, 1}).Generator(200, 100)
	if img.At(150, 99) != edge || img.At(170, 49) != edge || img.At(170, 50) != mint || img.At(190, 0) != mint {
		t.Fatal("trend order, scale or zero track")
	}
}

func TestClearHistory(t *testing.T) {
	v := keyboardView(t)
	store := history.Journal{Dir: t.TempDir()}
	flush := withStore(t, v, store)
	other := figureResult(t, 1, 2, 17)
	other.GameID = "updating-boxes"
	for _, r := range []history.Record{figureResult(t, 0, 1, 16), figureResult(t, 1, 1, 17), other} {
		if err := store.Append(r); err != nil {
			t.Fatal(err)
		}
	}
	v.typeKeys(fyne.KeyReturn, fyne.KeyDown, fyne.KeyDown, fyne.KeyReturn)
	flush()
	checkScreen(t, v, "80%", "P", "Clear game history", "Compare after 10 games")
	v.typeKeys(fyne.KeyP)
	checkScreen(t, v, "Clear all levels of this game?", "Moving Figures", "Cancel", "Clear history")
	stale := v.onlyTarget(t, action{"Choice", 1})
	v.typeKeys(fyne.KeyReturn, fyne.KeyP, fyne.KeyDown, fyne.KeyEscape)
	test.Tap(stale)
	v.typeKeys(fyne.KeyRight)
	checkScreen(t, v, "85%", "1 of 1")
	if rows, _, err := store.Load("moving-figures"); err != nil || len(rows) != 2 {
		t.Fatal("cancel deleted data", err)
	}
	test.Tap(v.onlyTarget(t, action{key: "Start"}))
	test.Tap(v.onlyTarget(t, action{"Choice", 1}))
	v.typeKeys(fyne.KeyReturn, fyne.KeyP)
	checkScreen(t, v, "Clearing history…")
	flush()
	checkAbsent(t, checkScreen(t, v, "No results at this level"), "Clear game history")
	v.typeKeys(fyne.KeyLeft)
	checkScreen(t, v, "No results at this level")
	if rows, _, err := store.Load("moving-figures"); err != nil || len(rows) != 0 {
		t.Fatal("game not cleared", err)
	}
	if rows, _, err := store.Load(other.GameID); err != nil || len(rows) != 1 {
		t.Fatal("other game changed", err)
	}
}
