package repository

import (
	"context"
	"todo/internal/model"
)

type TaskRepository interface {
	Create(ctx context.Context, task model.Task) (model.Task, error)
	GetTasks(ctx context.Context) ([]model.Task, error)
	GetTask(ctx context.Context, id int) (model.Task, error)
	Delete(ctx context.Context, id int) error
	Patch(ctx context.Context, id int) (model.Task, error)
}
