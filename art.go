package main

import (
	_ "embed"
	"fmt"

	"fyne.io/fyne/v2"
)

// Only the library uses the painted icons. See art/ART_DIRECTION.md for the source crops.
var (
	//go:embed art/library/brand.png
	brandPNG []byte
	//go:embed art/library/clock.png
	clockPNG []byte
	//go:embed art/library/moving-figures.png
	figuresPNG []byte
	//go:embed art/library/updating-boxes.png
	boxesPNG []byte
)

var (
	libraryLogo      = fyne.NewStaticResource("brand.png", brandPNG)
	clockIcon        = fyne.NewStaticResource("clock.png", clockPNG)
	figuresThumbnail = fyne.NewStaticResource("moving-figures.png", figuresPNG)
	boxesThumbnail   = fyne.NewStaticResource("updating-boxes.png", boxesPNG)
)

// Live pieces and directions remain independent of the system font.
func vector(name string, size int, drawing string) fyne.Resource {
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d">%s</svg>`, size, size, drawing)
	return fyne.NewStaticResource(name+".svg", []byte(svg))
}

const disc = `<circle cx="50" cy="50" r="44" fill="#50E9C3"/>`
const triangle = `<path d="M42 10 Q50 -4 58 10 L96 80 Q104 94 88 94 H12 Q-4 94 4 80 Z" fill="#FFBE61"/>`
const block = `<rect x="8" y="8" width="84" height="84" rx="15" ry="15" fill="#B39AFF"/>`

var pieces = [...]struct {
	name string
	art  fyne.Resource
}{
	{"Circle", vector("circle", 100, disc)},
	{"Triangle", vector("triangle", 100, triangle)},
	{"Square", vector("square", 100, block)},
}

const sparkle = `<path d="M0 -12 Q2 -2 10 0 Q2 2 0 12 Q-2 2 -10 0 Q-2 -2 0 -12"/>`

var brand = vector("brand", 100, `
<g transform="scale(0.5 0.5)">`+disc+`</g>
<g transform="translate(51 0) scale(0.5 0.5)">`+triangle+`</g>
<g transform="translate(0 51) scale(0.5 0.5)">`+block+`</g>
<g transform="translate(76 76) scale(2 2)" fill="#F8FAFF">`+sparkle+`</g>`)

const rightArrow = "M2 10 H15 L10 5 L13 2 L23 12 L13 22 L10 19 L15 14 H2Z"

// Five dots suggest the empty cells of a flat 3 × 3 board.
var figuresCover = vector("moving-figures", 400, `
<g fill="#505581">
<circle cx="85" cy="85" r="9"/>
<circle cx="315" cy="85" r="9"/>
<circle cx="315" cy="200" r="9"/>
<circle cx="85" cy="315" r="9"/>
<circle cx="200" cy="315" r="9"/>
</g>
<g transform="translate(150 35)">`+triangle+`</g>
<g transform="translate(35 150)">`+disc+`</g>
<g transform="translate(265 265)">`+block+`</g>
<path transform="translate(155 155) scale(3.75 3.75)" fill="#E6E7FF" d="`+rightArrow+`"/>`)

// The highlighted update and the quiet box use the same shapes as in play.
var boxesCover = vector("updating-boxes", 400, `
<rect x="29" y="121" width="158" height="158" rx="26" ry="26" fill="#BCA8FF"/>
<path fill="#1A1837" d="M76 168 H92 V192 H116 V208 H92 V232 H76 V208 H52 V192 H76 Z M123 175 L145 160 H161 V240 H142 V182 L130 190 Z"/>
<rect x="213" y="121" width="158" height="158" rx="26" ry="26" fill="#292C51" stroke="#505581" stroke-width="5"/>
<circle cx="292" cy="200" r="10" fill="#7077AC"/>`)

func lineIcon(name, path string) fyne.Resource {
	return vector(name, 24, `<path d="`+path+`" stroke="#E6E7FF" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" fill="none"/>`)
}

// Use a filled outline so the arrow stays bold at every display scale.
func directionIcon(name, path string) fyne.Resource {
	return vector(name, 24, `<path fill="#E6E7FF" d="`+path+`"/>`)
}

var (
	arrows = map[string]fyne.Resource{
		"Right": directionIcon("right", rightArrow),
		"Left":  directionIcon("left", "M22 10 H9 L14 5 L11 2 L1 12 L11 22 L14 19 L9 14 H22Z"),
		"Up":    directionIcon("up", "M10 22 V9 L5 14 L2 11 L12 1 L22 11 L19 14 L14 9 V22Z"),
		"Down":  directionIcon("down", "M10 2 V15 L5 10 L2 13 L12 23 L22 13 L19 10 L14 15 V2Z"),
	}
	correctIcon   = vector("correct", 24, `<path d="M2 13 L5 10 L10 15 L19 4 L22 7 L10 21 Z" fill="#5FF0C5"/>`)
	incorrectIcon = vector("incorrect", 24, `<path d="M3 6 L6 3 L12 9 L18 3 L21 6 L15 12 L21 18 L18 21 L12 15 L6 21 L3 18 L9 12 Z" fill="#FFB887"/>`)
	eyeIcon       = lineIcon("watch", "M2 12 Q12 -3 22 12 Q12 27 2 12 Z M15 12 A3 3 0 1 1 9 12 A3 3 0 1 1 15 12")
	pauseIcon     = vector("pause", 24, `<rect x="4" y="3" width="6" height="18" rx="2" fill="#B19BFF"/><rect x="14" y="3" width="6" height="18" rx="2" fill="#B19BFF"/>`)
	starIcon      = vector("star", 24, `<path d="M12 1 L15.5 8 L23 9 L17.5 14.5 L19 22 L12 18.5 L5 22 L6.5 14.5 L1 9 L8.5 8 Z" fill="#FFC36A"/>`)
)
