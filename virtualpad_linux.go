//go:build virtualpad && !android

package main

import (
	"log"
	"net"
	"strconv"
	"strings"
	"time"

	pad "example.com/android-memory-game/android"
	"fyne.io/fyne/v2"
)

// Only scripts/ui --pad builds this window. No desktop key handlers. The
// session owns the private working directory and removes run/ even on a crash.
func runWindow(w fyne.Window, g *view) {
	listener, err := net.Listen("unixpacket", "run/pad.sock")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	go servePad(listener, g)
	w.ShowAndRun()
}

// One bounded packet per connection, one reader across all play commands.
// Acknowledge dispatch, not paint. Never retry a possibly delivered report.
func servePad(listener net.Listener, g *view) {
	var controller pad.Controller
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		dispatchPad(conn, &controller, g)
		conn.Close()
	}
}

func dispatchPad(conn net.Conn, controller *pad.Controller, g *view) {
	deadline := time.Now().Add(2 * time.Second)
	if conn.SetDeadline(deadline) != nil {
		return
	}
	var packet [128]byte
	n, err := conn.Read(packet[:])
	if err != nil || n == len(packet) {
		return
	}
	report := string(packet[:n])
	reply := "invalid pad report"
	fyne.DoAndWait(func() {
		if time.Now().After(deadline) {
			return
		}
		var messages []string
		controller.Emit = func(name string) { messages = append(messages, name) }
		if !applyReport(report, controller, g) {
			return
		}
		// Keep every emission, even when the app ignores it.
		for _, name := range messages {
			g.mobileKey(&fyne.KeyEvent{Name: fyne.KeyName(name)})
		}
		reply = "ok " + strings.Join(messages, " ")
	})
	conn.Write([]byte(reply))
}

func applyReport(report string, controller *pad.Controller, g *view) bool {
	kind, value, _ := strings.Cut(report, ":")
	switch {
	case report == "pad:blur", report == "pad:focus":
		controller.Focus(report == "pad:focus")
	case report == "background", report == "foreground":
		g.setForeground(report == "foreground")
	case report == "motion:cancel":
		controller.CancelMotion()
	case kind == "motion":
		axes, ok := motionAxes(value)
		if !ok {
			return false
		}
		controller.Motion(axes[0], axes[1], axes[2])
	case kind == "press", kind == "release", kind == "repeat", kind == "cancel":
		switch value {
		case "Left", "Right", "Up", "Down", "L2", "A", "B", "X", "Y", "Start", "Select":
			controller.Key(pad.KeyReport{
				Button: value, Down: kind == "press" || kind == "repeat",
				Repeat: kind == "repeat", Canceled: kind == "cancel",
			})
		default:
			return false
		}
	default:
		return false
	}
	return true
}

func motionAxes(value string) ([3]float32, bool) {
	var axes [3]float32
	fields := strings.Split(value, ":")
	if len(fields) != len(axes) {
		return axes, false
	}
	for i, field := range fields {
		v, err := strconv.ParseFloat(field, 64)
		// Positive range checks also reject NaN. Only the hat is signed.
		if err != nil || !(v >= -1 && v <= 1) || i == 2 && v < 0 {
			return axes, false
		}
		axes[i] = float32(v)
	}
	return axes, true
}
