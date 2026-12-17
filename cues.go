package main

import (
	"math"
	"time"
)

// A timed presentation ends after the last gap. What follows (and how to
// step through the same cues in Practice) is up to the session.
type cueClock struct {
	due         time.Time // phase boundary, not the next countdown tick
	secondsLeft int
	remaining   int
	showing     bool
	exposure    time.Duration
	gap         time.Duration
}

func startCues(now time.Time, count int, study, exposure, gap time.Duration) cueClock {
	return cueClock{
		due: now.Add(study), secondsLeft: int(math.Ceil(study.Seconds())),
		remaining: count, exposure: exposure, gap: gap,
	}
}

func (c *cueClock) resume(pausedFor time.Duration) {
	if !c.due.IsZero() {
		c.due = c.due.Add(pausedFor)
	}
}

// Count back from the original study deadline so late ticks don't extend it.
func (c *cueClock) deadline() time.Time {
	if c.secondsLeft > 1 {
		return c.due.Add(-time.Duration(c.secondsLeft-1) * time.Second)
	}
	return c.due
}

type cueEvent int

const (
	noTick cueEvent = iota
	countdown
	showCue
	hideCue
	cuesOver
)

func (c *cueClock) tick(now time.Time) cueEvent {
	if c.due.IsZero() || now.Before(c.deadline()) {
		return noTick
	}
	if now.Before(c.due) {
		c.secondsLeft = int(math.Ceil(c.due.Sub(now).Seconds()))
		return countdown
	}
	// A late tick may skip a number, but never skip or shorten a cue.
	c.secondsLeft = 0
	if c.showing {
		c.showing, c.due = false, now.Add(c.gap)
		return hideCue
	}
	if c.remaining == 0 {
		c.due = time.Time{}
		return cuesOver
	}
	c.remaining--
	c.showing, c.due = true, now.Add(c.exposure)
	return showCue
}
