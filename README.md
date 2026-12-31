# ymcp-pipeline-sandbox

A sandbox for `ymcp pipeline` live runs. It holds `tasks`, a tiny to-do CLI.

## tasks

```
go build -o bin/tasks ./cmd/tasks
tasks add buy milk
tasks list
tasks done 1
tasks list --all
tasks rm 1
tasks clear
tasks count
```

`tasks list` shows only open tasks; pass `--all` to include done ones.

`tasks clear` removes all done tasks; open tasks are left untouched.

Tasks live in `~/.tasks.json` (override with `TASKS_FILE`).

## Development

- `make test` runs the tests.
- `make lint` runs `go vet`.
