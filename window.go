//go:build !virtualpad || !linux || android

package main

import (
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
)

func runWindow(w fyne.Window, v *view) {
	if dc, ok := w.Canvas().(desktop.Canvas); ok {
		// Typed keys can repeat. Use raw edges exclusively on desktop.
		dc.SetOnKeyDown(func(e *fyne.KeyEvent) { v.press(binding(e.Name)) })
		dc.SetOnKeyUp(func(e *fyne.KeyEvent) { v.release(binding(e.Name)) })
	}
	if runtime.GOOS == "android" {
		w.Canvas().SetOnTypedKey(func(e *fyne.KeyEvent) {
			if e.Name == mobile.KeyBack {
				if d, ok := fyne.CurrentApp().Driver().(mobile.Driver); ok {
					v.leaveActivity(d)
				}
				return
			}
			v.mobileKey(e)
		})
	}
	w.ShowAndRun()
}

func (v *view) leaveActivity(d mobile.Driver) {
	// Closing the only canvas can leave a live, windowless activity.
	v.setForeground(false)
	d.GoBack()
}
