package main

import "example.com/android-memory-game/history"

type saveState struct {
	record history.Record
	failed bool
}

// Serialize sparse operations in input order, so opening History immediately
// after Results sees the write. Never wait for a Fyne callback from a worker.
func (v *view) enqueue(work func(history.Store) func()) {
	previous, store, post := v.pending, v.store, v.post
	done := make(chan struct{})
	v.pending = done
	go func() {
		defer close(done)
		if previous != nil {
			<-previous
		}
		post(work(store))
	}()
}

func (v *view) updateHistory(h *historyBrowser, c challenge, clearGame bool) {
	v.enqueue(func(store history.Store) func() {
		if clearGame {
			err := store.Clear(c.id)
			return func() {
				if v.model.browser != h {
					return
				}
				h.clearing, h.clearFailed = false, err != nil
				if err == nil {
					h.levels = make([]levelHistory, len(c.levels))
					h.skipped, h.cursor, h.canClear = 0, 0, false
				}
				v.refresh()
			}
		}
		rows, skipped, err := store.Load(c.id)
		data, hidden := historyLevels(c, rows)
		return func() {
			if v.model.browser != h {
				return
			}
			h.canClear = len(rows)+skipped > 0
			h.levels, h.skipped = data, skipped+hidden
			h.loading, h.failed = false, err != nil
			v.refresh()
		}
	})
}

func (v *view) save(s *saveState) {
	record := s.record
	v.enqueue(func(store history.Store) func() {
		err := store.Append(record)
		return func() {
			if v.model.saving != s {
				return
			}
			if err != nil {
				s.failed = true
			} else {
				v.model.saving = nil
			}
			if v.model.page == results {
				v.refresh()
			}
		}
	})
}
