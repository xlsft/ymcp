// Package store keeps tasks in a JSON file.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Task is one entry of the list.
type Task struct {
	ID      int       `json:"id"`
	Title   string    `json:"title"`
	Done    bool      `json:"done"`
	Created time.Time `json:"created"`
}

// Store is a list of tasks backed by a JSON file.
type Store struct {
	path  string
	tasks []Task
	next  int
}

type fileFormat struct {
	Next  int    `json:"next"`
	Tasks []Task `json:"tasks"`
}

// ErrNotFound is returned when no task has the given id.
var ErrNotFound = errors.New("task not found")

// Open loads the store at path; a missing file is an empty store.
func Open(path string) (*Store, error) {
	s := &Store{path: path, next: 1}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var f fileFormat
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	s.tasks = f.Tasks
	s.next = f.Next
	if s.next < 1 {
		s.next = 1
	}
	return s, nil
}

// Save writes the store back to its file atomically.
func (s *Store) Save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(fileFormat{Next: s.next, Tasks: s.tasks}, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// Add appends a task and returns it.
func (s *Store) Add(title string, now time.Time) (Task, error) {
	if strings.TrimSpace(title) == "" {
		return Task{}, errors.New("a task needs a title")
	}
	t := Task{ID: s.next, Title: title, Created: now}
	s.next++
	s.tasks = append(s.tasks, t)
	return t, nil
}

// List returns the tasks ordered by id.
func (s *Store) List() []Task {
	out := append([]Task(nil), s.tasks...)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Done marks a task as done.
func (s *Store) Done(id int) error {
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Done = true
			return nil
		}
	}
	return ErrNotFound
}

// Clear removes all done tasks and returns how many were removed.
func (s *Store) Clear() int {
	kept := s.tasks[:0]
	removed := 0
	for _, t := range s.tasks {
		if t.Done {
			removed++
			continue
		}
		kept = append(kept, t)
	}
	s.tasks = kept
	return removed
}

// Remove deletes a task.
func (s *Store) Remove(id int) error {
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}
