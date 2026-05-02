package core

import (
	"fmt"
	"strings"
	"time"
)

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) AddTask(description string) (Task, error) {
	description = strings.TrimSpace(description)
	if description == "" {
		return Task{}, fmt.Errorf("task description cannot be empty")
	}

	var createdTask Task
	err := s.store.UpdateTasks(func(tasks []Task) ([]Task, error) {
		createdTask = Task{
			ID:          nextTaskID(tasks),
			Description: description,
			CreatedAt:   time.Now(),
			IsComplete:  false,
		}

		return append(tasks, createdTask), nil
	})
	if err != nil {
		return Task{}, err
	}

	return createdTask, nil
}

func (s *Service) ListTasks(status string) ([]Task, error) {
	tasks, err := s.store.LoadTasks()
	if err != nil {
		return nil, err
	}

	if status == "" {
		return tasks, nil
	}

	switch status {
	case "pending":
		filtered := make([]Task, 0, len(tasks))
		for _, task := range tasks {
			if !task.IsComplete {
				filtered = append(filtered, task)
			}
		}
		return filtered, nil
	case "done", "complete", "completed":
		filtered := make([]Task, 0, len(tasks))
		for _, task := range tasks {
			if task.IsComplete {
				filtered = append(filtered, task)
			}
		}
		return filtered, nil
	default:
		return nil, fmt.Errorf("invalid status %q", status)
	}
}

func (s *Service) UpdateTask(id int, description string) (Task, error) {
	description = strings.TrimSpace(description)
	if description == "" {
		return Task{}, fmt.Errorf("task description cannot be empty")
	}

	var updatedTask Task
	err := s.store.UpdateTasks(func(tasks []Task) ([]Task, error) {
		index := findTaskIndex(tasks, id)
		if index == -1 {
			return nil, fmt.Errorf("task with id %d not found", id)
		}

		tasks[index].Description = description
		updatedTask = tasks[index]
		return tasks, nil
	})
	if err != nil {
		return Task{}, err
	}

	return updatedTask, nil
}

func (s *Service) RemoveTask(id int) error {
	return s.store.UpdateTasks(func(tasks []Task) ([]Task, error) {
		index := findTaskIndex(tasks, id)
		if index == -1 {
			return nil, fmt.Errorf("task with id %d not found", id)
		}

		return append(tasks[:index], tasks[index+1:]...), nil
	})
}

func (s *Service) CompleteTask(id int) (Task, error) {
	var completedTask Task
	err := s.store.UpdateTasks(func(tasks []Task) ([]Task, error) {
		index := findTaskIndex(tasks, id)
		if index == -1 {
			return nil, fmt.Errorf("task with id %d not found", id)
		}

		tasks[index].IsComplete = true
		completedTask = tasks[index]
		return tasks, nil
	})
	if err != nil {
		return Task{}, err
	}

	return completedTask, nil
}

func nextTaskID(tasks []Task) int {
	maxID := 0
	for _, task := range tasks {
		if task.ID > maxID {
			maxID = task.ID
		}
	}
	return maxID + 1
}

func findTaskIndex(tasks []Task, id int) int {
	for i, task := range tasks {
		if task.ID == id {
			return i
		}
	}
	return -1
}
