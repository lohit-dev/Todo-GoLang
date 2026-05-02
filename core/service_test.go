package core

import (
	"errors"
	"testing"
)

type fakeStore struct {
	tasks     []Task
	loadErr   error
	saveErr   error
	savedTask []Task
}

func (f *fakeStore) LoadTasks() ([]Task, error) {
	if f.loadErr != nil {
		return nil, f.loadErr
	}
	return append([]Task(nil), f.tasks...), nil
}

func (f *fakeStore) SaveTasks(tasks []Task) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.savedTask = append([]Task(nil), tasks...)
	f.tasks = append([]Task(nil), tasks...)
	return nil
}

func (f *fakeStore) UpdateTasks(updateFn func([]Task) ([]Task, error)) error {
	if f.loadErr != nil {
		return f.loadErr
	}
	if f.saveErr != nil {
		return f.saveErr
	}

	updatedTasks, err := updateFn(append([]Task(nil), f.tasks...))
	if err != nil {
		return err
	}

	f.savedTask = append([]Task(nil), updatedTasks...)
	f.tasks = append([]Task(nil), updatedTasks...)
	return nil
}

func TestServiceAddTaskAssignsNextIDAndSaves(t *testing.T) {
	t.Parallel()

	store := &fakeStore{
		tasks: []Task{
			{ID: 2, Description: "existing"},
			{ID: 5, Description: "another"},
		},
	}

	service := NewService(store)
	task, err := service.AddTask("new task")
	if err != nil {
		t.Fatalf("AddTask() error = %v", err)
	}

	if task.ID != 6 {
		t.Fatalf("AddTask() id = %d, want 6", task.ID)
	}

	if task.Description != "new task" {
		t.Fatalf("AddTask() description = %q, want %q", task.Description, "new task")
	}

	if len(store.savedTask) != 3 {
		t.Fatalf("SaveTasks() len = %d, want 3", len(store.savedTask))
	}
}

func TestServiceListTasksFiltersPending(t *testing.T) {
	t.Parallel()

	store := &fakeStore{
		tasks: []Task{
			{ID: 1, Description: "a", IsComplete: false},
			{ID: 2, Description: "b", IsComplete: true},
		},
	}

	service := NewService(store)
	tasks, err := service.ListTasks("pending")
	if err != nil {
		t.Fatalf("ListTasks() error = %v", err)
	}

	if len(tasks) != 1 || tasks[0].ID != 1 {
		t.Fatalf("ListTasks() = %#v, want only task 1", tasks)
	}
}

func TestServiceRemoveTaskNotFound(t *testing.T) {
	t.Parallel()

	service := NewService(&fakeStore{})
	err := service.RemoveTask(99)
	if err == nil {
		t.Fatal("RemoveTask() error = nil, want not found")
	}
}

func TestServicePropagatesStoreErrors(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("store failed")
	service := NewService(&fakeStore{loadErr: wantErr})

	_, err := service.ListTasks("")
	if !errors.Is(err, wantErr) {
		t.Fatalf("ListTasks() error = %v, want %v", err, wantErr)
	}
}
