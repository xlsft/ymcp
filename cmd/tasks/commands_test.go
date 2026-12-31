package main

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func exec(t *testing.T, path string, args ...string) string {
	t.Helper()
	var buf bytes.Buffer
	if err := run(args, &buf, path); err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	return buf.String()
}

func TestCLI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if got := exec(t, path, "list"); got != "no tasks\n" {
		t.Fatalf("list on empty: %q", got)
	}
	exec(t, path, "add", "buy", "milk")
	exec(t, path, "add", "call mom")
	exec(t, path, "done", "1")

	got := exec(t, path, "list")
	if strings.Contains(got, "buy milk") {
		t.Fatalf("list hid done task: %q", got)
	}
	if !strings.Contains(got, "[ ]   2  call mom") {
		t.Fatalf("list: %q", got)
	}

	gotAll := exec(t, path, "list", "--all")
	if !strings.Contains(gotAll, "[x]   1  buy milk") || !strings.Contains(gotAll, "[ ]   2  call mom") {
		t.Fatalf("list --all: %q", gotAll)
	}

	if got := exec(t, path, "count"); got != "1 open\n" {
		t.Fatalf("count: %q", got)
	}

	exec(t, path, "rm", "2")
	if strings.Contains(exec(t, path, "list", "--all"), "call mom") {
		t.Fatal("rm did not remove")
	}

	if got := exec(t, path, "list"); got != "no tasks\n" {
		t.Fatalf("list with only done tasks: %q", got)
	}
}

func TestClear(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	exec(t, path, "add", "buy", "milk")
	exec(t, path, "add", "call mom")
	exec(t, path, "done", "1")

	if got := exec(t, path, "clear"); got != "cleared 1\n" {
		t.Fatalf("clear: %q", got)
	}

	gotAll := exec(t, path, "list", "--all")
	if strings.Contains(gotAll, "buy milk") {
		t.Fatalf("clear did not remove done task: %q", gotAll)
	}
	if !strings.Contains(gotAll, "call mom") {
		t.Fatalf("clear removed an open task: %q", gotAll)
	}

	if got := exec(t, path, "clear"); got != "cleared 0\n" {
		t.Fatalf("clear with no done tasks: %q", got)
	}
}

func TestVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if got := exec(t, path, "version"); got != "0.1.0\n" {
		t.Fatalf("version: %q", got)
	}
}

func TestErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	var buf bytes.Buffer
	if err := run([]string{"nope"}, &buf, path); err == nil {
		t.Fatal("unknown command must fail")
	}
	if err := run([]string{"done", "x"}, &buf, path); err == nil {
		t.Fatal("bad id must fail")
	}
	if err := run([]string{"rm", "7"}, &buf, path); err == nil {
		t.Fatal("missing id must fail")
	}
}

func TestFormatError(t *testing.T) {
	cases := []struct {
		args []string
		err  error
		want string
	}{
		{args: []string{"add"}, err: errors.New("a task needs a title"), want: "tasks add: a task needs a title"},
		{args: []string{"done", "x"}, err: errors.New(`task id must be a positive number, got "x"`), want: `tasks done: task id must be a positive number, got "x"`},
		{args: []string{"nope"}, err: errors.New(`unknown command "nope"`), want: `tasks: unknown command "nope"`},
		{args: nil, err: errors.New("boom"), want: "tasks: boom"},
	}
	for _, c := range cases {
		if got := formatError(c.args, c.err); got != c.want {
			t.Errorf("formatError(%v, %v) = %q, want %q", c.args, c.err, got, c.want)
		}
	}
}

func TestAddRequiresTitle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	var buf bytes.Buffer
	for _, args := range [][]string{{"add"}, {"add", "   "}, {"add", " ", " "}} {
		err := run(args, &buf, path)
		if err == nil {
			t.Fatalf("%v: want error, got none", args)
		}
		if err.Error() != "a task needs a title" {
			t.Fatalf("%v: got %q, want %q", args, err.Error(), "a task needs a title")
		}
	}
}

func TestParseID(t *testing.T) {
	cases := []struct {
		in      string
		want    int
		wantErr string
	}{
		{in: "abc", wantErr: `task id must be a positive number, got "abc"`},
		{in: "0", wantErr: `task id must be a positive number, got "0"`},
		{in: "-1", wantErr: `task id must be a positive number, got "-1"`},
		{in: "1", want: 1},
		{in: "42", want: 42},
	}
	for _, c := range cases {
		got, err := parseID(c.in)
		if c.wantErr != "" {
			if err == nil || err.Error() != c.wantErr {
				t.Errorf("parseID(%q): got (%d, %v), want error %q", c.in, got, err, c.wantErr)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("parseID(%q): got (%d, %v), want (%d, nil)", c.in, got, err, c.want)
		}
	}
}

func TestBadID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	var buf bytes.Buffer
	for _, cmd := range []string{"done", "rm"} {
		for _, id := range []string{"abc", "0", "-1"} {
			err := run([]string{cmd, id}, &buf, path)
			if err == nil {
				t.Fatalf("%s %s: want error, got none", cmd, id)
			}
			want := `task id must be a positive number, got "` + id + `"`
			if err.Error() != want {
				t.Fatalf("%s %s: got %q, want %q", cmd, id, err.Error(), want)
			}
		}
	}
}
