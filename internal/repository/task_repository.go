package repository

import "todo/internal/model"

type TaskRepository interface {
	Create(task model.Task) (model.Task, error)
}
