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

// Help can launch a separate session. Keep the caller's focus and completed
// session together until the player backs out of Help itself.
type helpOrigin struct {
	page   page
	choice int
	active session
}

type model struct {
	catalog                      []challenge
	page                         page
	helpReturn                   *helpOrigin
	selected, choice, difficulty int
	active                       session
	pausedAt                     time.Time
}

func (m *model) current() challenge { return m.catalog[m.selected] }

func (m *model) begin(practice bool, now time.Time) {
	m.active = m.current().start(m.difficulty, practice, now)
	m.page, m.choice = playing, 0
}

func (m *model) pause(now time.Time) {
	if m.page == playing {
		m.page, m.choice, m.pausedAt = paused, 0, now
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
			m.pause(now)
			return changed
		}
		result := m.active.handle(a, now)
		if result == finished {
			m.returnToMenu(results)
		}
		return result
	}
	if a.key == "B" {
		return m.back(now)
	}
	if m.page == help {
		if a.key != "A" || m.current().example == nil {
			return ignored
		}
		m.active, m.page = m.current().example(), playing
		return changed
	}
	if a.key == "Select" && m.page != paused {
		m.helpReturn = &helpOrigin{m.page, m.choice, m.active}
		m.page, m.choice, m.active = help, 0, nil
		return changed
	}
	return m.menu(a, now)
}

// Back dismisses a menu independently of its highlighted choice. During
// play the session owns B (e.g. Undo), and at the library there's no parent.
func (m *model) back(now time.Time) outcome {
	switch m.page {
	case help:
		from := m.helpReturn
		m.page, m.choice, m.active = from.page, from.choice, from.active
		m.helpReturn = nil
	case paused:
		m.active.resume(now.Sub(m.pausedAt))
		m.page, m.choice = playing, 0
	case options, results:
		m.returnToMenu(library)
	default:
		return ignored
	}
	return changed
}

// Finishing the example and leaving it through Pause both return to Help.
func (m *model) returnToMenu(next page) {
	if m.helpReturn != nil {
		next = help
	}
	m.page, m.choice = next, 0
	if next != results {
		m.active = nil
	}
}

// Pause always starts with Resume and ends with the exit. Only an
// unfinished board (or example) has a Restart action between them.
func (m *model) menuSize() int {
	if m.page == paused && m.active.canRestart() {
		return 3
	}
	return 2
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
		return choose(&m.choice, a.key, m.menuSize())
	case "Choice":
		if a.index < 0 || a.index >= m.menuSize() {
			return ignored
		}
		m.choice = a.index
	case "A":
	default:
		return ignored
	}
	return m.confirmChoice(now)
}

func (m *model) confirmChoice(now time.Time) outcome {
	switch {
	case m.page == options:
		m.begin(m.choice == 1, now)
	case m.choice == m.menuSize()-1:
		m.returnToMenu(library)
	case m.page == paused:
		if m.choice == 0 {
			return m.back(now)
		}
		m.active.restart(now)
		m.page, m.choice = playing, 0
	case m.page == results:
		m.begin(false, now)
	}
	return changed
}
