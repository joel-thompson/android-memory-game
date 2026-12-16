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
	targets        map[action]*target
	coverID        string
	cover          *canvas.Image
}

type screen struct {
	title, status string
	body          fyne.CanvasObject
	hints         []hint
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
	v.targets = make(map[action]*target)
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
	case help:
		return v.help(c)
	case paused:
		return screen{c.title, "Paused", surface(container.NewCenter(column(12,
			container.NewCenter(icon(pauseIcon, 40)), container.NewCenter(heading("Game paused")),
			container.NewCenter(note(c.pauseNote)),
			v.choices(m.choice, "Resume", "Challenge library"),
		))), []hint{{key: "D-pad", text: "Choose"}, {key: "A", text: "Confirm"}}}
	case results:
		body := container.NewGridWithColumns(2, container.NewCenter(m.active.resultCard()),
			container.NewCenter(column(16, heading("Block complete"), v.choices(m.choice, "Play again", "Challenge library"))))
		return screen{c.title, fmt.Sprintf("Level %d", m.difficulty+1), surface(body), []hint{
			{key: "D-pad", text: "Choose"}, {key: "A", text: "Confirm"},
			{key: "B", text: "Library"}, {key: "Select", text: "Help"},
		}}
	}
	return v.preview(c)
}

func (v *view) preview(c challenge) screen {
	m := &v.model
	s := screen{title: "Memory Game", status: "Challenge library"}
	details := column(12)
	if m.page == library {
		details.Add(label(c.category, 14, lilac, true))
		details.Add(label(c.title, 31, ink, true))
		lines := column(2)
		for _, line := range strings.Split(c.goal, "\n") {
			lines.Add(note(line))
		}
		details.Add(lines)
		details.Add(row(8, icon(clockIcon, 18), label(c.length, 15, soft, true)))
		details.Add(inset(0, 5, v.button("Open challenge", true, action{key: "A"})))
		if len(m.catalog) > 1 {
			s.status = fmt.Sprintf("Challenge %d / %d", m.selected+1, len(m.catalog))
			s.hints = append(s.hints, hint{key: "D-pad", text: "Browse"})
		}
		s.hints = append(s.hints, hint{key: "A", text: "Open"}, hint{key: "Select", text: "How to play"})
	} else {
		s.status = "Choose a mode"
		details.Add(heading(c.title))
		level := row(12, v.arrow("Left"), layout.NewSpacer(), container.NewCenter(label(fmt.Sprintf("Level %d", m.difficulty+1), 20, lilac, true)), layout.NewSpacer(), v.arrow("Right"))
		details.Add(column(4, level, container.NewCenter(note(c.levels[m.difficulty]))))
		details.Add(v.choices(m.choice, "Play", "Practice"))
		s.hints = []hint{
			{key: "Up / Down", text: "Mode"}, {key: "Left / Right", text: "Level"},
			{key: "A", text: "Start"}, {key: "B", text: "Back"}, {key: "Select", text: "Help"},
		}
	}
	detailWidth := box(panel, 0)
	detailWidth.SetMinSize(fyne.NewSize(250, 1))
	copyArea := container.NewStack(detailWidth, details)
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

func (v *view) arrow(key string) *target {
	return v.target(action{key: key}, container.NewStack(box(buttonFill, 11), inset(10, 7, icon(arrows[key], 18))))
}

func (v *view) help(c challenge) screen {
	lines := column(10, heading(c.title))
	for i, rule := range c.rules {
		lines.Add(row(10, badge(fmt.Sprint(i+1)), container.NewCenter(note(rule))))
	}
	lines.Add(container.NewCenter(note(c.controls)))
	return screen{"How to play", "Controls", surface(container.NewCenter(lines)), []hint{{key: "A", text: "Return"}, {key: "B", text: "Back"}}}
}
