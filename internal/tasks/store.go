package tasks

import (
	"errors"
	"fmt"
	"strings"
)

type Task struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Priority int    `json:"priority"`
}

type State struct {
	NextID int    `json:"next_id"`
	Tasks  []Task `json:"tasks"`
}

type MemoryStore struct {
	nextID int
	tasks  []Task
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		nextID: 1,
		tasks:  make([]Task, 0),
	}
}

func (s *MemoryStore) Add(title string, priority int) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, errors.New("название задачи не может быть пустым")
	}
	if priority < 1 || priority > 3 {
		return Task{}, errors.New("приоритет должен быть от 1 до 3")
	}

	task := Task{
		ID:       s.nextID,
		Title:    title,
		Status:   "new",
		Priority: priority,
	}
	s.tasks = append(s.tasks, task)
	s.nextID++
	return task, nil
}

func (s *MemoryStore) List() []Task {
	res := make([]Task, len(s.tasks))
	copy(res, s.tasks)
	return res
}

func (s *MemoryStore) Complete(id int) error {
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Status = "done"
			return nil
		}
	}
	return fmt.Errorf("задача с ID %d не найдена", id)
}

func (s *MemoryStore) Delete(id int) error {
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("задача с ID %d не найдена", id)
}

func (s *MemoryStore) Snapshot() State {
	tasksCopy := make([]Task, len(s.tasks))
	copy(tasksCopy, s.tasks)
	return State{
		NextID: s.nextID,
		Tasks:  tasksCopy,
	}
}

func (s *MemoryStore) Restore(state State) error {
	if state.NextID < 1 {
		return errors.New("некорректный next_id")
	}
	seen := make(map[int]bool)
	for _, t := range state.Tasks {
		if t.ID < 1 || t.ID >= state.NextID {
			return fmt.Errorf("некорректный ID задачи: %d", t.ID)
		}
		if seen[t.ID] {
			return fmt.Errorf("дубликат ID задачи: %d", t.ID)
		}
		seen[t.ID] = true

		if strings.TrimSpace(t.Title) == "" {
			return errors.New("пустое название задачи")
		}
		if t.Status != "new" && t.Status != "done" {
			return fmt.Errorf("некорректный статус: %s", t.Status)
		}
		if t.Priority < 1 || t.Priority > 3 {
			return fmt.Errorf("некорректный приоритет: %d", t.Priority)
		}
	}

	s.nextID = state.NextID
	s.tasks = make([]Task, len(state.Tasks))
	copy(s.tasks, state.Tasks)
	return nil
}
