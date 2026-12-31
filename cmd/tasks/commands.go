package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/xlsft/ymcp-pipeline-sandbox/internal/store"
)

type command func(args []string, out io.Writer, path string) error

const version = "0.1.0"

var commands = map[string]command{
	"add":     cmdAdd,
	"list":    cmdList,
	"done":    cmdDone,
	"rm":      cmdRemove,
	"clear":   cmdClear,
	"count":   cmdCount,
	"version": cmdVersion,
}

func cmdVersion(args []string, out io.Writer, path string) error {
	fmt.Fprintf(out, "%s\n", version)
	return nil
}

func cmdAdd(args []string, out io.Writer, path string) error {
	s, err := store.Open(path)
	if err != nil {
		return err
	}
	t, err := s.Add(strings.Join(args, " "), time.Now())
	if err != nil {
		return err
	}
	if err := s.Save(); err != nil {
		return err
	}
	fmt.Fprintf(out, "added %d: %s\n", t.ID, t.Title)
	return nil
}

func cmdList(args []string, out io.Writer, path string) error {
	all := false
	for _, a := range args {
		if a == "--all" {
			all = true
		}
	}
	s, err := store.Open(path)
	if err != nil {
		return err
	}
	tasks := s.List()
	if !all {
		open := tasks[:0]
		for _, t := range tasks {
			if !t.Done {
				open = append(open, t)
			}
		}
		tasks = open
	}
	if len(tasks) == 0 {
		fmt.Fprintln(out, "no tasks")
		return nil
	}
	for _, t := range tasks {
		mark := " "
		if t.Done {
			mark = "x"
		}
		fmt.Fprintf(out, "[%s] %3d  %s\n", mark, t.ID, t.Title)
	}
	return nil
}

func cmdCount(args []string, out io.Writer, path string) error {
	s, err := store.Open(path)
	if err != nil {
		return err
	}
	open := 0
	for _, t := range s.List() {
		if !t.Done {
			open++
		}
	}
	fmt.Fprintf(out, "%d open\n", open)
	return nil
}

func cmdDone(args []string, out io.Writer, path string) error {
	return withID(args, path, func(s *store.Store, id int) error {
		if err := s.Done(id); err != nil {
			return err
		}
		fmt.Fprintf(out, "done %d\n", id)
		return nil
	})
}

func cmdRemove(args []string, out io.Writer, path string) error {
	return withID(args, path, func(s *store.Store, id int) error {
		if err := s.Remove(id); err != nil {
			return err
		}
		fmt.Fprintf(out, "removed %d\n", id)
		return nil
	})
}

func cmdClear(args []string, out io.Writer, path string) error {
	s, err := store.Open(path)
	if err != nil {
		return err
	}
	n := s.Clear()
	if err := s.Save(); err != nil {
		return err
	}
	fmt.Fprintf(out, "cleared %d\n", n)
	return nil
}

func withID(args []string, path string, fn func(*store.Store, int) error) error {
	if len(args) != 1 {
		return fmt.Errorf("want exactly one task id")
	}
	id, err := parseID(args[0])
	if err != nil {
		return err
	}
	s, err := store.Open(path)
	if err != nil {
		return err
	}
	if err := fn(s, id); err != nil {
		return err
	}
	return s.Save()
}

func parseID(s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("task id must be a positive number, got %q", s)
	}
	return id, nil
}
