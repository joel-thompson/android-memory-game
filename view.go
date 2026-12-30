package main

import (
	"fmt"
	"time"

	"example.com/android-memory-game/history"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

type view struct {
	model      model
	held       map[string]bool
	timer      *time.Timer
	background bool
	keyboard   bool
	audio      *output
	store      history.Store
	post       func(func())
	pending    chan struct{}

	content, frame *fyne.Container
	targets        map[action][]*target
}

type screen struct {
	title string
	body  fyne.CanvasObject

	// Opt in only to context and actions the body doesn't already show.
	status    string
	shortcuts []shortcut
}

type pauseInfo struct {
	status, restart, leave, warning string
}

func newView() *view {
	v := &view{
		model: model{catalog: catalog()},
		held:  make(map[string]bool),
		frame: container.NewStack(),
	}
	v.content = container.NewStack(canvas.NewVerticalGradient(dusk, night), v.frame)
	v.refresh()
	return v
}

func (v *view) refresh() {
	v.targets = make(map[action][]*target)
	s := v.screen()
	header := row(11, icon(brand, 30), label(s.title, 22, ink, true), layout.NewSpacer())
	if s.status != "" {
		header.Add(badge(s.status))
	}
	body := container.NewBorder(header, v.legend(s.shortcuts), nil, nil, inset(0, 11, s.body))
	v.frame.RemoveAll()
	v.frame.Add(inset(17, 14, body))
	canvas.Refresh(v.frame)
}

func (v *view) screen() screen {
	m := &v.model
	c := m.current()
	switch m.page {
	case library:
		return v.libraryScreen()
	case playing:
		return m.active.playScreen(v)
	case libraryHelp:
		return v.libraryGuide(len(m.catalog) > 1)
	case help:
		return v.help(c)
	case controls:
		return v.controlGuide(c)
	case paused:
		p := m.active.pauseInfo()
		center := container.NewCenter
		body := column(9, center(row(8, icon(pauseIcon, 28), heading("Game paused"))))
		labels := []string{"Resume"}
		if p.restart != "" {
			labels = append(labels, p.restart)
		}
		body.Add(v.choices(m.choice, append(labels, p.leave)...))
		if p.warning != "" {
			body.Add(center(label(p.warning, 16, peach, true)))
		}
		return screen{title: c.title, body: surface(center(body)), status: p.status}
	case historyPage, historyDetail:
		return v.historyScreen(c)
	case results:
		score := column(6, m.active.resultCard())
		if s := m.saving; s != nil {
			status := note("Saving…")
			if s.failed {
				status = label("Result not saved", 16, peach, true)
			}
			score.Add(container.NewCenter(status))
		}
		body := container.NewGridWithColumns(2, container.NewCenter(score),
			container.NewCenter(column(16, heading("Block complete"), v.choices(m.choice, "Play again", "History", "Return to library"))))
		keys := []shortcut{{"Select", "Help"}}
		if m.saving != nil && m.saving.failed && m.saving.record.ID != "" {
			keys = append([]shortcut{{"Start", "Retry save"}}, keys...)
		}
		return screen{title: c.title, body: surface(body), status: fmt.Sprintf("Level %d", m.difficulty+1), shortcuts: keys}
	}
	return v.setup(c)
}

func (v *view) libraryScreen() screen {
	m := &v.model
	// Three slots between the header and footer keep each row about a
	// fifth of the screen tall, even when the library isn't full.
	const slots = 3
	list := container.NewGridWithRows(slots)
	first := max(0, min(m.selected-slots/2, len(m.catalog)-slots))
	for i := first; i < min(first+slots, len(m.catalog)); i++ {
		list.Add(inset(0, 8, v.libraryRow(i)))
	}

	return screen{title: "Memory Game", body: list, shortcuts: []shortcut{{"Select", "Help"}}}
}

func (v *view) libraryRow(i int) *target {
	c := v.model.catalog[i]
	art := canvas.NewImageFromImage(c.thumbnail)
	art.FillMode = canvas.ImageFillContain
	art.SetMinSize(fyne.NewSize(80, 1))
	thumbnail := container.NewStack(box(dusk, 10), art)
	title := column(3, label(c.title, 22, ink, true), note(c.goal))
	category := label(c.category, 14, lilac, true)
	category.Alignment = fyne.TextAlignTrailing
	details := column(6, category, row(6, icon(clockIcon, 16), label(c.length, 14, soft, true)))
	line := row(16, thumbnail, container.NewCenter(title), layout.NewSpacer(), container.NewCenter(details))
	card := container.NewStack(tileBase(i == v.model.selected), inset(12, 8, line))
	return v.target(action{"Choice", i}, card)
}

func (v *view) setup(c challenge) screen {
	m := &v.model
	count := len(c.levels)
	level := fmt.Sprintf("Level %d of %d", m.difficulty+1, count)
	details := column(5,
		label(c.title, 31, ink, true), layout.NewSpacer(),
		column(4, v.selector(level, m.difficulty > 0, m.difficulty+1 < count), container.NewCenter(note(c.levels[m.difficulty]))),
		layout.NewSpacer(),
		v.button("Play", c.playDetail, m.choice == 0, action{"Choice", 0}),
		v.button("Practice", c.practiceDetail, m.choice == 1, action{"Choice", 1}),
		v.button("History", "", m.choice == 2, action{"Choice", 2}))
	detailArea := box(panel, 0)
	detailArea.SetMinSize(fyne.NewSize(264, 236))
	copyArea := container.NewStack(detailArea, details)
	cover := icon(c.cover, 150)
	body := surface(inset(15, 10, container.NewBorder(nil, nil, nil, inset(11, 0, container.NewCenter(copyArea)), cover)))
	return screen{title: "Memory Game", body: body, shortcuts: []shortcut{{"B", "Library"}, {"Select", "Help"}}}
}

func (v *view) selector(text string, left, right bool) *fyne.Container {
	arrow := func(key string, enabled bool) fyne.CanvasObject {
		glyph := icon(arrows[key], 18)
		button := inset(10, 7, glyph)
		if !enabled {
			glyph.Translucency = 0.6
			return container.NewStack(box(tileFill, 11), button)
		}
		return v.target(action{key: key}, container.NewStack(box(buttonFill, 11), button))
	}
	return row(5, arrow("Left", left), layout.NewSpacer(), container.NewCenter(label(text, 18, lilac, true)), layout.NewSpacer(), arrow("Right", right))
}

func guide(title, status string, body fyne.CanvasObject) screen {
	return screen{title: title, body: surface(container.NewCenter(body)), status: status, shortcuts: []shortcut{{"B", "Back"}}}
}

func (v *view) libraryGuide(multiple bool) screen {
	center := container.NewCenter
	open := column(6, center(heading("Open a challenge")))
	if multiple {
		open.Add(center(note("Use Up and Down to highlight a game.")))
	}
	confirm, helpKey := "A", "Select"
	if v.keyboard {
		confirm, helpKey = "Enter", "H"
	}
	open.Add(center(note("Press " + confirm + " or tap a game to see levels and modes.")))
	rules := column(6, center(heading("Find the rules")),
		center(note("Open a challenge, then press "+helpKey+" for its rules.")))
	return guide("Library help", "", column(28, open, rules))
}

func (v *view) help(c challenge) screen {
	lines := column(6)
	for i, rule := range c.rules {
		lines.Add(row(10, badge(fmt.Sprint(i+1)), container.NewCenter(note(rule))))
	}
	lines.Add(container.NewCenter(note("Choose Results to save. Compare games in History.")))
	var labels []string
	if c.example != nil {
		labels = append(labels, "Try example")
	}
	buttons := v.choices(v.model.choice, append(labels, "Controls")...)
	return guide("How to play", c.title, column(15, lines, container.NewCenter(buttons)))
}

// Only Back is live here. Each diagram describes controls in its own context.
func (v *view) controlGuide(c challenge) screen {
	groups := c.controls
	if v.keyboard {
		groups = c.keyboardControls
	}
	names := container.NewGridWithRows(len(groups))
	keys := container.NewGridWithRows(len(groups))
	for _, group := range groups {
		names.Add(label(group.context, 16, lilac, true))
		line := row(18)
		for _, ref := range group.keys {
			line.Add(keyPair(ref.key, ref.text))
		}
		keys.Add(inset(0, 1, line))
	}
	return guide("Controls", c.title, row(24, names, keys))
}
