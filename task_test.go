package main

import (
	"bytes"
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestLegacyStoreRetainsHighWaterMarkAfterDeletingLastTask(t *testing.T) {
	store := &Store{path: filepath.Join(t.TempDir(), "tasks.json")}
	legacy := []byte(`[{"id":7,"text":"old task","done":false}]`)
	if err := os.WriteFile(store.path, legacy, 0o644); err != nil {
		t.Fatal(err)
	}
	tasks, err := store.Load()
	if err != nil || len(tasks) != 1 || tasks[0].ID != 7 {
		t.Fatalf("load legacy store: tasks=%v error=%v", tasks, err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(store.path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("legacy task file mode = %o, want 0600", info.Mode().Perm())
		}
	}

	cmdDelete(store, []string{"7"})
	reopened := &Store{path: store.path}
	if err := reopened.Update(func(state *taskState) error {
		task, err := state.add("replacement")
		if err != nil {
			return err
		}
		if task.ID != 8 {
			t.Fatalf("allocated ID %d, want 8", task.ID)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	tasks, err = reopened.Load()
	if err != nil || len(tasks) != 1 || tasks[0].ID != 8 {
		t.Fatalf("read replacement task: tasks=%v error=%v", tasks, err)
	}
}

func TestConcurrentUpdatesKeepEveryTask(t *testing.T) {
	store := &Store{path: filepath.Join(t.TempDir(), "tasks.json")}
	const updates = 24
	start := make(chan struct{})
	failures := make(chan error, updates)
	var workers sync.WaitGroup
	for i := 0; i < updates; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			otherInstance := &Store{path: store.path}
			failures <- otherInstance.Update(func(state *taskState) error {
				_, err := state.add("concurrent task")
				return err
			})
		}()
	}
	close(start)
	workers.Wait()
	close(failures)
	for err := range failures {
		if err != nil {
			t.Fatal(err)
		}
	}
	tasks, err := store.Load()
	if err != nil || len(tasks) != updates {
		t.Fatalf("got %d tasks, want %d. Read error: %v", len(tasks), updates, err)
	}
	for i, task := range tasks {
		if task.ID != i+1 {
			t.Fatalf("task %d has ID %d, want %d", i, task.ID, i+1)
		}
	}
}

func TestFailedChangesAndCorruptionPreserveFile(t *testing.T) {
	store := &Store{path: filepath.Join(t.TempDir(), "tasks.json")}
	raw := []byte(`[{"id":1,"text":"original","done":false}]`)
	if err := os.WriteFile(store.path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	want := errors.New("rejected change")
	if err := store.Update(func(state *taskState) error {
		state.Tasks[0].Text = "unsaved"
		return want
	}); !errors.Is(err, want) {
		t.Fatalf("Update error = %v, want %v", err, want)
	}
	got, err := os.ReadFile(store.path)
	if err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("rejected change modified the store: %s, error=%v", got, err)
	}

	raw = []byte(`[{"id":1,"text":"truncated"`)
	if err := os.WriteFile(store.path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(*taskState) error {
		t.Fatal("attempted to update a corrupt store")
		return nil
	}); err == nil {
		t.Fatal("accepted a corrupt store")
	}
	got, err = os.ReadFile(store.path)
	if err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("corrupt store changed: %s, error=%v", got, err)
	}
}

func TestSinglePositiveIDRequired(t *testing.T) {
	invalid := [][]string{nil, {"1", "2"}, {"zero"}, {"0"}, {"-1"}}
	for _, args := range invalid {
		if _, err := parseID(args, "todo delete <id>"); err == nil {
			t.Errorf("parseID(%q) accepted invalid arguments", args)
		}
	}
	if id, err := parseID([]string{"42"}, "todo delete <id>"); id != 42 || err != nil {
		t.Fatalf("parseID got ID=%d error=%v", id, err)
	}
}

func TestFailedEncodingLeavesOriginalFile(t *testing.T) {
	store := &Store{path: filepath.Join(t.TempDir(), "tasks.json")}
	raw := []byte(`[{"id":1,"text":"original","done":false}]`)
	if err := os.WriteFile(store.path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(state *taskState) error {
		state.Tasks[0].CreatedAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
		return nil
	}); err == nil {
		t.Fatal("expected JSON encoding to reject the timestamp")
	}
	got, err := os.ReadFile(store.path)
	if err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("failed encode replaced the original store: %s, error=%v", got, err)
	}
}

func TestTaskIDExhaustionDoesNotWrap(t *testing.T) {
	state := taskState{Version: taskStoreVersion, LastID: math.MaxInt}
	if _, err := state.add("overflow"); err == nil || state.LastID != math.MaxInt || len(state.Tasks) != 0 {
		t.Fatal("exhausted ID sequence was mutated")
	}
}
