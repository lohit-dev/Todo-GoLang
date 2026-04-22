package cli

import (
	"fmt"
	"todo/commands"
)

func Execute(args []string) error {
	if len(args) < 2 {
		return commands.Help(args)
	}

	cmd := args[1]
	task := args[2:]

	switch cmd {
	case "add":
		return commands.Add(task)
	case "list":
		return commands.List(task)
	case "update":
		return commands.Update(task)
	case "remove":
		return commands.Remove(task)
	case "version":
		return commands.Version(args)
	case "help":
		return commands.Help(args)
	default:
		return fmt.Errorf("unknown command: %s", cmd)
	}
}
