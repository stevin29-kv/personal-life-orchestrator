package repository

import (
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// NotificationRepositoryInterface defines the contract for notification repository operations
type NotificationRepositoryInterface interface {
	// TODO: Add repository methods when implementing Phase 2
}

// NotificationRepository handles database operations for notifications
// Phase 1: Placeholder - will be implemented in Phase 2
type NotificationRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewNotificationRepository creates a new notification repository
func NewNotificationRepository(db *gorm.DB, logger *zap.Logger) NotificationRepositoryInterface {
	return &NotificationRepository{
		db:     db,
		logger: logger,
	}
}

// TODO: Implement database operations in Phase 2
