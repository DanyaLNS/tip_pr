package service

import (
	"fmt"
	"sync"
)

type Task struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type CreateTaskInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type TaskService struct {
	mu     sync.RWMutex
	tasks  []Task
	nextID int
}

func NewTaskService() *TaskService {
	return &TaskService{
		nextID: 1,
		tasks:  make([]Task, 0),
	}
}

func (s *TaskService) CreateTask(input CreateTaskInput) Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := fmt.Sprintf("t_%03d", s.nextID)
	s.nextID++

	task := Task{
		ID:          id,
		Title:       input.Title,
		Description: input.Description,
	}

	s.tasks = append(s.tasks, task)

	return task
}

func (s *TaskService) ListTasks() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Task, len(s.tasks))
	copy(result, s.tasks)

	return result
}
