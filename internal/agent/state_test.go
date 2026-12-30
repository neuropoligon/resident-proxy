package agent

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"exitnode/internal/limits"
)

func TestStateMigration(t *testing.T) {
	dir := t.TempDir()
	old, current := filepath.Join(dir, "legacy.json"), filepath.Join(dir, "current.json")
	now := time.Now()
	key := limits.AccessKey{ID: "first", Value: "fixture", Day: now.Format(dayLayout), Month: now.Format("2006-01"), Used: 21, UsedMonth: 42}
	st := limits.State{Values: limits.Values{QuotaMB: 12}, Keys: []limits.AccessKey{key}}
	if err := limits.Save(old, st); err != nil {
		t.Fatal(err)
	}
	a := &Agent{limPath: current}
	if err := a.loadLimits(old); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("legacy file: %v", err)
	}
	restarted := &Agent{limPath: current}
	if err := restarted.loadLimits(old); err != nil {
		t.Fatal(err)
	}
	key.Limits = st.Values
	if !reflect.DeepEqual(restarted.keys, []limits.AccessKey{key}) || restarted.defaultLimits != st.Values {
		t.Fatal("migration lost key, counters or limits after restart")
	}
}

func TestMigrationFailureKeepsLegacy(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "legacy.json")
	st := limits.State{Keys: []limits.AccessKey{{ID: "first", Value: "fixture"}}}
	if err := limits.Save(old, st); err != nil {
		t.Fatal(err)
	}
	a := &Agent{limPath: filepath.Join(dir, "missing", "state.json")}
	if err := a.loadLimits(old); err == nil {
		t.Fatal("expected write error")
	}
	got, err := limits.Load(old)
	if err != nil || !reflect.DeepEqual(got, st) {
		t.Fatal("lost original state on write failure")
	}
}
