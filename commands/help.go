package commands

func Help(args []string) error {
	println("Todo CLI - A terminal task manager that stores tasks in a local CSV file")
	println()
	println("Usage:")
	println("  todo <command> [arguments]")
	println()
	println("Available Commands:")
	println("  add <task>           Add a new task")
	println("  list                 List tasks")
	println("  list --status=<x>    Filter tasks by status: pending or done")
	println("  update <id> <task>   Update an existing task")
	println("  remove <id>          Remove a task")
	println("  complete <id>        Mark a task as completed")
	println("  version              Show the version of the CLI")
	println("  help                 Show this help message")
	return nil
}
