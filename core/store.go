package core

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

const defaultStoreFileName = ".tasks.csv"

type Store interface {
	LoadTasks() ([]Task, error)
	SaveTasks(tasks []Task) error
	UpdateTasks(updateFn func([]Task) ([]Task, error)) error
}

type CSVStore struct {
	Path string
}

func NewCSVStore() (*CSVStore, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve home directory: %w", err)
	}

	return &CSVStore{
		Path: filepath.Join(homeDir, defaultStoreFileName),
	}, nil
}

func (s *CSVStore) LoadTasks() ([]Task, error) {
	file, err := os.Open(s.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil
		}
		return nil, fmt.Errorf("open task store: %w", err)
	}
	defer file.Close()

	if err := lockFile(file, syscall.LOCK_SH); err != nil {
		return nil, fmt.Errorf("lock task store for reading: %w", err)
	}
	defer unlockFile(file)

	tasks, err := readTasksFromFile(file)
	if err != nil {
		return nil, fmt.Errorf("read task store: %w", err)
	}

	return tasks, nil
}

func (s *CSVStore) SaveTasks(tasks []Task) error {
	return s.UpdateTasks(func([]Task) ([]Task, error) {
		return tasks, nil
	})
}

func (s *CSVStore) UpdateTasks(updateFn func([]Task) ([]Task, error)) error {
	file, err := os.OpenFile(s.Path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return fmt.Errorf("open task store for writing: %w", err)
	}
	defer file.Close()

	if err := lockFile(file, syscall.LOCK_EX); err != nil {
		return fmt.Errorf("lock task store for writing: %w", err)
	}
	defer unlockFile(file)

	tasks, err := readTasksFromFile(file)
	if err != nil {
		return fmt.Errorf("read task store: %w", err)
	}

	updatedTasks, err := updateFn(tasks)
	if err != nil {
		return err
	}

	if err := writeTasksToFile(file, updatedTasks); err != nil {
		return fmt.Errorf("write task store: %w", err)
	}

	return nil
}

func lockFile(file *os.File, how int) error {
	return syscall.Flock(int(file.Fd()), how)
}

func unlockFile(file *os.File) {
	_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
}

func readTasksFromFile(file *os.File) ([]Task, error) {
	if _, err := file.Seek(0, 0); err != nil {
		return nil, fmt.Errorf("seek task store: %w", err)
	}

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	tasks := make([]Task, 0, len(records))
	for i, record := range records {
		task, err := parseTaskRecord(record)
		if err != nil {
			return nil, fmt.Errorf("parse row %d: %w", i+1, err)
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func writeTasksToFile(file *os.File, tasks []Task) error {
	if err := file.Truncate(0); err != nil {
		return fmt.Errorf("truncate task store: %w", err)
	}

	if _, err := file.Seek(0, 0); err != nil {
		return fmt.Errorf("seek task store: %w", err)
	}

	writer := csv.NewWriter(file)
	for _, task := range tasks {
		record := []string{
			strconv.Itoa(task.ID),
			task.Description,
			task.CreatedAt.Format(time.RFC3339),
			strconv.FormatBool(task.IsComplete),
		}

		if err := writer.Write(record); err != nil {
			return fmt.Errorf("write task record: %w", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("flush task store: %w", err)
	}

	return nil
}

func parseTaskRecord(record []string) (Task, error) {
	if len(record) != 4 {
		return Task{}, fmt.Errorf("expected 4 fields, got %d", len(record))
	}

	id, err := strconv.Atoi(record[0])
	if err != nil {
		return Task{}, fmt.Errorf("parse id: %w", err)
	}

	createdAt, err := time.Parse(time.RFC3339, record[2])
	if err != nil {
		return Task{}, fmt.Errorf("parse created_at: %w", err)
	}

	isComplete, err := strconv.ParseBool(record[3])
	if err != nil {
		return Task{}, fmt.Errorf("parse is_complete: %w", err)
	}

	return Task{
		ID:          id,
		Description: record[1],
		CreatedAt:   createdAt,
		IsComplete:  isComplete,
	}, nil
}
