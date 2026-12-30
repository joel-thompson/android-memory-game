package main

import "time"

// Navigation belongs to the app. A session decides what its inputs, deadlines
// and results mean; in particular the app doesn't assume a grid or recall phase.
type page int

const (
	library page = iota
	options
	libraryHelp
	help
	controls
	playing
	paused
	results
	historyPage
	historyDetail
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
	saving                       *saveState
	browser                      *historyBrowser
}

func (m *model) current() challenge { return m.catalog[m.selected] }

func (m *model) begin(practice bool, now time.Time) {
	m.saving = nil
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
	if m.browser != nil {
		return m.browseHistory(a)
	}
	if m.page == playing {
		if a.key == "Start" {
			m.pause(now)
			return changed
		}
		result := m.active.handle(a, now)
		// Examples and replays consume Cancel to leave. Everywhere else
		// it pauses without undoing a placement or changing a digit.
		if a.key == "Cancel" && result == ignored {
			m.pause(now)
			return changed
		}
		if result == finished {
			m.returnToMenu(results)
			if m.page == results {
				r, err := m.completedRecord(now)
				m.saving = &saveState{record: r, failed: err != nil}
			}
		}
		return result
	}
	if m.page == results && a.key == "Start" && m.saving != nil && m.saving.failed && m.saving.record.ID != "" {
		m.saving.failed = false
		return retrySave
	}
	if a.key == "B" || a.key == "Cancel" {
		return m.back(now)
	}
	if m.page == libraryHelp || m.page == controls {
		return ignored // Reference pages only accept Back.
	}
	if a.key == "Select" {
		switch m.page {
		case library:
			m.page = libraryHelp
		case options, results:
			m.helpReturn = &helpOrigin{m.page, m.choice, m.active}
			m.page, m.choice, m.active = help, 0, nil
		default:
			return ignored
		}
		return changed
	}
	return m.menu(a, now)
}

// Back dismisses a menu independently of its highlighted choice. During
// play the session owns B (e.g. Undo), and at the library there's no parent.
func (m *model) back(now time.Time) outcome {
	switch m.page {
	case libraryHelp:
		m.page = library
	case controls:
		m.page = help // keep Controls highlighted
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
	if next == library {
		m.saving = nil
	}
	if next != results {
		m.active = nil
	}
}

// How to play ends with Controls; Pause starts with Resume and ends with exit.
func (m *model) menuSize() int {
	if m.page == help && m.current().example == nil {
		return 1
	}
	if m.page == options || m.page == results || (m.page == paused && m.active.canRestart()) {
		return 3
	}
	return 2
}

func (m *model) browse(a action) outcome {
	previous := m.selected
	switch a.key {
	case "Choice":
		if a.index < 0 || a.index >= len(m.catalog) {
			return ignored
		}
		m.selected = a.index
		fallthrough
	case "A":
		m.page, m.choice = options, 0
	default:
		if choose(&m.selected, a.key, len(m.catalog)) == ignored {
			return ignored
		}
	}
	if m.selected != previous {
		m.difficulty = 0
	}
	return changed
}

func (m *model) menu(a action, now time.Time) outcome {
	if m.page == library {
		return m.browse(a)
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
	case (m.page == options && m.choice == 2) || (m.page == results && m.choice == 1):
		m.browser = &historyBrowser{from: m.page, level: m.difficulty, loading: true}
		m.page = historyPage
		return loadHistory
	case m.page == options:
		m.begin(m.choice == 1, now)
	case m.page == help:
		if m.choice == m.menuSize()-1 {
			m.page = controls
		} else {
			m.active, m.page = m.current().example(), playing
		}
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
