package main

import (
	"fmt"
	"image"
	"image/draw"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

func (v *view) historyScreen(c challenge) screen {
	h := v.model.browser
	center := container.NewCenter
	if h.confirming {
		return guide(c.title, "History", column(12, center(heading("Clear all levels of this game?")),
			center(note("This permanently removes all saved results for")),
			center(label(c.title, 20, peach, true)), center(v.choices(h.confirmChoice, "Cancel", "Clear history"))))
	}
	if h.clearing {
		return guide(c.title, "History", note("Clearing history…"))
	}
	if h.loading {
		return guide(c.title, "History", note("Loading history…"))
	}
	if h.failed {
		return guide(c.title, "History", note("History unavailable. Go back and try again."))
	}
	data := h.levels[h.level]
	level := fmt.Sprintf("Level %d", h.level+1)
	if v.model.page == historyDetail {
		e := data.entries[h.cursor]
		return guide(c.title, level, column(10, center(note(e.date.Local().Format("2 Jan 2006 · 15:04:05"))),
			center(label(e.score, 38, mint, true)), center(heading(e.detail)), center(note(e.extra)), center(badge(c.levels[h.level]))))
	}
	header := v.selector(level+" of "+fmt.Sprint(len(h.levels)), h.level > 0, h.level+1 < len(h.levels))
	keys := []shortcut{{"B", "Back"}}
	body := center(column(10, center(heading("No results at this level")), center(note("Finish a game in Play and choose Results."))))
	if len(data.entries) != 0 {
		keys = append([]shortcut{{"A", "Details"}}, keys...)
		body = container.NewGridWithColumns(2, v.summary(data), v.recent(data.entries, h.cursor))
	}
	if h.canClear {
		keys = append([]shortcut{{"Start", "Clear game history"}}, keys...)
	}
	var warning fyne.CanvasObject
	if h.clearFailed {
		warning = center(label("Could not clear history. Try again.", 14, peach, true))
	} else if h.skipped > 0 {
		warning = center(label(fmt.Sprintf("%d incompatible or damaged results hidden", h.skipped), 14, peach, true))
	}
	return screen{title: c.title, status: "History", shortcuts: keys,
		body: surface(inset(14, 10, container.NewBorder(header, warning, nil, nil, body)))}
}

func (v *view) summary(data levelHistory) fyne.CanvasObject {
	center := container.NewCenter
	return inset(12, 0, column(5, layout.NewSpacer(),
		center(row(10, center(note("Personal best")), label(data.best, 23, mint, true))),
		center(note(data.recent)), center(label(data.comparison, 15, lilac, true)),
		trendGraph(data.trend),
		row(0, label("Older", 13, soft, false), layout.NewSpacer(), label("Latest", 13, soft, false)),
		layout.NewSpacer()))
}

// Keep a fixed 0–100% scale and ten slots. A full-height track distinguishes
// a real zero from an empty slot before the first game.
func trendGraph(values []float64) *canvas.Raster {
	graph := canvas.NewRaster(func(w, h int) image.Image {
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		for i, fraction := range values {
			slot := 10 - len(values) + i
			gap := max(1, w/100)
			x0, x1 := slot*w/10+gap, (slot+1)*w/10-gap
			draw.Draw(img, image.Rect(x0, 0, x1, h), image.NewUniform(edge), image.Point{}, draw.Src)
			y := h - int(math.Round(fraction*float64(h)))
			draw.Draw(img, image.Rect(x0, y, x1, h), image.NewUniform(mint), image.Point{}, draw.Src)
		}
		return img
	})
	graph.SetMinSize(fyne.NewSize(160, 64))
	return graph
}

func (v *view) recent(entries []historyEntry, cursor int) fyne.CanvasObject {
	const visible = 3
	first := max(0, min(cursor-1, len(entries)-visible))
	list := column(6)
	for i := first; i < min(first+visible, len(entries)); i++ {
		e := entries[i]
		content := row(6, note(e.date.Local().Format("02 Jan 06 · 15:04")), layout.NewSpacer(), label(e.score, 17, ink, true))
		list.Add(v.target(action{"Choice", i}, container.NewStack(tileBase(i == cursor), inset(12, 10, content))))
	}
	scroll := func(key string, enabled bool) fyne.CanvasObject {
		glyph := inset(10, 6, icon(arrows[key], 17))
		if !enabled {
			return spaceFor(glyph)
		}
		return v.target(action{key: key}, container.NewStack(box(buttonFill, 9), glyph))
	}
	head := row(5, scroll("Up", cursor > 0), layout.NewSpacer(),
		container.NewCenter(note(fmt.Sprintf("%d of %d", cursor+1, len(entries)))),
		layout.NewSpacer(), scroll("Down", cursor+1 < len(entries)))
	return column(6, layout.NewSpacer(), head, list, layout.NewSpacer())
}
