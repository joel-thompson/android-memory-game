package main

// Keys and taps share a single input path. Indexed actions are touch shortcuts.
type action struct {
	key   string
	index int
}

type outcome int

const (
	ignored outcome = iota
	changed
	placed
	finished
	retrySave
	loadHistory
	clearHistory
)

func choose(index *int, key string, count int) outcome {
	switch {
	case key == "Up" && *index > 0:
		*index--
	case key == "Down" && *index+1 < count:
		*index++
	default:
		return ignored
	}
	return changed
}
