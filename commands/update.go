package commands

import (
	"fmt"
	"strconv"
	"strings"
	"todo/core"
)

func Update(args []string) (core.Task, error) {
	if len(args) < 2 {
		return core.Task{}, fmt.Errorf("usage: todo update <id> <task>")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return core.Task{}, fmt.Errorf("invalid task id: %w", err)
	}

	service, err := newService()
	if err != nil {
		return core.Task{}, err
	}

	task, err := service.UpdateTask(id, strings.Join(args[1:], " "))
	if err != nil {
		return core.Task{}, err
	}

	return task, nil
}
