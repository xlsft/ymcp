package store

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if _, err := s.Add("write tests", now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Add("ship it", now); err != nil {
		t.Fatal(err)
	}
	if err := s.Done(1); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	got := s2.List()
	if len(got) != 2 || !got[0].Done || got[1].Done || got[1].Title != "ship it" {
		t.Fatalf("unexpected tasks: %+v", got)
	}
	if tk, _ := s2.Add("third", now); tk.ID != 3 {
		t.Fatalf("ids must keep counting, got %d", tk.ID)
	}
}

func TestClear(t *testing.T) {
	s, _ := Open(filepath.Join(t.TempDir(), "x.json"))
	s.Add("a", time.Now())
	s.Add("b", time.Now())
	s.Add("c", time.Now())
	if err := s.Done(1); err != nil {
		t.Fatal(err)
	}
	if err := s.Done(3); err != nil {
		t.Fatal(err)
	}
	if n := s.Clear(); n != 2 {
		t.Fatalf("Clear: got %d removed, want 2", n)
	}
	got := s.List()
	if len(got) != 1 || got[0].Title != "b" {
		t.Fatalf("unexpected tasks after Clear: %+v", got)
	}
	if n := s.Clear(); n != 0 {
		t.Fatalf("Clear on no done tasks: got %d, want 0", n)
	}
}

func TestRemoveAndErrors(t *testing.T) {
	s, _ := Open(filepath.Join(t.TempDir(), "x.json"))
	if _, err := s.Add("", time.Now()); err == nil {
		t.Fatal("empty title must fail")
	}
	s.Add("a", time.Now())
	if err := s.Remove(1); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if err := s.Done(42); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
