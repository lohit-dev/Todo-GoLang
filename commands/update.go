package commands

import "fmt"

func Update(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("please provide the old task and the new task")
	}

	oldTask := args[0]
	newTask := args[1]

	// Here you would update the task in your storage (e.g., a file or database)
	// For demonstration, we'll just print it out
	println("Updated task:", oldTask, "to", newTask)
	return nil
}
