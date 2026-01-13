package model

import "time"

// Notification represents the core notification entity
// Phase 1: Placeholder - will be fully implemented in Phase 2
type Notification struct {
	ID        string    `gorm:"primaryKey;type:text"`
	UserID    string    `gorm:"not null;type:text"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	// TODO: Add notification fields in Phase 2
}

// TableName specifies the table name for GORM
func (Notification) TableName() string {
	return "notifications"
}

// TODO: Add model methods and validations in Phase 2
