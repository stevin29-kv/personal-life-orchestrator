package repository

import "github.com/stevin29-kv/personal-life-orchestrator/services/task-service/internal/model"

// TaskRepositoryInterface defines the contract for task repository operations
type TaskRepositoryInterface interface {
	CreateTask(task *model.Task) error
	GetTask(id string) (*model.Task, error)
	ListPendingTasks(userID string) ([]*model.Task, error)
	CompleteTask(id string) error
}
