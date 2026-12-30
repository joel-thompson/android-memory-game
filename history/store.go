// Package history stores completed games without interpreting their scoring rules.
package history

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

const Version = 1

type Record struct {
	Version     int             `json:"version"`
	ID          string          `json:"id"`
	GameID      string          `json:"game_id"`
	CompletedAt time.Time       `json:"completed_at"`
	Rules       int             `json:"rules_version"`
	LevelID     string          `json:"level_id"`
	Mode        string          `json:"mode"`
	Settings    json.RawMessage `json:"settings"`
	Metrics     json.RawMessage `json:"metrics"`
}

func (r Record) valid() bool {
	return r.Version == Version && r.ID != "" && !r.CompletedAt.IsZero() &&
		r.Rules > 0 && r.LevelID != "" && r.Mode != "" && len(r.Settings) > 0 && len(r.Metrics) > 0
}

type Store interface {
	Append(Record) error
	Load(game string) (records []Record, skipped int, err error)
	Clear(game string) error
}

// One journal per game makes clearing independent of all other games. Only
// explicit Clear removes data (including unreadable or newer-format lines).
type Journal struct{ Dir string }

var gameID = regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")

func (j Journal) access(game string, fn func(string) error) error {
	if !filepath.IsAbs(j.Dir) || !gameID.MatchString(game) {
		return errors.New("invalid history location or game ID")
	}
	if err := os.MkdirAll(j.Dir, 0700); err != nil {
		return err
	}
	// Lock a stable file, not the journal that Clear can unlink. Closing it
	// releases the OS lock even if another desktop instance is waiting.
	f, err := os.OpenFile(filepath.Join(j.Dir, ".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := lock(f); err != nil {
		return err
	}
	return fn(filepath.Join(j.Dir, game+".jsonl"))
}

func (j Journal) Clear(game string) error {
	return j.access(game, func(path string) error {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	})
}

// Read through malformed and future records without ever rewriting them.
// A missing newline alone doesn't invalidate an otherwise complete result.
func scan(f *os.File, game string, visit func(Record)) (skipped int, terminated bool, err error) {
	reader := bufio.NewReader(f)
	terminated = true
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil && err != io.EOF {
			return skipped, false, err
		}
		if len(line) > 0 {
			terminated = line[len(line)-1] == '\n'
			var r Record
			if json.Unmarshal(line, &r) != nil || !r.valid() || r.GameID != game {
				skipped++
			} else {
				visit(r)
			}
		}
		if err == io.EOF {
			return skipped, terminated, nil
		}
	}
}

func (j Journal) Load(game string) (records []Record, skipped int, err error) {
	err = j.access(game, func(path string) error {
		f, err := os.Open(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer f.Close()
		seen := make(map[string]bool)
		skipped, _, err = scan(f, game, func(r Record) {
			if !seen[r.ID] {
				records = append(records, r)
				seen[r.ID] = true
			}
		})
		return err
	})
	return
}

func (j Journal) Append(r Record) error {
	if !r.valid() {
		return fmt.Errorf("invalid history record %q", r.ID)
	}
	line, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return j.access(r.GameID, func(path string) error {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0600)
		if err != nil {
			return err
		}
		duplicate := false
		_, terminated, err := scan(f, r.GameID, func(old Record) {
			if old.ID == r.ID {
				duplicate = true
			}
		})
		if err == nil && !duplicate {
			if !terminated { // isolate an interrupted tail from the next result
				line = append([]byte{'\n'}, line...)
			}
			_, err = f.Write(append(line, '\n'))
		}
		if err == nil {
			err = f.Sync()
		}
		return errors.Join(err, f.Close())
	})
}
