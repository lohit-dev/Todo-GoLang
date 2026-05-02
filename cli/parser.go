package cli

import "fmt"

type Command struct {
	Name string
	Args []string
}

func Parse(args []string) (Command, error) {
	if len(args) < 2 {
		return Command{Name: "help"}, nil
	}

	cmd := args[1]
	switch cmd {
	case "add", "list", "update", "remove", "version", "help":
		return Command{Name: cmd, Args: args[2:]}, nil
	case "complete", "done":
		return Command{Name: "complete", Args: args[2:]}, nil
	default:
		return Command{}, fmt.Errorf("unknown command: %s", cmd)
	}
}
