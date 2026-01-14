package repository

import (
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// HabitRepositoryInterface defines the contract for habit repository operations
type HabitRepositoryInterface interface {
	// TODO: Add repository methods when implementing Phase 2
}

// HabitRepository handles database operations for habits
// Phase 1: Placeholder - will be implemented in Phase 2
type HabitRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewHabitRepository creates a new habit repository
func NewHabitRepository(db *gorm.DB, logger *zap.Logger) HabitRepositoryInterface {
	return &HabitRepository{
		db:     db,
		logger: logger,
	}
}

// TODO: Implement database operations in Phase 2
