package model

import "time"

// Task represents the core task entity
type Task struct {
	ID          string     `gorm:"primaryKey;type:text"`
	UserID      string     `gorm:"not null;type:text;index:idx_tasks_user_status"`
	Title       string     `gorm:"not null;type:text"`
	Effort      int32      `gorm:"type:effort_level;not null;default:'MEDIUM_EFFORT'"`
	DueAtUnix   *int64     `gorm:"type:integer"` // NULL if no due date
	Status      int32      `gorm:"type:task_status;default:'PENDING';index:idx_tasks_user_status"`
	CreatedAt   time.Time  `gorm:"default:CURRENT_TIMESTAMP"`
	CompletedAt *time.Time `gorm:"type:timestamp"`
}

// TableName specifies the table name for GORM
func (Task) TableName() string {
	return "tasks"
}

// IsPending returns true if task is pending
func (t *Task) IsPending() bool {
	return t.Status == 1 // PENDING
}
