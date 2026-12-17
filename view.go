package main

import (
	"fmt"
	"strings"
	"time"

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
	audio      *output

	content, frame *fyne.Container
	targets        map[action][]*target
	coverID        string
	cover          *canvas.Image
}

type screen struct {
	title, status string
	body          fyne.CanvasObject
	hints         []hint
}

type pauseInfo struct {
	status, note, restart, leave, warning string
}

func newView() *view {
	v := &view{
		model: model{catalog: catalog()}, held: make(map[string]bool),
		frame: container.NewStack(),
	}
	v.content = container.NewStack(canvas.NewVerticalGradient(dusk, night), v.frame)
	v.refresh()
	return v
}

func (v *view) refresh() {
	v.targets = make(map[action][]*target)
	s := v.screen()
	header := row(11, icon(brand, 30), label(s.title, 22, ink, true), layout.NewSpacer(), badge(s.status))
	body := container.NewBorder(header, v.legend(s.hints), nil, nil, inset(0, 11, s.body))
	v.frame.RemoveAll()
	v.frame.Add(inset(17, 14, body))
	canvas.Refresh(v.frame)
}

func (v *view) screen() screen {
	m := &v.model
	c := m.current()
	switch m.page {
	case playing:
		return m.active.playScreen(v)
	case libraryHelp:
		return libraryGuide(len(m.catalog) > 1)
	case help:
		return v.help(c)
	case controls:
		return controlGuide(c)
	case paused:
		p := m.active.pauseInfo(m.difficulty)
		center := container.NewCenter
		body := column(9, center(row(8, icon(pauseIcon, 28), heading("Game paused"))))
		if p.note != "" {
			body.Add(center(note(p.note)))
		}
		labels := []string{"Resume"}
		if p.restart != "" {
			labels = append(labels, p.restart)
		}
		body.Add(v.choices(m.choice, append(labels, p.leave)...))
		if p.warning != "" {
			body.Add(center(label(p.warning, 16, peach, true)))
		}
		return screen{c.title, p.status, surface(center(body)), []hint{{key: "B", text: "Resume"}}}
	case results:
		body := container.NewGridWithColumns(2, container.NewCenter(m.active.resultCard()),
			container.NewCenter(column(16, heading("Block complete"), v.choices(m.choice, "Play again", "Return to library"))))
		return screen{c.title, fmt.Sprintf("Level %d", m.difficulty+1), surface(body), menuHints()}
	}
	return v.preview(c)
}

func menuHints() []hint {
	return []hint{{key: "B", text: "Library"}, {key: "Select", text: "Help"}}
}

func (v *view) preview(c challenge) screen {
	m := &v.model
	s := screen{title: "Memory Game", status: "Challenge library"}
	details := column(8, column(3, label(c.category, 14, lilac, true), label(c.title, 31, ink, true)), layout.NewSpacer())
	if m.page == library {
		lines := column(2)
		for _, line := range strings.Split(c.goal, "\n") {
			lines.Add(note(line))
		}
		details.Add(lines)
		details.Add(layout.NewSpacer())
		details.Add(row(8, icon(clockIcon, 18), label(c.length, 15, soft, true)))
		details.Add(layout.NewSpacer())
		details.Add(v.button("Open challenge", "", true, action{key: "A"}))
		if m.selected > 0 {
			s.hints = append(s.hints, hint{key: "Up", text: "Previous game"})
		}
		if m.selected+1 < len(m.catalog) {
			s.hints = append(s.hints, hint{key: "Down", text: "Next game", alternate: "Previous game"})
		}
		if len(m.catalog) > 1 {
			s.status = fmt.Sprintf("Challenge %d / %d", m.selected+1, len(m.catalog))
		}
		s.hints = append(s.hints, hint{key: "A", text: "Open"}, hint{key: "Select", text: "Help"})
	} else {
		s.status = "Choose a mode"
		count := len(c.levels)
		level := fmt.Sprintf("Level %d of %d", m.difficulty+1, count)
		details.Add(column(4, v.selector(level, m.difficulty > 0, m.difficulty+1 < count), container.NewCenter(note(c.levels[m.difficulty]))))
		details.Add(layout.NewSpacer())
		details.Add(v.button("Play", c.playDetail, m.choice == 0, action{"Choice", 0}))
		details.Add(v.button("Practice", c.practiceDetail, m.choice == 1, action{"Choice", 1}))
		s.hints = menuHints()
	}
	// Give both pages the same title origin and the same space for the cover.
	detailArea := box(panel, 0)
	detailArea.SetMinSize(fyne.NewSize(264, 236))
	copyArea := container.NewStack(detailArea, details)
	s.body = surface(inset(15, 10, container.NewBorder(nil, nil, nil, inset(11, 0, container.NewCenter(copyArea)), v.coverArt(c))))
	return s
}

// Rasterize only the current cover, once. Rebuilding a large SVG on every
// navigation step stalls the input loop on the 2× display.
func (v *view) coverArt(c challenge) *canvas.Image {
	if v.cover == nil || v.coverID != c.id {
		src := canvas.NewImageFromResource(c.cover)
		src.Resize(fyne.NewSquareSize(320))
		v.cover = canvas.NewImageFromImage(src.Image)
		v.cover.FillMode = canvas.ImageFillContain
		v.cover.SetMinSize(fyne.NewSquareSize(150))
		v.coverID = c.id
	}
	return v.cover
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
	return screen{title, status, surface(container.NewCenter(body)), []hint{{key: "B", text: "Back"}}}
}

func libraryGuide(multiple bool) screen {
	center := container.NewCenter
	open := column(6, center(heading("Open a challenge")))
	if multiple {
		open.Add(center(note("Use Up and Down to browse the library.")))
	}
	open.Add(center(note("In the library, press A to see levels and modes.")))
	rules := column(6, center(heading("Find the rules")),
		center(note("Open a challenge, then press Select for its rules.")))
	return guide("Library help", "Memory Game", column(28, open, rules))
}

func (v *view) help(c challenge) screen {
	lines := column(9)
	for i, rule := range c.rules {
		lines.Add(row(10, badge(fmt.Sprint(i+1)), container.NewCenter(note(rule))))
	}
	var labels []string
	if c.example != nil {
		labels = append(labels, "Try example")
	}
	buttons := v.choices(v.model.choice, append(labels, "Controls")...)
	return guide("How to play", c.title, column(15, lines, container.NewCenter(buttons)))
}

// Only Back is live here. Each diagram describes controls in its own context.
func controlGuide(c challenge) screen {
	names := container.NewGridWithRows(len(c.controls))
	keys := container.NewGridWithRows(len(c.controls))
	for _, group := range c.controls {
		names.Add(label(group.context, 16, lilac, true))
		line := row(18)
		for _, h := range group.keys {
			line.Add(h.pair())
		}
		keys.Add(inset(0, 4, line))
	}
	return guide("Controls", c.title, row(24, names, keys))
}
