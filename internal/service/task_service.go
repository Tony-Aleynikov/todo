package service

import (
	"context"
	"time"
	"todo/internal/model"
	"todo/internal/repository"
)

type TaskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) Create(ctx context.Context, task model.Task) (model.Task, error) {
	task.CreatedAt = time.Now()
	task.Done = false

	return s.repo.Create(ctx, task)
}

func (s *TaskService) GetTasks(ctx context.Context) ([]model.Task, error) {
	return s.repo.GetTasks(ctx)
}

func (s *TaskService) GetTask(ctx context.Context, id int) (model.Task, error) {
	return s.repo.GetTask(ctx, id)
}

func (s *TaskService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *TaskService) Patch(ctx context.Context, id int) (model.Task, error) {
	return s.repo.Patch(ctx, id)
}
