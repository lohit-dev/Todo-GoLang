package commands

import (
	"fmt"
	"strings"
)

func Done(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("no task provided")
	}

	task := strings.Join(args, " ")
	// Here you would mark the task as done in your storage (e.g., a file or database)
	// For demonstration, we'll just print it out
	fmt.Println("Marked task as done:", task)
	return nil
}
