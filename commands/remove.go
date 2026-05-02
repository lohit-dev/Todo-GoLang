package commands

import (
	"fmt"
	"strconv"
)

func Remove(args []string) (int, error) {
	if len(args) != 1 {
		return 0, fmt.Errorf("usage: todo remove <id>")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, fmt.Errorf("invalid task id: %w", err)
	}

	service, err := newService()
	if err != nil {
		return 0, err
	}

	if err := service.RemoveTask(id); err != nil {
		return 0, err
	}

	return id, nil
}
