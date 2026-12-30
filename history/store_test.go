package history

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func sample() Record {
	return Record{Version: Version, GameID: "figures", ID: "one", CompletedAt: time.Unix(123, 0).UTC(),
		Rules: 1, LevelID: "easy", Mode: "play", Settings: json.RawMessage(`{"moves":5}`), Metrics: json.RawMessage(`{"hits":12}`)}
}

func TestJournal(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "history")
	j := Journal{Dir: dir}
	a, b := sample(), sample()
	b.ID, b.GameID, b.Metrics = "two", "another-game", json.RawMessage(`{"streams":[{"hits":4}]}`)
	check := func(game string, want ...Record) {
		t.Helper()
		got, bad, err := (Journal{Dir: dir}).Load(game)
		if err != nil || bad != 0 || !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: got %+v, skipped %d: %v", game, got, bad, err)
		}
	}
	check(a.GameID)
	done := make(chan error)
	for _, r := range []Record{a, b, a, a} {
		go func() { done <- j.Append(r) }()
	}
	for range 4 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	check(a.GameID, a)
	data, err := os.ReadFile(filepath.Join(dir, "figures.jsonl"))
	if err != nil || bytes.Count(data, []byte{'\n'}) != 1 {
		t.Fatal("duplicate append", err)
	}
	if err := j.Clear(a.GameID); err != nil {
		t.Fatal(err)
	}
	check(a.GameID)
	check(b.GameID, b)
}

func TestRecovery(t *testing.T) {
	j := Journal{Dir: t.TempDir()}
	a, b := sample(), sample()
	b.ID = "two"
	path := filepath.Join(j.Dir, "figures.jsonl")
	valid, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	prefix := []byte("invalid\n" + string(valid) + "\n{\"version\":2}\n{\"version\":")
	if err := os.WriteFile(path, prefix, 0600); err != nil {
		t.Fatal(err)
	}
	if err := j.Append(b); err != nil {
		t.Fatal(err)
	}
	got, bad, err := j.Load(a.GameID)
	if err != nil || bad != 3 || !reflect.DeepEqual(got, []Record{a, b}) {
		t.Fatal(got, bad, err)
	}
	if data, err := os.ReadFile(path); err != nil || !bytes.HasPrefix(data, prefix) {
		t.Fatal("lost unreadable data", err)
	}
}

func TestStorageErrors(t *testing.T) {
	j := Journal{Dir: t.TempDir()}
	if j.Clear("../outside") == nil || j.Append(Record{}) == nil || (Journal{}).Append(sample()) == nil {
		t.Fatal("unsafe or incomplete input accepted")
	}
	if err := os.Mkdir(filepath.Join(j.Dir, "figures.jsonl"), 0700); err != nil {
		t.Fatal(err)
	}
	if j.Append(sample()) == nil {
		t.Fatal("failed write reported success")
	}
}
