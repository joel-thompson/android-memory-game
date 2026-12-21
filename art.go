package main

import (
	"embed"
	"fmt"
	"image"
	"image/png"
)

// Only runtime crops belong here. See art/ART_DIRECTION.md for the Krita sheets.
//
//go:embed art/library/*.png art/play/*.png
var artwork embed.FS

// Decode once before play. Share the pixels, never the sized canvas objects.
func painted(name string) image.Image {
	f, err := artwork.Open("art/" + name + ".png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		panic(fmt.Errorf("decode %s: %w", name, err))
	}
	return img
}

var (
	brand            = painted("library/brand")
	clockIcon        = painted("library/clock")
	figuresThumbnail = painted("library/moving-figures")
	boxesThumbnail   = painted("library/updating-boxes")
	figuresCover     = painted("play/figures-cover")
	boxesCover       = painted("play/boxes-cover")

	litBox   = painted("play/lit")
	quietBox = painted("play/quiet")

	correctIcon   = painted("play/correct")
	incorrectIcon = painted("play/incorrect")
	eyeIcon       = painted("play/watch")
	pauseIcon     = painted("play/pause")
	starIcon      = painted("play/star")
)

var pieces = [...]struct {
	name string
	art  image.Image
}{
	{"Circle", painted("play/circle")},
	{"Triangle", painted("play/triangle")},
	{"Square", painted("play/square")},
}

var arrows = map[string]image.Image{
	"Right": painted("play/right"),
	"Left":  painted("play/left"),
	"Up":    painted("play/up"),
	"Down":  painted("play/down"),
}
