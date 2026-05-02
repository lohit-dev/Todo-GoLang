package commands

import (
	"fmt"
	"strings"
	"todo/core"
)

func List(args []string) ([]core.Task, error) {
	service, err := newService()
	if err != nil {
		return nil, err
	}

	status, err := parseStatusArg(args)
	if err != nil {
		return nil, err
	}

	tasks, err := service.ListTasks(status)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func parseStatusArg(args []string) (string, error) {
	if len(args) == 0 {
		return "", nil
	}

	if len(args) != 1 {
		return "", fmt.Errorf("usage: todo list [--status=pending|done]")
	}

	const prefix = "--status="
	if !strings.HasPrefix(args[0], prefix) {
		return "", fmt.Errorf("unknown list argument: %s", args[0])
	}

	status := strings.TrimSpace(strings.TrimPrefix(args[0], prefix))
	if status == "" {
		return "", fmt.Errorf("status value cannot be empty")
	}

	return status, nil
}
