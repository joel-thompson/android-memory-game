package app

import (
	"slices"
	"testing"
)

func TestReports(t *testing.T) {
	var got []string
	c := Controller{Emit: func(s string) { got = append(got, s) }}
	check := func(want ...string) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Fatalf("messages %v, want %v", got, want)
		}
		got = nil
	}
	for _, face := range []string{"A", "B", "X", "Y"} {
		c.Key(KeyReport{Button: face, Down: true, Repeat: true})
		check()
		c.Key(KeyReport{Button: face, Down: true})
		check(face)
		c.Key(KeyReport{Button: face, Down: true})
		check()
		c.Key(KeyReport{Button: face})
		if face == "B" {
			check("F4")
		} else {
			check()
		}
	}
	c.Motion(1, 0, .6)
	check("F10", "Right")
	c.Key(KeyReport{Button: "Right", Down: true})
	c.CancelMotion()
	check("F11")
	c.Key(KeyReport{Button: "Right"})
	check("F7")
	c.Key(KeyReport{Button: "Start", Down: true})
	c.Focus(false)
	check("F5")
	c.Key(KeyReport{Button: "Select", Down: true})
	c.Focus(true)
	c.Key(KeyReport{Button: "Start"})
	c.Key(KeyReport{Button: "Select"})
	check()
	c.Key(KeyReport{Button: "Start", Down: true})
	c.Key(KeyReport{Button: "Select", Down: true})
	check("F3")
}
