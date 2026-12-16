//go:build !virtualpad || !linux || android

package main

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

type backDriver struct{ calls int }

func (d *backDriver) GoBack() { d.calls++ }

func TestAndroidBackLeavesActivity(t *testing.T) {
	test.NewTempApp(t)
	v := newView()
	for _, key := range []string{"A", "A"} {
		v.press(key)
	}
	d := &backDriver{}
	v.leaveActivity(d)
	if d.calls != 1 || !v.background || v.model.page != paused || v.timer != nil {
		t.Fatal("Back must pause play and defer navigation to Android")
	}
}
