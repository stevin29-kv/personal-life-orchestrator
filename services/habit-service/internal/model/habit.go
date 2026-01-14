package model

import "time"

// Habit represents the core habit entity
// Phase 1: Placeholder - will be fully implemented in Phase 2
type Habit struct {
	ID        string    `gorm:"primaryKey;type:text"`
	UserID    string    `gorm:"not null;type:text"`
	Name      string    `gorm:"type:text"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	// TODO: Add habit fields in Phase 2
}

// TableName specifies the table name for GORM
func (Habit) TableName() string {
	return "habits"
}

// TODO: Add model methods and validations in Phase 2
