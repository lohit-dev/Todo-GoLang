package cli

import (
	"fmt"
	"io"
	"os"
	"text/tabwriter"
	"todo/core"
)

const displayTimeLayout = "02 Jan 2006, 03:04 PM"

func PrintTask(task core.Task, prefix string) {
	status := "pending"
	if task.IsComplete {
		status = "done"
	}

	fmt.Fprintf(os.Stdout, "%s[%d] %s (%s)\n", prefix, task.ID, task.Description, status)
}

func PrintTasks(tasks []core.Task) {
	if len(tasks) == 0 {
		fmt.Fprintln(os.Stdout, "No tasks found.")
		return
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tDescription\tCreated At\tStatus")
	for _, task := range tasks {
		status := "pending"
		if task.IsComplete {
			status = "done"
		}

		fmt.Fprintf(
			writer,
			"%d\t%s\t%s\t%s\n",
			task.ID,
			task.Description,
			task.CreatedAt.Format(displayTimeLayout),
			status,
		)
	}
	_ = writer.Flush()
}

func PrintRemovedTask(id int) {
	fmt.Fprintf(os.Stdout, "Removed task %d\n", id)
}

func PrintHelp(w io.Writer) {
	fmt.Fprintln(w, "Todo CLI - A terminal task manager that stores tasks in a local CSV file")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  todo <command> [arguments]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Available Commands:")
	fmt.Fprintln(w, "  add <task>           Add a new task")
	fmt.Fprintln(w, "  list                 List tasks")
	fmt.Fprintln(w, "  list --status=<x>    Filter tasks by status: pending or done")
	fmt.Fprintln(w, "  update <id> <task>   Update an existing task")
	fmt.Fprintln(w, "  remove <id>          Remove a task")
	fmt.Fprintln(w, "  complete <id>        Mark a task as completed")
	fmt.Fprintln(w, "  done <id>            Alias for complete")
	fmt.Fprintln(w, "  version              Show the version of the CLI")
	fmt.Fprintln(w, "  help                 Show this help message")
}

func PrintVersion(w io.Writer, version string) {
	fmt.Fprintf(w, "Todo CLI version %s\n", version)
}
