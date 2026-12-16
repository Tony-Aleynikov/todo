package service

import (
	"todo/internal/model"
	"todo/internal/repository"
)

type TaskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) Create(task model.Task) (model.Task, error) {
	return s.repo.Create(task)
}
