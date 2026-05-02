package commands

import (
	"fmt"
	"strconv"
	"todo/core"
)

func Done(args []string) (core.Task, error) {
	if len(args) != 1 {
		return core.Task{}, fmt.Errorf("usage: todo complete <id>")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return core.Task{}, fmt.Errorf("invalid task id: %w", err)
	}

	service, err := newService()
	if err != nil {
		return core.Task{}, err
	}

	task, err := service.CompleteTask(id)
	if err != nil {
		return core.Task{}, err
	}

	return task, nil
}
