package commands

func Add(args []string) error {
	if len(args) == 0 {
		return ErrNoTaskProvided
	}

	task := args[0]
	// Here you would add the task to your storage (e.g., a file or database)
	// For demonstration, we'll just print it out
	println("Added task:", task)
	return nil
}
