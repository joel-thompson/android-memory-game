package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
)

// All of the art is resolution-independent. In particular, the tokens and
// directions don't depend on the system font having a particular glyph.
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

// The cover uses the same silhouettes as play, floating over a perspective grid.
func figuresCover() fyne.Resource {
	var b strings.Builder
	b.WriteString(`
<circle cx="160" cy="155" r="141" fill="#302957"/>
<circle cx="160" cy="155" r="120" fill="#3B316A"/>
<circle cx="160" cy="155" r="99" fill="#473B7C"/>
<path d="M31 178 C-2 234 205 164 284 68" fill="none" stroke="#856FCE" stroke-width="2"/>`)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			b.WriteString(fmt.Sprintf(`<g transform="translate(%d %d)">
<path d="M-44 0 Q-44 -3 -38 -6 L-6 -23 Q0 -26 6 -23 L38 -6 Q50 0 38 6 L6 23 Q0 26 -6 23 L-38 6 Q-44 3 -44 0Z" fill="#63569F" stroke="#9483DE" stroke-width="2"/>
</g>`, 160+(j-i)*48, 148+(i+j)*26))
		}
	}
	b.WriteString(`
<path d="M78 220 Q126 242 182 221" fill="none" stroke="#D7CAFF" stroke-width="4" stroke-dasharray="5,7"/>
<path d="M176 212 L192 217 L183 232" fill="none" stroke="#D7CAFF" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/>
<g transform="translate(52 48) scale(1.1 1.1)">` + disc + `</g>
<g transform="translate(164 23) scale(1.02 1.02)">` + triangle + `</g>
<g fill="#FFE19B" transform="translate(44 102) scale(1.3 1.3)">` + sparkle + `</g>
<g fill="#FFFFFF" transform="translate(149 27) scale(0.9 0.9)">` + sparkle + `</g>
<g fill="#C4A9FF" transform="translate(269 133) scale(1.6 1.6)">` + sparkle + `</g>
<g fill="#65EACE" transform="translate(252 262) scale(0.9 0.9)">` + sparkle + `</g>
<circle cx="26" cy="144" r="4" fill="#9586F3"/><circle cx="89" cy="34" r="3" fill="#BFA9FF"/>
<circle cx="288" cy="96" r="4" fill="#66E5CB"/><circle cx="51" cy="253" r="3" fill="#FFBD64"/>`)
	return vector("moving-figures", 320, b.String())
}

func lineIcon(name, path string) fyne.Resource {
	return vector(name, 24, `<path d="`+path+`" stroke="#E6E7FF" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" fill="none"/>`)
}

// Use a filled outline so the arrow stays bold at every display scale.
func directionIcon(name, path string) fyne.Resource {
	return vector(name, 24, `<path fill="#E6E7FF" d="`+path+`"/>`)
}

var (
	arrows = map[string]fyne.Resource{
		"Right": directionIcon("right", "M2 10 H15 L10 5 L13 2 L23 12 L13 22 L10 19 L15 14 H2Z"),
		"Left":  directionIcon("left", "M22 10 H9 L14 5 L11 2 L1 12 L11 22 L14 19 L9 14 H22Z"),
		"Up":    directionIcon("up", "M10 22 V9 L5 14 L2 11 L12 1 L22 11 L19 14 L14 9 V22Z"),
		"Down":  directionIcon("down", "M10 2 V15 L5 10 L2 13 L12 23 L22 13 L19 10 L14 15 V2Z"),
	}
	eyeIcon   = lineIcon("watch", "M2 12 Q12 -3 22 12 Q12 27 2 12 Z M15 12 A3 3 0 1 1 9 12 A3 3 0 1 1 15 12")
	clockIcon = lineIcon("clock", "M22 12 A10 10 0 1 1 2 12 A10 10 0 1 1 22 12 M12 6 V12 L16 15")
	pauseIcon = vector("pause", 24, `<rect x="4" y="3" width="6" height="18" rx="2" fill="#B19BFF"/><rect x="14" y="3" width="6" height="18" rx="2" fill="#B19BFF"/>`)
	starIcon  = vector("star", 24, `<path d="M12 1 L15.5 8 L23 9 L17.5 14.5 L19 22 L12 18.5 L5 22 L6.5 14.5 L1 9 L8.5 8 Z" fill="#FFC36A"/>`)
)
