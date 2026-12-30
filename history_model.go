package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"example.com/android-memory-game/history"
)

type historyEntry struct {
	date                 time.Time
	score, detail, extra string
}

type levelHistory struct {
	entries                  []historyEntry // newest first
	best, recent, comparison string
	trend                    []float64 // normalized heights, oldest to newest
}

type historyBrowser struct {
	from                                        page
	level, cursor                               int
	levels                                      []levelHistory
	loading, failed                             bool
	skipped                                     int
	canClear, confirming, clearing, clearFailed bool
	confirmChoice                               int
}

// Keep the caller's level, choice and session intact while browsing.
func (m *model) browseHistory(a action) outcome {
	h := m.browser
	if h.confirming {
		return h.confirmClear(a)
	}
	if a.key == "B" || a.key == "Cancel" {
		if m.page == historyDetail {
			m.page = historyPage
		} else {
			m.page, m.browser = h.from, nil
		}
		return changed
	}
	if h.loading || h.clearing || h.failed || m.page == historyDetail {
		return ignored
	}
	count := len(h.levels[h.level].entries)
	switch a.key {
	case "Start":
		if !h.canClear {
			return ignored
		}
		h.confirming, h.confirmChoice = true, 0
	case "Left", "Right":
		direction := "Up"
		if a.key == "Right" {
			direction = "Down"
		}
		if choose(&h.level, direction, len(h.levels)) == ignored {
			return ignored
		}
		h.cursor = 0
	case "Choice":
		if a.index < 0 || a.index >= count {
			return ignored
		}
		h.cursor = a.index
		fallthrough
	case "A":
		if count == 0 {
			return ignored
		}
		m.page = historyDetail
	default:
		return choose(&h.cursor, a.key, count)
	}
	return changed
}

func (h *historyBrowser) confirmClear(a action) outcome {
	switch a.key {
	case "B", "Cancel":
		h.confirming = false
		return changed
	case "Choice":
		if a.index < 0 || a.index > 1 {
			return ignored
		}
		h.confirmChoice = a.index
	case "A":
	default:
		return choose(&h.confirmChoice, a.key, 2)
	}
	h.confirming = false
	if h.confirmChoice == 0 {
		return changed
	}
	h.clearing = true
	return clearHistory
}

// Group on the worker before publishing. Do not mix loads, timings or
// scoring revisions even if a new release reuses the same displayed level.
func historyLevels(c challenge, rows []history.Record) ([]levelHistory, int) {
	grouped := make([][]history.Record, len(c.levels))
	keys := make(map[string]int)
	settings := make([][]byte, len(c.levels))
	rules := make([]int, len(c.levels))
	for i := range c.levels {
		cfg := c.condition(i)
		keys[cfg.level], rules[i] = i, cfg.rules
		settings[i], _ = json.Marshal(cfg.settings)
	}
	skipped := 0
	for _, r := range rows {
		i, ok := keys[r.LevelID]
		if !ok || r.GameID != c.id || r.Mode != "play" || r.Rules != rules[i] || !bytes.Equal(settings[i], r.Settings) {
			skipped++
			continue
		}
		grouped[i] = append(grouped[i], r)
	}
	out := make([]levelHistory, len(c.levels))
	for i, group := range grouped {
		slices.SortStableFunc(group, func(a, b history.Record) int { return b.CompletedAt.Compare(a.CompletedAt) })
		out[i] = c.summarize(group)
		skipped += len(group) - len(out[i].entries)
	}
	return out, skipped
}

func recallHistory(noun string) func([]history.Record) levelHistory {
	return func(rows []history.Record) levelHistory {
		var h levelHistory
		var best float64
		var recent, previous float64
		for _, r := range rows {
			var s recallMetrics
			if json.Unmarshal(r.Metrics, &s) != nil || s.Total <= 0 || s.Correct < 0 || s.Correct > s.Total ||
				s.Boards <= 0 || s.Perfect < 0 || s.Perfect > s.Boards {
				continue
			}
			accuracy := float64(s.Correct) / float64(s.Total)
			best = max(best, accuracy)
			if len(h.trend) < 10 {
				if len(h.trend) < 5 {
					recent += accuracy
				} else {
					previous += accuracy
				}
				h.trend = append(h.trend, accuracy)
			}
			h.entries = append(h.entries, historyEntry{
				date: r.CompletedAt, score: fmt.Sprintf("%.0f%%", accuracy*100),
				detail: fmt.Sprintf("%d / %d %s correct", s.Correct, s.Total, noun),
				extra:  fmt.Sprintf("%d / %d perfect boards", s.Perfect, s.Boards),
			})
		}
		slices.Reverse(h.trend)
		h.best = fmt.Sprintf("%.0f%%", best*100)
		if n := min(5, len(h.trend)); n > 0 {
			h.recent = fmt.Sprintf("Average of %d:  %.1f%%", n, recent*100/float64(n))
		}
		h.comparison = "Compare after 10 games"
		if len(h.trend) == 10 {
			change := (recent - previous) / 5 * 100
			if change > -0.05 && change < 0.05 {
				h.comparison = "Same as previous 5"
			} else {
				h.comparison = fmt.Sprintf("%+.1f pp vs previous 5", change)
			}
		}
		return h
	}
}
