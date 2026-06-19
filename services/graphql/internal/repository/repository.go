package repository

import (
	"fmt"
	"sync"
)

type Task struct {
	ID          string
	Title       string
	Description *string
	Done        bool
}

type TaskRepository struct {
	mu     sync.RWMutex
	tasks  []*Task
	nextID int
}

func NewTaskRepository() *TaskRepository {
	return &TaskRepository{
		nextID: 3,
		tasks: []*Task{
			{
				ID:          "t_001",
				Title:       "Первая задача",
				Description: stringPtr("Учебный пример"),
				Done:        false,
			},
			{
				ID:          "t_002",
				Title:       "Вторая задача",
				Description: stringPtr("GraphQL API"),
				Done:        true,
			},
		},
	}
}

func stringPtr(value string) *string {
	return &value
}

func (r *TaskRepository) List() []*Task {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*Task, 0, len(r.tasks))

	for _, task := range r.tasks {
		copyTask := *task
		result = append(result, &copyTask)
	}

	return result
}

func (r *TaskRepository) GetByID(id string) (*Task, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, task := range r.tasks {
		if task.ID == id {
			copyTask := *task
			return &copyTask, true
		}
	}

	return nil, false
}

func (r *TaskRepository) Create(title string, description *string) *Task {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := fmt.Sprintf("t_%03d", r.nextID)
	r.nextID++

	task := &Task{
		ID:          id,
		Title:       title,
		Description: description,
		Done:        false,
	}

	r.tasks = append(r.tasks, task)

	copyTask := *task
	return &copyTask
}

func (r *TaskRepository) Update(id string, title *string, description *string, done *bool) (*Task, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, task := range r.tasks {
		if task.ID == id {
			if title != nil {
				task.Title = *title
			}

			if description != nil {
				task.Description = description
			}

			if done != nil {
				task.Done = *done
			}

			copyTask := *task
			return &copyTask, true
		}
	}

	return nil, false
}

func (r *TaskRepository) Delete(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, task := range r.tasks {
		if task.ID == id {
			r.tasks = append(r.tasks[:i], r.tasks[i+1:]...)
			return true
		}
	}

	return false
}
