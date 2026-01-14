package service

import (
	"time"

	"github.com/google/uuid"
	"github.com/stevin29-kv/personal-life-orchestrator/services/task-service/internal/model"
	"github.com/stevin29-kv/personal-life-orchestrator/services/task-service/internal/repository"
)

// TaskService contains business logic for task operations
type TaskService struct {
	repo repository.TaskRepositoryInterface
}

// NewTaskService creates a new task service
func NewTaskService(repo repository.TaskRepositoryInterface) TaskServiceInterface {
	return &TaskService{
		repo: repo,
	}
}

// CreateTask creates a new task
func (s *TaskService) CreateTask(userID, title string, effort int32, dueAtUnix int64) (*model.Task, error) {
	if title == "" {
		return nil, ErrInvalidTitle
	}
	
	var dueAtUnixPtr *int64
	if dueAtUnix > 0 {
		dueAtUnixPtr = &dueAtUnix
	}
	
	task := &model.Task{
		ID:         uuid.New().String(),
		UserID:     userID,
		Title:      title,
		Effort:     effort,
		DueAtUnix:  dueAtUnixPtr,
		Status:     1, // PENDING
		CreatedAt:  time.Now(),
	}
	
	if err := s.repo.CreateTask(task); err != nil {
		return nil, err
	}
	
	return task, nil
}

// ListPendingTasks lists all pending tasks for a user
func (s *TaskService) ListPendingTasks(userID string) ([]*model.Task, error) {
	return s.repo.ListPendingTasks(userID)
}

// CompleteTask marks a task as completed
func (s *TaskService) CompleteTask(taskID string) error {
	return s.repo.CompleteTask(taskID)
}

// Errors
var (
	ErrInvalidTitle = &ServiceError{Message: "title is required"}
)

type ServiceError struct {
	Message string
}

func (e *ServiceError) Error() string {
	return e.Message
}
