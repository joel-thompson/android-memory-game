package main

import (
	_ "embed"
	"runtime"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

// The Android build and ES-DE helper read these same two files.
//
//go:embed app.id
var appID string

//go:embed app.name
var appName string

func main() {
	a := app.NewWithID(strings.TrimSpace(appID))
	w := a.NewWindow(strings.TrimSpace(appName))
	v := newView()
	v.audio = newOutput()
	if v.audio != nil {
		defer v.audio.close()
		if runtime.GOOS != "android" {
			// Desktop capture follows one stream across focus changes.
			v.audio.setActive(true)
		}
	}
	a.Lifecycle().SetOnExitedForeground(func() { v.setForeground(false) })
	a.Lifecycle().SetOnEnteredForeground(func() { v.setForeground(true) })
	w.SetContent(v.content)
	w.Resize(fyne.NewSize(640, 480))
	runWindow(w, v)
}

func (v *view) setForeground(active bool) {
	v.background = !active
	if !active {
		v.cancelInput()
	}
	if runtime.GOOS == "android" && v.audio != nil {
		v.audio.setActive(active)
	}
}
