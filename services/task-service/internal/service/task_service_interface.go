package service

import "github.com/stevin29-kv/personal-life-orchestrator/services/task-service/internal/model"

// TaskServiceInterface defines the contract for task service operations
type TaskServiceInterface interface {
	CreateTask(userID, title string, effort int32, dueAtUnix int64) (*model.Task, error)
	ListPendingTasks(userID string) ([]*model.Task, error)
	CompleteTask(taskID string) error
}
