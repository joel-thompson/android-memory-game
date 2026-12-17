package main

import (
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// Shared visual language for library cards, challenges and controller prompts.
var (
	night      = rgb(0x101127)
	dusk       = rgb(0x1A1837)
	panel      = rgb(0x222345)
	edge       = rgb(0x393B65)
	buttonFill = rgb(0x474A77)
	tileFill   = rgb(0x292C51)
	tileEdge   = rgb(0x505581)
	ink        = rgb(0xFAF9FF)
	soft       = rgb(0xC3C6E2)
	lilac      = rgb(0xBCA8FF)
	mint       = rgb(0x5FF0C5)
	peach      = rgb(0xFFB887)
)

func rgb(value uint32) color.NRGBA {
	return color.NRGBA{R: byte(value >> 16), G: byte(value >> 8), B: byte(value), A: 255}
}

func row(space float32, objects ...fyne.CanvasObject) *fyne.Container {
	return container.New(layout.NewCustomPaddedHBoxLayout(space), objects...)
}

func column(space float32, objects ...fyne.CanvasObject) *fyne.Container {
	return container.New(layout.NewCustomPaddedVBoxLayout(space), objects...)
}

func inset(x, y float32, obj fyne.CanvasObject) *fyne.Container {
	return container.New(layout.NewCustomPaddedLayout(y, y, x, x), obj)
}

func label(s string, size float32, c color.Color, bold bool) *canvas.Text {
	t := canvas.NewText(s, c)
	t.TextSize, t.TextStyle.Bold = size, bold
	return t
}

func heading(s string) *canvas.Text { return label(s, 25, ink, true) }
func note(s string) *canvas.Text    { return label(s, 16, soft, false) }

func icon(res fyne.Resource, size float32) *canvas.Image {
	img := canvas.NewImageFromResource(res)
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSquareSize(size))
	return img
}

func box(fill color.Color, radius float32) *canvas.Rectangle {
	r := canvas.NewRectangle(fill)
	r.CornerRadius = radius
	return r
}

func tileBase(focused bool) *canvas.Rectangle {
	tile := box(tileFill, 14)
	tile.StrokeWidth, tile.StrokeColor = 1, tileEdge
	if focused {
		tile.FillColor = rgb(0x334260)
		tile.StrokeColor, tile.StrokeWidth = mint, 3
	}
	return tile
}

func surface(content fyne.CanvasObject) *fyne.Container {
	bg := box(panel, 22)
	bg.StrokeColor, bg.StrokeWidth = edge, 1
	return container.NewStack(bg, content)
}

func badge(s string) *fyne.Container {
	return container.NewStack(box(edge, 12), inset(12, 5, label(s, 14, ink, true)))
}

// fitSquare keeps grids square even on a wide display, without sizing cells
// from the initial window dimensions.
type fitSquare struct{}

func (fitSquare) MinSize(objects []fyne.CanvasObject) fyne.Size {
	s := objects[0].MinSize()
	return fyne.NewSquareSize(max(s.Width, s.Height))
}

func (fitSquare) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	side := min(size.Width, size.Height)
	objects[0].Move(fyne.NewPos((size.Width-side)/2, (size.Height-side)/2))
	objects[0].Resize(fyne.NewSquareSize(side))
}

// A touch shortcut never takes keyboard focus. A delayed tap on a hidden
// screen must not dispatch to the new one, even if it has the same action.
type target struct {
	widget.BaseWidget
	content fyne.CanvasObject
	tap     func()
}

func (t *target) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(t.content) }
func (t *target) Tapped(*fyne.PointEvent)             { t.tap() }

func (v *view) target(a action, obj fyne.CanvasObject) *target {
	t := &target{content: obj}
	t.tap = func() {
		if slices.Contains(v.targets[a], t) {
			v.act(a)
		}
	}
	t.ExtendBaseWidget(t)
	// The main button and its footer shortcut can share an action.
	v.targets[a] = append(v.targets[a], t)
	return t
}

// Hidden objects collapse in a box layout. Reserve their measured space
// without drawing the object or creating a touch target.
func spaceFor(obj fyne.CanvasObject) *canvas.Rectangle {
	space := canvas.NewRectangle(color.Transparent)
	space.SetMinSize(obj.MinSize())
	return space
}

func (v *view) button(text, detail string, focused bool, a action) *target {
	// Draw the focus ring inside the button so focus never moves the label.
	fill, fg := box(buttonFill, 21), ink
	fill.SetMinSize(fyne.NewSize(185, 43))
	button := container.NewStack(fill)
	if focused {
		fill.FillColor, fg = mint, night
		button.Add(inset(2, 2, box(night, 19)))
		button.Add(inset(4, 4, box(mint, 17)))
	}
	line := container.NewCenter(label(text, 17, fg, true))
	if detail != "" {
		line = row(8, line, layout.NewSpacer(), container.NewCenter(label(detail, 13, fg, false)))
	}
	button.Add(inset(21, 5, line))
	return v.target(a, button)
}

func (v *view) choices(focus int, labels ...string) *fyne.Container {
	buttons := column(8)
	for i, text := range labels {
		buttons.Add(v.button(text, "", focus == i, action{"Choice", i}))
	}
	return buttons
}

type hint struct {
	key, text string
	alternate string // hold enough width for either caption
	reserved  bool
}

// Help uses the same symbols as the footer, without binding those actions.
func (h hint) pair() fyne.CanvasObject {
	bg, fg := edge, ink
	switch h.key {
	case "A":
		bg, fg = mint, night
	case "B":
		bg, fg = peach, night
	}
	var glyph fyne.CanvasObject = label(h.key, 14, fg, true)
	switch h.key {
	case "Up", "Down":
		glyph = icon(arrows[h.key], 17)
	case "Up / Down":
		glyph = row(1, icon(arrows["Up"], 17), icon(arrows["Down"], 17))
	case "Left / Right":
		glyph = row(1, icon(arrows["Left"], 17), icon(arrows["Right"], 17))
	}
	key := container.NewStack(box(bg, 9), inset(9, 4, glyph))
	var caption fyne.CanvasObject = label(h.text, 15, soft, true)
	if h.alternate != "" {
		caption = container.NewStack(spaceFor(label(h.alternate, 15, soft, true)), caption)
	}
	return row(7, key, container.NewCenter(caption))
}

func (v *view) legend(hints []hint) *fyne.Container {
	keys := row(18)
	for _, h := range hints {
		pair := h.pair()
		if h.reserved {
			keys.Add(spaceFor(pair))
			continue
		}
		switch h.key {
		case "A", "B", "Start", "Select", "Up", "Down":
			pair = v.target(action{key: h.key}, pair)
		}
		keys.Add(pair)
	}
	return container.NewCenter(keys)
}
