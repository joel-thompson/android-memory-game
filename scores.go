package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"time"

	"example.com/android-memory-game/history"
)

// The game owns the stable level key and scoring rules, not its position
// in the catalog. Include timing since it affects comparable difficulty.
type condition struct {
	level    string
	rules    int
	settings any
}

func figuresCondition(i int) condition {
	l := levels[i]
	return condition{fmt.Sprintf("grid-%d-shapes-%d-moves-%d", l.side, l.pieces, l.moves), 1,
		map[string]int{"grid": l.side, "shapes": l.pieces, "moves": l.moves,
			"study_ms": int(studyTime.Milliseconds()), "cue_ms": int(cueTime.Milliseconds()), "gap_ms": int(gapTime.Milliseconds())}}
}

func boxesCondition(i int) condition {
	l := boxLevels[i]
	return condition{fmt.Sprintf("boxes-%d-updates-%d", l.count, l.updates), 1,
		map[string]int{"boxes": l.count, "updates": l.updates,
			"study_ms": int(boxStudyTime.Milliseconds()), "cue_ms": int(boxCueTime.Milliseconds()), "gap_ms": int(boxGapTime.Milliseconds())}}
}

type recallMetrics struct {
	Correct int `json:"correct"`
	Total   int `json:"total"`
	Perfect int `json:"perfect_boards"`
	Boards  int `json:"boards"`
}

func (r recallBoard) tally(items int) recallMetrics {
	return recallMetrics{r.correct, r.boards * items, r.perfect, r.boards}
}

func (f *figures) metrics() any { return f.tally(f.pieces) }
func (b *boxes) metrics() any   { return b.tally(b.count) }

// Snapshot on the model thread. No session state is shared with the writer.
func (m *model) completedRecord(now time.Time) (history.Record, error) {
	c := m.current()
	cfg := c.condition(m.difficulty)
	settings, err := json.Marshal(cfg.settings)
	if err != nil {
		return history.Record{}, err
	}
	metrics, err := json.Marshal(m.active.metrics())
	return history.Record{
		Version: history.Version, ID: fmt.Sprintf("%016x%016x", rand.Uint64(), rand.Uint64()),
		GameID: c.id, CompletedAt: now.UTC(), LevelID: cfg.level, Rules: cfg.rules,
		Mode: "play", Settings: settings, Metrics: metrics,
	}, err
}
