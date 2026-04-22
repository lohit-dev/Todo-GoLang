# Todo CLI

A small terminal task manager written in Go.

The goal of this project is to build a simple, file-backed CLI application for learning core Go concepts through a practical project rather than relying on frameworks or external services.

## Project Goal

Build a terminal task manager that:

- stores tasks in a local CSV file
- supports common task commands from the command line
- uses only Go's standard library for the core implementation
- keeps the design small enough to understand end to end

## Planned Features

- `add` to create a task
- `list` to show tasks
- `update` to edit a task description
- `remove` to delete a task
- `complete` to mark a task as done
- `version` to show CLI version
- `help` to show usage
- `--status=pending|done` filter for `list`
- storage in `~/.tasks.csv`
- file locking with `syscall.Flock`
- stdout for normal output and stderr for errors
- table-formatted output with `text/tabwriter`

## Task Model

For now, each task is intentionally simple:

- `ID`
- `Description`
- `CreatedAt`
- `IsComplete`

This keeps the first version focused on the fundamentals: parsing input, reading and writing files, handling state, and structuring a CLI application.

## Tech Stack

The project is being built with the Go standard library, especially:

- `os`
- `encoding/csv`
- `flag`
- `syscall`
- `text/tabwriter`

## Project Structure

```text
.
├── main.go
├── cli/
│   ├── output.go
│   └── parser.go
├── commands/
│   ├── add.go
│   ├── done.go
│   ├── help.go
│   ├── list.go
│   ├── remove.go
│   ├── update.go
│   └── version.go
├── core/
│   ├── service.go
│   ├── store.go
│   └── task.go
└── go.mod
```

### Responsibilities

- `main.go`: entry point and top-level error handling
- `cli/`: command dispatch and output concerns
- `commands/`: subcommand-specific argument handling
- `core/`: domain model, storage, and business logic

## Current Status

This project is still in progress.

Some structure and command scaffolding exist already, but the full CSV-backed task workflow is still being built out. The repo is intentionally being developed in small steps to make the reasoning and implementation easier to follow.

## How It Should Work

The intended storage file is:

```text
~/.tasks.csv
```

Each row should represent one task in this form:

```text
ID,Description,CreatedAt,IsComplete
```

Typical command flow:

1. Parse CLI input.
2. Load tasks from the CSV file.
3. Apply the requested operation in memory.
4. Save the updated task list back to disk when needed.
5. Print results to stdout or errors to stderr.

## Intended Usage

Examples of the command shape for the finished CLI:

```bash
todo add "buy milk"
todo list
todo list --status=pending
todo update 2 "buy bread instead"
todo complete 2
todo remove 2
todo version
todo help
```

## Build and Run

From the project root:

```bash
go build ./...
go run . help
```

If you want a local binary:

```bash
go build -o todo
./todo help
```

## Learning Goals

This project is meant to help practice:

- struct design in Go
- file handling
- CSV encoding and decoding
- CLI argument parsing
- error handling
- package organization
- working with slices and simple state transitions
- separating command, service, and storage responsibilities

## Next Steps

The practical order for finishing the project is:

1. Make the command surface fully consistent.
2. Define the `Task` struct in `core/task.go`.
3. Resolve the storage path for `~/.tasks.csv`.
4. Implement CSV load and save logic.
5. Add file locking with `syscall.Flock`.
6. Implement task operations in the service layer.
7. Add formatted table output for `list`.
8. Add filtering by task status.

## Notes

- The codebase is intentionally small and beginner-friendly.
- The design favors clarity over abstraction.
- The project is being built as a learning exercise, so some scaffolding may exist before the final behavior is complete.
