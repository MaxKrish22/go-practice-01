package persistence

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"example.com/go-practice-01/internal/tasks"
)

func Load(path string) (tasks.State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return tasks.State{NextID: 1}, nil
		}
		return tasks.State{}, fmt.Errorf("чтение файла задач: %w", err)
	}

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	var state tasks.State
	if err := dec.Decode(&state); err != nil {
		return tasks.State{}, fmt.Errorf("разбор JSON: %w", err)
	}

	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return tasks.State{}, fmt.Errorf("файл содержит лишние данные")
	}

	if err := tasks.NewMemoryStore().Restore(state); err != nil {
		return tasks.State{}, fmt.Errorf("некорректное состояние в файле: %w", err)
	}

	return state, nil
}

func Save(path string, state tasks.State) error {
	if err := tasks.NewMemoryStore().Restore(state); err != nil {
		return fmt.Errorf("проверка состояния: %w", err)
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("сериализация в JSON: %w", err)
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	tmpFile, err := os.CreateTemp(dir, ".tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("создание временного файла: %w", err)
	}
	tmpName := tmpFile.Name()

	success := false
	defer func() {
		if !success {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("запись во временный файл: %w", err)
	}
	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("синхронизация файла: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("закрытие временного файла: %w", err)
	}

	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("переименование файла: %w", err)
	}

	success = true
	return nil
}
