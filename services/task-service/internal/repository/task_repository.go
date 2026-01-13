package repository

import (
	"errors"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	repoerrors "github.com/stevin29-kv/personal-life-orchestrator/pkg/errors"
	"github.com/stevin29-kv/personal-life-orchestrator/services/task-service/internal/model"
)

// TaskRepository handles database operations for tasks
type TaskRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewTaskRepository creates a new task repository
func NewTaskRepository(db *gorm.DB, logger *zap.Logger) *TaskRepository {
	return &TaskRepository{
		db:     db,
		logger: logger,
	}
}

// CreateTask creates a new task
func (r *TaskRepository) CreateTask(task *model.Task) error {
	r.logger.Info("creating task", zap.String("task_id", task.ID), zap.String("user_id", task.UserID))
	
	if err := r.db.Create(task).Error; err != nil {
		r.logger.Error("failed to create task", zap.Error(err), zap.String("task_id", task.ID))
		return err
	}

	r.logger.Info("task created successfully", zap.String("task_id", task.ID))
	return nil
}

// GetTask retrieves a task by ID
func (r *TaskRepository) GetTask(id string) (*model.Task, error) {
	r.logger.Debug("getting task", zap.String("task_id", id))
	
	var task model.Task
	if err := r.db.First(&task, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.Warn("task not found", zap.String("task_id", id))
			return nil, ErrTaskNotFound
		}
		r.logger.Error("failed to get task", zap.Error(err), zap.String("task_id", id))
		return nil, err
	}

	return &task, nil
}

// ListPendingTasks lists all pending tasks for a user
func (r *TaskRepository) ListPendingTasks(userID string) ([]*model.Task, error) {
	r.logger.Debug("listing pending tasks", zap.String("user_id", userID))
	
	var tasks []*model.Task
	if err := r.db.Where("user_id = ? AND status = ?", userID, 1).Find(&tasks).Error; err != nil {
		r.logger.Error("failed to list pending tasks", zap.Error(err), zap.String("user_id", userID))
		return nil, err
	}

	r.logger.Debug("found pending tasks", zap.String("user_id", userID), zap.Int("count", len(tasks)))
	return tasks, nil
}

// CompleteTask marks a task as completed
func (r *TaskRepository) CompleteTask(id string) error {
	r.logger.Info("completing task", zap.String("task_id", id))
	
	now := time.Now()
	result := r.db.Model(&model.Task{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":       2, // COMPLETED
		"completed_at": now,
	})
	
	if result.Error != nil {
		r.logger.Error("failed to complete task", zap.Error(result.Error), zap.String("task_id", id))
		return result.Error
	}
	
	if result.RowsAffected == 0 {
		r.logger.Warn("task not found for completion", zap.String("task_id", id))
		return ErrTaskNotFound
	}

	r.logger.Info("task completed successfully", zap.String("task_id", id))
	return nil
}

// Errors
var (
	ErrTaskNotFound = &repoerrors.Error{Message: "task not found"}
)
