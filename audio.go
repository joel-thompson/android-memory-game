package main

import (
	"encoding/binary"
	"log"
	"math"
	"sync/atomic"
)

const sampleRate = 48000

// A new instance per device lifetime. The UI only requests a one-shot;
// the callback owns the position and advances it by frames, not repaints.
type effect struct {
	ready, trigger atomic.Bool
	remaining      int
}

func (e *effect) render(out []byte) {
	const frames = sampleRate / 12
	if e.trigger.Swap(false) {
		e.remaining = frames
	}
	clear(out)
	for len(out) >= 2 && e.remaining > 0 {
		phase := 2 * math.Pi * 660 * float64(frames-e.remaining) / sampleRate
		sample := 6000 * math.Sin(phase) * float64(e.remaining) / frames
		binary.LittleEndian.PutUint16(out, uint16(int16(sample)))
		e.remaining--
		out = out[2:]
	}
}

type output struct {
	current  *effect // UI thread only
	requests chan *effect
	done     chan struct{}
}

// Opening and closing a device can block. One worker serializes both, even
// when an activity resumes before the preceding open has finished.
func newWorker(open func(*effect) (func(), error)) *output {
	a := &output{requests: make(chan *effect, 1), done: make(chan struct{})}
	go func() {
		defer close(a.done)
		var release func()
		for next := range a.requests {
			if release != nil {
				release()
				release = nil
			}
			if next != nil {
				closeDevice, err := open(next)
				if err != nil {
					log.Printf("Audio unavailable: %v", err)
					continue
				}
				release = closeDevice
				next.ready.Store(true)
			}
		}
	}()
	return a
}

func (a *output) setActive(active bool) {
	if active == (a.current != nil) {
		return
	}
	a.current = nil
	if active {
		a.current = &effect{}
	}
	// One producer: replace an unstarted request instead of blocking Fyne.
	select {
	case <-a.requests:
	default:
	}
	a.requests <- a.current
}

func (a *output) play() {
	if e := a.current; e != nil && e.ready.Load() {
		e.trigger.Store(true)
	}
}

// Only after the window loop, never inside a UI callback.
func (a *output) close() {
	a.setActive(false)
	close(a.requests)
	<-a.done
}
