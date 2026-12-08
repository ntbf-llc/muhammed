package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/gofrs/flock"
)

const taskStoreVersion = 1

type Task struct {
	ID          int        `json:"id"`
	Text        string     `json:"text"`
	Done        bool       `json:"done"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type taskState struct {
	Version int    `json:"version"`
	LastID  int    `json:"last_id"`
	Tasks   []Task `json:"tasks"`
}

func (s *taskState) add(text string) (Task, error) {
	if s.LastID == math.MaxInt {
		return Task{}, fmt.Errorf("no more task IDs are available")
	}
	s.LastID++
	task := Task{ID: s.LastID, Text: text, CreatedAt: time.Now()}
	s.Tasks = append(s.Tasks, task)
	return task, nil
}

type Store struct {
	path string
}

func NewStore() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolving home directory: %w", err)
	}
	dir := filepath.Join(home, ".muhammed-todo")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("creating data directory: %w", err)
	}
	return &Store{path: filepath.Join(dir, "tasks.json")}, nil
}

func (s *Store) Load() ([]Task, error) {
	var state taskState
	err := s.withLock(func() error {
		var err error
		state, err = s.read()
		return err
	})
	return state.Tasks, err
}

func (s *Store) Update(change func(*taskState) error) error {
	return s.withLock(func() error {
		state, err := s.read()
		if err != nil {
			return err
		}
		if err := change(&state); err != nil {
			return err
		}
		return s.save(state)
	})
}

func (s *Store) withLock(run func() error) error {
	// Lock a separate file so replacing the task file cannot replace the lock.
	lock := flock.New(s.path+".lock", flock.SetFlag(os.O_CREATE|os.O_RDWR), flock.SetPermissions(0o600))
	if err := lock.Lock(); err != nil {
		return fmt.Errorf("locking task store: %w", err)
	}
	defer lock.Close()
	return run()
}

func (s *Store) read() (taskState, error) {
	info, err := os.Lstat(s.path)
	if os.IsNotExist(err) {
		return taskState{Version: taskStoreVersion, Tasks: []Task{}}, nil
	}
	if err != nil {
		return taskState{}, fmt.Errorf("checking tasks file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return taskState{}, fmt.Errorf("tasks file must be a regular file")
	}

	file, err := os.Open(s.path)
	if err != nil {
		return taskState{}, fmt.Errorf("opening tasks file: %w", err)
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return taskState{}, fmt.Errorf("checking open tasks file: %w", err)
	}
	if !os.SameFile(info, opened) {
		return taskState{}, fmt.Errorf("tasks file changed while opening it")
	}
	if runtime.GOOS != "windows" && opened.Mode().Perm()&0o077 != 0 {
		if err := file.Chmod(0o600); err != nil {
			return taskState{}, fmt.Errorf("restricting tasks file permissions: %w", err)
		}
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return taskState{}, fmt.Errorf("reading tasks file: %w", err)
	}
	return decodeState(data)
}

func decodeState(data []byte) (taskState, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return taskState{}, fmt.Errorf("tasks file is empty")
	}

	var state taskState
	legacy := data[0] == '[' || bytes.Equal(data, []byte("null"))
	if legacy {
		state.Version = taskStoreVersion
		if err := json.Unmarshal(data, &state.Tasks); err != nil {
			return taskState{}, fmt.Errorf("parsing legacy tasks file: %w", err)
		}
		if state.Tasks == nil {
			state.Tasks = []Task{}
		}
	} else {
		if err := json.Unmarshal(data, &state); err != nil {
			return taskState{}, fmt.Errorf("parsing tasks file: %w", err)
		}
		if state.Version != taskStoreVersion || state.LastID < 0 || state.Tasks == nil {
			return taskState{}, fmt.Errorf("invalid or unsupported task store")
		}
	}

	ids := make(map[int]struct{}, len(state.Tasks))
	for _, task := range state.Tasks {
		if _, found := ids[task.ID]; found || task.ID <= 0 {
			return taskState{}, fmt.Errorf("invalid or duplicate task ID %d", task.ID)
		}
		ids[task.ID] = struct{}{}
		if task.ID > state.LastID {
			if !legacy {
				return taskState{}, fmt.Errorf("task ID %d exceeds the stored last ID", task.ID)
			}
			state.LastID = task.ID
		}
	}
	return state, nil
}

func (s *Store) save(state taskState) error {
	temp, err := os.CreateTemp(filepath.Dir(s.path), ".tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("creating temporary tasks file: %w", err)
	}
	defer os.Remove(temp.Name())
	defer temp.Close()

	encoder := json.NewEncoder(temp)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(state); err != nil {
		return fmt.Errorf("encoding tasks: %w", err)
	}
	if err := temp.Sync(); err != nil {
		return fmt.Errorf("syncing temporary tasks file: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("closing temporary tasks file: %w", err)
	}
	if err := os.Rename(temp.Name(), s.path); err != nil {
		return fmt.Errorf("replacing tasks file: %w", err)
	}
	return nil
}
