package commands

import (
	"fmt"
)

func Remove(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("no task provided")
	}

	task := args[0]
	// Here you would remove the task from your storage (e.g., a file or database)
	// For demonstration, we'll just print it out
	println("Removed task:", task)
	return nil
}
