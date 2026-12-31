// Command tasks is a tiny to-do list kept in a JSON file.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	args := os.Args[1:]
	if err := run(args, os.Stdout, defaultPath()); err != nil {
		fmt.Fprintln(os.Stderr, formatError(args, err))
		os.Exit(1)
	}
}

// formatError prefixes an error with the command that produced it, e.g.
// "tasks add: a task needs a title", falling back to "tasks: <err>" when
// no known command was given.
func formatError(args []string, err error) string {
	if len(args) > 0 {
		if _, ok := commands[args[0]]; ok {
			return fmt.Sprintf("tasks %s: %v", args[0], err)
		}
	}
	return fmt.Sprintf("tasks: %v", err)
}

func defaultPath() string {
	if p := os.Getenv("TASKS_FILE"); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "tasks.json"
	}
	return filepath.Join(home, ".tasks.json")
}

const usage = `usage: tasks <command> [args]

commands:
  add TITLE...   add a task
  list           list open tasks (add --all to include done tasks)
  done ID        mark a task as done
  rm ID          remove a task
  clear          remove all done tasks
  count          print the number of open tasks
  version        print the tasks version
`

func run(args []string, out io.Writer, path string) error {
	if len(args) == 0 {
		fmt.Fprint(out, usage)
		return nil
	}
	cmd, ok := commands[args[0]]
	if !ok {
		return fmt.Errorf("unknown command %q", args[0])
	}
	return cmd(args[1:], out, path)
}
