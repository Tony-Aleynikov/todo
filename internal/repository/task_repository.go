package repository

import (
	"context"
	"todo/internal/model"
)

type TaskRepository interface {
	Create(ctx context.Context, task model.Task) (model.Task, error)
	GetTasks(ctx context.Context) ([]model.Task, error)
}
