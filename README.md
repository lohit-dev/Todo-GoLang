# Todo CLI

`todo` is a small terminal task manager written in Go. It stores tasks in a local CSV file, uses only the Go standard library, and keeps the codebase deliberately small enough to understand end to end.

## Features

- Add tasks
- List all tasks
- Filter tasks with `--status=pending` or `--status=done`
- Update a task description
- Remove a task
- Mark a task as complete
- Show help and version information
- Persist tasks in `~/.tasks.csv`
- Use file locking with `syscall.Flock` to protect file access

## Task Model

Each task contains:

- `ID`
- `Description`
- `CreatedAt`
- `IsComplete`

Tasks are stored in CSV rows using this shape:

```text
ID,Description,CreatedAt,IsComplete
```

`CreatedAt` is stored in RFC3339 format for stable serialization, while CLI output formats it in a more readable way for users.

## Package Responsibilities

- `main.go`: application entry point, top-level dispatch, and error handling
- `cli/`: command parsing and user-facing output
- `commands/`: subcommand argument validation and orchestration
- `core/`: domain model, storage, locking, and business logic

## How It Works

The command flow is:

1. Parse CLI input in `cli.Parse`.
2. Dispatch to the appropriate command in `main.go`.
3. Validate subcommand arguments in `commands/`.
4. Execute business logic through `core.Service`.
5. Read or update `~/.tasks.csv` through `core.CSVStore`.
6. Print user-facing results through `cli/output.go`.

Write operations use a transactional store update path so the read-modify-write sequence happens under one file lock.

## Usage

```bash
todo add "buy milk"
todo list
todo list --status=pending
todo update 1 "buy bread instead"
todo complete 1
todo done 1
todo remove 1
todo version
todo help
```

Example list output:

```text
ID  Description  Created At             Status
1   buy milk     02 May 2026, 10:21 AM  pending
```

## Build

From the project root:

```bash
go build ./...
go run . help
```

To build a local binary:

```bash
go build -o todo
./todo help
```

## Design Notes

- The app uses only the Go standard library.
- Storage is intentionally simple and transparent.
- Output uses `text/tabwriter` for aligned tables.
- Errors are returned upward and printed once at the top level.
- The code favors small packages and explicit responsibilities over heavy abstraction.
