package repository

import (
	"context"
	"sync"
	"time"
	"todo/internal/model"
)

type TaskRepositoryMemory struct {
	tasks  map[int]model.Task
	mu     sync.Mutex
	nextID int
}

func NewTaskRepositoryMemory() *TaskRepositoryMemory {
	return &TaskRepositoryMemory{
		tasks:  make(map[int]model.Task),
		nextID: 1,
	}
}

func (r *TaskRepositoryMemory) Create(ctx context.Context, task model.Task) (model.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	task.ID = r.nextID
	task.CreatedAt = time.Now()
	task.Done = false
	r.tasks[r.nextID] = task
	r.nextID++

	return task, nil
}
