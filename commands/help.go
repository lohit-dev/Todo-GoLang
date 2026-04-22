package commands

func Help(args []string) error {
	println("Todo CLI - A simple command-line task manager")
	println()
	println("Usage:")
	println("  todo <command> [arguments]")
	println()
	println("Available Commands:")
	println("  add <task>       Add a new task")
	println("  list             List all tasks")
	println("  update <id> <task> Update an existing task")
	println("  remove <id>      Remove a task")
	println("  complete <id>    Mark a task as completed")
	println("  version          Show the version of the CLI")
	println("  help             Show this help message")
	return nil
}
