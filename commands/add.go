package commands

import (
	"fmt"
	"strings"
	"todo/core"
)

func Add(args []string) (core.Task, error) {
	if len(args) == 0 {
		return core.Task{}, fmt.Errorf("no task provided")
	}

	service, err := newService()
	if err != nil {
		return core.Task{}, err
	}

	task, err := service.AddTask(strings.Join(args, " "))
	if err != nil {
		return core.Task{}, err
	}

	return task, nil
}
