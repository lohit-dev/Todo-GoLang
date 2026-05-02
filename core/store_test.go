package core

import (
	"path/filepath"
	"testing"
	"time"
)

func TestCSVStoreSaveAndLoadTasks(t *testing.T) {
	t.Parallel()

	store := &CSVStore{
		Path: filepath.Join(t.TempDir(), "tasks.csv"),
	}

	now := time.Date(2026, 5, 2, 10, 30, 0, 0, time.UTC)
	tasks := []Task{
		{
			ID:          1,
			Description: "buy milk",
			CreatedAt:   now,
			IsComplete:  false,
		},
		{
			ID:          2,
			Description: "pay bills",
			CreatedAt:   now.Add(time.Hour),
			IsComplete:  true,
		},
	}

	if err := store.SaveTasks(tasks); err != nil {
		t.Fatalf("SaveTasks() error = %v", err)
	}

	got, err := store.LoadTasks()
	if err != nil {
		t.Fatalf("LoadTasks() error = %v", err)
	}

	if len(got) != len(tasks) {
		t.Fatalf("LoadTasks() len = %d, want %d", len(got), len(tasks))
	}

	for i := range tasks {
		if got[i] != tasks[i] {
			t.Fatalf("LoadTasks()[%d] = %#v, want %#v", i, got[i], tasks[i])
		}
	}
}

func TestCSVStoreLoadTasksMissingFileReturnsEmptySlice(t *testing.T) {
	t.Parallel()

	store := &CSVStore{
		Path: filepath.Join(t.TempDir(), "missing.csv"),
	}

	tasks, err := store.LoadTasks()
	if err != nil {
		t.Fatalf("LoadTasks() error = %v", err)
	}

	if len(tasks) != 0 {
		t.Fatalf("LoadTasks() len = %d, want 0", len(tasks))
	}
}
