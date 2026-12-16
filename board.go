package main

import "time"

// Navigation belongs to the app. A session decides what its inputs, deadlines
// and results mean; in particular the app doesn't assume a grid or recall phase.
type page int

const (
	library page = iota
	options
	help
	playing
	paused
	results
)

type model struct {
	catalog                      []challenge
	page, helpReturn             page
	selected, choice, difficulty int
	active                       session
}

func (m *model) current() challenge { return m.catalog[m.selected] }

func (m *model) begin(practice bool, now time.Time) {
	m.active = m.current().start(m.difficulty, practice, now)
	m.page, m.choice = playing, 0
}

func (m *model) pause() {
	if m.page == playing {
		m.page, m.choice = paused, 0
	}
}

func (m *model) deadline() time.Time {
	if m.page == playing {
		return m.active.deadline()
	}
	return time.Time{}
}

func (m *model) handle(a action, now time.Time) outcome {
	if m.page == playing {
		if a.key == "Start" {
			m.pause()
			return changed
		}
		result := m.active.handle(a, now)
		if result == finished {
			m.page, m.choice = results, 0
		}
		return result
	}
	if m.page == help {
		if a.key != "B" && a.key != "A" {
			return ignored
		}
		m.page = m.helpReturn
		return changed
	}
	if a.key == "Select" && m.page != paused {
		m.helpReturn, m.page = m.page, help
		return changed
	}
	return m.menu(a, now)
}

func (m *model) menu(a action, now time.Time) outcome {
	if m.page == library {
		if a.key == "A" {
			m.page, m.choice = options, 0
			return changed
		}
		if choose(&m.selected, a.key, len(m.catalog)) == ignored {
			return ignored
		}
		m.difficulty = 0
		return changed
	}
	if m.page == options {
		switch a.key {
		case "Left":
			return choose(&m.difficulty, "Up", len(m.current().levels))
		case "Right":
			return choose(&m.difficulty, "Down", len(m.current().levels))
		}
	}
	switch a.key {
	case "Up", "Down":
		return choose(&m.choice, a.key, 2)
	case "Choice":
		if a.index < 0 || a.index > 1 {
			return ignored
		}
		m.choice = a.index
	case "A":
	case "B":
		if m.page == paused {
			return ignored
		}
		m.page, m.active = library, nil
		return changed
	default:
		return ignored
	}
	return m.confirmChoice(now)
}

func (m *model) confirmChoice(now time.Time) outcome {
	switch {
	case m.page == options:
		m.begin(m.choice == 1, now)
	case m.choice == 1:
		m.page, m.active = library, nil
	case m.page == paused:
		m.active.resume(now)
		m.page = playing
	case m.page == results:
		m.begin(false, now)
	}
	return changed
}
