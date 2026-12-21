package repository

import (
	"context"
	"sync"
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
	r.tasks[r.nextID] = task
	r.nextID++

	return task, nil
}

func (r *TaskRepositoryMemory) GetTasks(ctx context.Context) ([]model.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	tasks := make([]model.Task, 0, len(r.tasks))

	for _, task := range r.tasks {
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (r *TaskRepositoryMemory) GetTask(ctx context.Context, id int) (model.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	task, ok := r.tasks[id]
	if !ok {
		return task, ErrTaskNotFound
	}

	return task, nil
}

func (r *TaskRepositoryMemory) Delete(ctx context.Context, id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, ok := r.tasks[id]
	if !ok {
		return ErrTaskNotFound
	}

	delete(r.tasks, id)
	return nil
}

func (r *TaskRepositoryMemory) Patch(ctx context.Context, id int) (model.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	task, ok := r.tasks[id]
	if !ok {
		return task, ErrTaskNotFound
	}

	task.Done = true
	r.tasks[id] = task

	return task, nil
}
