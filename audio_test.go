package main

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

func TestEffect(t *testing.T) {
	var full, split effect
	want := make([]byte, sampleRate/5)
	got := bytes.Repeat([]byte{255}, len(want))
	split.render(got)
	if !bytes.Equal(got, want) {
		t.Fatal("no request must produce silence")
	}
	full.trigger.Store(true)
	full.render(want)
	split.trigger.Store(true)
	for i := 0; i < len(got); i += 480 {
		split.render(got[i : i+480])
	}
	if !bytes.Equal(want, got) || bytes.Equal(got, make([]byte, len(got))) ||
		!bytes.Equal(got[8000:], make([]byte, len(got)-8000)) {
		t.Fatal("one-shot was silent, too long, or depended on buffer boundaries")
	}
	if testing.AllocsPerRun(20, func() { full.trigger.Store(true); full.render(want) }) != 0 {
		t.Fatal("audio callback allocated")
	}
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatal("device worker timed out")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestOutputRapidReturn(t *testing.T) {
	started, resume := make(chan struct{}), make(chan struct{})
	var events string
	a := newWorker(func(*effect) (func(), error) {
		if events == "" {
			close(started)
			select {
			case <-resume:
			case <-time.After(2 * time.Second):
				t.Error("foreground transition blocked on open")
			}
		}
		events += "open "
		return func() { events += "close " }, nil
	})
	a.setActive(true)
	<-started
	for range 3 {
		a.setActive(false)
		a.setActive(true)
	}
	a.play()
	close(resume)
	waitFor(t, a.current.ready.Load)
	if a.current.trigger.Load() {
		t.Error("input during opening replayed after resume")
	}
	a.play()
	if !a.current.trigger.Load() {
		t.Error("fresh request missing")
	}
	a.close()
	if events != "open close open close " {
		t.Errorf("devices overlapped or obsolete requests ran: %q", events)
	}
}

func TestOutputRecovery(t *testing.T) {
	first := make(chan struct{})
	closed := make(chan struct{}, 2)
	attempt := 0
	a := newWorker(func(*effect) (func(), error) {
		attempt++
		if attempt == 1 {
			close(first)
			return nil, errors.New("unavailable")
		}
		return func() { closed <- struct{}{} }, nil
	})
	defer a.close()
	a.setActive(true)
	<-first
	a.play()
	if a.current.trigger.Load() {
		t.Fatal("failed output accepted a request")
	}
	a.setActive(false)
	a.setActive(true)
	waitFor(t, a.current.ready.Load)
	a.play() // no callback before Home
	a.setActive(false)
	a.setActive(false)
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("device left open in background")
	}
	a.setActive(true)
	waitFor(t, a.current.ready.Load)
	if a.current.trigger.Load() {
		t.Fatal("stale sound after resume")
	}
}
