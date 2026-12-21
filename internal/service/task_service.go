package service

import (
	"context"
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
	return s.repo.Create(ctx, task)
}
